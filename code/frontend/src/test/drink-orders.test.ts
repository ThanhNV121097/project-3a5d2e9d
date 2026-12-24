import { afterEach, describe, expect, it, vi } from "vitest";
import { replaceOrder, sendOrder } from "../lib/drink-orders-with-size-sugar-ice-and-lock-orders-o";
import { encodeChoice } from "../lib/drinks";
import { rememberToken, tokenFor } from "../lib/invite-page-survey-answers-rsvp-add-to-calendar-re";
import type { CartLine } from "../lib/cart";

const meetup = { id: "m-1", code: "sat-4k7x" };
const lines: CartLine[] = [
  { id: "ca-phe-sua", name: "Cà phê sữa", price: 1, variant: encodeChoice({ size: "L", sugar: 30, ice: "less", note: "extra shot" }), qty: 2 },
  { id: "tra-dao", name: "Trà đào", price: 1, qty: 1 },
];
const saved = [
  { id: "o-1", meetup: "m-1", person: "Khanh", item: "ca-phe-sua", size: "L", sugar: 30, ice: "less", note: "extra shot", qty: 2, price: 45000 },
  { id: "o-2", meetup: "m-1", person: "Khanh", item: "tra-dao", size: "M", sugar: 50, ice: "regular", note: "", qty: 1, price: 35000 },
];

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

afterEach(() => {
  vi.unstubAllGlobals();
  localStorage.clear();
});

describe("sendOrder", () => {
  it("sends the whole cart in one request without a price, and keeps the token it is given", async () => {
    const fn = stub(answer(201, { items: saved, edit_token: "T".repeat(43) }));
    const res = await sendOrder(meetup, " Khanh ", lines);
    const call = sent(fn);
    expect(fn).toHaveBeenCalledTimes(1);
    expect(call.url).toMatch(/\/v1\/orders$/);
    expect(call.init.method).toBe("POST");
    expect(call.init.credentials).toBe("include");
    expect(call.body).toEqual({
      meetup: "m-1",
      person: "Khanh",
      lines: [
        { item: "ca-phe-sua", size: "L", sugar: 30, ice: "less", note: "extra shot", qty: 2 },
        { item: "tra-dao", size: "M", sugar: 50, ice: "regular", note: "", qty: 1 },
      ],
    });
    expect(res).toEqual({ ok: true, items: saved });
    expect(tokenFor("sat-4k7x", "khanh")).toBe("T".repeat(43));
  });

  it("sends the token the device already holds for the name", async () => {
    rememberToken("sat-4k7x", "Khanh", "K".repeat(43));
    const fn = stub(answer(201, { items: saved }));
    await sendOrder(meetup, "Khanh", lines);
    expect(sent(fn).headers["X-Edit-Token"]).toBe("K".repeat(43));
  });

  it("answers a refusal as a value that names what was refused, and never keeps a token for it", async () => {
    stub(answer(409, { error: { code: "CONFLICT", details: [{ code: "NAME_TAKEN" }] } }));
    expect(await sendOrder(meetup, "Lan", lines)).toMatchObject({ ok: false, status: 409, detail: "NAME_TAKEN" });

    stub(answer(422, { error: { code: "VALIDATION_FAILED", details: [{ field: "lines[1].qty", code: "OUT_OF_RANGE" }] } }));
    expect(await sendOrder(meetup, "Lan", lines)).toMatchObject({ ok: false, status: 422, field: "lines.qty" });

    stub(answer(429, { error: { code: "RATE_LIMITED" } }));
    expect(await sendOrder(meetup, "Lan", lines)).toMatchObject({ ok: false, status: 429 });

    vi.stubGlobal("fetch", vi.fn().mockRejectedValue(new TypeError("network")));
    expect(await sendOrder(meetup, "Lan", lines)).toMatchObject({ ok: false, status: 0 });
    expect(tokenFor("sat-4k7x", "Lan")).toBe("");
  });
});

describe("replaceOrder", () => {
  it("puts the lines to the guest's own order with the token of that name", async () => {
    rememberToken("sat-4k7x", "Khanh", "K".repeat(43));
    const fn = stub(answer(200, { items: saved }));
    const res = await replaceOrder(meetup, "Khanh", lines);
    const call = sent(fn);
    expect(call.url).toMatch(/\/v1\/meetups\/m-1\/orders\/Khanh$/);
    expect(call.init.method).toBe("PUT");
    expect(call.headers["X-Edit-Token"]).toBe("K".repeat(43));
    expect(Object.keys(call.body)).toEqual(["lines"]);
    expect(res.ok).toBe(true);
  });

  it("is refused for an order sent from another device", async () => {
    stub(answer(403, { error: { code: "PERMISSION_DENIED" } }));
    expect(await replaceOrder(meetup, "Khanh", lines)).toMatchObject({ ok: false, status: 403 });
  });

  it("says the orders are locked", async () => {
    stub(answer(409, { error: { code: "CONFLICT", details: [{ code: "ORDERS_LOCKED" }] } }));
    expect(await replaceOrder(meetup, "Khanh", lines)).toMatchObject({ ok: false, status: 409, detail: "ORDERS_LOCKED" });
  });
});
