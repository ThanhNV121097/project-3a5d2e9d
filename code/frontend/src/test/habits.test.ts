import { describe, expect, it } from "vitest";
import { habitsFor, whenOf } from "../lib/habits";
import type { Meetup } from "../lib/types";

const base: Meetup = {
  id: "a", code: "a", title: "A", description: "", organizer: "Linh", status: "settled", slots: [], candidate_venues: [],
  people: ["Linh", "Minh", "Vy"], payer: "Linh", bill_total: 300000, ship: 0, discount: 0, tip: 0, split_mode: "equal",
  paid: ["Linh", "Minh"], reminder_channel: "email", venue: "v1", final_slot: "2026-11-28T16:00:00+07:00",
};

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

describe("habitsFor", () => {
  const all = { meetups: [base], orders: [], responses: [], items: [] };

  it("counts meetups attended, venues and times", () => {
    const h = habitsFor("Minh", all);
    expect(h.attended).toBe(1);
    expect(h.venues).toEqual([["v1", 1]]);
    expect(h.grid[1][5]).toBe(1);
  });

  it("shows who still owes, and to whom", () => {
    expect(habitsFor("Vy", all).owes).toEqual([{ meetup: "a", title: "A", person: "Vy", to: "Linh", amount: 100000 }]);
    expect(habitsFor("Linh", all).owed.map((d) => d.person)).toEqual(["Vy"]);
    expect(habitsFor("Linh", all).paidBill).toBe(1);
  });

  it("has nothing to say about somebody who never came", () => {
    const h = habitsFor("Nobody", all);
    expect(h.attended).toBe(0);
    expect(h.owes).toEqual([]);
  });
});
