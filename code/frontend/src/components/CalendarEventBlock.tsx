import { useEffect, useId, useState } from "react";
import { useSearchParams } from "react-router-dom";
import { T, useContent } from "../editable";
import { btnPrimary, btnSmall, field, fieldLabel } from "../lib/ui";
import { fill } from "../lib/text";
import {
  readCalendarEvent,
  splitEmails,
  startCalendarEvent,
  type CalendarEventStatus,
} from "../lib/after-launch-bookings-in-your-google-calendar";
import Icon from "./Icon";

type Notice = "denied" | "failed" | "emails" | undefined;

/** What Google sent the organizer back with, read once and then taken off the address. */
function useReturnNotice(): [Notice, (n: Notice) => void] {
  const [params, setParams] = useSearchParams();
  const [notice, setNotice] = useState<Notice>(() => {
    const back = params.get("calendar");
    return back === "denied" || back === "failed" ? back : undefined;
  });
  useEffect(() => {
    if (!params.has("calendar")) return;
    const next = new URLSearchParams(params);
    next.delete("calendar");
    setParams(next, { replace: true });
  }, [params, setParams]);
  return [notice, setNotice];
}

/** The locked card's "Create the Google Calendar event" block: asks the server to start Google's consent, never decides success itself. */
export default function CalendarEventBlock({ meetupId, initial }: { meetupId: string; initial?: CalendarEventStatus }) {
  const inputId = useId();
  const hintId = `${inputId}-hint`;
  const [status, setStatus] = useState<CalendarEventStatus | undefined>(initial);
  const [emails, setEmails] = useState("");
  const [working, setWorking] = useState(false);
  const [notice, setNotice] = useReturnNotice();
  const invitedText = useContent<string>("pages.meetup.locked.gcalInvited");
  const invitedOne = useContent<string>("pages.meetup.locked.gcalInvitedOne");

  useEffect(() => {
    let live = true;
    readCalendarEvent(meetupId).then((s) => live && setStatus(s), () => live && setNotice("failed"));
    return () => {
      live = false;
    };
  }, [meetupId, setNotice]);

  async function start() {
    setWorking(true);
    setNotice(undefined);
    try {
      const res = await startCalendarEvent(meetupId, splitEmails(emails));
      if (res.ok) {
        window.location.assign(res.url);
        return;
      }
      if (res.reason === "created" || res.reason === "unavailable") {
        // The page was out of date: the server's own answer decides what the block shows.
        setStatus(await readCalendarEvent(meetupId));
      } else {
        setNotice(res.reason);
      }
    } catch {
      setNotice("failed");
    }
    setWorking(false);
  }

  return (
    <div className="flex flex-col items-start gap-3 mt-6 rounded-sm border border-line p-4" id="calendar-event" data-testid="calendar-event">
      <p className="font-semibold"><T k="pages.meetup.locked.gcalTitle" /></p>
      <T k="pages.meetup.locked.gcalText" as="p" className="text-sm text-ink-soft" />
      {status?.created ? (
        <div className="flex flex-col items-start gap-2 text-sm">
          <p className="flex items-center gap-2 font-semibold"><Icon name="date" size={14} className="text-accent" /><T k="pages.meetup.locked.gcalCreated" /></p>
          <a href={status.event_url} target="_blank" rel="noreferrer" className="underline underline-offset-4 hover:text-accent"><T k="pages.meetup.locked.gcalOpen" /></a>
          <p className="text-ink-soft tabular-nums">{fill(status.invited === 1 ? invitedOne : invitedText, { n: status.invited })}</p>
        </div>
      ) : (
        <>
          <div className="w-full max-w-md">
            <label htmlFor={inputId} className={fieldLabel}><T k="pages.meetup.locked.gcalEmails" /></label>
            <input
              id={inputId}
              type="text"
              inputMode="email"
              autoComplete="off"
              value={emails}
              onChange={(e) => setEmails(e.target.value)}
              aria-describedby={hintId}
              disabled={working || status?.available === false}
              className={field}
            />
            <p id={hintId} className="mt-2 text-xs text-ink-soft"><T k="pages.meetup.locked.gcalEmailsHint" /></p>
          </div>
          <button type="button" className={`${btnPrimary} ${btnSmall}`} disabled={!status?.available || working} onClick={start}>
            <Icon name="date" size={14} />
            {working ? <T k="pages.meetup.locked.gcalOpening" /> : <T k="pages.meetup.locked.gcalButton" />}
          </button>
          {status && !status.available && <T k="pages.meetup.locked.gcalUnavailable" as="p" className="text-sm text-ink-soft" />}
          {notice === "denied" && <T k="pages.meetup.locked.gcalDenied" as="p" className="text-sm text-ink-soft" />}
          {notice && notice !== "denied" && (
            <p role="alert" className="text-sm text-danger">
              <T k={notice === "emails" ? "pages.meetup.locked.gcalEmailsInvalid" : "pages.meetup.locked.gcalFailed"} />
            </p>
          )}
        </>
      )}
    </div>
  );
}
