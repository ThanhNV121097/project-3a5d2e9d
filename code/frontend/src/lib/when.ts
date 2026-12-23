import { formatDate, formatTime } from "./format";
import { whenOf } from "./habits";

/** "Sat 26 Dec 2026" — the one way a day is written on the site: the weekday, then the medium date. `days` is content.json's time.days. */
export function dayLabel(slot: string, days: readonly string[]): string {
  const w = whenOf(slot);
  return `${w ? days[w.day] : ""} ${formatDate(slot, "medium")}`.trim();
}

/** "Sat 26 Dec 2026 · 15:00" — a slot on the Vietnam clock. */
export function slotLabel(slot: string, days: readonly string[]): string {
  return `${dayLabel(slot, days)} · ${formatTime(slot)}`;
}

/** The cheapest drink a venue sells, for "Drinks from". */
export function fromPrice(items: readonly { venue: string; price: number }[], venue: string): number {
  const prices = items.filter((i) => i.venue === venue).map((i) => i.price);
  return prices.length ? Math.min(...prices) : 0;
}
