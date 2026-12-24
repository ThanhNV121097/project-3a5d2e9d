/**
 * The parts of a day the Habits page draws its grid in. The statistics
 * themselves are worked out by the server (GET /v1/habits).
 */
export const PARTS = ["morning", "afternoon", "evening"] as const;

/** The wall-clock day and part of day of a slot written with its Vietnam offset. */
export function whenOf(slot: string): { day: number; part: number } | null {
  const m = /^(\d{4})-(\d{2})-(\d{2})T(\d{2})/.exec(slot);
  if (!m) return null;
  const weekday = new Date(Date.UTC(Number(m[1]), Number(m[2]) - 1, Number(m[3]))).getUTCDay();
  const hour = Number(m[4]);
  return { day: (weekday + 6) % 7, part: hour < 12 ? 0 : hour < 17 ? 1 : 2 };
}
