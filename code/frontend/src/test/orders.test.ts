import { describe, expect, it } from "vitest";
import { cupsOf, decodeChoice, encodeChoice, ordersLocked, totalOf, totalsByItem, totalsByPerson, unitPrice } from "../lib/drinks";
import type { Order } from "../lib/types";

const o = (person: string, item: string, size: "M" | "L", price: number, qty = 1): Order =>
  ({ id: `${person}-${item}`, meetup: "m", person, item, size, sugar: 50, ice: "regular", note: "", qty, price });

describe("unitPrice", () => {
  it("adds the size L extra only for L", () => {
    expect(unitPrice({ price: 35000, size_up: 10000 }, "M")).toBe(35000);
    expect(unitPrice({ price: 35000, size_up: 10000 }, "L")).toBe(45000);
  });
});

describe("choices in the cart", () => {
  it("round-trips size, sugar, ice and a note", () => {
    const back = decodeChoice(encodeChoice({ size: "L", sugar: 30, ice: "less", note: "oat milk | please" }));
    expect(back).toEqual({ size: "L", sugar: 30, ice: "less", note: "oat milk   please" });
  });
  it("reads nothing as the plain defaults", () => {
    expect(decodeChoice(undefined)).toEqual({ size: "M", sugar: 50, ice: "regular", note: "" });
  });
});

describe("order totals", () => {
  const orders = [o("Linh", "a", "L", 45000), o("Linh", "b", "M", 20000, 2), o("Minh", "a", "L", 45000)];

  it("adds up by person", () => {
    const rows = totalsByPerson(orders);
    expect(rows.map((r) => [r.person, r.cups, r.total])).toEqual([["Linh", 3, 85000], ["Minh", 1, 45000]]);
  });

  it("merges identical cups by drink", () => {
    const rows = totalsByItem(orders);
    expect(rows[0]).toMatchObject({ item: "a", qty: 2, total: 90000 });
    expect(rows).toHaveLength(2);
  });

  it("counts cups and money over everything", () => {
    expect(cupsOf(orders)).toBe(4);
    expect(totalOf(orders)).toBe(130000);
    expect(totalOf([])).toBe(0);
  });
});

describe("ordersLocked", () => {
  it("is locked once the organizer locks, and stays locked", () => {
    expect(ordersLocked("scheduled")).toBe(false);
    expect(ordersLocked("orders-locked")).toBe(true);
    expect(ordersLocked("settled")).toBe(true);
  });
});
