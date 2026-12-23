import { describe, expect, it } from "vitest";
import { bestSlot, summariseSurvey, tallySlots, toSlot } from "../lib/slots";

const slots = [toSlot("2026-12-26", "10:00"), toSlot("2026-12-26", "15:00"), toSlot("2026-12-27", "09:30")];

describe("tallySlots", () => {
  it("counts who is free at each slot and flags the best", () => {
    const t = tallySlots(slots, [
      { name: "A", free_slots: [slots[1]] },
      { name: "B", free_slots: [slots[0], slots[1]] },
      { name: "C", free_slots: [slots[2]] },
    ]);
    expect(t.map((r) => r.count)).toEqual([1, 2, 1]);
    expect(t[1].best).toBe(true);
    expect(t[1].share).toBeCloseTo(2 / 3);
  });

  it("reads the same moment written with another offset", () => {
    const t = tallySlots([slots[1]], [{ name: "A", free_slots: ["2026-12-26T10:00:00+02:00"] }]);
    expect(t[0].count).toBe(1);
  });

  it("has no best slot when nobody answered", () => {
    const t = tallySlots(slots, []);
    expect(t.every((r) => !r.best)).toBe(true);
    expect(bestSlot(t)).toBeUndefined();
  });

  it("picks the earliest of tied slots", () => {
    const t = tallySlots(slots, [{ name: "A", free_slots: [slots[2], slots[0]] }]);
    expect(bestSlot(t)?.slot).toBe(slots[0]);
  });
});

describe("summariseSurvey", () => {
  it("ranks areas and lists what people cannot eat", () => {
    const s = summariseSurvey([
      { name: "A", area: "District 3", dietary: "No peanuts" },
      { name: "B", area: "District 3", dietary: "  " },
      { name: "C", area: "Phú Nhuận" },
    ]);
    expect(s.areas[0]).toEqual(["District 3", 2]);
    expect(s.dietary).toEqual([{ name: "A", text: "No peanuts" }]);
  });
});
