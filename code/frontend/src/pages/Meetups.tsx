import { Link } from "react-router-dom";
import { T } from "../editable";
import { useCollection } from "../data";
import { usePageMeta } from "../seo";
import HistoryTable from "../components/HistoryTable";
import Icon from "../components/Icon";
import MeetupSummary from "../components/MeetupSummary";
import PageHead from "../components/PageHead";
import Eyebrow from "../components/Eyebrow";
import { btnPrimary, h2, panel, wrap } from "../lib/ui";
import type { Meetup, Response, Venue } from "../lib/types";

const when = (m: Meetup) => new Date(m.final_slot ?? m.slots[0] ?? 0).getTime();

export default function Meetups() {
  usePageMeta("pages.meetups.title", "pages.meetups.description");
  const meetups = useCollection<Meetup>("meetups", { pageSize: 100 });
  const venues = useCollection<Venue>("venues", { pageSize: 50 });
  const answers = useCollection<Response>("responses", { pageSize: 300 });
  const name = (id?: string) => venues.items.find((v) => v.id === id)?.name ?? "—";
  const open = meetups.items.filter((m) => m.status !== "settled").sort((a, b) => when(a) - when(b));
  const past = meetups.items.filter((m) => m.status === "settled").sort((a, b) => when(b) - when(a));
  return (
    <>
      <section className="pb-16 pt-10 lg:pb-24">
        <div className={wrap}>
          <PageHead page="meetups" tiles>
            <Link to="/meetups/new" className={btnPrimary}><Icon name="plus" size={16} /><T k="pages.meetups.new" /></Link>
          </PageHead>
          <div className="mt-12 flex flex-col gap-6">
            {open.map((m) => <MeetupSummary key={m.id} meetup={m} venue={m.venue ? name(m.venue) : undefined} answered={answers.items.filter((a) => a.meetup === m.id).length} />)}
            {open.length === 0 && (
              <div className={`${panel} flex flex-col items-start gap-4 p-8`}>
                <T k="pages.meetups.empty.title" as="h2" className="text-xl font-semibold" />
                <T k="pages.meetups.empty.text" as="p" className="text-ink-soft" />
                <Link to="/meetups/new" className={btnPrimary}><T k="pages.meetups.empty.cta" /></Link>
              </div>
            )}
          </div>
        </div>
      </section>
      {past.length > 0 && (
        <section className="pb-16 lg:pb-24">
          <div className={wrap}>
            <Eyebrow k="pages.meetups.history" />
            <T k="pages.meetups.historyTitle" as="h2" className={`mt-6 ${h2}`} />
            <div className="mt-8"><HistoryTable meetups={past} venueName={name} /></div>
          </div>
        </section>
      )}
    </>
  );
}
