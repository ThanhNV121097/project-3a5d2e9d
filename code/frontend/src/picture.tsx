import { useState } from "react";
import { useFirstDataLifted } from "./lib/first-data";
import { fitSizes, sizesFor, srcSetFor } from "./lib/sizes";

/**
 * A photo — or the place for one the owner has not given yet.
 *
 * Give the path the picture will have (`/images/team.webp`) and what it should
 * show. While no file is there (or no path is given), a flat block with the
 * caption stands in; the owner drops a photo on it in the Studio and it is
 * saved at that path. Never a decorated placeholder, never a stock picture.
 *
 * `width`/`height` are the picture's intrinsic size: give them so the browser
 * keeps its place before it loads (no layout shift). `fit` tells the Studio
 * how to show a photo dropped on the empty place before the next build —
 * "contain" for a product, "cover" (default) for a photograph that fills.
 * A product picture goes through <ProductImage> (components/ProductImage.tsx),
 * which uses this for its empty state.
 */
export function Picture({ src, alt, caption, className = "", width, height, loading = "lazy", fit = "cover", motion, sizes }: {
  src: string;
  alt: string;
  caption?: string;
  className?: string;
  width?: number;
  height?: number;
  loading?: "lazy" | "eager";
  fit?: "cover" | "contain";
  /** How the picture moves with the scroll, on a site lively enough to
   *  (src/motion): "parallax" drifts against it, "zoom" grows as it passes.
   *  Give it only to a picture that fills a frame which hides its overflow. */
  motion?: "parallax" | "zoom";
  /** How wide the picture is drawn, for the browser to pick a copy that fits
   *  (src/lib/sizes.ts): "(min-width: 1024px) 25vw, 50vw" for a card in a
   *  grid. A lazy picture measures its own box, so this is only a fallback. */
  sizes?: string;
}) {
  // The block takes its ground from where it sits, not from the site's.
  // Inside a <ProductImage> the tile is --product-ground, which is light
  // whatever the site's ground is; a block
  // painted --surface there was a dark hole in a lit tile, and one run
  // shipped a grid of four products mixing the two. --picture-ground and
  // --picture-ink are set by whoever owns the frame, and default to the
  // site's own surface and ink-soft in theme.css — defined there rather than
  // as a var() fallback, which CI refuses as hiding an undefined token.
  //
  // The ring is not decoration. --picture-ground defaults to --surface, and
  // on a dark site surface and ground are neighbours: one run drew two empty
  // team frames at #0F3F3A on a #15514A page — 1.29:1, invisible — and the
  // walk, the tester and the review all passed that page. A fill can be made
  // to vanish by a palette nobody checked it against; an inset hairline on
  // --line cannot, because --line is the colour the design draws its own
  // boundaries in. A block with no edge is not a block.
  const [missing, setMissing] = useState(false);
  // A copy that did not load falls back to the picture itself before the
  // place is called empty.
  const [whole, setWhole] = useState(false);
  // A lazy picture asks for nothing while the first load is held
  // (src/lib/first-data.ts): the page is still short then, and it would be
  // fetched ahead of the hero.
  const wait = !useFirstDataLifted() && loading === "lazy";
  const srcSet = whole || wait ? undefined : srcSetFor(src);
  if (missing || !src) {
    return (
      <div data-picture={src || undefined} data-fit={fit} role="img" aria-label={alt}
        className={`flex items-end ring-1 ring-inset ring-[var(--line)] bg-[var(--picture-ground)] text-[var(--picture-ink)] ${className}`}>
        <span className="p-4 text-sm break-normal">{caption ?? alt}</span>
      </div>
    );
  }
  return (
    <img src={wait ? undefined : src} alt={alt} className={className} width={width} height={height}
      srcSet={srcSet} sizes={srcSet ? sizesFor(loading === "lazy", sizes) : undefined}
      data-parallax={motion === "parallax" ? "" : undefined} data-zoom={motion === "zoom" ? "" : undefined}
      // A picture in view as the page opens is the page's largest paint as
      // often as not: it goes ahead of the ones below it.
      loading={loading} fetchPriority={loading === "eager" ? "high" : undefined} decoding="async"
      ref={fitSizes} onLoad={(e) => fitSizes(e.currentTarget)}
      onError={() => (wait ? undefined : srcSet ? setWhole(true) : setMissing(true))} />
  );
}
