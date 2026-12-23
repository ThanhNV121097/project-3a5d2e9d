import { Link } from "react-router-dom";
import { T } from "../editable";
import { usePageMeta } from "../seo";
import HistoryTable from "../components/HistoryTable";
import Icon from "../components/Icon";
import MeetupSummary from "../components/MeetupSummary";
import PageHead from "../components/PageHead";
import Eyebrow from "../components/Eyebrow";
import { useMyMeetups } from "../lib/mock/create-a-meetup-and-invite-link-meetups";
import { btnOutline, btnPrimary, h2, panel, wrap } from "../lib/ui";

export default function Meetups() {
  usePageMeta("pages.meetups.title", "pages.meetups.description");
  const { open, past, loading, error, retry, venueName, answered } = useMyMeetups();
  const ready = !loading && !error;
  return (
    <>
      <section className="pb-16 pt-10 lg:pb-24">
        <div className={wrap}>
          <PageHead page="meetups" tiles>
            <Link to="/meetups/new" className={btnPrimary}><Icon name="plus" size={16} /><T k="pages.meetups.new" /></Link>
          </PageHead>
          <div className="mt-12 flex flex-col gap-6">
            {error && (
              <div role="alert" className={`${panel} flex flex-col items-start gap-4 p-8`}>
                <T k="pages.meetups.error.title" as="h2" className="text-xl font-semibold" />
                <T k="pages.meetups.error.text" as="p" className="text-ink-soft" />
                <button type="button" onClick={retry} className={btnOutline}><T k="pages.meetups.error.retry" /></button>
              </div>
            )}
            {loading && !error && (
              <div role="status" aria-busy="true" className={`${panel} p-8`}>
                <T k="pages.meetups.loading" as="p" className="text-ink-soft" />
              </div>
            )}
            {ready && open.map((m) => <MeetupSummary key={m.id} meetup={m} venue={m.venue ? venueName(m.venue) : undefined} answered={answered(m.id)} />)}
            {ready && open.length === 0 && (
              <div className={`${panel} flex flex-col items-start gap-4 p-8`}>
                <T k="pages.meetups.empty.title" as="h2" className="text-xl font-semibold" />
                <T k="pages.meetups.empty.text" as="p" className="text-ink-soft" />
                <Link to="/meetups/new" className={btnPrimary}><T k="pages.meetups.empty.cta" /></Link>
              </div>
            )}
          </div>
        </div>
      </section>
      {ready && past.length > 0 && (
        <section className="pb-16 lg:pb-24">
          <div className={wrap}>
            <Eyebrow k="pages.meetups.history" />
            <T k="pages.meetups.historyTitle" as="h2" className={`mt-6 ${h2}`} />
            <div className="mt-8"><HistoryTable meetups={past} venueName={venueName} /></div>
          </div>
        </section>
      )}
    </>
  );
}
