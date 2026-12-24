import { afterEach, describe, expect, it, vi } from "vitest";
import { renderHook, waitFor } from "@testing-library/react";
import { lockOrders, useOrderTotals, type OrderTotals } from "../lib/organizer-drink-totals-and-lock-orders";

const lost = vi.hoisted(() => vi.fn());
vi.mock("../lib/session", () => ({ sessionLost: lost }));

const totals: OrderTotals = {
  title: "Friday drinks", status: "scheduled", cups: 1, total: 35000,
  by_person: [{ name: "Lan", total: 35000, lines: [{ item: "ca-phe-sua", item_name: "Cà phê sữa", size: "M", sugar: 50, ice: "regular", note: "", qty: 1, price: 35000, line_total: 35000 }] }],
  waiting_for: ["Mai"],
  by_drink: [{ item: "ca-phe-sua", item_name: "Cà phê sữa", size: "M", sugar: 50, ice: "regular", cups: 1, for: ["Lan"], amount: 35000 }],
};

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

describe("useOrderTotals", () => {
  it("reads the totals with the session cookie and hands them over as sent", async () => {
    const fn = stub(answer(200, totals));
    const { result } = renderHook(() => useOrderTotals("m-1"));
    expect(result.current.loading).toBe(true);
    await waitFor(() => expect(result.current.loading).toBe(false));
    expect(result.current.totals).toEqual(totals);
    const [url, init] = fn.mock.calls[0] as [string, RequestInit];
    expect(url).toMatch(/\/v1\/meetups\/m-1\/order-totals$/);
    expect(init.credentials).toBe("include");
  });

  it("gives no totals after a 404, and does not ask the session", async () => {
    stub(answer(404));
    const { result } = renderHook(() => useOrderTotals("m-2"));
    await waitFor(() => expect(result.current.loading).toBe(false));
    expect(result.current.totals).toBeUndefined();
    expect(lost).not.toHaveBeenCalled();
  });

  it("reports a lost session on a 401", async () => {
    stub(answer(401));
    const { result } = renderHook(() => useOrderTotals("m-3"));
    await waitFor(() => expect(result.current.loading).toBe(false));
    expect(result.current.totals).toBeUndefined();
    expect(lost).toHaveBeenCalledTimes(1);
  });

  it("reads again on reload and keeps what is drawn until the answer lands", async () => {
    const fn = stub(answer(200, totals), answer(200, { ...totals, status: "orders-locked" }));
    const { result } = renderHook(() => useOrderTotals("m-4"));
    await waitFor(() => expect(result.current.totals?.status).toBe("scheduled"));
    result.current.reload();
    await waitFor(() => expect(result.current.totals?.status).toBe("orders-locked"));
    expect(fn).toHaveBeenCalledTimes(2);
  });
});

describe("lockOrders", () => {
  it("posts an empty object with the cookie and resolves on 200", async () => {
    const fn = stub(answer(200, { status: "orders-locked" }));
    await expect(lockOrders("m-1")).resolves.toBeUndefined();
    expect(fn).toHaveBeenCalledTimes(1);
    const [url, init] = fn.mock.calls[0] as [string, RequestInit];
    expect(url).toMatch(/\/v1\/meetups\/m-1\/lock-orders$/);
    expect(init.method).toBe("POST");
    expect(init.credentials).toBe("include");
    expect(init.body).toBe("{}");
  });

  it("rejects a 500 and a 503 without retrying", async () => {
    for (const status of [500, 503]) {
      const fn = stub(answer(status, { error: { code: "X" } }));
      await expect(lockOrders("m-1")).rejects.toThrow();
      expect(fn).toHaveBeenCalledTimes(1);
    }
  });

  it("rejects a 401 after reporting the lost session", async () => {
    stub(answer(401));
    await expect(lockOrders("m-1")).rejects.toThrow();
    expect(lost).toHaveBeenCalledTimes(1);
  });

  it("rejects when the request cannot be sent", async () => {
    vi.stubGlobal("fetch", vi.fn().mockRejectedValue(new TypeError("network")));
    await expect(lockOrders("m-1")).rejects.toThrow();
  });

  it("asks a page that is open to read again after a 409", async () => {
    const fn = stub(answer(200, totals), answer(409, { error: { code: "CONFLICT" } }), answer(200, { ...totals, status: "polling" }));
    const { result } = renderHook(() => useOrderTotals("m-5"));
    await waitFor(() => expect(result.current.totals?.status).toBe("scheduled"));
    await expect(lockOrders("m-5")).rejects.toThrow();
    await waitFor(() => expect(result.current.totals?.status).toBe("polling"));
    expect(fn).toHaveBeenCalledTimes(3);
  });
});
