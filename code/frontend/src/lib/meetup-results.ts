import { useEffect, useState } from "react";
import { refresh, saveRecord, useRecord, type Row } from "../data";
import { demoMode, useDemo } from "./demo";
import { sessionLost } from "./session";
import type { Meetup } from "./types";

/**
 * The organizer's page for one meetup, on the server: GET /v1/my-meetups/:id reads it (401 signed out,
 * 404 for another organizer's or a missing id), POST /v1/meetups/:id/lock fixes the time and the venue,
 * PUT /v1/meetups/:id/reminder-channel saves how reminders go. The server judges every rule; the browser
 * sends only the fields of each call and never retries a write.
 */
const apiBase: string = import.meta.env.VITE_API_URL ?? "/api";

const subscribers = new Set<(m: Meetup) => void>();

/** What a write answered goes to every page reading that meetup at once. */
function publish(m: Meetup): void {
  subscribers.forEach((fn) => fn(m));
  refresh("meetups");
}

/** The meetup as its organizer sees it, or undefined for a 404 and for a signed-out visitor. */
async function read(id: string, signal?: AbortSignal): Promise<Meetup | undefined> {
  const res = await fetch(`${apiBase}/v1/my-meetups/${encodeURIComponent(id)}`, {
    credentials: "include",
    headers: { Accept: "application/json" },
    signal,
  });
  if (res.status === 401) {
    sessionLost();
    return undefined;
  }
  if (res.status === 404) return undefined;
  if (!res.ok) throw new Error(`The meetup could not be read (${res.status}).`);
  return (await res.json()) as Meetup;
}

interface Loaded {
  id?: string;
  item?: Meetup;
  loading: boolean;
}

/**
 * The organizer's own meetup, read when the page opens and not kept between visits: a guest's answer
 * is counted on the next reload. `item` is undefined after a 404.
 */
export function useMyMeetup(id: string | undefined): { item?: Meetup; loading: boolean } {
  const demo = useDemo();
  const sample = useRecord<Meetup>("meetups", demo ? id : undefined);
  const [state, setState] = useState<Loaded>({ loading: true });

  useEffect(() => {
    if (demo || !id) return undefined;
    const ctl = new AbortController();
    setState((p) => (p.id === id ? p : { id, loading: true }));
    read(id, ctl.signal).then(
      (item) => setState({ id, item, loading: false }),
      () => {
        if (!ctl.signal.aborted) setState({ id, loading: false });
      },
    );
    const written = (m: Meetup) => {
      if (m.id === id) setState({ id, item: m, loading: false });
    };
    subscribers.add(written);
    return () => {
      ctl.abort();
      subscribers.delete(written);
    };
  }, [demo, id]);

  if (demo) return { item: sample.item, loading: sample.loading };
  const current = state.id === id;
  return { item: current ? state.item : undefined, loading: !current || state.loading };
}

/** Sends one write and puts the meetup it answers into the page. Any refusal rejects. */
async function send(meetup: Meetup, path: string, method: "POST" | "PUT", body: Record<string, string>): Promise<void> {
  let res: Awaited<ReturnType<typeof fetch>>;
  try {
    res = await fetch(`${apiBase}/v1/meetups/${encodeURIComponent(meetup.id)}/${path}`, {
      method,
      credentials: "include",
      headers: { "Content-Type": "application/json", Accept: "application/json" },
      body: JSON.stringify(body),
    });
  } catch {
    throw new Error("The meetup could not be saved.");
  }
  if (res.ok) {
    publish((await res.json()) as Meetup);
    return;
  }
  if (res.status === 401) sessionLost();
  if (res.status === 409) {
    // Locked from another tab: show the meetup as it is now.
    const now = await read(meetup.id).catch(() => undefined);
    if (now) publish(now);
  }
  throw new Error(`The meetup could not be saved (${res.status}).`);
}

export async function lockMeetup(meetup: Meetup, finalSlot: string, venue: string): Promise<void> {
  if (demoMode()) {
    await saveRecord("meetups", { ...(meetup as unknown as Row), status: "scheduled", final_slot: finalSlot, venue });
    return;
  }
  await send(meetup, "lock", "POST", { final_slot: finalSlot, venue });
}

export async function setReminderChannel(meetup: Meetup, channel: Meetup["reminder_channel"]): Promise<void> {
  if (demoMode()) {
    await saveRecord("meetups", { ...(meetup as unknown as Row), reminder_channel: channel });
    return;
  }
  await send(meetup, "reminder-channel", "PUT", { reminder_channel: channel });
}
