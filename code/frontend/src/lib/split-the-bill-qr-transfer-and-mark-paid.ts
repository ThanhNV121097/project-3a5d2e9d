import { useEffect, useState } from "react";
import { useRecord } from "../data";
import { demoMode, useDemo } from "./demo";
import { totalsByPerson } from "./drinks";
import { nameKey, tokenFor, useTokens } from "./invite-page-survey-answers-rsvp-add-to-calendar-re";
import { sessionLost } from "./session";
import { apiBase, loadPage } from "./site-data";
import { computeSplit, type SplitMode } from "./split";
import type { Meetup, MenuItem, Order } from "./types";

/**
 * The bill on the server: GET and PUT /v1/meetups/:id/split are the organizer's page, PUT .../payments/:name is
 * one tick, GET .../shares/:name is a guest's own share. The server works out every share, decides when the
 * meetup is settled and builds each transfer code; the browser draws what it answers. A guest's share is asked
 * with the edit token of the name on this device, and any refusal simply leaves the amount out.
 */

export type QrState = "NOTHING_TO_TRANSFER" | "MISSING_ACCOUNT" | "READY";

export interface SplitShare {
  name: string;
  is_payer: boolean;
  ordered_amount: number;
  custom_share: number;
  share: number;
  is_paid: boolean;
  qr_state: QrState;
  qr_payload: string | null;
}

export interface SplitView {
  meetup: string;
  title: string;
  payer: string;
  status: Meetup["status"];
  bill_total: number;
  ship: number;
  discount: number;
  tip: number;
  split_mode: SplitMode;
  is_bill_saved: boolean;
  order_sum: number;
  to_pay: number;
  shares_total: number;
  gap: number;
  collected: number;
  unpaid_count: number;
  shares: SplitShare[];
}

export interface SplitPanel {
  bill_total: number;
  ship: number;
  discount: number;
  tip: number;
  split_mode: SplitMode;
  custom_shares: { name: string; amount: number }[];
}

export interface MyLine { item_name: string; size: "M" | "L"; sugar: number; ice: Order["ice"]; note: string; qty: number; price: number }

export interface MyShareView {
  meetup: string;
  title: string;
  payer: string;
  name: string;
  amount: number;
  is_paid: boolean;
  is_payer: boolean;
  is_bill_saved: boolean;
  lines: MyLine[];
  qr_state: QrState;
  qr_payload: string | null;
}

/** A refusal or a failure of a write: the HTTP status (0 when nothing answered) and the field the server named. */
export class SplitError extends Error {
  status: number;
  field: string;
  constructor(status: number, field = "") {
    super(`The bill could not be saved (${status}).`);
    this.status = status;
    this.field = field;
  }
}

interface Reply<T> {
  status: number;
  body: T | null;
}

async function call<T>(method: string, path: string, token = "", json?: unknown, signal?: AbortSignal): Promise<Reply<T>> {
  const headers: Record<string, string> = { Accept: "application/json" };
  if (json !== undefined) headers["Content-Type"] = "application/json";
  if (token) headers["X-Edit-Token"] = token;
  try {
    const res = await fetch(`${apiBase}/v1${path}`, {
      method,
      headers,
      credentials: "include",
      body: json === undefined ? undefined : JSON.stringify(json),
      signal,
    });
    let body: T | null = null;
    try {
      body = (await res.json()) as T;
    } catch {
      body = null;
    }
    return { status: res.status, body };
  } catch (err) {
    if (signal?.aborted) throw err;
    return { status: 0, body: null };
  }
}

const firstField = (body: unknown): string =>
  (body as { error?: { details?: { field?: unknown }[] } } | null)?.error?.details?.[0]?.field?.toString() ?? "";

// ---- the demo: what the page shows when it is looked at rather than used ----

const demoOrdersOf = (id: string) => loadPage("orders", { where: { meetup: id } }, 1, 100).then((p) => p.items as unknown as Order[]);

/** The figures a sample meetup shows with no server to ask: the same rule, run here. */
function demoView(m: Meetup, orders: Order[]): SplitView {
  const by = totalsByPerson(orders);
  const people = m.people.map((name) => ({ name, ordered: by.find((r) => r.person === name)?.total ?? 0, custom: 0 }));
  const order_sum = people.reduce((n, p) => n + p.ordered, 0);
  const saved = m.bill_total > 0;
  const r = computeSplit(people, { bill: saved ? m.bill_total : order_sum, ship: m.ship, discount: m.discount, tip: m.tip }, m.split_mode, { payer: m.payer });
  const payerAt = Math.max(0, m.people.indexOf(m.payer));
  const shares: SplitShare[] = r.shares.map((s, i) => {
    const paid = i === payerAt || m.paid.includes(s.name);
    return {
      name: s.name, is_payer: i === payerAt, ordered_amount: people[i].ordered, custom_share: 0, share: s.amount, is_paid: paid,
      qr_state: paid || s.amount === 0 ? "NOTHING_TO_TRANSFER" : "MISSING_ACCOUNT", qr_payload: null,
    };
  });
  return {
    meetup: m.id, title: m.title, payer: m.payer, status: m.status, bill_total: m.bill_total, ship: m.ship, discount: m.discount,
    tip: m.tip, split_mode: m.split_mode, is_bill_saved: saved, order_sum, to_pay: r.payable, shares_total: r.assigned, gap: r.gap,
    collected: shares.filter((s) => s.is_paid).reduce((n, s) => n + s.share, 0), unpaid_count: shares.filter((s) => !s.is_paid).length, shares,
  };
}

