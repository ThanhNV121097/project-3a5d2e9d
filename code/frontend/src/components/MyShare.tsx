import { T, useContent } from "../editable";
import { formatPrice } from "../lib/format";
import { fill } from "../lib/text";
import { useChoiceText } from "../lib/useChoiceText";
import { panel } from "../lib/ui";
import type { MyLine, MyShareView } from "../lib/split-the-bill-qr-transfer-and-mark-paid";
import type { Meetup } from "../lib/types";
import Icon from "./Icon";

interface Props { meetup: Meetup; me: string; share: MyShareView | null }

function Status({ paid, payer }: { paid: boolean; payer: string }) {
  const waiting = useContent<string>("pages.joinpay.waiting");
  return (
    <p className={`mt-6 inline-flex items-center gap-2 rounded-full border px-4 py-2 text-sm font-medium ${paid ? "border-accent" : "border-field"}`}>
      <Icon name={paid ? "check" : "hours"} size={16} className="text-accent" />{paid ? <T k="pages.joinpay.paid" /> : fill(waiting, { payer })}
    </p>
  );
}

function MyDrinks({ lines }: { lines: MyLine[] }) {
  const text = useChoiceText();
  if (lines.length === 0) return null;
  return (
    <div className="min-w-0">
      <p className="text-sm font-medium text-ink-soft"><T k="pages.joinpay.drinks" /></p>
      <ul className="mt-3 divide-y divide-line border-y border-line">
        {lines.map((o, i) => (
          <li key={i} className="flex items-start justify-between gap-3 py-3">
            <span className="min-w-0"><span className="block break-words font-medium">{o.item_name}</span><span className="block break-words text-sm text-ink-soft">{text(o)}</span></span>
            <span className="shrink-0 tabular-nums">{formatPrice(o.price * o.qty)}</span>
          </li>
        ))}
      </ul>
    </div>
  );
}

/**
 * The big amount, who it is for, whether it has been ticked off, and the drinks it is made of. When the server
 * gave no share (no token for this name on this device) the name and the waiting pill show and no amount does.
 */
export default function MyShare({ meetup, me, share }: Props) {
  const toText = useContent<string>("pages.joinpay.to");
  return (
    <div className={`${panel} grid grid-cols-[minmax(0,1fr)] gap-8 p-6 sm:p-8 lg:grid-cols-2`} data-testid="my-share">
      <div className="min-w-0">
      <p className="text-sm font-medium text-ink-soft">{me}</p>
      {share && <p className="mt-3 text-6xl font-semibold leading-none tabular-nums lg:text-5xl">{formatPrice(share.amount)}</p>}
      <p className="mt-4 break-words text-ink-soft">{fill(toText, { payer: meetup.payer, title: meetup.title })}</p>
      <Status paid={share?.is_paid ?? false} payer={meetup.payer} />
      {share && !share.is_bill_saved && <T k="pages.joinpay.estimate" as="p" className="mt-4 text-sm text-ink-soft" />}
      {share?.is_payer && <T k="pages.joinpay.youPaid" as="p" className="mt-4 text-sm" />}
      </div>
      <MyDrinks lines={share?.lines ?? []} />
    </div>
  );
}
