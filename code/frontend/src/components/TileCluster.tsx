import { useCollection } from "../data";
import { useContent } from "../editable";
import type { Drink } from "../lib/types";
import ProductImage from "./ProductImage";

/** The template's TILE GRID, small: six of the drinks a group orders, in the corner of a page's heading. */
export default function TileCluster({ className = "" }: { className?: string }) {
  const { items } = useCollection<Drink>("drinks", { pageSize: 9 });
  const label = useContent<string>("hero.tiles");
  return (
    <ul aria-label={label} className={`hidden shrink-0 grid-cols-[repeat(3,5.5rem)] gap-2.5 lg:grid ${className}`}>
      {items.slice(3, 9).map((d) => (
        <li key={d.id} data-record={`drinks:${d.id}`} data-tilt="" className="rounded shadow-[var(--shadow-md)]">
          <ProductImage src={d.image} alt={d.name} aspect="1/1" sizes="88px" />
        </li>
      ))}
    </ul>
  );
}
