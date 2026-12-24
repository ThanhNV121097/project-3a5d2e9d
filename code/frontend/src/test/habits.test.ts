import { describe, expect, it } from "vitest";
import { whenOf } from "../lib/habits";

describe("whenOf", () => {
  it("reads the Vietnam wall clock: Saturday afternoon", () => {
    expect(whenOf("2026-11-28T16:00:00+07:00")).toEqual({ day: 5, part: 1 });
  });
  it("puts 09:30 in the morning and 18:00 in the evening", () => {
    expect(whenOf("2026-11-28T09:30:00+07:00")?.part).toBe(0);
    expect(whenOf("2026-11-28T18:00:00+07:00")?.part).toBe(2);
  });
  it("returns nothing for text that is not a slot", () => {
    expect(whenOf("soon")).toBeNull();
  });
});
