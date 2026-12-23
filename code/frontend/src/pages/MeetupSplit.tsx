import { Link, useParams } from "react-router-dom";
import { T, useContent } from "../editable";
import { saveRecord, useCollection, useRecord, type Row } from "../data";
import { useRecordMeta } from "../seo";
import { totalOf, totalsByPerson } from "../lib/drinks";
import { fill } from "../lib/text";
import { useProfile } from "../lib/mock/profile";
import type { Extras, SplitMode, SplitResult } from "../lib/split";
import { BANKS, vietQrPayload } from "../lib/vietqr";
import { btnOutline, h1, wrap } from "../lib/ui";
import type { Meetup, Order } from "../lib/types";
import Eyebrow from "../components/Eyebrow";
import Icon from "../components/Icon";
import PaidProgress from "../components/PaidProgress";
import QrCard from "../components/QrCard";
import SplitTool from "../components/SplitTool";

/** After the meetup: the bill split between the people who came, a transfer QR for each, and who has paid. */
export default function MeetupSplit() {
  const { id } = useParams();
  const { item: m } = useRecord<Meetup>("meetups", id);
  const orders = useCollection<Order>("orders", { where: { meetup: id ?? "" }, pageSize: 200 });
  const profile = useProfile();
  const forText = useContent<string>("pages.msplit.forMeetup");
  useRecordMeta(m ? { name: m.title } : null, "pages.msplit.description");
  if (!m) return <section className={`${wrap} py-24`}><T k="pages.msplit.missing" as="h1" className={h1} /></section>;

  const by = totalsByPerson(orders.items);
  const seed = m.people.map((name) => ({ name, ordered: by.find((r) => r.person === name)?.total ?? 0 }));
  const bank = BANKS.find((b) => b.code === profile.bank);
  const save = (patch: Record<string, unknown>) => { void saveRecord("meetups", { ...(m as unknown as Row), ...patch }); };
  // The meetup is settled only when a bill is saved, the shares add up and everyone but the payer is ticked.
  const togglePaid = (name: string, on: boolean, r: SplitResult) => {
    const paid = on ? [...m.paid.filter((p) => p !== name), name] : m.paid.filter((p) => p !== name);
    const everyone = m.bill_total > 0 && r.gap === 0 && r.shares.every((s) => s.name === m.payer || paid.includes(s.name));
    const status = everyone ? "settled" : m.status === "settled" ? "orders-locked" : m.status;
    save({ paid, status });
  };
  const keep = (e: Extras, mode: SplitMode) => save({ bill_total: e.bill, ship: e.ship, discount: e.discount, tip: e.tip, split_mode: mode });

  return (
    <section className="pb-16 pt-10 lg:pb-24">
      <div className={wrap}>
        <div className="flex flex-col gap-6 sm:flex-row sm:items-end sm:justify-between">
          <div className="min-w-0">
            <Eyebrow k="pages.msplit.eyebrow" />
            <T k="pages.msplit.title" as="h1" className={`mt-6 ${h1}`} />
            <p className="mt-4 max-w-[56ch] break-words text-ink-soft">{fill(forText, { title: m.title, payer: m.payer })}</p>
          </div>
          <Link to={`/meetups/${m.id}`} className={btnOutline}><Icon name="back" size={16} /><T k="pages.msplit.back" /></Link>
        </div>
        <div className="mt-12">
          {orders.loading ? <div className="min-h-[28rem]" /> : (
            <SplitTool key={m.id} seed={seed} payer={m.payer} mode={m.split_mode}
              extras={{ bill: m.bill_total || totalOf(orders.items), ship: m.ship, discount: m.discount, tip: m.tip }}
              paid={m.paid} onPaid={togglePaid} onExtras={keep}
              summary={(r) => <PaidProgress result={r} paid={m.paid} payer={m.payer} />}
              aside={(s) => (
                <QrCard name={s?.name ?? ""} amount={s?.amount ?? 0}
                  nothing={Boolean(s) && (s?.name === m.payer || m.paid.includes(s?.name ?? "") || s?.amount === 0)}
                  payload={bank && profile.account && s ? vietQrPayload({ bin: bank.bin, account: profile.account, amount: s.amount, note: m.title }) : null} />
              )} />
          )}
        </div>
      </div>
    </section>
  );
}
