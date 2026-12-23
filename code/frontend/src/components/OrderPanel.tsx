import { useState } from "react";
import { Link } from "react-router-dom";
import { T, useContent } from "../editable";
import { deleteRecord, saveRecord, useCollection, type Row } from "../data";
import { addToCart, clearCart, lineKey, removeFromCart, setQuantity, useCart } from "../lib/cart";
import { decodeChoice, encodeChoice, ordersLocked } from "../lib/drinks";
import { formatPrice } from "../lib/format";
import { saveGuest, setActiveCode, useGuest } from "../lib/mock/guest";
import { fill } from "../lib/text";
import { useChoiceText } from "../lib/useChoiceText";
import { btnOutline, btnPrimary, field, fieldLabel, panel } from "../lib/ui";
import type { MenuItem, Meetup, Order } from "../lib/types";
import Icon from "./Icon";
import QuantityStepper from "./QuantityStepper";

const MAX_CUPS = 20;
const same = (a: string, b: string) => a.trim().toLowerCase() === b.trim().toLowerCase();

/** "Your order": the cups chosen so far, a name, and Send. After sending it is read back, and editable until the organizer locks. */
export default function OrderPanel({ meetup, items }: { meetup: Meetup; items: MenuItem[] }) {
  const { lines, total } = useCart();
  const guest = useGuest(meetup.code);
  const orders = useCollection<Order>("orders", { where: { meetup: meetup.id }, pageSize: 200 });
  const [name, setName] = useState(guest.name);
  const [editing, setEditing] = useState(false);
  const [failed, setFailed] = useState(false);
  const text = useChoiceText();
  const sentTitle = useContent<string>("pages.joinorder.sent.title");
  const sentText = useContent<string>("pages.joinorder.sent.text");
  const removeLabel = useContent<string>("pages.joinorder.panel.remove");
  const locked = ordersLocked(meetup.status);
  const person = name.trim();
  const mine = guest.name ? orders.items.filter((o) => same(o.person, guest.name)) : [];
  const taken = Boolean(person) && !same(person, guest.name) && orders.items.some((o) => same(o.person, person));
  const nameOf = (id: string) => items.find((i) => i.id === id)?.name ?? id;

  const send = async () => {
    if (!person || lines.length === 0 || taken) return;
    setFailed(false);
    // A failed send leaves the draft where it was, so nothing is cleared before this block ends.
    try {
      await Promise.all(mine.map((o) => deleteRecord("orders", o.id)));
      for (const l of lines) {
        const c = decodeChoice(l.variant);
        await saveRecord("orders", { id: "", meetup: meetup.id, person, item: l.id, size: c.size, sugar: c.sugar, ice: c.ice, note: c.note, qty: l.qty, price: l.price, _source: "owner" } as Row);
      }
      if (!meetup.people.includes(person)) await saveRecord("meetups", { ...(meetup as unknown as Row), people: [...meetup.people, person] });
    } catch {
      setFailed(true);
      return;
    }
    saveGuest(meetup.code, { name: person, contact: guest.contact });
    setActiveCode(meetup.code);
    clearCart();
    setEditing(false);
  };
  const change = () => {
    clearCart();
    mine.forEach((o) => addToCart({ id: o.item, name: nameOf(o.item), price: o.price, variant: encodeChoice(o) }, o.qty));
    setEditing(true);
  };

  if (mine.length > 0 && !editing && lines.length === 0) {
    return (
      <aside className={`${panel} p-6`} data-testid="order-sent">
        <p className="flex items-center gap-2 text-xl font-semibold"><Icon name="check" size={20} className="text-accent" />{fill(sentTitle, { name: guest.name })}</p>
        <p className="mt-2 text-sm text-ink-soft">{locked ? <T k="pages.joinorder.locked.banner" /> : fill(sentText, { organizer: meetup.organizer })}</p>
        <ul className="mt-5 divide-y divide-line border-y border-line">
          {mine.map((o) => (
            <li key={o.id} className="flex items-start justify-between gap-3 py-3">
              <span className="min-w-0"><span className="block break-words font-medium">{o.qty > 1 ? `${o.qty} × ` : ""}{nameOf(o.item)}</span><span className="block break-words text-xs text-ink-soft">{text(o)}</span></span>
              <span className="shrink-0 tabular-nums">{formatPrice(o.price * o.qty)}</span>
            </li>
          ))}
        </ul>
        <div className="mt-5 flex flex-wrap gap-3">
          {!locked && <button type="button" onClick={change} className={btnOutline}><T k="pages.joinorder.sent.change" /></button>}
          <Link to={`/join/${meetup.code}/pay`} className={btnPrimary}><T k="pages.joinorder.sent.pay" /></Link>
        </div>
      </aside>
    );
  }
  return (
    <aside className={`${panel} p-6`}>
      <T k="pages.joinorder.panel.title" as="h2" className="text-xl font-semibold" />
      {locked ? <T k="pages.joinorder.locked.none" as="p" className="mt-4 text-ink-soft" /> : (
        <>
          <div className="mt-5">
            <label htmlFor="order-name" className={fieldLabel}><T k="pages.joinorder.panel.name" /></label>
            <input id="order-name" maxLength={30} autoComplete="name" value={name} onChange={(e) => setName(e.target.value)} className={field} />
            {taken && <T k="pages.joinorder.panel.taken" as="p" className="mt-2 text-sm" />}
          </div>
          {lines.length === 0 ? <T k="pages.joinorder.panel.empty" as="p" className="mt-6 text-ink-soft" /> : (
            <ul className="mt-6 divide-y divide-line border-y border-line">
              {lines.map((l) => (
                <li key={lineKey(l)} className="py-3">
                  <div className="flex items-start justify-between gap-3">
                    <span className="min-w-0"><span className="block break-words font-medium">{l.name}</span><span className="block break-words text-xs text-ink-soft">{text(decodeChoice(l.variant))}</span></span>
                    <span className="shrink-0 tabular-nums">{formatPrice(l.price * l.qty)}</span>
                  </div>
                  <div className="mt-2 flex items-center justify-between">
                    <QuantityStepper value={l.qty} max={MAX_CUPS} onChange={(q) => setQuantity(lineKey(l), q)} />
                    <button type="button" aria-label={`${removeLabel}: ${l.name}`} onClick={() => removeFromCart(lineKey(l))} className="inline-flex h-9 w-9 items-center justify-center rounded-full text-ink-soft hover:text-ink"><Icon name="remove" size={16} /></button>
                  </div>
                </li>
              ))}
            </ul>
          )}
          <div className="mt-6 flex items-baseline justify-between gap-4">
            <span className="text-xs font-medium text-ink-soft"><T k="pages.joinorder.panel.total" /></span>
            <span className="text-2xl font-semibold tabular-nums">{formatPrice(total)}</span>
          </div>
          <button type="button" data-testid="send-order" disabled={!person || lines.length === 0 || taken} onClick={send} className={`${btnPrimary} mt-5 w-full`}><Icon name="send" size={16} /><T k="pages.joinorder.panel.send" /></button>
          {(!person || lines.length === 0) && <T k="pages.joinorder.panel.need" as="p" className="mt-3 text-xs text-ink-soft" />}
          {failed && <div role="alert" className="mt-3 text-sm text-danger"><T k="pages.joinorder.panel.failed" /></div>}
        </>
      )}
    </aside>
  );
}
