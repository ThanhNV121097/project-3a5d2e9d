import { describe, expect, it } from "vitest";
import { computeSplit, parseMoney, payable } from "../lib/split";

const five = ["Linh", "Minh", "Hạnh", "Quân", "Đức"].map((name) => ({ name, ordered: 0, custom: 0 }));
const none = { bill: 0, ship: 0, discount: 0, tip: 0 };

describe("payable", () => {
  it("adds delivery and tip and takes the discount off", () => {
    expect(payable({ bill: 500000, ship: 20000, discount: 50000, tip: 30000 })).toBe(500000);
  });
  it("is never below zero", () => {
    expect(payable({ bill: 10000, ship: 0, discount: 50000, tip: 0 })).toBe(0);
  });
});

describe("parseMoney", () => {
  it("reads typed Vietnamese money", () => {
    expect(parseMoney("1.250.000 ₫")).toBe(1250000);
    expect(parseMoney("")).toBe(0);
    expect(parseMoney("abc")).toBe(0);
  });
});

describe("computeSplit", () => {
  it("has nothing to share between nobody", () => {
    expect(computeSplit([], { ...none, bill: 100000 }, "equal").shares).toEqual([]);
  });

  it("splits equally and adds up exactly", () => {
    const r = computeSplit(five, { ...none, bill: 850000 }, "equal", { payer: "Linh" });
    expect(r.shares.map((s) => s.amount)).toEqual([170000, 170000, 170000, 170000, 170000]);
    expect(r.gap).toBe(0);
  });

  it("rounds others up to 1.000 and lets the payer cover the rounding", () => {
    const six = [...five, { name: "Trang", ordered: 0, custom: 0 }];
    const r = computeSplit(six, { ...none, bill: 412000 }, "equal", { payer: "Linh" });
    expect(r.shares.find((s) => s.name === "Minh")?.amount).toBe(69000);
    expect(r.shares.find((s) => s.name === "Linh")?.amount).toBe(67000);
    expect(r.assigned).toBe(412000);
  });

  it("shares by what each person ordered, with delivery and tip spread the same way", () => {
    const people = [
      { name: "A", ordered: 30000, custom: 0 },
      { name: "B", ordered: 90000, custom: 0 },
    ];
    const r = computeSplit(people, { bill: 120000, ship: 20000, discount: 0, tip: 0 }, "orders", { payer: "A" });
    expect(r.shares.find((s) => s.name === "B")?.amount).toBe(105000);
    expect(r.assigned).toBe(140000);
  });

  it("falls back to equal when nobody has an order", () => {
    const r = computeSplit(five.slice(0, 2), { ...none, bill: 100000 }, "orders", { payer: "Linh" });
    expect(r.shares.map((s) => s.amount)).toEqual([50000, 50000]);
  });

  it("in custom mode keeps typed amounts and reports what is left over", () => {
    const people = [
      { name: "A", ordered: 0, custom: 60000 },
      { name: "B", ordered: 0, custom: 30000 },
    ];
    const r = computeSplit(people, { ...none, bill: 100000 }, "custom");
    expect(r.assigned).toBe(90000);
    expect(r.gap).toBe(10000);
  });

  it("asks nothing when the discount covers everything", () => {
    const r = computeSplit(five, { bill: 50000, ship: 0, discount: 50000, tip: 0 }, "equal");
    expect(r.assigned).toBe(0);
  });
});

const group = (n: number) => Array.from({ length: n }, (_, i) => ({ name: `p${i}`, ordered: 0, custom: 0 }));
const amounts = (n: number, bill: number, payer = "p0") => computeSplit(group(n), { ...none, bill }, "equal", { payer }).shares.map((s) => s.amount);

describe("the rounding rule when the payer's left-over would be negative", () => {
  it("gives back from the last in the list first: 5.000 over four", () => {
    expect(amounts(4, 5000)).toEqual([0, 2000, 2000, 1000]);
  });
  it("1.000 over three leaves the payer and the last at 0", () => {
    expect(amounts(3, 1000)).toEqual([0, 1000, 0]);
  });
  it("100.500 over two: the payer covers 49.500", () => {
    expect(amounts(2, 100500)).toEqual([49500, 51000]);
  });
  it("is exact above 2^53 / 1000", () => {
    const r = computeSplit(group(7), { ...none, bill: 999999999999 }, "equal", { payer: "p3" });
    expect(r.assigned).toBe(999999999999);
    expect(r.shares.every((s) => s.amount >= 0)).toBe(true);
  });
  it("one person pays everything", () => {
    expect(amounts(1, 123456)).toEqual([123456]);
  });
});

describe("shares always add up", () => {
  it("for any bill and 1 to 30 people, by orders or equally", () => {
    let seed = 12345;
    const next = () => { seed = (seed * 1103515245 + 12345) % 2147483648; return seed / 2147483648; };
    for (let i = 0; i < 2000; i += 1) {
      const n = 1 + Math.floor(next() * 30);
      const people = group(n).map((p) => ({ ...p, ordered: next() < 0.3 ? 0 : Math.floor(next() * 1e12) }));
      const bill = next() < 0.3 ? Math.floor(next() * 20000) : Math.floor(next() * 999999999999);
      const r = computeSplit(people, { ...none, bill }, next() < 0.5 ? "orders" : "equal", { payer: `p${Math.floor(next() * n)}` });
      expect(r.assigned).toBe(bill);
      expect(r.shares.every((s) => s.amount >= 0)).toBe(true);
    }
  });
});
