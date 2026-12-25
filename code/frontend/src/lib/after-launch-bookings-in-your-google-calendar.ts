import { demoMode } from "./demo";
import { sessionLost } from "./session";

/**
 * The "Create the Google Calendar event" block, on the server: GET /v1/meetups/:id/calendar-event says whether
 * Google is connected and whether the event exists; POST sends the typed guest emails and answers Google's
 * consent address, where the page then goes. The event itself is made by the server when Google sends the
 * browser back, so this module never claims success: only a read of the server says "created". The checks on
 * the emails are the server's; here they are only split and trimmed. Nothing is retried.
 */
const apiBase: string = import.meta.env.VITE_API_URL ?? "/api";

export interface CalendarEventStatus {
  available: boolean;
  created: boolean;
  event_url: string;
  invited: number;
}

/** `created` and `unavailable` mean the page's picture is out of date: read the status again. */
export type StartResult = { ok: true; url: string } | { ok: false; reason: "emails" | "failed" | "created" | "unavailable" };

export function splitEmails(raw: string): string[] {
  return raw.split(/[,;\n]+/).map((e) => e.trim()).filter(Boolean);
}

const endpoint = (id: string) => `${apiBase}/v1/meetups/${encodeURIComponent(id)}/calendar-event`;

/** What the server knows of the meetup's event. Any refusal rejects; a 401 also tells the session. */
export async function readCalendarEvent(id: string): Promise<CalendarEventStatus> {
  // The Studio and the walk draw the block with nobody signed in.
  if (demoMode()) return { available: true, created: false, event_url: "", invited: 0 };
  const res = await fetch(endpoint(id), { credentials: "include", headers: { Accept: "application/json" }, cache: "no-store" });
  if (res.status === 401) sessionLost();
  if (!res.ok) throw new Error(`The calendar event could not be read (${res.status}).`);
  return (await res.json()) as CalendarEventStatus;
}

/** The code of the first problem an error answer names: details[0].code, else the error's own. */
async function errorCode(res: Awaited<ReturnType<typeof fetch>>): Promise<string> {
  try {
    const body = (await res.json()) as { error?: { code?: string; details?: { code?: string }[] } };
    return body.error?.details?.[0]?.code ?? body.error?.code ?? "";
  } catch {
    return "";
  }
}

function isWebAddress(value: unknown): value is string {
  if (typeof value !== "string") return false;
  try {
    const u = new URL(value);
    return u.protocol === "https:" || u.protocol === "http:";
  } catch {
    return false;
  }
}

/** Asks the server to start the flow with these guest emails. A 401 rejects after telling the session. */
export async function startCalendarEvent(id: string, emails: string[]): Promise<StartResult> {
  if (demoMode()) return { ok: false, reason: "failed" };
  const res = await fetch(endpoint(id), {
    method: "POST",
    credentials: "include",
    headers: { "Content-Type": "application/json", Accept: "application/json" },
    body: JSON.stringify(emails.length > 0 ? { emails } : {}),
  });
  if (res.ok) {
    const body = (await res.json()) as { url?: unknown };
    return isWebAddress(body.url) ? { ok: true, url: body.url } : { ok: false, reason: "failed" };
  }
  if (res.status === 401) {
    sessionLost();
    throw new Error("Sign in to create the event.");
  }
  if (res.status === 422) return { ok: false, reason: "emails" };
  const code = await errorCode(res);
  if (res.status === 409 && code === "ALREADY_CREATED") return { ok: false, reason: "created" };
  if (res.status === 503 && code === "NOT_CONFIGURED") return { ok: false, reason: "unavailable" };
  return { ok: false, reason: "failed" };
}
