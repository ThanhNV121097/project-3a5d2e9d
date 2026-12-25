/**
 * Mock of the Google Calendar event block, deleted when the API lands: GET /v1/meetups/{id}/calendar-event
 * answers { available, created, event_url, invited }; POST starts the Google consent flow with the typed emails.
 * The shapes below are assumptions (services.md has not decided them yet).
 */
export interface CalendarEventStatus {
  available: boolean;
  created: boolean;
  event_url: string;
  invited: number;
}

export type StartResult = { ok: true; url: string } | { ok: false; reason: "emails" | "failed" };

const key = (id: string) => `mock:calendar-event:${id}`;
const EMAIL = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;

export async function readCalendarEvent(id: string): Promise<CalendarEventStatus> {
  const made = sessionStorage.getItem(key(id));
  return { available: true, created: made !== null, event_url: "https://calendar.google.com/calendar/", invited: Number(made ?? 0) };
}

export function splitEmails(raw: string): string[] {
  return raw.split(/[,;\n]+/).map((e) => e.trim()).filter(Boolean);
}

export async function startCalendarEvent(id: string, emails: string[]): Promise<StartResult> {
  const seen = new Set(emails.map((e) => e.toLowerCase()));
  if (emails.length > 20 || seen.size !== emails.length || !emails.every((e) => EMAIL.test(e))) return { ok: false, reason: "emails" };
  sessionStorage.setItem(key(id), String(emails.length));
  return { ok: true, url: `/meetups/${encodeURIComponent(id)}?calendar=created` };
}
