/** "Add to my calendar": a downloadable .ics file and a Google Calendar link. Neither needs a key. */
export interface CalEvent { uid: string; title: string; start: string; place?: string; details?: string; hours?: number }

const stamp = (d: Date) => d.toISOString().replace(/[-:]|\.\d{3}/g, "");
const esc = (s: string) => s.replace(/\\/g, "\\\\").replace(/[,;]/g, (c) => `\\${c}`).replace(/\r?\n/g, "\\n");

function span(e: CalEvent): [Date, Date] {
  const start = new Date(e.start);
  return [start, new Date(start.getTime() + (e.hours ?? 2) * 3_600_000)];
}

export function icsFor(e: CalEvent): string {
  const [start, end] = span(e);
  return [
    "BEGIN:VCALENDAR", "VERSION:2.0", "PRODID:-//Chot//Meetup//EN", "BEGIN:VEVENT",
    `UID:${e.uid}@chot`, `DTSTAMP:${stamp(new Date(0))}`, `DTSTART:${stamp(start)}`, `DTEND:${stamp(end)}`,
    `SUMMARY:${esc(e.title)}`, ...(e.place ? [`LOCATION:${esc(e.place)}`] : []), ...(e.details ? [`DESCRIPTION:${esc(e.details)}`] : []),
    "END:VEVENT", "END:VCALENDAR",
  ].join("\r\n");
}

/** A link that opens the visitor's own calendar with the event filled in. */
export function icsHref(e: CalEvent): string {
  return `data:text/calendar;charset=utf-8,${encodeURIComponent(icsFor(e))}`;
}

export function googleHref(e: CalEvent): string {
  const [start, end] = span(e);
  const q = new URLSearchParams({ action: "TEMPLATE", text: e.title, dates: `${stamp(start)}/${stamp(end)}`, location: e.place ?? "", details: e.details ?? "" });
  return `https://calendar.google.com/calendar/render?${q.toString()}`;
}
