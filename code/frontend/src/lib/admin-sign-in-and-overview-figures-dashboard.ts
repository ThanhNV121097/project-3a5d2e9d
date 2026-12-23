import { useEffect, useState } from "react";
import { sessionLost } from "./session";
import type { MeetupStatus } from "./types";

/**
 * The admin's side of the server: the sign-in door and the overview's figures.
 * Every figure is worked out by the server over all records; this file only
 * maps its answer onto the shape the page draws. A failure comes back as data,
 * never thrown.
 */
const apiBase: string = import.meta.env.VITE_API_URL ?? "/api";

export type SignInResult = "ok" | "refused" | "limited" | "unreachable";

export type SignInOutcome =
  | { result: "ok"; account: { email: string; name: string; role: string } }
  | { result: Exclude<SignInResult, "ok"> };

/**
 * Asks the server to sign the admin in. A 401 (and a 422 the form's own
 * required fields stop first) is refused, a 429 is limited, and everything
 * else (no answer, a 5xx, an unreadable body) is unreachable.
 */
export async function adminSignIn(email: string, password: string): Promise<SignInOutcome> {
  try {
    const res = await fetch(`${apiBase}/v1/admin/sessions`, {
      method: "POST",
      credentials: "include",
      headers: { "Content-Type": "application/json", Accept: "application/json" },
      body: JSON.stringify({ email, password }),
    });
    if (res.status === 401 || res.status === 422) return { result: "refused" };
    if (res.status === 429) return { result: "limited" };
    if (res.status !== 200) return { result: "unreachable" };
    const a = ((await res.json()) as { account?: { email?: unknown; name?: unknown; role?: unknown } | null }).account;
    if (a && typeof a.email === "string" && typeof a.name === "string") {
      return { result: "ok", account: { email: a.email, name: a.name, role: typeof a.role === "string" ? a.role : "admin" } };
    }
    return { result: "unreachable" };
  } catch {
    return { result: "unreachable" };
  }
}

export interface AdminOverview {
  meetups: number;
  inProgress: number;
  settled: number;
  fullyPaid: number;
  organizers: number;
  orders: number;
  cups: number;
  answers: number;
  going: number;
  notGoing: number;
  noAnswer: number;
  /** VND still unpaid on saved bills. */
  outstanding: number;
  byMonth: [string, number][];
  byKind: [string, number][];
  byVenue: [string, number][];
  byStatus: [MeetupStatus, number][];
  /** [Monday of the week as YYYY-MM-DD, meetups], oldest first. */
  perWeek: [string, number][];
}

const STATUSES: readonly string[] = ["polling", "scheduled", "orders-locked", "settled"];

/** A value the server must have sent as a number; anything else makes the whole answer unreadable. */
function num(v: unknown): number {
  if (typeof v !== "number" || !Number.isFinite(v)) throw new Error("not a number");
  return v;
}

function obj(v: unknown): Record<string, unknown> {
  if (typeof v !== "object" || v === null || Array.isArray(v)) throw new Error("not an object");
  return v as Record<string, unknown>;
}

function text(v: unknown): string {
  if (typeof v !== "string") throw new Error("not a text");
  return v;
}

function rows<T>(v: unknown, row: (r: Record<string, unknown>) => T): T[] {
  if (!Array.isArray(v)) throw new Error("not a list");
  return v.map((r) => row(obj(r)));
}

/** The server's snake_case body as the page's own shape. */
function toOverview(body: unknown): AdminOverview {
  const b = obj(body);
  const meetups = obj(b.meetups);
  const cups = obj(b.cups);
  const paid = obj(b.bills_fully_paid);
  const rsvp = obj(b.rsvp);
  return {
    meetups: num(meetups.total),
    inProgress: num(meetups.in_progress),
    settled: num(paid.of_settled),
    fullyPaid: num(paid.count),
    organizers: num(b.organizers),
    orders: num(cups.orders),
    cups: num(cups.total),
    answers: num(b.answers_collected),
    going: num(rsvp.going),
    notGoing: num(rsvp.not_going),
    noAnswer: num(rsvp.pending),
    outstanding: num(b.outstanding_vnd),
    byMonth: rows(b.meetups_by_month, (r) => [text(r.month), num(r.count)] as [string, number]),
    byKind: rows(b.cups_by_kind, (r) => [text(r.kind), num(r.cups)] as [string, number]),
    byVenue: rows(b.meetups_by_venue, (r) => [text(r.name), num(r.count)] as [string, number]),
    byStatus: rows(b.meetups_by_status, (r) => {
      const status = text(r.status);
      if (!STATUSES.includes(status)) throw new Error("unknown status");
      return [status as MeetupStatus, num(r.count)] as [MeetupStatus, number];
    }),
    perWeek: rows(b.meetups_per_week, (r) => [text(r.week_start), num(r.count)] as [string, number]),
  };
}

interface View { overview: AdminOverview | null; loading: boolean }

/**
 * The overview: `overview` is null while loading and when the figures cannot
 * be read. One request when the page opens, none after: a reload shows the
 * newest figures. A 401 or 403 means the session is over and the gate sends
 * the visitor to the door.
 */
export function useAdminOverview(): View {
  const [view, setView] = useState<View>({ overview: null, loading: true });
  useEffect(() => {
    const abort = new AbortController();
    (async () => {
      try {
        const res = await fetch(`${apiBase}/v1/admin/overview`, {
          credentials: "include",
          headers: { Accept: "application/json" },
          signal: abort.signal,
        });
        if (res.status === 401 || res.status === 403) {
          sessionLost();
          setView({ overview: null, loading: false });
          return;
        }
        if (!res.ok) throw new Error(`overview answered ${res.status}`);
        setView({ overview: toOverview(await res.json()), loading: false });
      } catch {
        if (!abort.signal.aborted) setView({ overview: null, loading: false });
      }
    })();
    return () => abort.abort();
  }, []);
  return view;
}
