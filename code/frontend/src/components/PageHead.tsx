import type { ReactNode } from "react";
import { T } from "../editable";
import { h1 } from "../lib/ui";
import Eyebrow from "./Eyebrow";
import TileCluster from "./TileCluster";

/** The top of every inner page: orange-rule label, heading, one line, and the page's own actions (or a small tile grid) on the right. */
export default function PageHead({ page, children, tiles = false }: { page: string; children?: ReactNode; tiles?: boolean }) {
  return (
    <div className="flex flex-col gap-6 sm:flex-row sm:items-end sm:justify-between">
      <div className="min-w-0">
        <Eyebrow k={`pages.${page}.eyebrow`} />
        <T k={`pages.${page}.title`} as="h1" className={`mt-6 break-words ${h1}`} />
        <T k={`pages.${page}.lede`} as="p" className="mt-4 max-w-[56ch] text-ink-soft" />
      </div>
      {tiles && children ? (
        <div className="flex flex-col gap-6 sm:items-end">
          <TileCluster />
          <div className="flex flex-wrap items-center gap-3">{children}</div>
        </div>
      ) : children ? (
        <div className="flex flex-wrap items-center gap-3">{children}</div>
      ) : tiles ? (
        <TileCluster className="lg:self-center" />
      ) : null}
    </div>
  );
}
