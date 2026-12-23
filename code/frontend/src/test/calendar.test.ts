import { describe, expect, it } from "vitest";
import { googleHref, icsFor } from "../lib/calendar";

const ev = { uid: "m-fri", title: "Team Friday drinks, Bàn Dài", start: "2026-12-25T17:30:00+07:00", place: "Bàn Dài" };

describe("calendar", () => {
  it("writes the start in UTC and a two-hour end", () => {
    const ics = icsFor(ev);
    expect(ics).toContain("DTSTART:20261225T103000Z");
    expect(ics).toContain("DTEND:20261225T123000Z");
    expect(ics).toContain("SUMMARY:Team Friday drinks\\, Bàn Dài");
  });

  it("links to Google Calendar with the same times", () => {
    const url = googleHref(ev);
    expect(url).toContain("calendar.google.com");
    expect(decodeURIComponent(url)).toContain("20261225T103000Z/20261225T123000Z");
  });
});
