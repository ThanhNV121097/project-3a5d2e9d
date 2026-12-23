import { Link } from "react-router-dom";
import { T } from "../editable";
import { formatPrice } from "../lib/format";
import type { Venue } from "../lib/types";
import ProductImage from "./ProductImage";

/** A venue: its photograph (a second one under the pointer), its name, where it is, and what a drink costs there. */
export default function VenueCard({ venue, from }: { venue: Venue; from: number }) {
  return (
    <Link to={`/venues/${venue.id}`} data-record={`venues:${venue.id}`} data-tilt=""
      className="group flex h-full flex-col rounded bg-surface shadow-[var(--shadow-md)]">
      <ProductImage src={venue.image} hover={venue.image_back} alt={venue.name} aspect="4/3" />
      <div className="flex min-w-0 flex-1 flex-col gap-2 p-5">
        <p className="inline-flex items-center gap-2 text-xs font-medium"><span aria-hidden="true" className="h-2 w-2 rounded-full bg-accent" />{venue.kind}</p>
        <h3 className="line-clamp-2 break-words text-xl leading-tight">{venue.name}</h3>
        <p className="line-clamp-2 break-words text-ink-soft">{venue.area}</p>
        {from > 0 && (
          <p className="mt-auto pt-3 text-xs text-ink-soft">
            <T k="venuesRow.from" /> <span className="text-sm font-semibold tabular-nums text-ink">{formatPrice(from)}</span>
          </p>
        )}
      </div>
    </Link>
  );
}
