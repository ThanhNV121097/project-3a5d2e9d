import { totalOf, totalsByPerson } from "./drinks";
import { useProfile } from "./mock/profile";
import { computeSplit } from "./split";
import { BANKS, vietQrPayload } from "./vietqr";
import type { Meetup, Order } from "./types";

/** One guest's share of a meetup's bill, whether they have paid, and the transfer QR text for it. */
export function useShare(meetup: Meetup, orders: Order[], name: string) {
  const profile = useProfile();
  const me = meetup.people.find((p) => p === name) ?? "";
  const by = totalsByPerson(orders);
  const seed = meetup.people.map((p) => ({ name: p, ordered: by.find((r) => r.person === p)?.total ?? 0, custom: 0 }));
  const entered = meetup.bill_total > 0;
  const bill = entered ? meetup.bill_total : totalOf(orders);
  const result = computeSplit(seed, { bill, ship: meetup.ship, discount: meetup.discount, tip: meetup.tip }, meetup.split_mode, { payer: meetup.payer });
  const share = result.shares.find((s) => s.name === me)?.amount ?? 0;
  const paid = me === meetup.payer || meetup.paid.includes(me);
  const bank = BANKS.find((b) => b.code === profile.bank);
  const ready = Boolean(bank && profile.account && share > 0 && !paid);
  const payload = bank && ready ? vietQrPayload({ bin: bank.bin, account: profile.account, amount: share, note: meetup.title }) : null;
  return { me, share, paid, entered, payload, mine: orders.filter((o) => o.person === me) };
}
