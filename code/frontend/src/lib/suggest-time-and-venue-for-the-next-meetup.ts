import { demoMode } from "./demo";
import { sessionLost } from "./session";
import { budgetLabel } from "./survey";

/**
 * The signed-in organizer's suggestion for the next meetup: GET /v1/habits/suggestion answers only for the
 * account behind the session cookie, so no name is sent. The server sends counts and a budget key; the two
 * reason lines are written here so money goes through the site's one formatter.
 */
const apiBase: string = import.meta.env.VITE_API_URL ?? "/api";

export interface Suggestion {
  day: number | null;
  part: "MORNING" | "AFTERNOON" | "EVENING" | null;
  time_reason: string;
  venue: string | null;
  venue_name: string | null;
  venue_reason: string;
  answers_free: number;
  answers_total: number;
  visits: number;
  budget: string | null;
}

/** The answer of GET /v1/habits/suggestion (docs/architecture/services/suggest-time-and-venue-for-the-next-meetup.md §2). */
type Wire = Omit<Suggestion, "time_reason" | "venue_reason">;

const plural = (n: number, one: string, many: string) => `${n} ${n === 1 ? one : many}`;

function withReasons(w: Wire): Suggestion {
  const time = w.day === null ? "" : `Free in ${w.answers_free} of ${plural(w.answers_total, "answer", "answers")}`;
  const venue = w.venue === null
    ? ""
    : `Visited ${plural(w.visits, "time", "times")} · ${w.budget === null ? "no budget applied" : `fits your usual budget of ${budgetLabel(w.budget)}`}`;
  return { ...w, time_reason: time, venue_reason: venue };
}

/** What the design shows while it is being looked at rather than used. */
const EXAMPLE: Wire = {
  day: 5,
  part: "AFTERNOON",
  venue: "hem-24",
  venue_name: "Hem 24",
  answers_free: 6,
  answers_total: 9,
  visits: 3,
  budget: "40-60",
};

/**
 * Reads the suggestion. Resolves null when there is nothing to show: a 404 is fewer than two settled meetups,
 * and a 401 ends the session. Any other refusal rejects, so the panel shows its one-line error.
 */
export async function fetchSuggestion(): Promise<Suggestion | null> {
  if (demoMode()) return withReasons(EXAMPLE);
  const res = await fetch(`${apiBase}/v1/habits/suggestion`, { credentials: "include", headers: { Accept: "application/json" } });
  if (res.status === 404) return null;
  if (res.status === 401) {
    sessionLost();
    return null;
  }
  if (!res.ok) throw new Error(`The suggestion could not be read (${res.status}).`);
  return withReasons((await res.json()) as Wire);
}
