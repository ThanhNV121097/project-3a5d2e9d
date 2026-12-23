/**
 * The admin story's mock: sign-in and the overview's figures. The API replaces this one file
 * (POST /v1/admin/sign-in, GET /v1/admin/overview); the figures here are worked out from the
 * design's records, the server will work them out over all of them.
 */
import { useCollection } from "../../data";
import { cupsOf, totalOf } from "../drinks";
import { businessNow } from "../format";
import { addDays, owing } from "../meetups";
import { computeSplit } from "../split";
import type { Meetup, MeetupStatus, MenuItem, Order, Response, Venue } from "../types";

export type SignInResult = "ok" | "refused" | "limited" | "unreachable";

const MAX_FAILURES = 10;
const failures = new Map<string, number>();

/** Mock of the sign-in call: organizer addresses are refused like any unknown one, and ten refusals lock an address out. */
export async function adminSignIn(email: string, password: string): Promise<SignInResult> {
  const key = email.trim().toLowerCase();
  if (typeof navigator !== "undefined" && !navigator.onLine) return "unreachable";
  if ((failures.get(key) ?? 0) >= MAX_FAILURES) return "limited";
  if (key.startsWith("organizer@") || !password) {
    failures.set(key, (failures.get(key) ?? 0) + 1);
    return "refused";
  }
  failures.delete(key);
  return "ok";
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
  /** VND still owed on settled bills. */
  outstanding: number;
  byMonth: [string, number][];
  byKind: [string, number][];
  byVenue: [string, number][];
  byStatus: [MeetupStatus, number][];
  /** [Monday of the week as YYYY-MM-DD, meetups created], oldest first. */
  perWeek: [string, number][];
}

const STATUSES: MeetupStatus[] = ["polling", "scheduled", "orders-locked", "settled"];

const ranked = (keys: string[]): [string, number][] => {
  const map = new Map<string, number>();
  keys.filter(Boolean).forEach((k) => map.set(k, (map.get(k) ?? 0) + 1));
  return [...map.entries()].sort((a, b) => b[1] - a[1] || a[0].localeCompare(b[0]));
};

/** The Vietnam calendar day of a moment, so 23:30 on the 31st stays in December. */
const vnDay = (moment: string | undefined): string => {
  if (!moment || Number.isNaN(new Date(moment).getTime())) return "";
  return businessNow(new Date(moment)).day;
};

const mondayOf = (day: string): string => {
  const [y, m, d] = day.split("-").map(Number);
  return addDays(day, -((new Date(Date.UTC(y, m - 1, d)).getUTCDay() + 6) % 7));
};

function outstandingOf(settled: Meetup[], orders: Order[]): number {
  return settled.reduce((sum, m) => {
    const mine = orders.filter((o) => o.meetup === m.id);
    const people = m.people.map((name) => ({ name, ordered: totalOf(mine.filter((o) => o.person === name)), custom: 0 }));
    const split = computeSplit(people, { bill: m.bill_total, ship: m.ship, discount: m.discount, tip: m.tip },
      m.split_mode === "custom" ? "equal" : m.split_mode, { payer: m.payer });
    const owed = new Set(owing(m));
    return sum + split.shares.filter((s) => owed.has(s.name)).reduce((a, s) => a + s.amount, 0);
  }, 0);
}

interface Records { meetups: Meetup[]; orders: Order[]; items: MenuItem[]; venues: Venue[]; answers: Response[] }

function build(r: Records, orderCount: number, meetupCount: number): AdminOverview {
  const settled = r.meetups.filter((m) => m.status === "settled");
  const kinds = new Map<string, number>();
  r.orders.forEach((o) => {
    const kind = r.items.find((i) => i.id === o.item)?.kind ?? "";
    if (kind) kinds.set(kind, (kinds.get(kind) ?? 0) + o.qty);
  });
  const weeks = ranked(r.meetups.map((m) => vnDay(m.created_at ?? m.slots[0])).filter(Boolean).map(mondayOf))
    .sort((a, b) => a[0].localeCompare(b[0]));
  return {
    meetups: meetupCount,
    inProgress: r.meetups.length - settled.length,
    settled: settled.length,
    fullyPaid: settled.filter((m) => owing(m).length === 0).length,
    organizers: new Set(r.meetups.map((m) => m.organizer)).size,
    orders: orderCount,
    cups: cupsOf(r.orders),
    answers: r.answers.length,
    going: r.answers.filter((a) => a.rsvp === "going").length,
    notGoing: r.answers.filter((a) => a.rsvp === "not-going").length,
    noAnswer: r.answers.filter((a) => a.rsvp === "pending").length,
    outstanding: outstandingOf(settled, r.orders),
    byMonth: ranked(r.meetups.map((m) => vnDay(m.final_slot ?? m.slots[0]).slice(0, 7))),
    byKind: [...kinds.entries()].sort((a, b) => b[1] - a[1]),
    byVenue: ranked(r.meetups.map((m) => r.venues.find((v) => v.id === m.venue)?.name ?? "")),
    byStatus: STATUSES.map((s) => [s, r.meetups.filter((m) => m.status === s).length] as [MeetupStatus, number]),
    perWeek: weeks.slice(-8),
  };
}

/** The overview: `overview` is null while loading and when the figures cannot be read. */
export function useAdminOverview(): { overview: AdminOverview | null; loading: boolean } {
  const meetups = useCollection<Meetup>("meetups", { pageSize: 500 });
  const orders = useCollection<Order>("orders", { pageSize: 500 });
  const items = useCollection<MenuItem>("menu_items", { pageSize: 200 });
  const venues = useCollection<Venue>("venues", { pageSize: 100 });
  const answers = useCollection<Response>("responses", { pageSize: 500 });
  const all = [meetups, orders, items, venues, answers];
  const loading = all.some((c) => c.loading);
  if (loading || all.some((c) => c.error)) return { overview: null, loading };
  const records = { meetups: meetups.items, orders: orders.items, items: items.items, venues: venues.items, answers: answers.items };
  return { overview: build(records, orders.total, meetups.total), loading: false };
}
