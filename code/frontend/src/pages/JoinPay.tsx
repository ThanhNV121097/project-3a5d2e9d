import { useParams } from "react-router-dom";
import { T, useContent } from "../editable";
import { useCollection } from "../data";
import { useRecordMeta } from "../seo";
import { useDemo } from "../lib/demo";
import { fill } from "../lib/text";
import { useJoin } from "../lib/useJoin";
import { useShare } from "../lib/useShare";
import { h1, wrap } from "../lib/ui";
import type { Meetup, MenuItem, Order } from "../lib/types";
import Eyebrow from "../components/Eyebrow";
import GuestSteps from "../components/GuestSteps";
import MyShare from "../components/MyShare";
import QrCard from "../components/QrCard";
import TileCluster from "../components/TileCluster";
import WhoAmI from "../components/WhoAmI";

function Share({ meetup, name, code }: { meetup: Meetup; name: string; code: string }) {
  const orders = useCollection<Order>("orders", { where: { meetup: meetup.id }, pageSize: 200 });
  const items = useCollection<MenuItem>("menu_items", { pageSize: 100 });
  const s = useShare(meetup, orders.items, name);
  if (!s.me) return <WhoAmI code={code} people={meetup.people} k="pages.joinpay" />;
  return (
    <div className="grid grid-cols-[minmax(0,1fr)] items-start gap-8 lg:grid-cols-[minmax(0,1fr)_360px]">
      <MyShare meetup={meetup} me={s.me} share={s.share} paid={s.paid} entered={s.entered} mine={s.mine} items={items.items} />
      <QrCard payload={s.payload} name={s.me} amount={s.share} testId="my-qr" nothing={s.paid || s.share === 0} />
    </div>
  );
}

/** A guest's share of the bill: one large amount, who it goes to, the QR to scan, and whether it has been ticked off. */
export default function JoinPay() {
  const { code } = useParams();
  const { meetup, guest, loading } = useJoin(code);
  const lede = useContent<string>("pages.joinpay.lede");
  const tab = useContent<string>("pages.joinpay.tab");
  const demo = useDemo();
  useRecordMeta(meetup ? { name: fill(tab, { title: meetup.title }) } : null, "pages.joinpay.description");
  if (loading) return <section className="min-h-[60vh]" />;
  if (!meetup || !code) return <section className={`${wrap} py-24`}><T k="pages.joinpay.missing" as="h1" className={h1} /></section>;
  return (
    <section className="pb-16 pt-10 lg:pb-24">
      <div className={`${wrap} max-w-5xl`}>
        <div className="flex items-start justify-between gap-10">
          <div className="min-w-0">
            <Eyebrow k="pages.joinpay.eyebrow" />
            <T k="pages.joinpay.title" as="h1" className={`mt-6 ${h1}`} />
            <p className="mt-4 max-w-[56ch] break-words text-ink-soft">{fill(lede, { organizer: meetup.organizer })}</p>
          </div>
          <TileCluster />
        </div>
        <div className="mt-8"><GuestSteps code={code} /></div>
        <div className="mt-12"><Share meetup={meetup} name={guest.name || (demo ? meetup.people.find((p) => p !== meetup.payer) ?? "" : "")} code={code} /></div>
      </div>
    </section>
  );
}
