import { useState } from "react";
import { T, useContent } from "../editable";
import { setReminderChannel } from "../lib/mock/survey-results-by-time-slot-and-lock-time-and-venu";
import { reminderTimes } from "../lib/meetups";
import { slotLabel } from "../lib/when";
import { btnOutline, btnSmall, chip, chipOn, panel } from "../lib/ui";
import type { Meetup } from "../lib/types";
import AfterLaunch from "./AfterLaunch";
import Icon from "./Icon";
import SocialIcon from "./SocialIcon";

const CHANNELS = ["email", "zalo"] as const;

/** The two reminders (a day and an hour before), and whether they go by email or Zalo. */
export default function ReminderPanel({ meetup }: { meetup: Meetup }) {
  const channelWords = useContent<Record<(typeof CHANNELS)[number], string>>("pages.meetup.reminders.channels");
  const days = useContent<string[]>("time.days");
  const times = meetup.final_slot ? reminderTimes(meetup.final_slot) : null;
  const [failed, setFailed] = useState(false);
  const set = (c: (typeof CHANNELS)[number]) => {
    setFailed(false);
    setReminderChannel(meetup, c).catch(() => setFailed(true));
  };
  return (
    <div className={`${panel} p-6`}>
      <T k="pages.meetup.reminders.title" as="h2" className="text-xl font-semibold" />
      <T k="pages.meetup.reminders.lede" as="p" className="mt-2 text-ink-soft" />
      {times ? (
        <ul className="mt-4 divide-y divide-line border-y border-line">
          <li className="flex items-baseline justify-between gap-4 py-3"><T k="pages.meetup.reminders.dayBefore" /><span className="text-sm tabular-nums text-ink-soft">{slotLabel(times.dayBefore, days)}</span></li>
          <li className="flex items-baseline justify-between gap-4 py-3"><T k="pages.meetup.reminders.hourBefore" /><span className="text-sm tabular-nums text-ink-soft">{slotLabel(times.hourBefore, days)}</span></li>
        </ul>
      ) : <T k="pages.meetup.reminders.notLocked" as="p" className="mt-4 text-sm text-ink-soft" />}
      <p className="mb-2 mt-6 text-xs font-medium text-ink-soft"><T k="pages.meetup.reminders.channel" /></p>
      <div role="radiogroup" className="flex gap-2">
        {CHANNELS.map((c) => (
          <button key={c} type="button" role="radio" aria-checked={meetup.reminder_channel === c} data-testid={`channel-${c}`} onClick={() => set(c)}
            className={`${chip} ${meetup.reminder_channel === c ? chipOn : ""}`}>{c === "zalo" ? <SocialIcon network="zalo" size={14} /> : <Icon name="mail" size={14} />}{channelWords[c]}</button>
        ))}
      </div>
      {failed && <p role="alert" className="mt-3 text-sm text-danger"><T k="pages.meetup.reminders.failed" /></p>}
      <AfterLaunch className="mt-6">
        <button type="button" className={`${btnOutline} ${btnSmall}`}><Icon name="notify" size={14} /><T k="pages.meetup.reminders.test" /></button>
      </AfterLaunch>
    </div>
  );
}
