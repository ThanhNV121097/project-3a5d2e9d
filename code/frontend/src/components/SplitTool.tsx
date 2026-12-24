import { useMemo, useState, type ReactNode } from "react";
import { T, useContent } from "../editable";
import { formatPrice } from "../lib/format";
import { fill } from "../lib/text";
import { computeSplit, type Extras, type SplitMode, type SplitPerson, type SplitResult } from "../lib/split";
import { btnSoft, btnSmall, chip, chipOn, fieldLabel, panel } from "../lib/ui";
import Icon from "./Icon";
import MoneyInput from "./MoneyInput";
import ShareRows from "./ShareRows";

export interface SplitProps {
  seed: { name: string; ordered: number; custom?: number }[];
  payer: string;
  extras?: Partial<Extras>;
  mode?: SplitMode;
  /** The free tool lets people be added, renamed and removed; a meetup's group is fixed. */
  editable?: boolean;
  paid?: string[];
  onPaid?: (name: string, paid: boolean) => void;
  /** Every change of a money field, the mode or a typed amount, with the amounts typed per person. */
  onExtras?: (e: Extras, mode: SplitMode, custom: { name: string; amount: number }[]) => void;
  /** The figures the server answered; they stand in for the browser's own while they are not behind what was typed. */
  figures?: SplitResult;
  /** What sits beside the shares: the transfer QR of whoever is selected. */
  aside?: (share: { name: string; amount: number } | undefined) => ReactNode;
  /** What sits under the total: how much has been collected so far. */
  summary?: (result: SplitResult) => ReactNode;
  /** The page's heading, set in the left column so the results can start at the top of the page. */
  head?: ReactNode;
}

const MODES: SplitMode[] = ["orders", "equal", "custom"];

/** One tool for both the free splitter and a meetup's bill: the money in on the left, what each person owes on the right. */
export default function SplitTool({ seed, payer, extras, mode: startMode = "orders", editable = false, paid, onPaid, onExtras, figures, aside, summary, head }: SplitProps) {
  const [people, setPeople] = useState<SplitPerson[]>(() => seed.map((s) => ({ custom: 0, ...s })));
  const [e, setE] = useState<Extras>({ bill: extras?.bill ?? 0, ship: extras?.ship ?? 0, discount: extras?.discount ?? 0, tip: extras?.tip ?? 0 });
  const [mode, setMode] = useState<SplitMode>(startMode);
  const [selected, setSelected] = useState(0);
  const preview = useMemo(() => computeSplit(people, e, mode, { payer }), [people, e, mode, payer]);
  const result = figures ?? preview;
  const gapText = useContent<string>("split.gap");
  const modeLabels = useContent<Record<SplitMode, string>>("split.modes");
  const modeHints = useContent<Record<SplitMode, string>>("split.hints");
  const addLabel = useContent<string>("split.add");

  const typed = (ps: SplitPerson[]) => ps.map((p) => ({ name: p.name, amount: p.custom }));
  const change = (patch: Partial<Extras>) => { const next = { ...e, ...patch }; setE(next); onExtras?.(next, mode, typed(people)); };
  const pick = (m: SplitMode) => { setMode(m); onExtras?.(e, m, typed(people)); };
  const edit = (i: number, patch: Partial<SplitPerson>) => {
    const next = people.map((p, at) => (at === i ? { ...p, ...patch } : p));
    setPeople(next);
    if (patch.custom !== undefined) onExtras?.(e, mode, typed(next));
  };
  const remove = (i: number) => { setPeople((ps) => ps.filter((_, at) => at !== i)); setSelected(0); };
  const add = () => setPeople((ps) => [...ps, { name: "", ordered: 0, custom: 0 }]);
  const share = result.shares[selected];

  return (
    <div className="grid grid-cols-[minmax(0,1fr)] gap-6 lg:grid-cols-[minmax(0,400px)_minmax(0,1fr)]">
      <div className="flex min-w-0 flex-col gap-10">
      {head}
      <div className={`${panel} p-6`}>
        <div className="grid grid-cols-[repeat(2,minmax(0,1fr))] gap-x-4 gap-y-5">
          <MoneyInput id="bill-total" k="split.bill" value={e.bill} onChange={(n) => change({ bill: n })} />
          <MoneyInput id="bill-ship" k="split.ship" value={e.ship} onChange={(n) => change({ ship: n })} />
          <MoneyInput id="bill-discount" k="split.discount" value={e.discount} onChange={(n) => change({ discount: n })} />
          <MoneyInput id="bill-tip" k="split.tip" value={e.tip} onChange={(n) => change({ tip: n })} />
        </div>
        <p className={`${fieldLabel} mt-8`}><T k="split.how" /></p>
        <div role="radiogroup" aria-label={modeLabels.orders} className="flex flex-wrap gap-2">
          {MODES.map((m) => (
            <button key={m} type="button" role="radio" aria-checked={mode === m} data-testid={`mode-${m}`} onClick={() => pick(m)}
              className={`${chip} ${mode === m ? chipOn : ""}`}>{modeLabels[m]}</button>
          ))}
        </div>
        <p className="mt-3 text-sm text-ink-soft">{modeHints[mode]}</p>
      </div>
      </div>

      <div className="flex flex-col gap-6">
        <div className={`${panel} p-6`}>
          <ShareRows people={people} amounts={result.shares.map((s) => s.amount)} mode={mode} editable={editable} paid={paid} selected={selected}
            onSelect={setSelected} onPerson={edit} onRemove={remove} onPaid={onPaid} />
          {editable && (
            <button type="button" onClick={add} className={`${btnSoft} ${btnSmall} mt-4`}><Icon name="plus" size={16} /> {addLabel}</button>
          )}
          <div className="mt-6 flex items-baseline justify-between gap-4 border-t border-line pt-5">
            <span className="text-xs font-medium text-ink-soft"><T k="split.total" /></span>
            <span data-testid="share-total" className="text-3xl font-semibold tabular-nums">{formatPrice(result.assigned)}</span>
          </div>
          {summary?.(result)}
          {result.gap !== 0 && <p role="status" className="mt-2 text-right text-sm">{fill(gapText, { n: formatPrice(Math.abs(result.gap)), side: result.gap > 0 ? "short" : "over" })}</p>}
        </div>
        {aside?.(share)}
      </div>
    </div>
  );
}
