import { useEffect, useSyncExternalStore } from "react";
import { refresh } from "../data";
import type { CartLine } from "./cart";
import { decodeChoice } from "./drinks";
import { nameKey, rememberToken, tokenFor } from "./invite-page-survey-answers-rsvp-add-to-calendar-re";
import { apiBase } from "./site-data";
import type { Meetup, Order } from "./types";

/**
 * A guest's drink order on the server: POST /v1/orders sends the whole cart under a name (one request, all
 * lines or none) and may issue the name's edit token, PUT /v1/meetups/{id}/orders/{name} replaces the
 * guest's own lines in one step, and GET /v1/orders returns only the lines this device's token owns. The
 * price of a cup is never sent: the server works it out from the venue's menu. Every refusal is a value,
 * never a throw, so the panel can keep the draft and say what happened.
 */

export type OrderResult =
  | { ok: true; items: Order[] }
  | { ok: false; status: number; code: string; detail: string; field: string };

type Target = Pick<Meetup, "id" | "code">;

interface Reply {
  status: number;
  body: Record<string, unknown> | null;
}

async function call(method: string, path: string, token: string, json?: unknown, signal?: AbortSignal): Promise<Reply> {
  const headers: Record<string, string> = { Accept: "application/json" };
  if (json !== undefined) headers["Content-Type"] = "application/json";
  if (token) headers["X-Edit-Token"] = token;
  try {
    const res = await fetch(`${apiBase}/v1${path}`, {
      method,
      headers,
      credentials: "include",
      body: json === undefined ? undefined : JSON.stringify(json),
      signal,
    });
    let body: Record<string, unknown> | null = null;
    try {
      body = (await res.json()) as Record<string, unknown>;
    } catch {
      body = null;
    }
    return { status: res.status, body };
  } catch (err) {
    if (signal?.aborted) throw err;
    return { status: 0, body: null };
  }
}

const text = (v: unknown) => (typeof v === "string" ? v : "");

function refused(reply: Reply): OrderResult {
  const error = (reply.body as { error?: { code?: unknown; details?: { code?: unknown; field?: unknown }[] } } | null)?.error;
  const first = error?.details?.[0];
  return { ok: false, status: reply.status, code: text(error?.code), detail: text(first?.code), field: text(first?.field).replace(/\[\d+\]/g, "") };
}

/** The lines as the server takes them: the cart's variant decoded, no price. */
const payload = (lines: readonly CartLine[]) =>
  lines.map((l) => {
    const c = decodeChoice(l.variant);
    return { item: l.id, size: c.size, sugar: c.sugar, ice: c.ice, note: c.note, qty: l.qty };
  });

// ---- the lines this device holds ----

const known = new Map<string, Order[]>();
const listeners = new Set<() => void>();
let tick = 0;

const subscribe = (l: () => void) => {
  listeners.add(l);
  return () => { listeners.delete(l); };
};
const changed = () => listeners.forEach((l) => l());
const keyOf = (meetup: string, name: string) => `${meetup}|${nameKey(name)}`;

/** Asks every reader of the lines to read them again, and the meetup too: its people moved. */
function reread() {
  tick += 1;
  refresh("meetups");
  changed();
}

function settle(meetup: Target, name: string, reply: Reply): OrderResult {
  if (reply.status !== 200 && reply.status !== 201) return refused(reply);
  const items = (reply.body?.items ?? []) as Order[];
  const issued = reply.body?.edit_token;
  if (typeof issued === "string") rememberToken(meetup.code, name, issued);
  known.set(keyOf(meetup.id, name), items);
  reread();
  return { ok: true, items };
}

/** Sends a cart as a first order under a name. The token it is given is kept before anything else happens. */
export async function sendOrder(meetup: Target, person: string, lines: readonly CartLine[]): Promise<OrderResult> {
  const who = person.trim();
  const reply = await call("POST", "/orders", tokenFor(meetup.code, who), { meetup: meetup.id, person: who, lines: payload(lines) });
  return settle(meetup, who, reply);
}

/** Replaces this guest's own lines with the cart, in one step: a failure leaves the earlier lines as they were. */
export async function replaceOrder(meetup: Target, name: string, lines: readonly CartLine[]): Promise<OrderResult> {
  const who = name.trim();
  const reply = await call("PUT", `/meetups/${encodeURIComponent(meetup.id)}/orders/${encodeURIComponent(who)}`, tokenFor(meetup.code, who), { lines: payload(lines) });
  return settle(meetup, who, reply);
}

const NONE: Order[] = [];

/** This guest's own lines: what a write answered at once, then what the server holds. Nothing without a name and its token. */
export function useMyOrder(meetup: Target | undefined, name: string): Order[] {
  const id = meetup?.id;
  const code = meetup?.code;
  const key = id && name.trim() ? keyOf(id, name) : "";
  const mine = useSyncExternalStore(subscribe, () => (key ? known.get(key) ?? NONE : NONE), () => NONE);
  const again = useSyncExternalStore(subscribe, () => tick, () => 0);

  useEffect(() => {
    if (!key || !id || !code) return undefined;
    const token = tokenFor(code, name);
    if (!token) return undefined;
    const ctl = new AbortController();
    call("GET", `/orders?meetup=${encodeURIComponent(id)}&limit=100`, token, undefined, ctl.signal).then(
      (reply) => {
        if (reply.status !== 200) return;
        const items = ((reply.body?.items ?? []) as Order[]).filter((o) => nameKey(o.person) === nameKey(name));
        known.set(key, items);
        changed();
      },
      () => undefined,
    );
    return () => ctl.abort();
  }, [key, id, code, name, again]);
  return mine;
}
