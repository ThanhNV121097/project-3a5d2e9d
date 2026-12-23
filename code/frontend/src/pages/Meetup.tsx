import { useState } from "react";
import { Link, useParams } from "react-router-dom";
import { T, useContent } from "../editable";
import { useCollection, useRecord } from "../data";
import { useRecordMeta } from "../seo";
import { tallySlots, bestSlot } from "../lib/slots";
import { fill } from "../lib/text";
import { btnOutline, btnPrimary, h1, wrap } from "../lib/ui";
import type { Meetup as MeetupRecord, MeetupStatus, Response, Venue } from "../lib/types";
import CopyLink from "../components/CopyLink";
import Eyebrow from "../components/Eyebrow";
import Icon from "../components/Icon";
import LockPanel from "../components/LockPanel";
import LockedCard from "../components/LockedCard";
import ReminderPanel from "../components/ReminderPanel";
import RsvpList from "../components/RsvpList";
import SlotBars from "../components/SlotBars";
import SurveySummary from "../components/SurveySummary";

/** The organizer's room for one meetup: read the survey, lock the time and the venue, see who is coming. */
export default function Meetup() {
  const { id } = useParams();
  const { item: m, loading } = useRecord<MeetupRecord>("meetups", id);
  const answers = useCollection<Response>("responses", { where: { meetup: id ?? "" }, pageSize: 100 });
  const venues = useCollection<Venue>("venues", { pageSize: 50 });
  const status = useContent<Record<MeetupStatus, string>>("pages.meetup.status");
  const answeredText = useContent<string>("pages.meetup.survey.answered");
  const [picked, setPicked] = useState<string>();
  useRecordMeta(m ? { name: m.title, description: m.description } : null);
  // While the record is on its way, say nothing: "could not find" is for a record that is not there.
  if (!m && loading) return <section className={`${wrap} min-h-[60vh]`} aria-busy="true" />;
  if (!m) {
    return <section className={`${wrap} py-24`}><T k="pages.meetup.missing" as="h1" className={h1} /><Link to="/meetups" className={`${btnOutline} mt-8`}><T k="pages.meetup.back" /></Link></section>;
  }
  const polling = m.status === "polling";
  const best = bestSlot(tallySlots(m.slots, answers.items));
  const venue = venues.items.find((v) => v.id === m.venue);
  const candidates = venues.items.filter((v) => m.candidate_venues.includes(v.id));
  return (
    <section className="pb-16 pt-10 lg:pb-24">
      <div className={wrap}>
        <div className="flex flex-col gap-6 lg:flex-row lg:items-end lg:justify-between">
          <div className="min-w-0">
            <Eyebrow k="pages.meetup.eyebrow" />
            <h1 className={`mt-6 break-words ${h1}`}>{m.title}</h1>
            <p className="mt-4 inline-flex items-center gap-2 text-xs font-medium text-accent"><Icon name="info" size={14} />{status[m.status]}</p>
            {m.description && <p className="mt-3 max-w-[56ch] break-words text-ink-soft">{m.description}</p>}
          </div>
          <div className="flex w-full flex-col gap-4 rounded bg-surface p-5 shadow-[var(--shadow-md)] lg:w-[440px]">
            <CopyLink code={m.code} />
            <div className="flex flex-wrap gap-3">
              <Link to={`/meetups/${m.id}/orders`} className={btnOutline}><Icon name="cart" size={16} /><T k="pages.meetup.orders" /></Link>
              <Link to={`/meetups/${m.id}/split`} className={btnPrimary}><Icon name="qr" size={16} /><T k="pages.meetup.split" /></Link>
            </div>
          </div>
        </div>

        <div className="mt-12 grid grid-cols-[minmax(0,1fr)] items-start gap-8 lg:grid-cols-[minmax(0,1fr)_380px]">
          <div className="flex min-w-0 flex-col gap-8">
            <div className="rounded bg-(--accent-soft) p-6 shadow-[var(--shadow-md)] sm:p-8">
              <T k="pages.meetup.survey.title" as="h2" className="text-xl font-semibold" />
              <p className="mt-2 text-sm text-ink-soft">{fill(answeredText, { n: answers.items.length, total: m.people.length })}{polling ? <> · <T k="pages.meetup.survey.lede" /></> : null}</p>
              <div className="mt-6">
                <SlotBars meetupId={m.id} slots={m.slots} names selected={polling ? picked ?? best?.slot : m.final_slot} onSelect={polling ? setPicked : undefined} />
              </div>
            </div>
            <SurveySummary answers={answers.items} />
            {polling ? <LockPanel meetup={m} slot={picked ?? best?.slot} venues={candidates.length ? candidates : venues.items} /> : <LockedCard meetup={m} venue={venue} />}
          </div>
          <div className="flex min-w-0 flex-col gap-8">
            <RsvpList meetup={m} responses={answers.items} />
            <ReminderPanel meetup={m} />
          </div>
        </div>
      </div>
    </section>
  );
}
