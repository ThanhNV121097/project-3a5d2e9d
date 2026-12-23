import type { ReactNode } from "react";
import { T, useContent, useList } from "../editable";
import { formatDate } from "../lib/format";
import { h1 } from "../lib/ui";
import { usePageMeta } from "../seo";
import Eyebrow from "./Eyebrow";

/**
 * A policy page — returns and refunds, delivery, privacy, terms — read from
 * content.json's `policies.<name>`:
 *
 *   "policies": { "returns": { "title": "Returns and refunds",
 *     "description": "One sentence for search results.",
 *     "eyebrow": "Policy", "updated": "2026-12-01",   (a day; shown as "Last updated 1 Dec 2026")
 *     "sections": [{ "heading": "Changed your mind?", "body": "…" }] } }
 *
 * A shop that takes orders has all four, one route each, linked from the
 * footer, because a buyer who cannot find how to send a thing back does not
 * send money first. Words the owner never gave are invented and their path is
 * in content.json's "_invented", so Approve asks the owner about each.
 * Every heading and paragraph is editable in the Studio. Style it to the
 * design; keep its shape — one heading, the date, the sections in order.
 *
 * A POLICY PAGE IS WORDS, AND CARRIES NO PICTURE. No band, no hero, no
 * photograph beside the title: there is nothing to show about a returns
 * policy, and four pages that share one layout share its picture — run
 * a1fd7e47 put one band photograph on all four and the walk reported it as
 * one picture for four records (image-duplicate). The look is carried by its
 * type, its rules and its colours. open_pr's policy-pages gate refuses a
 * picture here or in a page that draws this.
 */
export default function PolicyPage({ name, className = "", aside }: { name: string; className?: string; aside?: ReactNode }) {
  const base = `policies.${name}`;
  usePageMeta(`${base}.title`, `${base}.description`);
  const sections = useList<{ heading?: string; body?: string }>(`${base}.sections`);
  const updated = useContent<string | undefined>(`${base}.updated`);
  const updatedLabel = useContent<string | undefined>("policies.updatedLabel");
  const eyebrow = useContent<string | undefined>(`${base}.eyebrow`);
  return (
    <article className={`w-full ${className}`} data-policy={name}>
      <div className="grid grid-cols-[minmax(0,1fr)] gap-8 lg:grid-cols-[minmax(0,1fr)_minmax(0,17rem)] lg:items-end lg:gap-12">
        <div className="min-w-0">
          {eyebrow && <Eyebrow k={`${base}.eyebrow`} />}
          <T k={`${base}.title`} as="h1" className={`${eyebrow ? "mt-6" : ""} break-words ${h1}`} />
          {updated && (
            <p className="mt-4 text-sm text-ink-soft">{updatedLabel} <span className="tabular-nums">{formatDate(updated, "medium") || updated}</span></p>
          )}
        </div>
        {aside}
      </div>
      <div className="mt-12 border-t border-line">
        {sections.map((s, i) => (
          <section key={i} className="grid grid-cols-[minmax(0,1fr)] gap-3 border-b border-line py-8 lg:grid-cols-[minmax(0,5fr)_minmax(0,7fr)] lg:gap-12">
            {s.heading && <T k={`${base}.sections.${i}.heading`} as="h2" className="break-words text-xl font-semibold leading-snug" />}
            {s.body && <T k={`${base}.sections.${i}.body`} as="p" className="max-w-[60ch] whitespace-pre-line leading-relaxed lg:col-start-2" />}
          </section>
        ))}
      </div>
    </article>
  );
}

/**
 * The business's registered name and registration number, for the footer:
 * "Cỏ May Flowers Co., Ltd · Business registration no. 0318 456 789". From
 * content.json's `legal` ({ name, registration, registration_label }); nothing
 * shows while both are empty. A number the owner never gave is invented and
 * marked in "_invented", like every other claim about the business.
 */
export function LegalLine({ className = "" }: { className?: string }) {
  const name = useContent<string | undefined>("legal.name");
  const number = useContent<string | undefined>("legal.registration");
  const label = useContent<string | undefined>("legal.registration_label");
  if (!name && !number) return null;
  return (
    <p className={`text-xs leading-relaxed text-ink-soft ${className}`} data-legal>
      {name && <T k="legal.name" />}
      {name && number && " · "}
      {number && (
        <>
          {label ? <T k="legal.registration_label" /> : "Business registration no."} <T k="legal.registration" />
        </>
      )}
    </p>
  );
}
