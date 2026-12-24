import { afterEach, describe, expect, it, vi } from "vitest";
import { lockMeetup, setReminderChannel } from "../lib/meetup-results";
import type { Meetup } from "../lib/types";

const meetup = {
  id: "m-1", code: "friday-drink-4k7x", title: "Friday drinks", description: "", organizer: "Linh", payer: "Linh", status: "polling",
  slots: ["2026-12-26T15:00:00+07:00", "2026-12-27T10:00:00+07:00"], candidate_venues: [], people: ["Linh"],
  bill_total: 0, ship: 0, discount: 0, tip: 0, split_mode: "orders", paid: [], reminder_channel: "email",
} as unknown as Meetup;

const answer = (status: number, body: unknown = null) => ({ status, ok: status < 400, json: async () => body });
const stub = (...answers: ReturnType<typeof answer>[]) => {
  const fn = vi.fn();
  answers.forEach((a) => fn.mockResolvedValueOnce(a));
  vi.stubGlobal("fetch", fn);
  return fn;
};

afterEach(() => vi.unstubAllGlobals());

describe("lockMeetup", () => {
  it("posts only the time and the venue and resolves on 200", async () => {
    const fn = stub(answer(200, { ...meetup, status: "scheduled", final_slot: meetup.slots[1], venue: "hem-24" }));
    await expect(lockMeetup(meetup, meetup.slots[1], "hem-24")).resolves.toBeUndefined();
    expect(fn).toHaveBeenCalledTimes(1);
    const [url, init] = fn.mock.calls[0] as [string, RequestInit];
    expect(url).toMatch(/\/v1\/meetups\/m-1\/lock$/);
    expect(init.method).toBe("POST");
    expect(init.credentials).toBe("include");
    expect(JSON.parse(init.body as string)).toEqual({ final_slot: "2026-12-27T10:00:00+07:00", venue: "hem-24" });
  });

  it("rejects a 422 and a 500 without retrying", async () => {
    for (const status of [422, 500, 503]) {
      const fn = stub(answer(status, { error: { code: "X" } }));
      await expect(lockMeetup(meetup, meetup.slots[0], "hem-24")).rejects.toThrow();
      expect(fn).toHaveBeenCalledTimes(1);
    }
  });

  it("reads the meetup again after a 409 and still rejects", async () => {
    const fn = stub(answer(409, { error: { code: "CONFLICT" } }), answer(200, { ...meetup, status: "scheduled" }));
    await expect(lockMeetup(meetup, meetup.slots[0], "hem-24")).rejects.toThrow();
    expect(fn).toHaveBeenCalledTimes(2);
    expect((fn.mock.calls[1] as [string])[0]).toMatch(/\/v1\/my-meetups\/m-1$/);
  });

  it("rejects when the request cannot be sent", async () => {
    vi.stubGlobal("fetch", vi.fn().mockRejectedValue(new TypeError("network")));
    await expect(lockMeetup(meetup, meetup.slots[0], "hem-24")).rejects.toThrow();
  });
});

describe("setReminderChannel", () => {
  it("puts only the channel", async () => {
    const fn = stub(answer(200, { ...meetup, reminder_channel: "zalo" }));
    await setReminderChannel(meetup, "zalo");
    const [url, init] = fn.mock.calls[0] as [string, RequestInit];
    expect(url).toMatch(/\/v1\/meetups\/m-1\/reminder-channel$/);
    expect(init.method).toBe("PUT");
    expect(JSON.parse(init.body as string)).toEqual({ reminder_channel: "zalo" });
  });

  it("rejects a refusal so the panel keeps the previous option", async () => {
    stub(answer(404));
    await expect(setReminderChannel(meetup, "zalo")).rejects.toThrow();
  });
});
