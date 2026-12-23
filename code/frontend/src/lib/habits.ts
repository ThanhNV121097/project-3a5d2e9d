/**
 * What the history says about one person: when they are usually free, what
 * they usually order, where they usually go, who usually pays and who still
 * owes. Read off the saved meetups, answers and orders — never typed in.
 */
import type { Meetup, MenuItem, Order, Response } from "./types";

export const PARTS = ["morning", "afternoon", "evening"] as const;

export interface Debt { meetup: string; title: string; person: string; to: string; amount: number }
export interface Habits {
  attended: number;
  grid: number[][];
  drinks: [string, number][];
  venues: [string, number][];
  paidBill: number;
  owes: Debt[];
  owed: Debt[];
}

/** The wall-clock day and part of day of a slot written with its Vietnam offset. */
export function whenOf(slot: string): { day: number; part: number } | null {
  const m = /^(\d{4})-(\d{2})-(\d{2})T(\d{2})/.exec(slot);
  if (!m) return null;
  const weekday = new Date(Date.UTC(Number(m[1]), Number(m[2]) - 1, Number(m[3]))).getUTCDay();
  const hour = Number(m[4]);
  return { day: (weekday + 6) % 7, part: hour < 12 ? 0 : hour < 17 ? 1 : 2 };
}

const ranked = (counts: Map<string, number>): [string, number][] =>
  [...counts.entries()].sort((a, b) => b[1] - a[1] || a[0].localeCompare(b[0]));

function share(m: Meetup): number {
  return m.people.length ? Math.ceil(m.bill_total / m.people.length / 1000) * 1000 : 0;
}

export function habitsFor(person: string, all: { meetups: Meetup[]; orders: Order[]; responses: Response[]; items: MenuItem[] }): Habits {
  const past = all.meetups.filter((m) => m.status === "settled");
  const mine = past.filter((m) => m.people.includes(person));
  const grid = PARTS.map(() => [0, 0, 0, 0, 0, 0, 0]);
  const bump = (slot: string | undefined) => {
    const w = slot ? whenOf(slot) : null;
    if (w) grid[w.part][w.day] += 1;
  };
  all.responses.filter((r) => r.name === person).forEach((r) => r.free_slots.forEach(bump));
  mine.forEach((m) => bump(m.final_slot));

  const names = new Map(all.items.map((i) => [i.id, i.name]));
  const drinks = new Map<string, number>();
  all.orders.filter((o) => o.person === person).forEach((o) => {
    const name = names.get(o.item) ?? o.item;
    drinks.set(name, (drinks.get(name) ?? 0) + o.qty);
  });
  const venues = new Map<string, number>();
  mine.forEach((m) => m.venue && venues.set(m.venue, (venues.get(m.venue) ?? 0) + 1));

  const debt = (m: Meetup, who: string): Debt => ({ meetup: m.id, title: m.title, person: who, to: m.payer, amount: share(m) });
  return {
    attended: mine.length,
    grid,
    drinks: ranked(drinks).slice(0, 5),
    venues: ranked(venues),
    paidBill: mine.filter((m) => m.payer === person).length,
    owes: mine.filter((m) => m.payer !== person && !m.paid.includes(person)).map((m) => debt(m, person)),
    owed: past.filter((m) => m.payer === person).flatMap((m) => m.people.filter((p) => p !== person && !m.paid.includes(p)).map((p) => debt(m, p))),
  };
}
