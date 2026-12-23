import { Link } from "react-router-dom";
import { T, useContent } from "../editable";
import { formatTime } from "../lib/format";
import { dayLabel } from "../lib/when";
import { btnPrimary, btnSmall, panel } from "../lib/ui";
import type { Meetup, Venue } from "../lib/types";
import AfterLaunch from "./AfterLaunch";
import CalendarButtons from "./CalendarButtons";
import Icon from "./Icon";

/** The meetup once the time and venue are locked: the date large, the place, the calendar buttons. */
export default function LockedCard({ meetup, venue }: { meetup: Meetup; venue?: Venue }) {
  const days = useContent<string[]>("time.days");
  return (
    <div className={`${panel} p-6 sm:p-8`} data-testid="locked-card">
      <p className="flex items-center gap-2 text-xs font-medium"><Icon name="lock" size={14} className="text-accent" /><T k="pages.meetup.locked.title" /></p>
      <p className="mt-4 text-4xl font-semibold tabular-nums">{formatTime(meetup.final_slot)}</p>
      <p className="mt-1 text-lg">{dayLabel(meetup.final_slot ?? "", days)}</p>
      {venue && (
        <p className="mt-4 flex items-center gap-2 text-ink-soft"><Icon name="address" size={16} />
          <Link to={`/venues/${venue.id}`} className="underline-offset-4 hover:underline">{venue.name}</Link>
          <span className="text-ink-soft">· {venue.area}</span>
        </p>
      )}
      <T k="pages.meetup.locked.lede" as="p" className="mt-4 max-w-[48ch] text-ink-soft" />
      <div className="mt-6"><CalendarButtons meetup={meetup} place={venue?.name ?? ""} /></div>
      <AfterLaunch className="mt-6">
        <div className="flex flex-col items-start gap-3 rounded-sm border border-line p-4">
          <p className="font-semibold"><T k="pages.meetup.locked.gcalTitle" /></p>
          <T k="pages.meetup.locked.gcalText" as="p" className="text-sm text-ink-soft" />
          <button type="button" className={`${btnPrimary} ${btnSmall}`}><Icon name="date" size={14} /><T k="pages.meetup.locked.gcalButton" /></button>
        </div>
      </AfterLaunch>
    </div>
  );
}
