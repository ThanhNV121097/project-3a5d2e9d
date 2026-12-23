import { useCallback, useEffect, useState } from "react";
import { useCollection } from "../data";
import { useDemo } from "./demo";
import { sessionLost } from "./session";
import { toSlot } from "./slots";
import type { Meetup, Response, Venue } from "./types";

/**
 * The organizer's meetups on the server: POST /v1/my-meetups opens one, GET /v1/my-meetups lists the
 * signed-in organizer's own (open ones, and settled ones for the history). The server judges every rule
 * and makes the organizer, the status and the invite code; the browser sends only what the form holds.
 */
const apiBase: string = import.meta.env.VITE_API_URL ?? "/api";

export const MAX_SLOTS = 10;
export const MAX_VENUES = 3;
/** Most pages read for one list: a hundred meetups each, far more than one organizer runs at once. */
const MAX_PAGES = 5;

/** The API's 422 VALIDATION_FAILED: the field it names and the words to show for it. */
export class MeetupFieldError extends Error {
  field: string;
  key: string;
  constructor(field: string, key: string) {
    super(key);
    this.field = field;
    this.key = key;
  }
}

export interface NewMeetupInput {
  title: string;
  description: string;
  slots: { day: string; time: string }[];
  venues: string[];
}

/** A meetup of the organizer's with the two numbers its card shows. */
export type MyMeetup = Meetup & { answered_count: number; people_count: number };

const failure = (field: string, key: string) => new MeetupFieldError(field, `pages.newmeetup.errors.${key}`);

/** Which line of the form each refusal of the server is shown under. */
function refusal(field: string, code: string): MeetupFieldError | null {
  switch (field.replace(/\[\d+\]$/, "")) {
    case "title": return failure("title", "title");
    case "description": return failure("description", "description");
    case "slots":
      if (code === "TOO_MANY" || code === "REQUIRED") return failure("slots", "tooManySlots");
      if (code === "IN_THE_PAST") return failure("slots", "past");
      if (code === "NOT_UNIQUE") return failure("slots", "repeat");
      return null;
    case "candidate_venues":
      if (code === "TOO_MANY") return failure("candidate_venues", "tooManyVenues");
      if (code === "UNKNOWN_REFERENCE") return failure("candidate_venues", "unknownVenue");
      return null;
    default: return null;
  }
}

async function readBody(res: Response | globalThis.Response): Promise<unknown> {
  try {
    return await res.json();
  } catch {
    return null;
  }
}

/**
 * Opens a meetup and answers its id and invite code. A refusal the form has a line for is a
 * MeetupFieldError; every other failure is a plain Error ("could not be created"). It is not retried:
 * a lost answer may hide a meetup that was made, and the organizer finds it in their list.
 */
export async function createMeetup(input: NewMeetupInput): Promise<{ id: string; code: string }> {
  let res: globalThis.Response;
  try {
    res = await fetch(`${apiBase}/v1/my-meetups`, {
      method: "POST",
      credentials: "include",
      headers: { "Content-Type": "application/json", Accept: "application/json" },
      body: JSON.stringify({
        title: input.title,
        description: input.description,
        slots: input.slots.map((s) => toSlot(s.day, s.time)),
        candidate_venues: input.venues,
      }),
    });
  } catch {
    throw new Error("The meetup could not be created.");
  }
  const body = await readBody(res);
  if (res.status === 201) {
    const made = body as { id?: unknown; code?: unknown } | null;
    if (typeof made?.id === "string" && typeof made.code === "string") return { id: made.id, code: made.code };
  }
  if (res.status === 401) sessionLost();
  if (res.status === 422) {
    const first = (body as { error?: { details?: { field?: unknown; code?: unknown }[] } } | null)?.error?.details?.[0];
    const found = typeof first?.field === "string" && typeof first.code === "string" ? refusal(first.field, first.code) : null;
    if (found) throw found;
  }
  throw new Error("The meetup could not be created.");
}

/** Every meetup of one state, a hundred a page, from the signed-in organizer's own list. */
async function readState(state: "open" | "settled", signal: AbortSignal): Promise<MyMeetup[]> {
  const out: MyMeetup[] = [];
  for (let page = 1; page <= MAX_PAGES; page += 1) {
    const res = await fetch(`${apiBase}/v1/my-meetups?state=${state}&limit=100&page=${page}`, {
      credentials: "include",
      headers: { Accept: "application/json" },
      signal,
    });
    if (res.status === 401) {
      sessionLost();
      throw new Error("Signed out");
    }
    if (!res.ok) throw new Error(`The meetups could not be read (${res.status}).`);
    const body = (await res.json()) as { items?: MyMeetup[]; total?: number };
    out.push(...(body.items ?? []));
    if (!body.items?.length || out.length >= (body.total ?? 0)) break;
  }
  return out;
}

/** The example meetups the Studio and the walk draw the page with: nobody is signed in there. */
async function readSamples(signal: AbortSignal): Promise<{ open: MyMeetup[]; past: MyMeetup[] }> {
  const read = async <T,>(path: string): Promise<T[]> => {
    const res = await fetch(`${apiBase}${path}?limit=100`, { headers: { Accept: "application/json" }, signal });
    if (!res.ok) throw new Error(`The meetups could not be read (${res.status}).`);
    return ((await res.json()) as { items?: T[] }).items ?? [];
  };
  const [meetups, answers] = await Promise.all([read<Meetup>("/v1/meetups"), read<Response>("/v1/responses")]);
  const all = meetups.map((m) => ({ ...m, answered_count: answers.filter((a) => a.meetup === m.id).length, people_count: m.people.length }));
  return { open: all.filter((m) => m.status !== "settled"), past: all.filter((m) => m.status === "settled") };
}

const when = (m: Meetup) => new Date(m.final_slot ?? m.slots[0] ?? 0).getTime();

interface Loaded { open: MyMeetup[]; past: MyMeetup[]; error: Error | null; settled: boolean }

/** The signed-in organizer's own meetups: open ones soonest first, settled ones newest first. */
export function useMyMeetups() {
  const demo = useDemo();
  const venues = useCollection<Venue>("venues", { pageSize: 50 });
  const [attempt, setAttempt] = useState(0);
  const [loaded, setLoaded] = useState<Loaded>({ open: [], past: [], error: null, settled: false });

  useEffect(() => {
    const ctl = new AbortController();
    setLoaded((p) => (p.settled || p.error ? { open: [], past: [], error: null, settled: false } : p));
    const done = demo
      ? readSamples(ctl.signal)
      : Promise.all([readState("open", ctl.signal), readState("settled", ctl.signal)]).then(([open, past]) => ({ open, past }));
    done.then(
      ({ open, past }) => setLoaded({ open, past, error: null, settled: true }),
      (err: unknown) => {
        if (!ctl.signal.aborted) setLoaded({ open: [], past: [], error: err instanceof Error ? err : new Error("failed"), settled: true });
      },
    );
    return () => ctl.abort();
  }, [demo, attempt]);

  const retry = useCallback(() => setAttempt((n) => n + 1), []);
  return {
    open: [...loaded.open].sort((a, b) => when(a) - when(b)),
    past: [...loaded.past].sort((a, b) => when(b) - when(a)),
    loading: !loaded.settled || venues.loading,
    error: loaded.error ?? venues.error,
    retry,
    venueName: (id?: string) => venues.items.find((v) => v.id === id)?.name ?? "—",
  };
}
