import { afterEach, describe, expect, it, vi } from "vitest";
import { readCalendarEvent, splitEmails, startCalendarEvent } from "../lib/after-launch-bookings-in-your-google-calendar";

const lost = vi.hoisted(() => vi.fn());
vi.mock("../lib/session", () => ({ sessionLost: lost }));

const answer = (status: number, body: unknown = null) => ({ status, ok: status < 400, json: async () => body });
const stub = (...answers: ReturnType<typeof answer>[]) => {
  const fn = vi.fn();
  answers.forEach((a) => fn.mockResolvedValueOnce(a));
  vi.stubGlobal("fetch", fn);
  return fn;
};

afterEach(() => {
  vi.unstubAllGlobals();
  lost.mockClear();
});

describe("splitEmails", () => {
  it("splits on commas, semicolons and new lines and trims", () => {
    expect(splitEmails(" ann@example.com, ben@example.com;\n cy@example.com ,, ")).toEqual(["ann@example.com", "ben@example.com", "cy@example.com"]);
    expect(splitEmails("   ")).toEqual([]);
  });
});

describe("readCalendarEvent", () => {
  it("reads the status with the session cookie and hands it over as sent", async () => {
    const status = { available: true, created: true, event_url: "https://calendar.google.com/event?eid=1", invited: 2 };
    const fn = stub(answer(200, status));
    await expect(readCalendarEvent("m-1")).resolves.toEqual(status);
    const [url, init] = fn.mock.calls[0] as [string, RequestInit];
    expect(url).toMatch(/\/v1\/meetups\/m-1\/calendar-event$/);
    expect(init.credentials).toBe("include");
  });

  it("rejects a refusal, and tells the session on a 401", async () => {
    stub(answer(401));
    await expect(readCalendarEvent("m-1")).rejects.toThrow();
    expect(lost).toHaveBeenCalledTimes(1);
    stub(answer(404));
    await expect(readCalendarEvent("m-1")).rejects.toThrow();
    expect(lost).toHaveBeenCalledTimes(1);
  });
});

describe("startCalendarEvent", () => {
  it("posts the emails and answers the address Google's consent is at", async () => {
    const fn = stub(answer(200, { url: "https://accounts.google.com/o/oauth2/v2/auth?state=x" }));
    await expect(startCalendarEvent("m-1", ["ann@example.com"])).resolves.toEqual({ ok: true, url: "https://accounts.google.com/o/oauth2/v2/auth?state=x" });
    const [url, init] = fn.mock.calls[0] as [string, RequestInit];
    expect(url).toMatch(/\/v1\/meetups\/m-1\/calendar-event$/);
    expect(init.method).toBe("POST");
    expect(init.credentials).toBe("include");
    expect(init.body).toBe(JSON.stringify({ emails: ["ann@example.com"] }));
  });

  it("sends no emails key when none were typed", async () => {
    const fn = stub(answer(200, { url: "https://accounts.google.com/x" }));
    await startCalendarEvent("m-1", []);
    expect((fn.mock.calls[0] as [string, RequestInit])[1].body).toBe("{}");
  });

  it("does not follow an address that is not a web address", async () => {
    stub(answer(200, { url: "javascript:alert(1)" }));
    await expect(startCalendarEvent("m-1", [])).resolves.toEqual({ ok: false, reason: "failed" });
  });

  it("maps each refusal to the state the block draws", async () => {
    stub(answer(422, { error: { code: "VALIDATION_FAILED" } }));
    await expect(startCalendarEvent("m-1", ["x"])).resolves.toEqual({ ok: false, reason: "emails" });
    stub(answer(409, { error: { code: "CONFLICT", details: [{ code: "ALREADY_CREATED" }] } }));
    await expect(startCalendarEvent("m-1", [])).resolves.toEqual({ ok: false, reason: "created" });
    stub(answer(409, { error: { code: "CONFLICT", details: [{ code: "NOT_LOCKED_YET" }] } }));
    await expect(startCalendarEvent("m-1", [])).resolves.toEqual({ ok: false, reason: "failed" });
    stub(answer(503, { error: { code: "NOT_CONFIGURED" } }));
    await expect(startCalendarEvent("m-1", [])).resolves.toEqual({ ok: false, reason: "unavailable" });
    stub(answer(503, { error: { code: "UNAVAILABLE" } }));
    await expect(startCalendarEvent("m-1", [])).resolves.toEqual({ ok: false, reason: "failed" });
    stub(answer(429, { error: { code: "RATE_LIMITED" } }));
    await expect(startCalendarEvent("m-1", [])).resolves.toEqual({ ok: false, reason: "failed" });
    stub(answer(500, null));
    await expect(startCalendarEvent("m-1", [])).resolves.toEqual({ ok: false, reason: "failed" });
  });

  it("rejects a 401 after telling the session, and never retries", async () => {
    const fn = stub(answer(401));
    await expect(startCalendarEvent("m-1", [])).rejects.toThrow();
    expect(lost).toHaveBeenCalledTimes(1);
    expect(fn).toHaveBeenCalledTimes(1);
  });
});
