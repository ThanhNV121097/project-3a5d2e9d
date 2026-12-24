import { afterEach, describe, expect, it, vi } from "vitest";
import { GuestError, checkName, rememberToken, sendAnswer, setRsvp, tokenFor } from "../lib/invite-page-survey-answers-rsvp-add-to-calendar-re";
import type { Meetup } from "../lib/types";

const meetup = { id: "m-1", code: "sat-4k7x" } as Meetup;
const input = { free_slots: ["2026-12-26T10:00:00+07:00"], area: "District 1", budget: "", favourite: "", dietary: "" };
const saved = { id: "r-1", meetup: "m-1", name: "Khanh", ...input, rsvp: "pending" };

const answer = (status: number, body: unknown) => ({ status, ok: status < 400, json: async () => body });
const stub = (...replies: ReturnType<typeof answer>[]) => {
  const fn = vi.fn();
  replies.forEach((r) => fn.mockResolvedValueOnce(r));
  vi.stubGlobal("fetch", fn);
  return fn;
};
const sent = (fn: ReturnType<typeof vi.fn>, i = 0) => {
  const [url, init] = fn.mock.calls[i] as [string, RequestInit];
  return { url, init, headers: init.headers as Record<string, string>, body: init.body ? JSON.parse(init.body as string) : undefined };
};
const failure = (p: Promise<unknown>): Promise<GuestError> => p.then(() => new GuestError(200), (e: unknown) => e as GuestError);

afterEach(() => {
  vi.unstubAllGlobals();
  localStorage.clear();
});

describe("sendAnswer", () => {
  it("posts the first answer, keeps the token it is given once, and never keeps it in the answer", async () => {
    const fn = stub(answer(201, { ...saved, edit_token: "T".repeat(43) }));
    const out = await sendAnswer(meetup, " Khanh ", input, false);
    const call = sent(fn);
    expect(call.url).toMatch(/\/v1\/responses$/);
    expect(call.init.method).toBe("POST");
    expect(call.init.credentials).toBe("include");
    expect(call.body).toEqual({ meetup: "m-1", name: "Khanh", ...input });
    expect(call.headers["X-Edit-Token"]).toBeUndefined();
    expect(out).toEqual(saved);
    expect(tokenFor("sat-4k7x", "khanh")).toBe("T".repeat(43));
  });

  it("changes its own answer with the token, and posts again when the server has none to change", async () => {
    rememberToken("sat-4k7x", "Khanh", "K".repeat(43));
    const fn = stub(answer(200, saved));
    await sendAnswer(meetup, "Khanh", input, true);
    expect(sent(fn).url).toMatch(/\/v1\/meetups\/m-1\/answers\/Khanh$/);
    expect(sent(fn).init.method).toBe("PUT");
    expect(sent(fn).headers["X-Edit-Token"]).toBe("K".repeat(43));
    expect(sent(fn).body).toEqual(input);

    const again = stub(answer(404, null), answer(201, saved));
    await sendAnswer(meetup, "Khanh", input, true);
    expect(again).toHaveBeenCalledTimes(2);
    expect(sent(again, 1).init.method).toBe("POST");
  });

  it("names what the server refused, and says nothing was saved when nothing answered", async () => {
    stub(answer(422, { error: { code: "VALIDATION_FAILED", details: [{ field: "favourite", code: "TOO_LONG" }] } }));
    const invalid = await failure(sendAnswer(meetup, "Khanh", input, false));
    expect([invalid.status, invalid.field, invalid.detail]).toEqual([422, "favourite", "TOO_LONG"]);

    stub(answer(409, { error: { code: "CONFLICT", details: [{ code: "NAME_TAKEN" }] } }));
    expect((await failure(sendAnswer(meetup, "Khanh", input, false))).detail).toBe("NAME_TAKEN");

    stub(answer(409, { error: { code: "CONFLICT", details: [{ code: "SURVEY_CLOSED" }] } }));
    expect((await failure(sendAnswer(meetup, "Khanh", input, false))).detail).toBe("SURVEY_CLOSED");

    stub(answer(429, { error: { code: "RATE_LIMITED" } }));
    expect((await failure(sendAnswer(meetup, "Khanh", input, false))).status).toBe(429);

    vi.stubGlobal("fetch", vi.fn().mockRejectedValue(new TypeError("network")));
    expect((await failure(sendAnswer(meetup, "Khanh", input, false))).status).toBe(0);
    expect(tokenFor("sat-4k7x", "Khanh")).toBe("");
  });
});

describe("setRsvp", () => {
  it("sends the press with the token of that name and keeps a token the press was given", async () => {
    const fn = stub(answer(201, { name: "Minh", rsvp: "going", edit_token: "M".repeat(43) }));
    await setRsvp(meetup, "Minh", "going");
    expect(sent(fn).url).toMatch(/\/v1\/meetups\/m-1\/rsvps\/Minh$/);
    expect(sent(fn).body).toEqual({ rsvp: "going" });
    expect(tokenFor("sat-4k7x", "Minh")).toBe("M".repeat(43));
  });

  it("is refused for a name answered on another device", async () => {
    stub(answer(403, { error: { code: "PERMISSION_DENIED" } }));
    expect((await failure(setRsvp(meetup, "Hanh", "going"))).status).toBe(403);
  });
});

describe("checkName", () => {
  it("asks with the invite code and the token of that name", async () => {
    rememberToken("sat-4k7x", "Khanh", "K".repeat(43));
    const fn = stub(answer(200, { name: "Khanh", name_state: "YOURS" }));
    expect(await checkName(meetup, "Khanh")).toBe("YOURS");
    expect(sent(fn).url).toMatch(/\/v1\/meetups\/m-1\/name-checks\?code=sat-4k7x&name=Khanh$/);
    expect(sent(fn).headers["X-Edit-Token"]).toBe("K".repeat(43));
  });
});
