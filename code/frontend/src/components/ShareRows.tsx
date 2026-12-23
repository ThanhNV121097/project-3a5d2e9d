import { useContent } from "../editable";
import { formatPrice } from "../lib/format";
import { parseMoney, type SplitMode, type SplitPerson } from "../lib/split";
import { field } from "../lib/ui";
import Icon from "./Icon";
import Initial from "./Initial";

interface Props {
  people: SplitPerson[];
  amounts: number[];
  mode: SplitMode;
  editable: boolean;
  paid?: string[];
  selected: number;
  onSelect: (i: number) => void;
  onPerson: (i: number, patch: Partial<SplitPerson>) => void;
  onRemove: (i: number) => void;
  onPaid?: (name: string, paid: boolean) => void;
}

const small = `${field} !h-9 !px-3 text-sm`;

function Name({ p, i, editable, onPerson }: { p: SplitPerson; i: number; editable: boolean; onPerson: Props["onPerson"] }) {
  const label = useContent<string>("split.name");
  if (!editable) return <span className="min-w-0 flex-1 basis-24 break-words font-medium">{p.name}</span>;
  return <input aria-label={label} maxLength={40} value={p.name} onChange={(e) => onPerson(i, { name: e.target.value })} className={`${small} min-w-0 flex-1 basis-24 !w-auto`} />;
}

function Amount({ p, i, a, mode, onPerson }: { p: SplitPerson; i: number; a: number; mode: SplitMode; onPerson: Props["onPerson"] }) {
  const label = useContent<string>("split.amount");
  if (mode === "custom") {
    return <input aria-label={label} inputMode="numeric" maxLength={12} value={p.custom ? String(p.custom) : ""} placeholder="0"
      onChange={(e) => onPerson(i, { custom: parseMoney(e.target.value) })} className={`${small} !w-32 text-right tabular-nums`} />;
  }
  return <span className="min-w-24 shrink-0 text-right text-lg font-semibold tabular-nums">{formatPrice(a)}</span>;
}

export default function ShareRows(props: Props) {
  const { people, amounts, mode, editable, paid, selected, onSelect, onPerson, onRemove, onPaid } = props;
  const orderedLabel = useContent<string>("split.ordered");
  const removeLabel = useContent<string>("split.remove");
  const paidLabel = useContent<string>("split.paid");
  return (
    <ul className="divide-y divide-line">
      {people.map((p, i) => (
        <li key={i} data-testid={`share-${i}`} aria-current={selected === i || undefined}
          className={`flex flex-wrap items-center gap-x-3 gap-y-2 py-3 ${selected === i ? "bg-wash" : ""} -mx-3 rounded-sm px-3`} onClick={() => onSelect(i)}>
          <Initial name={p.name || "?"} />
          <Name p={p} i={i} editable={editable} onPerson={onPerson} />
          {editable && mode === "orders" && (
            <input aria-label={orderedLabel} inputMode="numeric" maxLength={12} value={p.ordered ? String(p.ordered) : ""} placeholder="0"
              onChange={(e) => onPerson(i, { ordered: parseMoney(e.target.value) })} className={`${small} !w-28 text-right tabular-nums max-sm:order-last max-sm:!w-full`} />
          )}
          {!editable && mode === "orders" && p.ordered > 0 && <span className="hidden text-xs tabular-nums text-ink-soft sm:block">{formatPrice(p.ordered)}</span>}
          <Amount p={p} i={i} a={amounts[i] ?? 0} mode={mode} onPerson={onPerson} />
          {onPaid && (
            <button type="button" aria-pressed={paid?.includes(p.name) ?? false} aria-label={`${paidLabel}: ${p.name}`} data-testid={`paid-${i}`}
              onClick={(e) => { e.stopPropagation(); onPaid(p.name, !paid?.includes(p.name)); }}
              className={`inline-flex h-9 w-9 shrink-0 items-center justify-center rounded-full border ${paid?.includes(p.name) ? "border-accent bg-accent text-accent-ink" : "border-field text-ink-soft"}`}>
              <Icon name="check" size={16} />
            </button>
          )}
          {editable && (
            <button type="button" aria-label={`${removeLabel}: ${p.name}`} onClick={(e) => { e.stopPropagation(); onRemove(i); }}
              className="inline-flex h-9 w-9 shrink-0 items-center justify-center rounded-full text-ink-soft hover:text-ink">
              <Icon name="close" size={16} />
            </button>
          )}
        </li>
      ))}
    </ul>
  );
}
