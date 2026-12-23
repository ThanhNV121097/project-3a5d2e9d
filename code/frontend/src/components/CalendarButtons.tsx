import { T } from "../editable";
import { googleHref, icsHref } from "../lib/calendar";
import { btnOutline, btnSmall } from "../lib/ui";
import type { Meetup } from "../lib/types";
import Icon from "./Icon";

/** "Add to my calendar": a downloadable .ics and a Google Calendar link — neither needs a key, and anybody can use them. */
export default function CalendarButtons({ meetup, place }: { meetup: Meetup; place: string }) {
  if (!meetup.final_slot) return null;
  const event = { uid: meetup.id, title: meetup.title, start: meetup.final_slot, place, details: meetup.description };
  return (
    <div className="flex flex-wrap gap-3" data-testid="add-to-calendar">
      <a href={icsHref(event)} download={`${meetup.code}.ics`} className={`${btnOutline} ${btnSmall}`}><Icon name="download" size={14} /><T k="calendar.ics" /></a>
      <a href={googleHref(event)} target="_blank" rel="noreferrer" className={`${btnOutline} ${btnSmall}`}><Icon name="date" size={14} /><T k="calendar.google" /></a>
    </div>
  );
}
