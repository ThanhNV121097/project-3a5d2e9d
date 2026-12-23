import { useContent } from "../editable";
import { fill } from "./text";
import type { Order } from "./types";

/** "L · 50% sugar · Less ice · oat milk" — how a cup is written on the order, in content.json's words. */
export function useChoiceText(): (o: Pick<Order, "size" | "sugar" | "ice" | "note">) => string {
  const sugar = useContent<string>("order.sugar");
  const ice = useContent<Record<string, string>>("order.ice");
  return (o) => [o.size, fill(sugar, { n: o.sugar }), ice[o.ice], o.note].filter(Boolean).join(" · ");
}
