import { useState } from "react";
import { Link, useParams } from "react-router-dom";
import { T, useContent } from "../editable";
import { saveRecord, useCollection, useRecord, type Row } from "../data";
import { useRecordMeta } from "../seo";
import { cupsOf, ordersLocked, totalOf } from "../lib/drinks";
import { formatPrice } from "../lib/format";
import { fill } from "../lib/text";
import { btnOutline, btnPrimary, btnSoft, chip, chipOn, h1, panel, wrap } from "../lib/ui";
import type { Meetup, MenuItem, Order } from "../lib/types";
import Eyebrow from "../components/Eyebrow";
import Icon from "../components/Icon";
import OrderSheet from "../components/OrderSheet";

/** The organizer's view of the drinks: totals by person and by drink, and the button that locks them. */
export default function Orders() {
  const { id } = useParams();
  const { item: m, loading } = useRecord<Meetup>("meetups", id);
  const orders = useCollection<Order>("orders", { where: { meetup: id ?? "" }, pageSize: 200 });
  const items = useCollection<MenuItem>("menu_items", { pageSize: 100 });
  const [view, setView] = useState<"person" | "item">("person");
  const [asking, setAsking] = useState(false);
  const [saving, setSaving] = useState(false);
  const [failed, setFailed] = useState(false);
  const views = useContent<Record<"person" | "item", string>>("pages.orders.views");
  const tab = useContent<string>("pages.orders.tab");
  useRecordMeta(m ? { name: fill(tab, { title: m.title }) } : null, "pages.orders.description");
  if (!m && loading) return <section className={`${wrap} py-24`} aria-busy="true" />;
  if (!m) return <section className={`${wrap} py-24`}><T k="pages.orders.missing" as="h1" className={h1} /></section>;

  const locked = ordersLocked(m.status);
  const open = m.status === "scheduled";
  const waiting = m.people.filter((p) => !orders.items.some((o) => o.person === p));
  // The banner follows the saved status, so a failed request leaves the question open to retry.
  const lock = async () => {
    setSaving(true);
    setFailed(false);
    try {
      await saveRecord("meetups", { ...(m as unknown as Row), status: "orders-locked" });
      setAsking(false);
    } catch {
      setFailed(true);
    } finally {
      setSaving(false);
    }
  };
  const close = () => { setAsking(false); setFailed(false); };
  return (
    <section className="pb-16 pt-10 lg:pb-24">
      <div className={wrap}>
        <div className="flex flex-col gap-6 lg:flex-row lg:items-end lg:justify-between">
          <div className="min-w-0">
            <Eyebrow k="pages.orders.eyebrow" />
            <h1 className={`mt-6 break-words ${h1}`}>{m.title}</h1>
            <T k="pages.orders.lede" as="p" className="mt-4 max-w-[56ch] text-ink-soft" />
          </div>
          <dl className="flex gap-10">
            <div><dt className="text-xs text-ink-soft"><T k="pages.orders.cups" /></dt><dd data-count="" className="mt-1 text-4xl font-semibold tabular-nums">{cupsOf(orders.items)}</dd></div>
            <div><dt className="text-xs text-ink-soft"><T k="pages.orders.total" /></dt><dd className="mt-1 text-4xl font-semibold tabular-nums">{formatPrice(totalOf(orders.items))}</dd></div>
          </dl>
        </div>

        <div className={`${panel} mt-10 flex flex-col gap-4 p-5 sm:flex-row sm:items-center sm:justify-between`}>
          {locked ? (
            <p data-testid="orders-locked-banner" role="status" className="flex items-center gap-3"><Icon name="lock" size={18} className="text-accent" /><T k="pages.orders.lock.banner" /></p>
          ) : open ? (
            <p className="flex items-center gap-3"><Icon name="info" size={18} className="text-accent" /><T k="pages.orders.lock.open" /></p>
          ) : (
            <p className="flex items-center gap-3"><Icon name="info" size={18} className="text-accent" /><T k="pages.orders.lock.needTime" /></p>
          )}
          {open && !asking && <button type="button" data-testid="lock-orders" onClick={() => { setFailed(false); setAsking(true); }} className={btnPrimary}><Icon name="lock" size={16} /><T k="pages.orders.lock.button" /></button>}
          {open && asking && (
            <div className="flex flex-col gap-3 sm:items-end">
              <p className="max-w-[40ch] text-sm text-ink-soft sm:text-right"><span className="font-semibold text-ink"><T k="pages.orders.lock.ask" /></span> <T k="pages.orders.lock.text" /></p>
              {failed && <p role="alert" className="max-w-[40ch] text-sm text-danger sm:text-right"><T k="pages.orders.lock.failed" /></p>}
              <div className="flex flex-wrap gap-3">
                <button type="button" data-testid="confirm-lock" disabled={saving} onClick={() => void lock()} className={btnPrimary}><T k="pages.orders.lock.confirm" /></button>
                <button type="button" onClick={close} className={btnSoft}><T k="pages.orders.lock.cancel" /></button>
              </div>
            </div>
          )}
          {locked && <Link to={`/meetups/${m.id}/split`} className={btnOutline}><T k="pages.orders.lock.next" /></Link>}
          {m.status === "polling" && <Link to={`/meetups/${m.id}`} className={btnOutline}><T k="pages.orders.lock.toMeetup" /></Link>}
        </div>

        <div role="group" className="mb-6 mt-10 flex gap-2">
          {(["person", "item"] as const).map((v) => (
            <button key={v} type="button" aria-pressed={view === v} data-testid={`view-${v}`} onClick={() => setView(v)} className={`${chip} ${view === v ? chipOn : ""}`}>{views[v]}</button>
          ))}
        </div>
        <OrderSheet orders={orders.items} items={items.items} view={view} waiting={waiting} />
      </div>
    </section>
  );
}
