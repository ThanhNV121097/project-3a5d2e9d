import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { act, renderHook, waitFor } from "@testing-library/react";
import { deleteRecord, saveRecord, schema, uploadPicture, useCollection, useRecord } from "../data";
import { newId } from "../components/admin/store";
import { params } from "../lib/site-data";

// THE DATA LAYER AGAINST AN API THAT IS ANSWERED BY HAND: what each hook and
// write sends, and what it makes of the answer. The database answers search,
// filters and order, so nothing here filters a page in the browser.

type Call = { method: string; url: string; body?: string };
let calls: Call[] = [];
let answer: (call: Call) => { status: number; body?: unknown };

function stub() {
  calls = [];
  vi.stubGlobal("fetch", vi.fn(async (url: string, init?: RequestInit) => {
    const call = { method: init?.method ?? "GET", url, body: typeof init?.body === "string" ? init.body : undefined };
    calls.push(call);
    const out = answer(call);
    return { ok: out.status >= 200 && out.status < 300, status: out.status, json: async () => out.body ?? null } as Response;
  }));
}

const venues = (from: number, to: number) => Array.from({ length: to - from }, (_, i) => ({ id: `v${from + i}`, name: `Venue ${from + i}` }));
const page = (items: unknown[], total: number, n = 1, limit = 12) => ({ status: 200, body: { items, total, page: n, limit } });

beforeEach(stub);
afterEach(() => vi.unstubAllGlobals());

describe("a list that asks the database", () => {
  it("shows the first page and appends the next on loadMore", async () => {
    answer = ({ url }) => (url.includes("page=2") ? page(venues(12, 15), 15, 2) : page(venues(0, 12), 15));
    const { result } = renderHook(() => useCollection("venues", { pageSize: 12 }));
    expect(result.current.loading).toBe(true);
    await waitFor(() => expect(result.current.items).toHaveLength(12));
    expect(result.current.total).toBe(15);
    expect(result.current.hasMore).toBe(true);
    act(() => result.current.loadMore());
    await waitFor(() => expect(result.current.items).toHaveLength(15));
    expect(result.current.hasMore).toBe(false);
    expect(calls.map((c) => c.url)).toEqual([
      expect.stringContaining("/v1/venues?page=1&limit=12"),
      expect.stringContaining("/v1/venues?page=2&limit=12"),
    ]);
  });

  it("sends the whole query and does not filter what it holds", async () => {
    answer = () => page(venues(0, 2), 2);
    const { result } = renderHook(() => useCollection("venues", {
      q: "ca phe", search: ["name", "area"], sort: "-group_max", pageSize: 500,
      where: { kind: ["Rooftop", "Tea house"], seats: { from: 5, to: 30 }, area: "", name: [] },
    }));
    await waitFor(() => expect(result.current.items).toHaveLength(2));
    const url = new URL(calls[0].url, "http://x");
    expect(url.searchParams.get("q")).toBe("ca phe");
    expect(url.searchParams.get("search")).toBe("name,area");
    expect(url.searchParams.get("sort")).toBe("-group_max");
    expect(url.searchParams.get("limit")).toBe("100");
    expect(url.searchParams.getAll("kind")).toEqual(["Rooftop", "Tea house"]);
    expect(url.searchParams.get("seats_from")).toBe("5");
    expect(url.searchParams.get("seats_to")).toBe("30");
    expect(url.searchParams.has("area")).toBe(false);
    expect(url.searchParams.has("name")).toBe(false);
  });

  it("encodes a moment in a range", () => {
    expect(params({ where: { final_slot: { from: "2026-12-26T10:00:00+07:00" } } }, 1, 12))
      .toContain("final_slot_from=2026-12-26T10%3A00%3A00%2B07%3A00");
  });

  it("asks for one page alone and falls back to the last one", async () => {
    answer = ({ url }) => (url.includes("page=7") ? page([], 15, 7) : page(venues(12, 15), 15, 2));
    const { result } = renderHook(() => useCollection("venues", { page: 7, pageSize: 12 }));
    await waitFor(() => expect(result.current.items).toHaveLength(3));
    expect(result.current.page).toBe(2);
    expect(result.current.pages).toBe(2);
  });

  it("reports a failed request and shows nothing as fresh", async () => {
    answer = () => ({ status: 500, body: { error: { code: "INTERNAL", message: "Something went wrong." } } });
    const { result } = renderHook(() => useCollection("venues"));
    await waitFor(() => expect(result.current.error).toBeInstanceOf(Error));
    expect(result.current.error?.message).toBe("Something went wrong.");
    expect(result.current.items).toEqual([]);
    expect(result.current.loading).toBe(false);
  });

  it("clears the old list when the query changes", async () => {
    answer = ({ url }) => (url.includes("q=zz") ? page([], 0) : page(venues(0, 3), 3));
    const { result, rerender } = renderHook(({ q }) => useCollection("venues", { q }), { initialProps: { q: "" } });
    await waitFor(() => expect(result.current.items).toHaveLength(3));
    rerender({ q: "zz" });
    expect(result.current.items).toEqual([]);
    await waitFor(() => expect(result.current.loading).toBe(false));
    expect(result.current.total).toBe(0);
  });
});

