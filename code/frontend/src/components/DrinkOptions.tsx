import { useState } from "react";
import { T, useContent } from "../editable";
import { ICE, SIZES, SUGAR, unitPrice, type Choice } from "../lib/drinks";
import { formatPrice } from "../lib/format";
import { btnPrimary, btnSoft, btnSmall, chip, chipOn, field, fieldLabel } from "../lib/ui";
import type { MenuItem } from "../lib/types";
import Icon from "./Icon";

function Group({ k, children }: { k: string; children: React.ReactNode }) {
  return (
    <div>
      <p className={fieldLabel}><T k={k} /></p>
      <div className="flex flex-wrap gap-2">{children}</div>
    </div>
  );
}

/** Size, sugar, ice and a note for one drink, then add it. Opens under the row that was picked. */
export default function DrinkOptions({ item, onAdd, onClose }: { item: MenuItem; onAdd: (c: Choice) => void; onClose: () => void }) {
  const [c, setC] = useState<Choice>({ size: "M", sugar: 50, ice: "regular", note: "" });
  const ice = useContent<Record<string, string>>("order.ice");
  const set = (patch: Partial<Choice>) => setC((x) => ({ ...x, ...patch }));
  const on = (v: boolean) => (v ? chipOn : "");
  return (
    <div className="mt-3 flex flex-col gap-5 rounded border border-line bg-ground p-5" data-testid="drink-options">
      {item.size_up > 0 && (
        <Group k="pages.joinorder.options.size">
          {SIZES.map((s) => <button key={s} type="button" aria-pressed={c.size === s} onClick={() => set({ size: s })} className={`${chip} ${on(c.size === s)}`}>{s}{s === "L" ? ` +${formatPrice(item.size_up)}` : ""}</button>)}
        </Group>
      )}
      <Group k="pages.joinorder.options.sugar">
        {SUGAR.map((s) => <button key={s} type="button" aria-pressed={c.sugar === s} onClick={() => set({ sugar: s })} className={`${chip} ${on(c.sugar === s)}`}>{s}%</button>)}
      </Group>
      <Group k="pages.joinorder.options.ice">
        {ICE.map((i) => <button key={i} type="button" aria-pressed={c.ice === i} onClick={() => set({ ice: i })} className={`${chip} ${on(c.ice === i)}`}>{ice[i]}</button>)}
      </Group>
      <div>
        <label htmlFor="drink-note" className={fieldLabel}><T k="pages.joinorder.options.note" /></label>
        <input id="drink-note" maxLength={120} value={c.note} onChange={(e) => set({ note: e.target.value })} className={field} />
      </div>
      <div className="flex flex-wrap items-center justify-between gap-4">
        <p className="text-xl font-semibold tabular-nums">{formatPrice(unitPrice(item, c.size))}</p>
        <div className="flex gap-3">
          <button type="button" onClick={onClose} className={`${btnSoft} ${btnSmall}`}><T k="pages.joinorder.options.close" /></button>
          <button type="button" data-testid="add-to-order" onClick={() => onAdd(c)} className={btnPrimary}><Icon name="plus" size={16} /><T k="pages.joinorder.options.add" /></button>
        </div>
      </div>
    </div>
  );
}
