import { useParams } from "react-router-dom";
import { T, useContent } from "../editable";
import { useCollection } from "../data";
import { useRecordMeta } from "../seo";
import { useJoin } from "../lib/useJoin";
import { fill } from "../lib/text";
import { h1, wrap } from "../lib/ui";
import type { MenuItem } from "../lib/types";
import Eyebrow from "../components/Eyebrow";
import GuestSteps from "../components/GuestSteps";
import MenuList from "../components/MenuList";
import OrderPanel from "../components/OrderPanel";
import { ordersLocked } from "../lib/drinks";

/** A guest's drinks: the venue's menu on the left, "Your order" on the right. */
export default function JoinOrder() {
  const { code } = useParams();
  const { meetup, venue, loading } = useJoin(code);
  const menu = useCollection<MenuItem>("menu_items", { where: { venue: venue?.id ?? "-" }, pageSize: 60 });
  const lede = useContent<string>("pages.joinorder.lede");
  useRecordMeta(meetup ? { name: meetup.title } : null, "pages.joinorder.description");
  if (loading) return <section className="min-h-[60vh]" />;
  if (!meetup || !code) return <section className={`${wrap} py-24`}><T k="pages.joinorder.missing" as="h1" className={h1} /></section>;
  const ready = Boolean(meetup.venue) && Boolean(venue);
  return (
    <section className="pb-16 pt-10 lg:pb-24">
      <div className={wrap}>
        <Eyebrow k="pages.joinorder.eyebrow" />
        <T k="pages.joinorder.title" as="h1" className={`mt-6 ${h1}`} />
        <p className="mt-4 max-w-[56ch] break-words text-ink-soft">{ready ? fill(lede, { venue: venue?.name ?? "" }) : <T k="pages.joinorder.notYet" />}</p>
        <div className="mt-8"><GuestSteps code={code} /></div>
        {ready && venue && (
          <div className="mt-12 grid items-start gap-10 lg:grid-cols-[minmax(0,1fr)_380px] lg:gap-16">
            <MenuList items={menu.items} disabled={ordersLocked(meetup.status)} />
            <div className="lg:sticky lg:top-24"><OrderPanel meetup={meetup} items={menu.items} /></div>
          </div>
        )}
      </div>
    </section>
  );
}
