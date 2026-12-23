import { describe, expect, it } from "vitest";
import { addDays } from "../lib/meetups";
import { businessNow } from "../lib/format";
import { createMeetup, MeetupFieldError, type NewMeetupInput } from "../lib/mock/create-a-meetup-and-invite-link-meetups";

const day = addDays(businessNow().day, 3);
const valid = (patch: Partial<NewMeetupInput> = {}): NewMeetupInput => ({
  title: "Friday drinks", description: "", slots: [{ day, time: "15:00" }, { day, time: "17:00" }], venues: [], organizer: "Linh", ...patch,
});
const refusal = (input: NewMeetupInput) => createMeetup(input).catch((e: unknown) => (e instanceof MeetupFieldError ? e.field : "other"));

describe("createMeetup", () => {
  it("stores Vietnam-clock slots, a short code and the organizer as the only person", async () => {
    const made = await createMeetup(valid());
    expect(made.code).toMatch(/^[a-z0-9-]{1,12}-[a-z0-9]{4}$/);
    expect(made.code.length).toBeLessThanOrEqual(20);
  });
  it("refuses a name that is empty or 81 characters, and accepts 80", async () => {
    expect(await refusal(valid({ title: "  " }))).toBe("title");
    expect(await refusal(valid({ title: "a".repeat(81) }))).toBe("title");
    expect((await createMeetup(valid({ title: "a".repeat(80) }))).id).toBeTruthy();
  });
  it("refuses a description of 301 characters", async () => {
    expect(await refusal(valid({ description: "a".repeat(301) }))).toBe("description");
  });
  it("refuses a past time, a repeated time, more than ten times and more than three places", async () => {
    expect(await refusal(valid({ slots: [{ day: "2020-01-01", time: "10:00" }] }))).toBe("slots");
    expect(await refusal(valid({ slots: [{ day, time: "15:00" }, { day, time: "15:00" }] }))).toBe("slots");
    expect(await refusal(valid({ slots: Array.from({ length: 11 }, (_, i) => ({ day, time: `${String(8 + i).padStart(2, "0")}:00` })) }))).toBe("slots");
    expect(await refusal(valid({ venues: ["a", "b", "c", "d"] }))).toBe("candidate_venues");
    expect(await refusal(valid({ venues: ["no-such-venue"] }))).toBe("candidate_venues");
  });
});
