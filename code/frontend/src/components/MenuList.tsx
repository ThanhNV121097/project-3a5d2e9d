import { useState } from "react";
import { addToCart } from "../lib/cart";
import { encodeChoice, unitPrice, type Choice } from "../lib/drinks";
import { formatPrice } from "../lib/format";
import type { MenuItem } from "../lib/types";
import DrinkOptions from "./DrinkOptions";
import Icon from "./Icon";

/** The venue's menu as ruled rows. Picking one opens its options right under it; adding puts it in the order. */
export default function MenuList({ items, disabled }: { items: MenuItem[]; disabled: boolean }) {
  const [open, setOpen] = useState<string | null>(null);
  const kinds = [...new Set(items.map((i) => i.kind))];
  const add = (item: MenuItem, c: Choice) => {
    addToCart({ id: item.id, name: item.name, price: unitPrice(item, c.size), variant: encodeChoice(c) });
    setOpen(null);
  };
  return (
    <div className="flex flex-col gap-10">
      {kinds.map((k) => (
        <div key={k}>
          <h2 className="text-xs font-medium capitalize text-ink">{k}</h2>
          <span aria-hidden="true" className="mt-2 block h-[2px] w-[18px] bg-accent" />
          <ul className="mt-4 divide-y divide-line border-y border-line">
            {items.filter((i) => i.kind === k).map((i) => (
              <li key={i.id} data-record={`menu_items:${i.id}`} className="py-4">
                <button type="button" disabled={disabled} aria-expanded={open === i.id} data-testid={`pick-${i.id}`} onClick={() => setOpen(open === i.id ? null : i.id)}
                  className="flex w-full items-start justify-between gap-4 text-left disabled:cursor-not-allowed disabled:opacity-60">
                  <span className="min-w-0"><span className="block break-words font-semibold">{i.name}</span><span className="block break-words text-ink-soft">{i.note}</span></span>
                  <span className="flex shrink-0 items-center gap-3"><span className="tabular-nums">{formatPrice(i.price)}</span><Icon name={open === i.id ? "minus" : "plus"} size={18} className="text-accent" /></span>
                </button>
                {open === i.id && <DrinkOptions item={i} onAdd={(c) => add(i, c)} onClose={() => setOpen(null)} />}
              </li>
            ))}
          </ul>
        </div>
      ))}
    </div>
  );
}
