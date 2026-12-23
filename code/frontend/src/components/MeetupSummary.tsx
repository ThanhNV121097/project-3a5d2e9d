import { Link } from "react-router-dom";
import { T, useContent } from "../editable";
import { currentStep } from "../lib/meetups";
import { fill } from "../lib/text";
import { slotLabel } from "../lib/when";
import { btnPrimary, btnSmall, chip, chipOn, panel } from "../lib/ui";
import type { Meetup } from "../lib/types";
import Icon from "./Icon";

/** A meetup in progress: when, where, and the four steps with the one it is on. */
export default function MeetupSummary({ meetup: m, venue, answered }: { meetup: Meetup; venue?: string; answered: number }) {
  const days = useContent<string[]>("time.days");
  const steps = useContent<string[]>("pages.meetups.steps");
  const answeredText = useContent<string>("pages.meetups.answered");
  const peopleText = useContent<string>("pages.meetups.people");
  const step = currentStep(m.status);
  return (
    <article data-record={`meetups:${m.id}`} className={`${panel} flex flex-col gap-6 p-6 sm:p-8`}>
      <div className="flex items-start justify-between gap-4">
        <div className="min-w-0">
          <p className="text-xs tabular-nums text-ink-soft">{m.final_slot ? slotLabel(m.final_slot, days) : <T k="pages.meetups.noTime" />}</p>
          <h2 className="mt-2 line-clamp-2 break-words text-2xl font-semibold leading-tight">{m.title}</h2>
          {venue && <p className="mt-2 flex items-center gap-2 text-ink-soft"><Icon name="address" size={16} /><span className="min-w-0 break-words">{venue}</span></p>}
        </div>
        <Link to={`/meetups/${m.id}`} className={`${btnPrimary} ${btnSmall}`}><T k="pages.meetups.open_btn" /></Link>
      </div>
      <ol className="flex flex-wrap gap-2">
        {steps.map((s, i) => (
          <li key={s} aria-current={i === step ? "step" : undefined}
            className={`${chip} ${i === step ? chipOn : i > step ? "!border-line !text-ink-soft" : ""}`}>
            {i < step && <Icon name="check" size={14} />}{s}
          </li>
        ))}
      </ol>
      <p className="text-xs tabular-nums text-ink-soft">{fill(answeredText, { n: answered })} · {fill(peopleText, { n: m.people.length })}</p>
    </article>
  );
}
