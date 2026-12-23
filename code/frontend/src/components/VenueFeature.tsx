import { Link } from "react-router-dom";
import { T } from "../editable";
import { formatPrice } from "../lib/format";
import { btnOutline, btnPrimary, chip, h2 } from "../lib/ui";
import type { Venue } from "../lib/types";
import Icon from "./Icon";
import ProductImage from "./ProductImage";

function Figure({ k, children }: { k: string; children: React.ReactNode }) {
  return (
    <div>
      <dt className="text-xs text-ink-soft"><T k={k} /></dt>
      <dd className="mt-1 text-lg font-semibold tabular-nums">{children}</dd>
    </div>
  );
}

/** One venue as a wide row: the photograph on the left, what to decide by on the right. */
export default function VenueFeature({ venue, from }: { venue: Venue; from: number }) {
  return (
    <article data-record={`venues:${venue.id}`}
      className="grid overflow-hidden rounded bg-surface shadow-[var(--shadow-md)] md:grid-cols-[minmax(0,1.1fr)_minmax(0,1fr)]">
      <Link to={`/venues/${venue.id}`} aria-label={venue.name} className="block">
        <ProductImage src={venue.image} hover={venue.image_back} alt={venue.name} aspect="4/3" sizes="(min-width: 768px) 55vw, 100vw" className="!rounded-none" />
      </Link>
      <div className="flex min-w-0 flex-col gap-5 p-6 sm:p-8">
        <p className="text-xs font-medium text-accent">{venue.kind}</p>
        <h2 className={`break-words ${h2}`}>{venue.name}</h2>
        <p className="flex items-start gap-2 text-ink-soft"><Icon name="address" size={16} className="mt-1" /><span className="min-w-0 break-words">{venue.area}</span></p>
        <p className="line-clamp-3 max-w-[52ch] break-words">{venue.blurb}</p>
        <dl className="grid grid-cols-3 gap-4 border-y border-line py-4">
          <Figure k="pages.venues.from">{from > 0 ? formatPrice(from) : "—"}</Figure>
          <Figure k="pages.venues.group">{venue.group_max}</Figure>
          <Figure k="pages.venues.seats">{venue.seats}</Figure>
        </dl>
        <ul className="flex flex-wrap gap-2">
          {venue.good_for.map((g) => <li key={g} className={`${chip} !h-8 cursor-default`}>{g}</li>)}
        </ul>
        <div className="mt-auto flex flex-wrap gap-3 pt-2">
          <Link to={`/venues/${venue.id}`} className={btnOutline}><T k="pages.venues.menu" /></Link>
          <Link to={`/meetups/new?venue=${venue.id}`} className={btnPrimary}><T k="pages.venues.plan" /></Link>
        </div>
      </div>
    </article>
  );
}
