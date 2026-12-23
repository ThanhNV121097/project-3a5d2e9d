import { motion, useReducedMotion } from "framer-motion";
import { useCollection } from "../data";
import { useContent } from "../editable";
import { movement } from "../motion";
import { formatPrice } from "../lib/format";
import type { Drink } from "../lib/types";
import ProductImage from "./ProductImage";

/**
 * The hero's picture: the drink a group orders most, drawn as large as the
 * column allows, with four more under it as the template's small tiles. The
 * lead frame is square so the crop keeps the whole glass.
 */
export default function DrinkFeature() {
  const { items } = useCollection<Drink>("drinks", { pageSize: 5 });
  const label = useContent<string>("hero.tiles");
  const still = useReducedMotion() || movement() === "still";
  const [lead, ...rest] = items;
  if (!lead) return null;
  const ease = [0.2, 0.7, 0.2, 1] as const;
  return (
    <div className="flex w-full max-w-[560px] flex-col gap-3">
      <motion.figure
        data-record={`drinks:${lead.id}`}
        initial={still ? false : { opacity: 0, y: 18, scale: 0.97 }}
        animate={{ opacity: 1, y: 0, scale: 1 }}
        transition={{ duration: 0.6, ease }}
        className="relative rounded shadow-[var(--shadow-md)]"
      >
        <ProductImage src={lead.image} alt={lead.name} aspect="1/1" eager sizes="(min-width: 1024px) 520px, 100vw" />
        <figcaption className="absolute inset-x-0 bottom-0 flex items-end justify-between gap-4 rounded-b bg-gradient-to-t from-black/75 to-transparent p-5 pt-16">
          <span className="line-clamp-2 min-w-0 text-lg font-semibold leading-tight">{lead.name}</span>
          <span className="shrink-0 font-semibold tabular-nums">{formatPrice(lead.price)}</span>
        </figcaption>
      </motion.figure>
      <ul aria-label={label} className="grid grid-cols-4 gap-3">
        {rest.slice(0, 4).map((d, i) => (
          <motion.li
            key={d.id}
            data-record={`drinks:${d.id}`}
            data-tilt=""
            initial={still ? false : { opacity: 0, y: 18, scale: 0.94 }}
            animate={{ opacity: 1, y: 0, scale: 1 }}
            transition={{ duration: 0.5, delay: 0.15 + i * 0.06, ease }}
            className="group relative rounded shadow-[var(--shadow-md)]"
          >
            <ProductImage src={d.image} alt={d.name} aspect="1/1" eager sizes="(min-width: 1024px) 130px, 22vw" />
            <span className="pointer-events-none absolute inset-x-0 bottom-0 rounded-b bg-gradient-to-t from-black/70 to-transparent p-1.5 pt-6 text-xs font-medium leading-tight opacity-0 transition-opacity duration-[var(--duration-base)] group-hover:opacity-100">
              {d.name}
            </span>
          </motion.li>
        ))}
      </ul>
    </div>
  );
}