describe("one record", () => {
  it("is the record the API answers", async () => {
    answer = () => ({ status: 200, body: { id: "hem-24", name: "Hẻm 24" } });
    const { result } = renderHook(() => useRecord("venues", "hem-24"));
    await waitFor(() => expect(result.current.item?.id).toBe("hem-24"));
    expect(calls[0].url).toContain("/v1/venues/hem-24");
  });

  it("is no item, and no error, when there is none", async () => {
    answer = () => ({ status: 404, body: { error: { code: "NOT_FOUND", message: "Not found." } } });
    const { result } = renderHook(() => useRecord("venues", "nope"));
    await waitFor(() => expect(result.current.loading).toBe(false));
    expect(result.current.item).toBeUndefined();
    expect(result.current.error).toBeNull();
  });

  it("asks for nothing without an id", () => {
    const { result } = renderHook(() => useRecord("venues", undefined));
    expect(result.current.loading).toBe(false);
    expect(calls).toEqual([]);
  });
});

describe("a write", () => {
  afterEach(() => { delete schema.collections.things; });

  it("changes a record with PUT, sending only what the server takes, and every reader asks again", async () => {
    answer = ({ method }) => (method === "GET" ? page([{ id: "d1", name: "Old" }], 1) : { status: 200, body: { id: "d1", name: "New" } });
    const { result } = renderHook(() => useCollection("drinks"));
    await waitFor(() => expect(result.current.items).toHaveLength(1));
    const saved = await saveRecord("drinks", { id: "d1", name: "New", updated_at: "x", _source: "owner", surprise: 1 });
    expect(saved.name).toBe("New");
    const put = calls.find((c) => c.method === "PUT");
    expect(put?.url).toContain("/v1/drinks/d1");
    expect(JSON.parse(put?.body ?? "{}")).toEqual({ name: "New", _source: "owner" });
    await waitFor(() => expect(calls.filter((c) => c.method === "GET")).toHaveLength(2));
  });

  it("adds a record with POST when it has no id", async () => {
    answer = () => ({ status: 201, body: { id: "made", name: "A" } });
    expect((await saveRecord("drinks", { id: "", name: "A" })).id).toBe("made");
    expect(calls[0].method).toBe("POST");
    expect(calls[0].url).toMatch(/\/v1\/drinks$/);
  });

  it("throws the server's message, with the fields it names", async () => {
    answer = () => ({ status: 422, body: { error: { code: "VALIDATION_FAILED", message: "Some values are not valid.", details: [{ field: "name", code: "TOO_LONG" }] } } });
    await expect(saveRecord("drinks", { id: "", name: "x" })).rejects.toThrow("Some values are not valid. (name)");
    await expect(deleteRecord("venues", "hem-24")).rejects.toThrow("Some values are not valid.");
    await expect(uploadPicture(new File(["x"], "a.txt"))).rejects.toThrow("Some values are not valid.");
  });

  it("deletes with DELETE and keeps a picture's url", async () => {
    answer = ({ method }) => (method === "DELETE" ? { status: 204 } : { status: 201, body: { url: "/api/v1/files/a.webp" } });
    await deleteRecord("venues", "hem-24");
    expect(calls[0]).toMatchObject({ method: "DELETE" });
    expect(await uploadPicture(new File(["x"], "a.png"))).toBe("/api/v1/files/a.webp");
    expect(calls[1].url).toMatch(/\/v1\/uploads$/);
  });

  it("never gives two records the same id", () => {
    expect(newId("things")).not.toBe(newId("things"));
  });
});
