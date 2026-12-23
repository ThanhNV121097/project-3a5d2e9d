import { budgetLabel } from "../survey";

/**
 * Mock of GET /v1/habits/suggestion (docs/architecture/services.md 3.8). The backend story deletes this
 * module and writes src/lib/suggestion.ts with the same fetchSuggestion signature.
 * null is the 404: fewer than two settled meetups, so no panel.
 */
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

const CANNED: Suggestion = {
  day: 5,
  part: "AFTERNOON",
  time_reason: "Free in 6 of 9 answers",
  venue: "hem-24",
  venue_name: "Hem 24",
  venue_reason: `Visited 3 times · fits your usual budget of ${budgetLabel("40-60")}`,
  answers_free: 6,
  answers_total: 9,
  visits: 3,
  budget: "40-60",
};

export function fetchSuggestion(person: string): Promise<Suggestion | null> {
  return new Promise((resolve) => {
    setTimeout(() => resolve(person ? CANNED : null), 400);
  });
}
