import { motion, useReducedMotion } from "framer-motion";
import { useCollection } from "../data";
import { useContent } from "../editable";
import { movement } from "../motion";
import type { Drink } from "../lib/types";
import ProductImage from "./ProductImage";

/**
 * The template's TILE GRID: nine square tiles, three by three, each in the
 * lighter violet with a 14px radius, each holding one drink. They pop in one
 * after another on load (under a second in all) and tilt under the pointer.
 */
export default function DrinkGrid() {
  const { items } = useCollection<Drink>("drinks", { pageSize: 9 });
  const label = useContent<string>("hero.tiles");
  const still = useReducedMotion() || movement() === "still";
  return (
    <ul aria-label={label} className="grid grid-cols-3 gap-3 sm:gap-5">
      {items.map((d, i) => (
        <motion.li
          key={d.id}
          data-record={`drinks:${d.id}`}
          data-tilt=""
          initial={still ? false : { opacity: 0, y: 18, scale: 0.94 }}
          animate={{ opacity: 1, y: 0, scale: 1 }}
          transition={{ duration: 0.5, delay: i * 0.06, ease: [0.2, 0.7, 0.2, 1] }}
          className="group relative rounded shadow-[var(--shadow-md)]"
        >
          <ProductImage src={d.image} alt={d.name} aspect="1/1" eager sizes="(min-width: 1024px) 170px, 30vw" />
          <span className="pointer-events-none absolute inset-x-0 bottom-0 rounded-b bg-gradient-to-t from-black/70 to-transparent p-1.5 pt-6 text-xs font-medium leading-tight sm:p-2 sm:pt-8 opacity-0 transition-opacity duration-[var(--duration-base)] group-hover:opacity-100">
            {d.name}
          </span>
        </motion.li>
      ))}
    </ul>
  );
}