// ---- the organizer's page ----

interface Loaded {
  id?: string;
  view?: SplitView;
  loading: boolean;
}

/**
 * The organizer's split page for one meetup, read when it opens. `view` is undefined after a 404 and for a
 * signed-out visitor, whose 401 also sends every guarded page to sign in.
 */
export function useSplit(id: string | undefined): { view?: SplitView; loading: boolean } {
  const demo = useDemo();
  const sample = useRecord<Meetup>("meetups", demo ? id : undefined);
  const [state, setState] = useState<Loaded>({ loading: true });
  const [sampleOrders, setSampleOrders] = useState<Order[] | undefined>();

  useEffect(() => {
    if (!id) return undefined;
    const ctl = new AbortController();
    if (demo) {
      demoOrdersOf(id).then((o) => { if (!ctl.signal.aborted) setSampleOrders(o); }, () => { if (!ctl.signal.aborted) setSampleOrders([]); });
      return () => ctl.abort();
    }
    setState((p) => (p.id === id ? p : { id, loading: true }));
    call<SplitView>("GET", `/meetups/${encodeURIComponent(id)}/split`, "", undefined, ctl.signal).then(
      (r) => {
        if (r.status === 401) sessionLost();
        setState({ id, view: r.status === 200 && r.body ? r.body : undefined, loading: false });
      },
      () => undefined,
    );
    return () => ctl.abort();
  }, [demo, id]);

  if (demo) {
    const ready = !sample.loading && sampleOrders !== undefined;
    return { view: ready && sample.item ? demoView(sample.item, sampleOrders) : undefined, loading: !ready };
  }
  const current = state.id === id;
  return { view: current ? state.view : undefined, loading: !current || state.loading };
}

async function write(id: string, path: string, body: unknown): Promise<SplitView | null> {
  if (demoMode()) return null;
  const r = await call<SplitView>("PUT", `/meetups/${encodeURIComponent(id)}/${path}`, "", body);
  if (r.status === 200 && r.body) return r.body;
  if (r.status === 401) sessionLost();
  throw new SplitError(r.status, firstField(r.body));
}

/** Saves the whole panel. The answer is the page's new figures; null means nothing was asked (a demo). Any refusal throws. */
export function saveSplit(id: string, panel: SplitPanel): Promise<SplitView | null> {
  return write(id, "split", panel);
}

/** Ticks or unticks one person. The answer carries the progress and the status the server decided. */
export function setPaid(id: string, name: string, isPaid: boolean): Promise<SplitView | null> {
  return write(id, `payments/${encodeURIComponent(name)}`, { is_paid: isPaid });
}

// ---- a guest's own share ----

function demoShare(m: Meetup, orders: Order[], items: MenuItem[], name: string): MyShareView | null {
  const view = demoView(m, orders);
  const mine = view.shares.find((s) => s.name === name);
  if (!mine) return null;
  return {
    meetup: m.id, title: m.title, payer: m.payer, name, amount: mine.share, is_paid: mine.is_paid, is_payer: mine.is_payer,
    is_bill_saved: view.is_bill_saved, qr_state: mine.qr_state, qr_payload: null,
    lines: orders.filter((o) => o.person === name).map((o) => ({
      item_name: items.find((i) => i.id === o.item)?.name ?? o.item, size: o.size, sugar: o.sugar, ice: o.ice, note: o.note, qty: o.qty, price: o.price,
    })),
  };
}

interface SharePart {
  key: string;
  share: MyShareView | null;
}

/**
 * This guest's own share, asked with the edit token this device holds for the name (or with none, which the
 * server refuses): `share` is null for any answer that is not a 200, and the page then shows the name and no amount.
 */
export function useMyShare(meetup: Pick<Meetup, "id" | "code"> | undefined, name: string): { share: MyShareView | null; loading: boolean } {
  const demo = useDemo();
  const sample = useRecord<Meetup>("meetups", demo ? meetup?.id : undefined);
  const tokens = useTokens(meetup?.code ?? "");
  const [part, setPart] = useState<SharePart | undefined>();
  const id = meetup?.id;
  const code = meetup?.code;
  const key = id && code && name ? `${id}|${nameKey(name)}|${tokens[nameKey(name)] ?? ""}` : "";

  useEffect(() => {
    if (!key || !id || !code) return undefined;
    const ctl = new AbortController();
    const done = (share: MyShareView | null) => { if (!ctl.signal.aborted) setPart({ key, share }); };
    if (demo) {
      Promise.all([demoOrdersOf(id), loadPage("menu_items", {}, 1, 100)]).then(
        ([orders, items]) => { if (sample.item) done(demoShare(sample.item, orders, items.items as unknown as MenuItem[], name)); },
        () => done(null),
      );
      return () => ctl.abort();
    }
    call<MyShareView>("GET", `/meetups/${encodeURIComponent(id)}/shares/${encodeURIComponent(name)}`, tokenFor(code, name), undefined, ctl.signal).then(
      (r) => done(r.status === 200 ? r.body : null),
      () => undefined,
    );
    return () => ctl.abort();
  }, [key, id, code, name, demo, sample.item]);

  if (!key) return { share: null, loading: false };
  const current = part?.key === key;
  return { share: current ? (part?.share ?? null) : null, loading: !current };
}
