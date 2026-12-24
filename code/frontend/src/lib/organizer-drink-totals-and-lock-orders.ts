import { useCallback, useEffect, useState } from "react";
import { demoMode, useDemo } from "./demo";
import { sessionLost } from "./session";
import type { MeetupStatus, Order } from "./types";

/**
 * The organizer's drink orders, on the server: GET /v1/meetups/:id/order-totals answers the figures,
 * both groupings and who is still waiting (401 signed out, 404 for another organizer's or a missing
 * id), POST /v1/meetups/:id/lock-orders fixes the orders. The server sums the money and sorts; the
 * browser draws what it receives and never retries a write.
 */
const apiBase: string = import.meta.env.VITE_API_URL ?? "/api";

export interface OrderLine {
  item: string; item_name: string; size: "M" | "L"; sugar: number; ice: Order["ice"]; note: string;
  qty: number; price: number; line_total: number;
}
export interface PersonTotals { name: string; total: number; lines: OrderLine[] }
export interface DrinkTotals {
  item: string; item_name: string; size: "M" | "L"; sugar: number; ice: Order["ice"]; cups: number; for: string[]; amount: number;
}
export interface OrderTotals {
  title: string; status: MeetupStatus; cups: number; total: number;
  by_person: PersonTotals[]; waiting_for: string[]; by_drink: DrinkTotals[];
}

const reloaders = new Set<() => void>();

/** The totals as their organizer reads them, or undefined for a 404 and for a signed-out visitor. */
async function read(id: string, signal?: AbortSignal): Promise<OrderTotals | undefined> {
  const res = await fetch(`${apiBase}/v1/meetups/${encodeURIComponent(id)}/order-totals`, {
    credentials: "include",
    headers: { Accept: "application/json" },
    cache: "no-store",
    signal,
  });
  if (res.status === 401) {
    sessionLost();
    return undefined;
  }
  if (res.status === 404) return undefined;
  if (!res.ok) throw new Error(`The orders could not be read (${res.status}).`);
  return (await res.json()) as OrderTotals;
}

// What the Studio and the walk draw, with nobody signed in: two people, one waiting.
const line = (item: string, name: string, sugar: number, ice: Order["ice"], qty: number, price: number): OrderLine =>
  ({ item, item_name: name, size: "M", sugar, ice, note: "", qty, price, line_total: qty * price });
let exampleStatus: MeetupStatus = "scheduled";
function example(): OrderTotals {
  return {
    title: "Saturday catch-up", status: exampleStatus, cups: 3, total: 115000,
    by_person: [
      { name: "Khanh", total: 45000, lines: [line("tra-dao", "Trà đào", 50, "regular", 1, 45000)] },
      { name: "Lan", total: 70000, lines: [line("ca-phe-sua", "Cà phê sữa", 50, "regular", 2, 35000)] },
    ],
    waiting_for: ["Mai"],
    by_drink: [
      { item: "ca-phe-sua", item_name: "Cà phê sữa", size: "M", sugar: 50, ice: "regular", cups: 2, for: ["Lan"], amount: 70000 },
      { item: "tra-dao", item_name: "Trà đào", size: "M", sugar: 50, ice: "regular", cups: 1, for: ["Khanh"], amount: 45000 },
    ],
  };
}

interface Loaded {
  id?: string;
  totals?: OrderTotals;
  loading: boolean;
}

/**
 * The meetup's order totals, read when the page opens and again on `reload()`; nothing is kept between
 * visits, so a guest's new line is counted when the organizer comes back. `totals` is undefined after a 404.
 */
export function useOrderTotals(id: string | undefined): { totals?: OrderTotals; loading: boolean; reload: () => void } {
  const demo = useDemo();
  const [state, setState] = useState<Loaded>({ loading: true });
  const [turn, setTurn] = useState(0);
  const reload = useCallback(() => setTurn((n) => n + 1), []);

  useEffect(() => {
    reloaders.add(reload);
    return () => {
      reloaders.delete(reload);
    };
  }, [reload]);

  useEffect(() => {
    if (!id) return undefined;
    if (demo) {
      setState({ id, totals: example(), loading: false });
      return undefined;
    }
    const ctl = new AbortController();
    // A reload keeps what is drawn until the new answer lands.
    setState((p) => (p.id === id ? p : { id, loading: true }));
    read(id, ctl.signal).then(
      (totals) => setState({ id, totals, loading: false }),
      () => {
        if (!ctl.signal.aborted) setState({ id, loading: false });
      },
    );
    return () => ctl.abort();
  }, [demo, id, turn]);

  const current = state.id === id;
  return { totals: current ? state.totals : undefined, loading: !current || state.loading, reload };
}

/** Locks the orders. Any refusal rejects; a 409 reads the totals again so the page draws the status as it is now. */
export async function lockOrders(id: string): Promise<void> {
  if (demoMode()) {
    exampleStatus = "orders-locked";
    return;
  }
  let res: Awaited<ReturnType<typeof fetch>>;
  try {
    res = await fetch(`${apiBase}/v1/meetups/${encodeURIComponent(id)}/lock-orders`, {
      method: "POST",
      credentials: "include",
      headers: { "Content-Type": "application/json", Accept: "application/json" },
      body: "{}",
    });
  } catch {
    throw new Error("The orders could not be locked.");
  }
  if (res.ok) return;
  if (res.status === 401) sessionLost();
  if (res.status === 409) reloaders.forEach((r) => r());
  throw new Error(`The orders could not be locked (${res.status}).`);
}
