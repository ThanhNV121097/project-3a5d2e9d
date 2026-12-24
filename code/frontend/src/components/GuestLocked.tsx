import { useState } from "react";
import { Link } from "react-router-dom";
import { T, useContent } from "../editable";
import { GuestError, meetupMoved, setRsvp } from "../lib/invite-page-survey-answers-rsvp-add-to-calendar-re";
import { formatTime } from "../lib/format";
import { dayLabel } from "../lib/when";
import { btnOutline, btnPrimary, chip, chipOn, panel } from "../lib/ui";
import type { Meetup, Response, Venue } from "../lib/types";
import CalendarButtons from "./CalendarButtons";
import Icon from "./Icon";

/** Once the time is locked: when and where, "going or not going", the calendar, and the way on to drinks and the bill. */
export default function GuestLocked({ meetup, venue, name, mine }: { meetup: Meetup; venue?: Venue; name: string; mine?: Response }) {
  const days = useContent<string[]>("time.days");
  const rsvp = mine?.rsvp ?? "pending";
  const settled = meetup.status === "settled";
  const messages = {
    elsewhere: useContent<string>("pages.join.locked.elsewhere"),
    limited: useContent<string>("pages.join.form.limited"),
    failed: useContent<string>("pages.join.locked.failed"),
  };
  const [problem, setProblem] = useState<keyof typeof messages | null>(null);
  const set = async (value: "going" | "not-going") => {
    setProblem(null);
    try {
      await setRsvp(meetup, name, value);
    } catch (err) {
      const refusal = err instanceof GuestError ? err : new GuestError(0);
      if (refusal.detail === "MEETUP_SETTLED") meetupMoved();
      setProblem(refusal.status === 403 ? "elsewhere" : refusal.status === 429 ? "limited" : "failed");
    }
  };
  return (
    <div className={`${panel} p-6 sm:p-8`} data-testid="guest-locked">
      <p className="flex items-center gap-2 text-xs font-medium"><Icon name="lock" size={14} className="text-accent" /><T k="pages.join.locked.title" /></p>
      <p className="mt-4 text-4xl font-semibold tabular-nums">{formatTime(meetup.final_slot)}</p>
      <p className="mt-1 text-lg">{dayLabel(meetup.final_slot ?? "", days)}</p>
      {venue && <p className="mt-4 flex items-center gap-2 text-ink-soft"><Icon name="address" size={16} /><Link to={`/venues/${venue.id}`} className="underline-offset-4 hover:underline">{venue.name}</Link> · {venue.area}</p>}
      <div className="mt-6"><CalendarButtons meetup={meetup} place={venue?.name ?? ""} /></div>
      <div className="mt-8 border-t border-line pt-6">
        <T k="pages.join.locked.rsvp" as="p" className="text-xs font-medium text-ink-soft" />
        <div role="radiogroup" className="mt-3 flex flex-wrap gap-2">
          <button type="button" role="radio" aria-checked={rsvp === "going"} data-testid="rsvp-going" disabled={settled} onClick={() => void set("going")} className={`${chip} !h-11 !px-6 ${rsvp === "going" ? chipOn : ""}`}><Icon name="check" size={16} /><T k="pages.join.locked.going" /></button>
          <button type="button" role="radio" aria-checked={rsvp === "not-going"} data-testid="rsvp-not-going" disabled={settled} onClick={() => void set("not-going")} className={`${chip} !h-11 !px-6 ${rsvp === "not-going" ? chipOn : ""}`}><Icon name="close" size={16} /><T k="pages.join.locked.notGoing" /></button>
        </div>
        {problem && <p role="alert" className="mt-3 text-sm text-danger">{messages[problem]}</p>}
      </div>
      <div className="mt-8 flex flex-wrap gap-3">
        <Link to={`/join/${meetup.code}/order`} className={btnPrimary}><Icon name="cart" size={16} /><T k="pages.join.locked.orders" /></Link>
        <Link to={`/join/${meetup.code}/pay`} className={btnOutline}><Icon name="qr" size={16} /><T k="pages.join.locked.pay" /></Link>
      </div>
    </div>
  );
}
