import { toSlot } from "./slots";
import type { Meetup, MeetupStatus } from "./types";

/** Survey → time and venue → drinks → settle up. The number is the step a meetup is on; earlier steps are done. */
export function currentStep(status: MeetupStatus): number {
  switch (status) {
    case "polling": return 0;
    case "scheduled": return 2;
    case "orders-locked": return 3;
    default: return 4;
  }
}

/** "2026-12-23" + 3 days = "2026-12-26", calendar days, no time zone in the way. */
export function addDays(day: string, n: number): string {
  const [y, m, d] = day.split("-").map(Number);
  const next = new Date(Date.UTC(y, m - 1, d + n));
  return next.toISOString().slice(0, 10);
}

/** "Friday drinks!" → "friday-drinks-4k7x": a link people can read aloud. */
export function slugCode(title: string, random: string): string {
  const slug = title
    .normalize("NFD")
    .replace(/[̀-ͯ]/g, "")
    .replace(/đ/gi, "d")
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, "-")
    .replace(/^-+|-+$/g, "")
    .slice(0, 12)
    .replace(/-+$/, "");
  return `${slug || "meetup"}-${random}`;
}

/** Everyone but the person who paid, who has not marked their share paid. */
export function owing(m: Pick<Meetup, "people" | "payer" | "paid">): string[] {
  return m.people.filter((p) => p !== m.payer && !m.paid.includes(p));
}

/** When the two reminders go out, written as Vietnam-clock slots like every other time on the site. */
export function reminderTimes(finalSlot: string): { dayBefore: string; hourBefore: string } {
  const at = new Date(finalSlot).getTime();
  const slotAt = (ms: number) => {
    const wall = new Date(ms + 7 * 3_600_000).toISOString();
    return toSlot(wall.slice(0, 10), wall.slice(11, 16));
  };
  return { dayBefore: slotAt(at - 24 * 3_600_000), hourBefore: slotAt(at - 3_600_000) };
}
