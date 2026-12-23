import { describe, expect, it } from "vitest";
import { businessNow, formatDate, formatDateTime, formatPrice, formatTime } from "../lib/format";

// ONE TEST, AND IT IS THE SCAFFOLD'S OWN CONTRACT.
//
// It is here so that `npm test` means something from the first commit: a
// runner with no test in it passes, and a passing run of nothing is the
// sentence that let every "tests pass" claim in this pipeline be true and
// worthless. It also tests the one rule the whole site depends on — every
// date and every price on the site goes through src/lib/format.ts, so that a
// page cannot write one format while another page writes a second (the free
// walk reports `date-format` when they do).
describe("the site's one date and price format", () => {
  it("formats a price for the site's locale", () => {
    const out = formatPrice(1234.5);
    expect(out).toBeTruthy();
    expect(typeof out).toBe("string");
  });

  it("formats a date for the site's locale", () => {
    const out = formatDate("2026-11-04");
    expect(out).toBeTruthy();
    expect(typeof out).toBe("string");
  });

  it("does not crash on a value the data does not have", () => {
    expect(() => formatDate("")).not.toThrow();
    expect(() => formatPrice(Number.NaN)).not.toThrow();
  });
});

// The scaffold's locale is vi-VN, so the business is in Vietnam whatever zone
// this test, or a visitor, runs in.
describe("the business's clock", () => {
  it("shows a moment at the business's hour and day", () => {
    expect(formatTime("2026-12-15T02:00:00Z")).toBe("9:00");
    expect(formatDateTime("2026-12-14T18:30:00Z")).toBe("15/12/2026, 1:30");
  });

  it("leaves a wall-clock time and a day as they are written", () => {
    expect(formatTime("2026-12-15T14:30:00")).toBe("14:30");
    expect(formatTime(new Date(2026, 11, 15, 14, 30))).toBe("14:30");
    expect(formatDate("2026-12-15")).toBe("15/12/2026");
  });

  it("knows what day it is there", () => {
    expect(businessNow(new Date("2026-12-14T18:30:00Z"))).toEqual({ day: "2026-12-15", time: "01:30" });
  });
});
