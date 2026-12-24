import { useEffect, useRef, useState } from "react";
import { Link, useParams } from "react-router-dom";
import { T, useContent } from "../editable";
import { useRecordMeta } from "../seo";
import { fill } from "../lib/text";
import { saveSplit, setPaid, useSplit, type SplitView } from "../lib/split-the-bill-qr-transfer-and-mark-paid";
import type { Extras, SplitMode, SplitResult } from "../lib/split";
import { btnOutline, h1, wrap } from "../lib/ui";
import Eyebrow from "../components/Eyebrow";
import Icon from "../components/Icon";
import PaidProgress from "../components/PaidProgress";
import QrCard from "../components/QrCard";
import SplitTool from "../components/SplitTool";

/** How long the page waits after a keystroke before it sends the panel. */
const SAVE_DELAY = 400;

const missing = (
  <section className={`${wrap} py-24`}><T k="pages.msplit.missing" as="h1" className={h1} /></section>
);

/** The server's figures in the shape the tool draws. */
const figuresOf = (v: SplitView): SplitResult => ({
  shares: v.shares.map((s) => ({ name: s.name, amount: s.share })),
  payable: v.to_pay,
  assigned: v.shares_total,
  gap: v.gap,
});

/** After the meetup: the bill split between the people who came, a transfer QR for each, and who has paid. */
function Split({ first }: { first: SplitView }) {
  const [view, setView] = useState(first);
  // Typed since the last answer: the browser's own figures stand in until the server's arrive.
  const [stale, setStale] = useState(false);
  const [ticks, setTicks] = useState<Record<string, boolean>>({});
  const [notice, setNotice] = useState<"" | "saveFailed" | "tickFailed">("");
  const newest = useRef(0);
  const timer = useRef<number | undefined>(undefined);
  const forText = useContent<string>("pages.msplit.forMeetup");
  const saveFailed = useContent<string>("pages.msplit.saveFailed");
  const tickFailed = useContent<string>("pages.msplit.tickFailed");
  useEffect(() => {
    return () => window.clearTimeout(timer.current);
  }, []);

  const payer = view.shares.find((s) => s.is_payer)?.name ?? view.payer;
  const paid = view.shares.filter((s) => s.is_paid).map((s) => s.name).filter((n) => ticks[n] !== false);
  Object.keys(ticks).forEach((n) => { if (ticks[n] && !paid.includes(n)) paid.push(n); });

  const keep = (e: Extras, mode: SplitMode, custom: { name: string; amount: number }[]) => {
    setStale(true);
    setNotice("");
    window.clearTimeout(timer.current);
    const mine = (newest.current += 1);
    timer.current = window.setTimeout(() => {
      saveSplit(view.meetup, {
        bill_total: e.bill, ship: e.ship, discount: e.discount, tip: e.tip, split_mode: mode,
        custom_shares: custom.filter((c) => c.amount > 0),
      }).then(
        (v) => {
          if (mine !== newest.current || !v) return;
          setView(v);
          setStale(false);
        },
        () => {
          if (mine !== newest.current) return;
          setStale(false);
          setNotice("saveFailed");
        },
      );
    }, SAVE_DELAY);
  };

  const togglePaid = (name: string, on: boolean) => {
    setNotice("");
    setTicks((t) => ({ ...t, [name]: on }));
    const clear = () => setTicks((t) => Object.fromEntries(Object.entries(t).filter(([n]) => n !== name)));
    setPaid(view.meetup, name, on).then(
      (v) => {
        if (!v) return;
        setView(v);
        clear();
      },
      () => {
        clear();
        setNotice("tickFailed");
      },
    );
  };

  return (
    <section className="pb-16 pt-10 lg:pb-24">
      <div className={wrap}>
        <div className="flex flex-col gap-6 sm:flex-row sm:items-end sm:justify-between">
          <div className="min-w-0">
            <Eyebrow k="pages.msplit.eyebrow" />
            <T k="pages.msplit.title" as="h1" className={`mt-6 ${h1}`} />
            <p className="mt-4 max-w-[56ch] break-words text-ink-soft">{fill(forText, { title: view.title, payer: view.payer })}</p>
          </div>
          <Link to={`/meetups/${view.meetup}`} className={btnOutline}><Icon name="back" size={16} /><T k="pages.msplit.back" /></Link>
        </div>
        {notice && <p role="alert" className="mt-6 text-sm text-danger">{notice === "saveFailed" ? saveFailed : tickFailed}</p>}
        <div className="mt-12">
          <SplitTool key={view.meetup} seed={view.shares.map((s) => ({ name: s.name, ordered: s.ordered_amount, custom: s.custom_share }))} payer={payer} mode={view.split_mode}
            extras={{ bill: view.is_bill_saved ? view.bill_total : view.order_sum, ship: view.ship, discount: view.discount, tip: view.tip }}
            figures={stale ? undefined : figuresOf(view)} paid={paid} onPaid={togglePaid} onExtras={keep}
            summary={(r) => <PaidProgress result={r} paid={paid} payer={payer} />}
            aside={(s) => {
              const row = view.shares.find((x) => x.name === s?.name);
              return (
                <QrCard name={s?.name ?? ""} amount={s?.amount ?? 0}
                  nothing={Boolean(s) && (Boolean(row?.is_payer) || paid.includes(s?.name ?? "") || s?.amount === 0)}
                  payload={row?.qr_state === "READY" ? row.qr_payload : null} />
              );
            }} />
        </div>
      </div>
    </section>
  );
}

export default function MeetupSplit() {
  const { id } = useParams();
  const { view, loading } = useSplit(id);
  useRecordMeta(view ? { name: view.title } : null, "pages.msplit.description");
  if (loading) return <section className="min-h-[60vh]" />;
  if (!view) return missing;
  return <Split key={view.meetup} first={view} />;
}
