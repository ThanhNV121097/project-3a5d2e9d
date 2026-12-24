import { demoMode } from "./demo";
import { sessionLost } from "./session";
import { budgetLabel } from "./survey";

/**
 * The suggested time and venue for the signed-in organizer's next meetup, worked out by the server from
 * their own settled meetups. GET /v1/habits/suggestion sends counts only; the two reason lines are written
 * here so that money goes through the site's one formatter.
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

type Answer = Omit<Suggestion, "time_reason" | "venue_reason">;

const plural = (n: number, one: string, many: string) => `${n} ${n === 1 ? one : many}`;

function withReasons(a: Answer): Suggestion {
  const time = a.day === null ? "" : `Free in ${a.answers_free} of ${plural(a.answers_total, "answer", "answers")}`;
  const visited = `Visited ${plural(a.visits, "time", "times")}`;
  const budget = a.budget === null ? " · no budget applied" : ` · fits your usual budget of ${budgetLabel(a.budget)}`;
  return { ...a, time_reason: time, venue_reason: a.venue === null ? "" : visited + budget };
}

/** What the design shows while it is being looked at rather than used. */
const example: Answer = {
  day: 5,
  part: "AFTERNOON",
  answers_free: 6,
  answers_total: 9,
  venue: "hem-24",
  venue_name: "Hem 24",
  visits: 3,
  budget: "40-60",
};

/**
 * Reads the suggestion. null means no panel: the server answered 404 (fewer than two settled meetups) or
 * the session is over (401, which also ends it here). Any other failure rejects, so the panel shows its
 * one-line error.
 */
export async function fetchSuggestion(): Promise<Suggestion | null> {
  if (demoMode()) return withReasons(example);
  const res = await fetch(`${apiBase}/v1/habits/suggestion`, { credentials: "include", headers: { Accept: "application/json" } });
  if (res.status === 404) return null;
  if (res.status === 401) {
    sessionLost();
    return null;
  }
  if (!res.ok) throw new Error(`The suggestion could not be read (${res.status}).`);
  return withReasons((await res.json()) as Answer);
}
