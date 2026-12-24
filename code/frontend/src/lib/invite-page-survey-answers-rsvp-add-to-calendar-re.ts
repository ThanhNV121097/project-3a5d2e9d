import { useEffect, useSyncExternalStore } from "react";
import { refresh } from "../data";
import { kvGet, kvSet, useKv } from "./mock/kv";
import { apiBase } from "./site-data";
import type { Meetup, Response as Answer } from "./types";

/**
 * A guest's side of an invite link on the server: POST /v1/responses makes the first answer and the
 * person's edit token, PUT /v1/meetups/{id}/answers/{name} changes it, PUT .../rsvps/{name} is going or
 * not going. The token is shown once; it is kept on this device per meetup and name and sent as
 * X-Edit-Token, which is the only proof that an answer is the guest's own. The server judges every rule.
 */

/** What the survey form holds; the name is the person's, not part of the answer. */
export interface AnswerInput {
  free_slots: string[];
  area: string;
  budget: string;
  favourite: string;
  dietary: string;
}

/** A refusal or a failure: the HTTP status (0 when nothing answered), the error code, the first detail's code and field. */
export class GuestError extends Error {
  status: number;
  code: string;
  detail: string;
  field: string;
  constructor(status: number, code = "", detail = "", field = "") {
    super(code || "The request failed.");
    this.status = status;
    this.code = code;
    this.detail = detail;
    this.field = field;
  }
}

export const nameKey = (name: string): string => name.trim().toLowerCase();

// ---- the token of each name, kept on this device ----

type Tokens = Record<string, string>;
const NO_TOKENS: Tokens = {};
const tokenKey = (code: string) => `chot:token:${code}`;

export function tokenFor(code: string, name: string): string {
  return kvGet<Tokens>(tokenKey(code), NO_TOKENS)[nameKey(name)] ?? "";
}

export function rememberToken(code: string, name: string, token: string): void {
  kvSet(tokenKey(code), { ...kvGet<Tokens>(tokenKey(code), NO_TOKENS), [nameKey(name)]: token });
}

/** Every token this device holds for one meetup, drawn again when one is added. */
export const useTokens = (code: string): Tokens => useKv(tokenKey(code), NO_TOKENS);

// ---- the request ----

interface Reply {
  status: number;
  body: Record<string, unknown> | null;
}

async function send(method: string, path: string, token: string, json?: unknown, signal?: AbortSignal): Promise<Reply> {
  const headers: Record<string, string> = { Accept: "application/json" };
  if (json !== undefined) headers["Content-Type"] = "application/json";
  if (token) headers["X-Edit-Token"] = token;
  let res: Awaited<ReturnType<typeof fetch>>;
  try {
    res = await fetch(`${apiBase}/v1${path}`, {
      method,
      headers,
      credentials: "include",
      body: json === undefined ? undefined : JSON.stringify(json),
      signal,
    });
  } catch (err) {
    if (signal?.aborted) throw err;
    throw new GuestError(0);
  }
  let body: Record<string, unknown> | null = null;
  try {
    body = (await res.json()) as Record<string, unknown>;
  } catch {
    body = null;
  }
  return { status: res.status, body };
}

function refused(reply: Reply): GuestError {
  const error = (reply.body as { error?: { code?: unknown; details?: { code?: unknown; field?: unknown }[] } } | null)?.error;
  const first = error?.details?.[0];
  const text = (v: unknown) => (typeof v === "string" ? v : "");
  return new GuestError(reply.status, text(error?.code), text(first?.code), text(first?.field).replace(/\[\d+\]$/, ""));
}

// ---- the answer this device holds ----

const known = new Map<string, Answer>();
const listeners = new Set<() => void>();
let tick = 0;

const subscribe = (l: () => void) => {
  listeners.add(l);
  return () => { listeners.delete(l); };
};
const changed = () => listeners.forEach((l) => l());
const answerKey = (meetup: string, name: string) => `${meetup}|${nameKey(name)}`;

function remember(key: string, answer: Answer | undefined) {
  if (answer) known.set(key, answer);
  else known.delete(key);
  changed();
}

