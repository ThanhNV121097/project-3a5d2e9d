import { afterEach, describe, expect, it, vi } from "vitest";
import { fetchHabits } from "../lib/habits-basic-personal-statistics";

const lost = vi.hoisted(() => vi.fn());
vi.mock("../lib/session", () => ({ sessionLost: lost, useSession: () => null }));

const answer = (status: number, body: unknown = null) => ({ status, ok: status < 400, json: async () => body });

afterEach(() => {
  vi.unstubAllGlobals();
  lost.mockReset();
});

describe("fetchHabits", () => {
  it("asks for the signed-in person only: credentials sent, no name in the address", async () => {
    const body = { person: "Lan", figures: { meetups: 5, times_paid: 2, you_owe: 75000, owed_to_you: 55000 } };
    const fn = vi.fn().mockResolvedValue(answer(200, body));
    vi.stubGlobal("fetch", fn);
    await expect(fetchHabits()).resolves.toEqual(body);
    const [url, init] = fn.mock.calls[0] as [string, RequestInit];
    expect(url).toMatch(/\/v1\/habits$/);
    expect(init.credentials).toBe("include");
  });

  it("ends the session on a 401 so the guarded page redirects to sign-in", async () => {
    vi.stubGlobal("fetch", vi.fn().mockResolvedValue(answer(401)));
    await expect(fetchHabits()).resolves.toBeNull();
    expect(lost).toHaveBeenCalledTimes(1);
  });

  it("rejects any other refusal without ending the session", async () => {
    for (const status of [403, 422, 500, 503]) {
      vi.stubGlobal("fetch", vi.fn().mockResolvedValue(answer(status)));
      await expect(fetchHabits()).rejects.toThrow();
    }
    expect(lost).not.toHaveBeenCalled();
  });

  it("rejects when the request cannot be sent", async () => {
    vi.stubGlobal("fetch", vi.fn().mockRejectedValue(new TypeError("network")));
    await expect(fetchHabits()).rejects.toThrow();
  });
});
