import { useParams } from "react-router-dom";
import { T, useContent } from "../editable";
import { useCollection } from "../data";
import { useRecordMeta } from "../seo";
import { totalOf, totalsByPerson } from "../lib/drinks";
import { formatPrice } from "../lib/format";
import { useProfile } from "../lib/mock/profile";
import { computeSplit } from "../lib/split";
import { fill } from "../lib/text";
import { useChoiceText } from "../lib/useChoiceText";
import { useJoin } from "../lib/useJoin";
import { BANKS, vietQrPayload } from "../lib/vietqr";
import { h1, panel, wrap } from "../lib/ui";
import type { MenuItem, Order } from "../lib/types";
import Eyebrow from "../components/Eyebrow";
import GuestSteps from "../components/GuestSteps";
import Icon from "../components/Icon";
import QrCard from "../components/QrCard";
import WhoAmI from "../components/WhoAmI";

/** A guest's share of the bill: one large amount, who it goes to, the QR to scan, and whether it has been ticked off. */
export default function JoinPay() {
  const { code } = useParams();
  const { meetup, guest, loading } = useJoin(code);
  const orders = useCollection<Order>("orders", { where: { meetup: meetup?.id ?? "-" }, pageSize: 200 });
  const items = useCollection<MenuItem>("menu_items", { pageSize: 100 });
  const profile = useProfile();
  const text = useChoiceText();
  const ledeText = useContent<string>("pages.joinpay.lede");
  const toText = useContent<string>("pages.joinpay.to");
  const waitingText = useContent<string>("pages.joinpay.waiting");
  useRecordMeta(meetup ? { name: meetup.title } : null, "pages.joinpay.description");
  if (loading) return <section className="min-h-[60vh]" />;
  if (!meetup || !code) return <section className={`${wrap} py-24`}><T k="pages.joinpay.missing" as="h1" className={h1} /></section>;

  const me = meetup.people.find((p) => p === guest.name) ?? "";
  const by = totalsByPerson(orders.items);
  const seed = meetup.people.map((name) => ({ name, ordered: by.find((r) => r.person === name)?.total ?? 0 }));
  const entered = meetup.bill_total > 0;
  const result = computeSplit(seed, { bill: entered ? meetup.bill_total : totalOf(orders.items), ship: meetup.ship, discount: meetup.discount, tip: meetup.tip }, meetup.split_mode, { payer: meetup.payer });
  const share = result.shares.find((s) => s.name === me)?.amount ?? 0;
  const paid = me === meetup.payer || meetup.paid.includes(me);
  const bank = BANKS.find((b) => b.code === profile.bank);
  const payload = bank && profile.account && share > 0 && !paid ? vietQrPayload({ bin: bank.bin, account: profile.account, amount: share, note: meetup.title }) : null;
  const mine = orders.items.filter((o) => o.person === me);
  const nameOf = (id: string) => items.items.find((i) => i.id === id)?.name ?? id;

  return (
    <section className="pb-16 pt-10 lg:pb-24">
      <div className={`${wrap} max-w-5xl`}>
        <Eyebrow k="pages.joinpay.eyebrow" />
        <T k="pages.joinpay.title" as="h1" className={`mt-6 ${h1}`} />
        <p className="mt-4 max-w-[56ch] break-words text-ink-soft">{fill(ledeText, { organizer: meetup.organizer })}</p>
        <div className="mt-8"><GuestSteps code={code} /></div>
        <div className="mt-12">
          {!me ? <WhoAmI code={code} people={meetup.people} k="pages.joinpay" /> : (
            <div className="grid items-start gap-8 lg:grid-cols-[minmax(0,1fr)_360px]">
              <div className={`${panel} p-6 sm:p-8`} data-testid="my-share">
                <p className="text-xs font-medium text-ink-soft">{me}</p>
                <p className="mt-3 text-6xl font-semibold leading-none tabular-nums">{formatPrice(share)}</p>
                <p className="mt-4 break-words text-ink-soft">{fill(toText, { payer: meetup.payer, title: meetup.title })}</p>
                <p className={`mt-6 inline-flex items-center gap-2 rounded-full border px-4 py-2 text-sm font-medium ${paid ? "border-accent text-accent" : "border-field"}`}>
                  <Icon name={paid ? "check" : "hours"} size={16} />{paid ? <T k="pages.joinpay.paid" /> : fill(waitingText, { payer: meetup.payer })}
                </p>
                {!entered && <T k="pages.joinpay.estimate" as="p" className="mt-4 text-xs text-ink-soft" />}
                {me === meetup.payer && <T k="pages.joinpay.youPaid" as="p" className="mt-4 text-sm" />}
                {mine.length > 0 && (
                  <>
                    <p className="mt-8 text-xs font-medium text-ink-soft"><T k="pages.joinpay.drinks" /></p>
                    <ul className="mt-3 divide-y divide-line border-y border-line">
                      {mine.map((o) => (
                        <li key={o.id} className="flex items-start justify-between gap-3 py-3">
                          <span className="min-w-0"><span className="block break-words font-medium">{nameOf(o.item)}</span><span className="block break-words text-xs text-ink-soft">{text(o)}</span></span>
                          <span className="shrink-0 tabular-nums">{formatPrice(o.price * o.qty)}</span>
                        </li>
                      ))}
                    </ul>
                  </>
                )}
              </div>
              <QrCard payload={payload} name={me} amount={share} testId="my-qr" />
            </div>
          )}
        </div>
      </div>
    </section>
  );
}
