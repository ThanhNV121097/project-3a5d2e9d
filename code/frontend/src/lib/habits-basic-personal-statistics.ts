import { useEffect, useMemo, useState } from "react";
import { useDemo } from "./demo";
import { sessionLost, useSession } from "./session";

/**
 * The signed-in person's own statistics, worked out by the server: GET /v1/habits answers only for the
 * account behind the session cookie, so this sends no name and the page can never ask for another person's.
 */
const apiBase: string = import.meta.env.VITE_API_URL ?? "/api";

/** The answer of GET /v1/habits (docs/architecture/services.md §3.8). */
export interface HabitsStats {
  person: string;
  figures: { meetups: number; times_paid: number; you_owe: number; owed_to_you: number };
  free_grid: { day: number; part: "MORNING" | "AFTERNOON" | "EVENING"; count: number }[];
  top_drinks: { name: string; cups: number }[];
  top_venues: { venue: string; name: string; visits: number }[];
  you_owe: { meetup: string; title: string; payer: string; amount: number }[];
  owed_to_you: { meetup: string; title: string; person: string; amount: number }[];
  history: { meetup: string; date: string; title: string; venue: string; venue_name: string; people_count: number; bill_total: number; still_owe_count: number }[];
}

/** Reads the statistics. A 401 ends the session here; any other refusal rejects so the caller can log it. */
export async function fetchHabits(signal?: AbortSignal): Promise<HabitsStats | null> {
  const res = await fetch(`${apiBase}/v1/habits`, { credentials: "include", headers: { Accept: "application/json" }, signal });
  if (res.status === 401) {
    sessionLost();
    return null;
  }
  if (!res.ok) throw new Error(`The statistics could not be read (${res.status}).`);
  return (await res.json()) as HabitsStats;
}

const PARTS = ["MORNING", "AFTERNOON", "EVENING"] as const;

/** What the design shows while it is being looked at rather than used: a person with a little of everything. */
function example(person: string): HabitsStats {
  const counts: Record<string, number> = { "5-AFTERNOON": 3, "6-MORNING": 1, "4-EVENING": 2 };
  return {
    person,
    figures: { meetups: 5, times_paid: 2, you_owe: 75000, owed_to_you: 55000 },
    free_grid: Array.from({ length: 21 }, (_, i) => {
      const day = Math.floor(i / 3);
      const part = PARTS[i % 3];
      return { day, part, count: counts[`${day}-${part}`] ?? 0 };
    }),
    top_drinks: [{ name: "Cà phê sữa", cups: 4 }, { name: "Trà đào", cups: 2 }],
    top_venues: [{ venue: "hem-24", name: "Hem 24", visits: 3 }, { venue: "cafe-a", name: "Cafe A", visits: 1 }],
    you_owe: [{ meetup: "m-fri", title: "Friday drinks", payer: "Mai", amount: 40000 }, { meetup: "m-sat", title: "Saturday coffee", payer: "Mai", amount: 35000 }],
    owed_to_you: [{ meetup: "m-lunch", title: "Lunch check", person: "Khanh", amount: 55000 }],
    history: [
      { meetup: "m-sat", date: "2026-12-26T15:00:00+07:00", title: "Saturday coffee", venue: "hem-24", venue_name: "Hem 24", people_count: 4, bill_total: 850000, still_owe_count: 0 },
      { meetup: "m-fri", date: "2026-12-25T19:00:00+07:00", title: "Friday drinks", venue: "cafe-a", venue_name: "Cafe A", people_count: 3, bill_total: 420000, still_owe_count: 1 },
    ],
  };
}

interface Loaded {
  identity: string;
  stats: HabitsStats;
}

/**
 * The statistics of whoever is signed in, or null until they arrive. It is read again when the identity
 * changes, and an answer that belongs to a request no longer wanted is dropped, so two accounts signed in
 * one after the other in the same tab never see each other's figures. A failure leaves it null: an empty
 * page would claim "no history" falsely.
 */
export function useHabitsStats(): HabitsStats | null {
  const demo = useDemo();
  const session = useSession();
  const identity = session?.email ?? "";
  const [state, setState] = useState<Loaded | null>(null);
  const sample = useMemo(() => example(session?.name ?? ""), [session?.name]);

  useEffect(() => {
    if (demo || !identity) return undefined;
    const ctl = new AbortController();
    fetchHabits(ctl.signal).then(
      (stats) => {
        if (stats && !ctl.signal.aborted) setState({ identity, stats });
      },
      (err: unknown) => {
        if (!ctl.signal.aborted) console.error(err);
      },
    );
    return () => ctl.abort();
  }, [demo, identity]);

  if (demo) return sample;
  return state && state.identity === identity ? state.stats : null;
}