/** Asks every reader of an answer to read it again, and the meetup too: its people and its status moved. */
function reread() {
  tick += 1;
  refresh("meetups");
  changed();
}

/** This guest's own answer: what a write answered at once, then what the server holds. */
export function useMyAnswer(meetup: Meetup | undefined, name: string): Answer | undefined {
  const key = meetup && name.trim() ? answerKey(meetup.id, name) : "";
  const mine = useSyncExternalStore(subscribe, () => (key ? known.get(key) : undefined), () => undefined);
  const again = useSyncExternalStore(subscribe, () => tick, () => 0);
  const id = meetup?.id;
  const code = meetup?.code;

  useEffect(() => {
    if (!key || !id || !code) return undefined;
    const ctl = new AbortController();
    send("GET", `/responses?meetup=${encodeURIComponent(id)}&limit=100`, tokenFor(code, name), undefined, ctl.signal).then(
      (reply) => {
        if (reply.status !== 200) return;
        const items = (reply.body?.items ?? []) as Answer[];
        remember(key, items.find((r) => nameKey(r.name) === nameKey(name)));
      },
      () => undefined,
    );
    return () => ctl.abort();
  }, [key, id, code, name, again]);
  return mine;
}

/**
 * Sends the form: a change of an answer this device holds the token for, otherwise the first answer.
 * A new person's token is kept before anything else happens. A refusal is a GuestError.
 */
export async function sendAnswer(meetup: Meetup, name: string, input: AnswerInput, hasAnswer: boolean): Promise<Answer> {
  const who = name.trim();
  const token = tokenFor(meetup.code, who);
  let reply: Reply | undefined;
  if (token && hasAnswer) {
    reply = await send("PUT", `/meetups/${encodeURIComponent(meetup.id)}/answers/${encodeURIComponent(who)}`, token, input);
    if (reply.status === 404) reply = undefined;
  }
  reply ??= await send("POST", "/responses", token, { meetup: meetup.id, name: who, ...input });
  if (reply.status !== 200 && reply.status !== 201) throw refused(reply);
  const saved = reply.body as unknown as Answer & { edit_token?: string };
  if (saved.edit_token) rememberToken(meetup.code, who, saved.edit_token);
  const { edit_token: _issued, ...answer } = saved;
  void _issued;
  remember(answerKey(meetup.id, who), answer);
  reread();
  return answer;
}

/** Going or not going, once the time is locked. A name nobody answered under yet gets an answer made of this press. */
export async function setRsvp(meetup: Meetup, name: string, rsvp: "going" | "not-going"): Promise<void> {
  const who = name.trim();
  const reply = await send("PUT", `/meetups/${encodeURIComponent(meetup.id)}/rsvps/${encodeURIComponent(who)}`, tokenFor(meetup.code, who), { rsvp });
  if (reply.status !== 200 && reply.status !== 201) throw refused(reply);
  const issued = reply.body?.edit_token;
  if (typeof issued === "string") rememberToken(meetup.code, who, issued);
  const key = answerKey(meetup.id, who);
  const held = known.get(key);
  if (held) remember(key, { ...held, rsvp });
  reread();
}

/** Re-reads the meetup after a refusal that says it moved (the time was locked while the form was open). */
export function meetupMoved(): void {
  refresh("meetups");
}

/** Whether a name is free, taken or this device's own, so the form can say so before it is sent. A hint, never a gate. */
export async function checkName(meetup: Pick<Meetup, "id" | "code">, name: string, signal?: AbortSignal): Promise<"FREE" | "TAKEN" | "YOURS"> {
  const who = name.trim();
  const query = `code=${encodeURIComponent(meetup.code)}&name=${encodeURIComponent(who)}`;
  const reply = await send("GET", `/meetups/${encodeURIComponent(meetup.id)}/name-checks?${query}`, tokenFor(meetup.code, who), undefined, signal);
  const state = reply.body?.name_state;
  if (reply.status !== 200 || (state !== "FREE" && state !== "TAKEN" && state !== "YOURS")) throw refused(reply);
  return state;
}
