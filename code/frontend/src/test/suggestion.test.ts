import { afterEach, describe, expect, it, vi } from "vitest";
import { fetchSuggestion } from "../lib/suggest-time-and-venue-for-the-next-meetup";
import { budgetLabel } from "../lib/survey";

const lost = vi.hoisted(() => vi.fn());
vi.mock("../lib/session", () => ({ sessionLost: lost, useSession: () => null }));

const answer = (status: number, body: unknown = null) => ({ status, ok: status < 400, json: async () => body });

const full = { day: 5, part: "AFTERNOON", answers_free: 6, answers_total: 9, venue: "hem-24", venue_name: "Hem 24", visits: 3, budget: "40-60" };

afterEach(() => {
  vi.unstubAllGlobals();
  lost.mockReset();
});

describe("fetchSuggestion", () => {
  it("sends the session cookie and no name, and writes both reasons from the counts", async () => {
    const fn = vi.fn().mockResolvedValue(answer(200, full));
    vi.stubGlobal("fetch", fn);
    const s = await fetchSuggestion();
    const [url, init] = fn.mock.calls[0] as [string, RequestInit];
    expect(url).toMatch(/\/v1\/habits\/suggestion$/);
    expect(init.credentials).toBe("include");
    expect(s?.time_reason).toBe("Free in 6 of 9 answers");
    expect(s?.venue_reason).toBe(`Visited 3 times · fits your usual budget of ${budgetLabel("40-60")}`);
    expect(s?.venue_name).toBe("Hem 24");
  });

  it("uses the singular and says when no budget applied", async () => {
    vi.stubGlobal("fetch", vi.fn().mockResolvedValue(answer(200, { ...full, answers_free: 1, answers_total: 1, visits: 1, budget: null })));
    const s = await fetchSuggestion();
    expect(s?.time_reason).toBe("Free in 1 of 1 answer");
    expect(s?.venue_reason).toBe("Visited 1 time · no budget applied");
    expect(s?.venue_reason).not.toContain("₫");
  });

  it("leaves a reason empty for a part the server left null", async () => {
    vi.stubGlobal("fetch", vi.fn().mockResolvedValue(answer(200, { ...full, day: null, part: null, answers_free: 0, venue: null, venue_name: null, visits: 0 })));
    const s = await fetchSuggestion();
    expect(s).toMatchObject({ day: null, part: null, time_reason: "", venue: null, venue_reason: "" });
  });

  it("resolves null on a 404 without ending the session", async () => {
    vi.stubGlobal("fetch", vi.fn().mockResolvedValue(answer(404)));
    await expect(fetchSuggestion()).resolves.toBeNull();
    expect(lost).not.toHaveBeenCalled();
  });

  it("ends the session on a 401 and resolves null", async () => {
    vi.stubGlobal("fetch", vi.fn().mockResolvedValue(answer(401)));
    await expect(fetchSuggestion()).resolves.toBeNull();
    expect(lost).toHaveBeenCalledTimes(1);
  });

  it("rejects any other refusal and a network failure", async () => {
    for (const status of [403, 422, 500, 503]) {
      vi.stubGlobal("fetch", vi.fn().mockResolvedValue(answer(status)));
      await expect(fetchSuggestion()).rejects.toThrow();
    }
    vi.stubGlobal("fetch", vi.fn().mockRejectedValue(new TypeError("network")));
    await expect(fetchSuggestion()).rejects.toThrow();
    expect(lost).not.toHaveBeenCalled();
  });
});
