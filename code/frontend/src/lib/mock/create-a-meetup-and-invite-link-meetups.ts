/**
 * The story's mock: the one module the pages read meetups through. The backend step replaces it with
 * POST /v1/meetups and the organizer-scoped GET /v1/meetups (src/lib/meetups.ts) and deletes this file.
 */
import { collections, saveRecord, setCollection, useCollection } from "../../data";
import { useDemo } from "../demo";
import { businessNow } from "../format";
import { slugCode } from "../meetups";
import { useSession } from "../session";
import { toSlot } from "../slots";
import type { Meetup, Response, Venue } from "../types";

export const MAX_SLOTS = 10;
export const MAX_VENUES = 3;

/** The API's 422 VALIDATION_FAILED: the field it names and the words to show for it. */
export class MeetupFieldError extends Error {
  field: string;
  key: string;
  constructor(field: string, key: string) {
    super(key);
    this.field = field;
    this.key = key;
  }
}

export interface NewMeetupInput {
  title: string;
  description: string;
  slots: { day: string; time: string }[];
  venues: string[];
  organizer: string;
}

const failure = (field: string, key: string) => new MeetupFieldError(field, `pages.newmeetup.errors.${key}`);

function check(input: NewMeetupInput) {
  const title = input.title.trim();
  if (!title || title.length > 80) throw failure("title", "title");
  if (input.description.trim().length > 300) throw failure("description", "description");
  if (input.slots.length < 1 || input.slots.length > MAX_SLOTS) throw failure("slots", "tooManySlots");
  const now = businessNow();
  if (input.slots.some((s) => `${s.day}T${s.time}` < `${now.day}T${now.time}`)) throw failure("slots", "past");
  if (new Set(input.slots.map((s) => `${s.day}T${s.time}`)).size !== input.slots.length) throw failure("slots", "repeat");
  if (input.venues.length > MAX_VENUES) throw failure("candidate_venues", "tooManyVenues");
  const known = new Set((collections().venues ?? []).map((v) => v.id));
  if (input.venues.some((id) => !known.has(id))) throw failure("candidate_venues", "unknownVenue");
}

/** Creates a meetup in `polling` with a fresh invite code; the code is never edited afterwards. */
export async function createMeetup(input: NewMeetupInput): Promise<{ id: string; code: string }> {
  check(input);
  const taken = new Set((collections().meetups ?? []).map((m) => String(m.code)));
  let code = slugCode(input.title.trim(), Math.random().toString(36).slice(2, 6));
  while (taken.has(code)) code = slugCode(input.title.trim(), Math.random().toString(36).slice(2, 6));
  const saved = await saveRecord("meetups", {
    id: "", title: input.title.trim(), code, description: input.description.trim(), organizer: input.organizer, status: "polling",
    slots: input.slots.map((s) => toSlot(s.day, s.time)), candidate_venues: input.venues, people: [input.organizer], payer: input.organizer,
    bill_total: 0, ship: 0, discount: 0, tip: 0, split_mode: "orders", paid: [], reminder_channel: "email", _source: "owner",
  });
  return { id: saved.id, code };
}

const when = (m: Meetup) => new Date(m.final_slot ?? m.slots[0] ?? 0).getTime();

/** The signed-in organizer's own meetups: open ones soonest first, settled ones newest first. */
export function useMyMeetups() {
  const session = useSession();
  const demo = useDemo();
  const meetups = useCollection<Meetup>("meetups", { pageSize: 100 });
  const venues = useCollection<Venue>("venues", { pageSize: 50 });
  const answers = useCollection<Response>("responses", { pageSize: 300 });
  const mine = meetups.items.filter((m) => m.organizer === session?.name);
  // Looked at in the Studio the demo visitor owns nothing, so the design shows the example meetups.
  const own = demo && mine.length === 0 ? meetups.items : mine;
  return {
    open: own.filter((m) => m.status !== "settled").sort((a, b) => when(a) - when(b)),
    past: own.filter((m) => m.status === "settled").sort((a, b) => when(b) - when(a)),
    loading: meetups.loading || venues.loading || answers.loading,
    error: meetups.error ?? venues.error ?? answers.error,
    retry: () => setCollection("meetups", [...(collections().meetups ?? [])]),
    venueName: (id?: string) => venues.items.find((v) => v.id === id)?.name ?? "—",
    answered: (id: string) => answers.items.filter((a) => a.meetup === id).length,
  };
}
