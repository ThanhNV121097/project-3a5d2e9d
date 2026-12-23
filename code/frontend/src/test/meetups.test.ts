import { describe, expect, it } from "vitest";
import { addDays, currentStep, owing, reminderTimes, slugCode } from "../lib/meetups";

describe("currentStep", () => {
  it("walks survey → drinks → settle → done", () => {
    expect(["polling", "scheduled", "orders-locked", "settled"].map((s) => currentStep(s as never))).toEqual([0, 2, 3, 4]);
  });
});

describe("addDays", () => {
  it("crosses a month and a year", () => {
    expect(addDays("2026-12-30", 3)).toBe("2027-01-02");
    expect(addDays("2026-03-01", -1)).toBe("2026-02-28");
  });
});

describe("slugCode", () => {
  it("drops diacritics and symbols and keeps a readable start", () => {
    expect(slugCode("Hạnh's birthday!!", "4k7x")).toBe("hanh-s-birthda-4k7x");
  });
  it("falls back to meetup for a name with no letters", () => {
    expect(slugCode("☕☕", "ab12")).toBe("meetup-ab12");
  });
});

describe("owing", () => {
  it("is everyone who has not paid, except the person who paid", () => {
    expect(owing({ people: ["A", "B", "C"], payer: "A", paid: ["B"] })).toEqual(["C"]);
    expect(owing({ people: ["A"], payer: "A", paid: [] })).toEqual([]);
  });
});

describe("reminderTimes", () => {
  it("is one day and one hour before the locked time", () => {
    const t = reminderTimes("2026-12-25T17:30:00+07:00");
    expect(new Date(t.dayBefore).toISOString()).toBe("2026-12-24T10:30:00.000Z");
    expect(new Date(t.hourBefore).toISOString()).toBe("2026-12-25T09:30:00.000Z");
  });
});
