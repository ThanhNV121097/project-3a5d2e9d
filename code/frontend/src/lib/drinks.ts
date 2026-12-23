/**
 * A drink order: what a cup costs in a size, how a line is written down
 * (size, sugar, ice, note), and the two views the organizer reads — by person
 * and by drink.
 */
import type { MenuItem, Order, MeetupStatus } from "./types";

export const SUGAR = [0, 30, 50, 70, 100] as const;
export const ICE = ["none", "less", "regular", "hot"] as const;
export const SIZES = ["M", "L"] as const;

export interface Choice { size: "M" | "L"; sugar: number; ice: Order["ice"]; note: string }

export function unitPrice(item: Pick<MenuItem, "price" | "size_up">, size: "M" | "L"): number {
  return item.price + (size === "L" ? item.size_up : 0);
}

/** The cart keeps one string per variant; this is it, and decode is its way back. */
export function encodeChoice(c: Choice): string {
  return [c.size, c.sugar, c.ice, c.note.replace(/\|/g, " ")].join("|");
}

export function decodeChoice(text: string | undefined): Choice {
  const [size, sugar, ice, ...note] = (text ?? "").split("|");
  return {
    size: size === "L" ? "L" : "M",
    sugar: Number.isFinite(Number(sugar)) && sugar !== "" ? Number(sugar) : 50,
    ice: (ICE as readonly string[]).includes(ice) ? (ice as Order["ice"]) : "regular",
    note: note.join(" "),
  };
}

/** Orders are locked once the organizer presses "Lock orders", and stay locked. */
export function ordersLocked(status: MeetupStatus): boolean {
  return status === "orders-locked" || status === "settled";
}

export interface PersonTotal { person: string; cups: number; total: number; lines: Order[] }

export function totalsByPerson(orders: readonly Order[]): PersonTotal[] {
  const map = new Map<string, PersonTotal>();
  orders.forEach((o) => {
    const row = map.get(o.person) ?? { person: o.person, cups: 0, total: 0, lines: [] };
    row.cups += o.qty;
    row.total += o.price * o.qty;
    row.lines.push(o);
    map.set(o.person, row);
  });
  return [...map.values()].sort((a, b) => a.person.localeCompare(b.person));
}

export interface ItemTotal { key: string; item: string; size: string; sugar: number; ice: string; qty: number; total: number; people: string[] }

/** Identical cups (same drink, size, sugar and ice) are one line, so the counter hears "3 × …". */
export function totalsByItem(orders: readonly Order[]): ItemTotal[] {
  const map = new Map<string, ItemTotal>();
  orders.forEach((o) => {
    const key = [o.item, o.size, o.sugar, o.ice].join("|");
    const row = map.get(key) ?? { key, item: o.item, size: o.size, sugar: o.sugar, ice: o.ice, qty: 0, total: 0, people: [] };
    row.qty += o.qty;
    row.total += o.price * o.qty;
    row.people.push(o.person);
    map.set(key, row);
  });
  return [...map.values()].sort((a, b) => b.qty - a.qty || a.item.localeCompare(b.item));
}

export const cupsOf = (orders: readonly Order[]) => orders.reduce((n, o) => n + o.qty, 0);
export const totalOf = (orders: readonly Order[]) => orders.reduce((n, o) => n + o.price * o.qty, 0);
