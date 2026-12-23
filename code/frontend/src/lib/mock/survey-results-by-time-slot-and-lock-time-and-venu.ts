import { saveRecord, type Row } from "../../data";
import type { Meetup } from "../types";

/**
 * The organizer's two writes on the meetup page, in one place so the backend
 * story swaps this file for POST /v1/meetups/:id/lock and
 * PUT /v1/meetups/:id/reminder-channel. A refusal (404, 409, 422, a failed
 * save) rejects, and the panel that asked says it was not saved.
 */
export async function lockMeetup(meetup: Meetup, finalSlot: string, venue: string): Promise<void> {
  if (meetup.status !== "polling") throw new Error("already locked");
  if (!meetup.slots.some((s) => new Date(s).getTime() === new Date(finalSlot).getTime())) throw new Error("final_slot");
  await saveRecord("meetups", { ...(meetup as unknown as Row), status: "scheduled", final_slot: finalSlot, venue });
}

export async function setReminderChannel(meetup: Meetup, channel: Meetup["reminder_channel"]): Promise<void> {
  await saveRecord("meetups", { ...(meetup as unknown as Row), reminder_channel: channel });
}
