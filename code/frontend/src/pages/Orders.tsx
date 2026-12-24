import { useState } from "react";
import { Link, useParams } from "react-router-dom";
import { T, useContent } from "../editable";
import { useRecordMeta } from "../seo";
import { ordersLocked } from "../lib/drinks";
import { formatPrice } from "../lib/format";
import { lockOrders, useOrderTotals } from "../lib/organizer-drink-totals-and-lock-orders";
import { fill } from "../lib/text";
import { btnOutline, btnPrimary, btnSoft, chip, chipOn, h1, panel, wrap } from "../lib/ui";
import Eyebrow from "../components/Eyebrow";
import Icon from "../components/Icon";
import OrderSheet from "../components/OrderSheet";

/** The organizer's view of the drinks: totals by person and by drink, and the button that locks them. */
export default function Orders() {
  const { id } = useParams();
  const { totals, loading, reload } = useOrderTotals(id);
  const [view, setView] = useState<"person" | "item">("person");
  const [asking, setAsking] = useState(false);
  const [saving, setSaving] = useState(false);
  const [failed, setFailed] = useState(false);
  const views = useContent<Record<"person" | "item", string>>("pages.orders.views");
  const tab = useContent<string>("pages.orders.tab");
  useRecordMeta(totals ? { name: fill(tab, { title: totals.title }) } : null, "pages.orders.description");
  if (!totals && loading) return <section className={`${wrap} py-24`} aria-busy="true" />;
  if (!totals || !id) return <section className={`${wrap} py-24`}><T k="pages.orders.missing" as="h1" className={h1} /></section>;

  const locked = ordersLocked(totals.status);
  const open = totals.status === "scheduled";
  // The banner follows the status the server answers, so a failed request leaves the question open to retry.
  const lock = async () => {
    setSaving(true);
    setFailed(false);
    try {
      await lockOrders(id);
      reload();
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
            <h1 className={`mt-6 break-words ${h1}`}>{totals.title}</h1>
            <T k="pages.orders.lede" as="p" className="mt-4 max-w-[56ch] text-ink-soft" />
          </div>
          <dl className="flex gap-10">
            <div><dt className="text-xs text-ink-soft"><T k="pages.orders.cups" /></dt><dd data-count="" className="mt-1 text-4xl font-semibold tabular-nums">{totals.cups}</dd></div>
            <div><dt className="text-xs text-ink-soft"><T k="pages.orders.total" /></dt><dd className="mt-1 text-4xl font-semibold tabular-nums">{formatPrice(totals.total)}</dd></div>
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
          {locked && <Link to={`/meetups/${id}/split`} className={btnOutline}><T k="pages.orders.lock.next" /></Link>}
          {totals.status === "polling" && <Link to={`/meetups/${id}`} className={btnOutline}><T k="pages.orders.lock.toMeetup" /></Link>}
        </div>

        <div role="group" className="mb-6 mt-10 flex gap-2">
          {(["person", "item"] as const).map((v) => (
            <button key={v} type="button" aria-pressed={view === v} data-testid={`view-${v}`} onClick={() => setView(v)} className={`${chip} ${view === v ? chipOn : ""}`}>{views[v]}</button>
          ))}
        </div>
        <OrderSheet totals={totals} view={view} />
      </div>
    </section>
  );
}
