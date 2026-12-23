import { useContent } from "../editable";
import { formatPrice } from "../lib/format";
import { parseMoney } from "../lib/split";
import { field, fieldLabel } from "../lib/ui";

/** An amount in dong: digits typed, the formatted figure echoed under it, right-aligned so digits line up. */
export default function MoneyInput({ id, k, value, onChange }: { id: string; k: string; value: number; onChange: (n: number) => void }) {
  const label = useContent<string>(k);
  return (
    <div>
      <label htmlFor={id} className={fieldLabel}>{label}</label>
      <input id={id} inputMode="numeric" autoComplete="off" maxLength={12} placeholder="0"
        value={value ? String(value) : ""} onChange={(e) => onChange(parseMoney(e.target.value))}
        className={`${field} text-right tabular-nums`} />
      <p className="mt-1 text-right text-xs tabular-nums text-ink-soft">{formatPrice(value)}</p>
    </div>
  );
}
