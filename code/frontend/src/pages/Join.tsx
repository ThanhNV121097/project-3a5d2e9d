import { useState } from "react";
import { T, useContent } from "../editable";
import { useParams } from "react-router-dom";
import { useRecordMeta } from "../seo";
import { setActiveCode } from "../lib/mock/guest";
import { useJoin } from "../lib/useJoin";
import { fill } from "../lib/text";
import { slotLabel } from "../lib/when";
import { h1, panel, wrap, btnOutline } from "../lib/ui";
import { useEffect } from "react";
import Eyebrow from "../components/Eyebrow";
import GuestLocked from "../components/GuestLocked";
import GuestSteps from "../components/GuestSteps";
import GuestSurvey from "../components/GuestSurvey";
import Icon from "../components/Icon";
import WhoAmI from "../components/WhoAmI";

/** What a friend sees when they open the invite link: no sign-up, just the questions — or, once it is locked, the plan. */
export default function Join() {
  const { code } = useParams();
  const { meetup, venue, guest, mine, answers, loading } = useJoin(code);
  const [editing, setEditing] = useState(false);
  const days = useContent<string[]>("time.days");
  const invited = useContent<string>("pages.join.invited");
  const savedTitle = useContent<string>("pages.join.saved.title");
  const tab = useContent<string>("pages.join.tab");
  useRecordMeta(meetup ? { name: fill(tab, { title: meetup.title }), description: meetup.description } : null, "pages.join.description");
  useEffect(() => { if (code) setActiveCode(code); }, [code]);

  if (loading) return <section className="min-h-[60vh]" />;
  if (!meetup || !code) {
    return <section className={`${wrap} py-24`}><T k="pages.join.missing" as="h1" className={h1} /><T k="pages.join.missingText" as="p" className="mt-4 text-ink-soft" /></section>;
  }
  const locked = meetup.status !== "polling";
  return (
    <section className="pb-16 pt-10 lg:pb-24">
      <div className={`${wrap} max-w-4xl`}>
        <Eyebrow k="pages.join.eyebrow" />
        <p className="mt-6 text-sm text-ink-soft">{fill(invited, { name: meetup.organizer })}</p>
        <h1 className={`mt-2 break-words ${h1}`}>{meetup.title}</h1>
        {meetup.description && <p className="mt-4 max-w-[56ch] break-words text-ink-soft">{meetup.description}</p>}
        <div className="mt-8"><GuestSteps code={code} /></div>
        <div className="mt-10">
          {locked ? (
            guest.name ? <GuestLocked meetup={meetup} venue={venue} name={guest.name} mine={mine} /> : <WhoAmI code={code} people={meetup.people} k="pages.join.locked" />
          ) : mine && !editing ? (
            <div className={`${panel} p-6 sm:p-8`} data-testid="answers-saved">
              <p className="flex items-center gap-2 text-xl font-semibold"><Icon name="check" size={20} className="text-accent" />{fill(savedTitle, { name: guest.name })}</p>
              <T k="pages.join.saved.text" as="p" className="mt-2 text-ink-soft" />
              <p className="mt-6 text-xs font-medium text-ink-soft"><T k="pages.join.saved.free" /></p>
              <ul className="mt-3 flex flex-col gap-2">{mine.free_slots.map((s) => <li key={s} className="tabular-nums">{slotLabel(s, days)}</li>)}</ul>
              <p className="mt-6 flex items-center gap-2 text-xs text-ink-soft"><Icon name="lock" size={14} /><T k="pages.join.saved.only" /></p>
              <button type="button" onClick={() => setEditing(true)} className={`${btnOutline} mt-6`}><T k="pages.join.saved.edit" /></button>
            </div>
          ) : (
            <GuestSurvey meetup={meetup} guest={guest} mine={mine} answers={answers} onDone={() => setEditing(false)} />
          )}
        </div>
      </div>
    </section>
  );
}
