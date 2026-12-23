import { useCollection } from "../../data";
import { habitsFor, PARTS } from "../habits";
import { owing } from "../meetups";
import { useSession } from "../session";
import type { Meetup, MenuItem, Order, Response, Venue } from "../types";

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

const key = (name: string) => name.trim().toLowerCase();
const total = (rows: { amount: number }[]) => rows.reduce((n, r) => n + r.amount, 0);

/** The signed-in person's statistics, worked out from the design's records; the backend story replaces this with the API call. */
export function useHabitsStats(): HabitsStats {
  const session = useSession();
  const meetups = useCollection<Meetup>("meetups", { pageSize: 100 }).items;
  const orders = useCollection<Order>("orders", { pageSize: 300 }).items;
  const answers = useCollection<Response>("responses", { pageSize: 300 }).items;
  const items = useCollection<MenuItem>("menu_items", { pageSize: 100 }).items;
  const venues = useCollection<Venue>("venues", { pageSize: 50 }).items;

  const asked = session?.name ?? "";
  const person = meetups.flatMap((m) => m.people).find((p) => key(p) === key(asked)) ?? asked;
  const h = habitsFor(person, { meetups, orders, responses: answers, items });
  const venueName = (id?: string) => venues.find((v) => v.id === id)?.name ?? "—";
  const you_owe = h.owes.map((d) => ({ meetup: d.meetup, title: d.title, payer: d.to, amount: d.amount }));
  const owed_to_you = h.owed.map((d) => ({ meetup: d.meetup, title: d.title, person: d.person, amount: d.amount }));

  return {
    person: asked,
    figures: { meetups: h.attended, times_paid: h.paidBill, you_owe: total(you_owe), owed_to_you: total(owed_to_you) },
    free_grid: h.grid.flatMap((row, p) => row.map((count, day) => ({ day, part: PARTS[p].toUpperCase() as HabitsStats["free_grid"][number]["part"], count }))),
    top_drinks: h.drinks.map(([name, cups]) => ({ name, cups })),
    top_venues: h.venues.map(([venue, visits]) => ({ venue, name: venueName(venue), visits })),
    you_owe,
    owed_to_you,
    history: meetups
      .filter((m) => m.status === "settled" && m.people.includes(person))
      .sort((a, b) => new Date(b.final_slot ?? 0).getTime() - new Date(a.final_slot ?? 0).getTime())
      .map((m) => ({
        meetup: m.id, date: m.final_slot ?? "", title: m.title, venue: m.venue ?? "", venue_name: venueName(m.venue),
        people_count: m.people.length, bill_total: m.bill_total, still_owe_count: owing(m).length,
      })),
  };
}
