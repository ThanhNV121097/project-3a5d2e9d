import { afterEach, describe, expect, it, vi } from "vitest";
import { addDays } from "../lib/meetups";
import { businessNow } from "../lib/format";
import { createMeetup, MeetupFieldError, type NewMeetupInput } from "../lib/create-a-meetup-and-invite-link-meetups";

const day = addDays(businessNow().day, 3);
const valid = (patch: Partial<NewMeetupInput> = {}): NewMeetupInput => ({
  title: "Friday drinks", description: "", slots: [{ day, time: "15:00" }, { day, time: "17:00" }], venues: ["hem-24"], ...patch,
});

const answer = (status: number, body: unknown) => vi.fn().mockResolvedValue({ status, ok: status < 400, json: async () => body });
const refused = (field: string, code: string) => answer(422, { error: { code: "VALIDATION_FAILED", details: [{ field, code }] } });
const stub = (fn: ReturnType<typeof vi.fn>) => vi.stubGlobal("fetch", fn);
const failure = (input: NewMeetupInput) => createMeetup(input).catch((e: unknown) => e);

afterEach(() => vi.unstubAllGlobals());

describe("createMeetup", () => {
  it("posts the form's own fields, times with the Vietnam offset, and answers the id and code", async () => {
    const fn = answer(201, { id: "m-1", code: "friday-drink-4k7x", title: "Friday drinks" });
    stub(fn);
    expect(await createMeetup(valid())).toEqual({ id: "m-1", code: "friday-drink-4k7x" });
    expect(fn).toHaveBeenCalledTimes(1);
    const [url, init] = fn.mock.calls[0] as [string, RequestInit];
    expect(url).toMatch(/\/v1\/my-meetups$/);
    expect(init.method).toBe("POST");
    expect(init.credentials).toBe("include");
    expect(JSON.parse(init.body as string)).toEqual({
      title: "Friday drinks", description: "", slots: [`${day}T15:00:00+07:00`, `${day}T17:00:00+07:00`], candidate_venues: ["hem-24"],
    });
  });

  it("shows each refusal the server names under the part of the form it is about", async () => {
    const cases: [string, string, string, string][] = [
      ["title", "TOO_LONG", "title", "title"],
      ["description", "TOO_LONG", "description", "description"],
      ["slots[1]", "IN_THE_PAST", "slots", "past"],
      ["slots[1]", "NOT_UNIQUE", "slots", "repeat"],
      ["slots", "TOO_MANY", "slots", "tooManySlots"],
      ["candidate_venues", "TOO_MANY", "candidate_venues", "tooManyVenues"],
      ["candidate_venues[0]", "UNKNOWN_REFERENCE", "candidate_venues", "unknownVenue"],
    ];
    for (const [field, code, at, key] of cases) {
      stub(refused(field, code));
      const err = await failure(valid());
      expect(err).toBeInstanceOf(MeetupFieldError);
      expect((err as MeetupFieldError).field).toBe(at);
      expect((err as MeetupFieldError).key).toBe(`pages.newmeetup.errors.${key}`);
    }
  });

  it("says the meetup could not be created for anything else, and does not retry", async () => {
    for (const fn of [refused("candidate_venues[1]", "NOT_UNIQUE"), answer(400, null), answer(429, null), answer(500, null), answer(503, null)]) {
      stub(fn);
      const err = await failure(valid());
      expect(err).toBeInstanceOf(Error);
      expect(err).not.toBeInstanceOf(MeetupFieldError);
      expect(fn).toHaveBeenCalledTimes(1);
    }
    stub(vi.fn().mockRejectedValue(new TypeError("network")));
    expect(await failure(valid())).not.toBeInstanceOf(MeetupFieldError);
  });
});
