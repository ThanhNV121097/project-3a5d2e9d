import { createElement, type ElementType } from "react";
import { Link } from "react-router-dom";
import { useContent } from "../editable";
import { usePageMeta } from "../seo";

/**
 * The page for an address the site does not have: <Route path="*"> in App.tsx,
 * inside the shell so the header and footer stay. Without it a mistyped or old
 * link drew a blank page with no way on (Mây Spa, run ae9de8bf), and open_pr's
 * not-found-route gate refuses a design whose router has none.
 *
 * Its words are content.json's notFound.title, .lede and .home; a key a design
 * dropped falls back to the plain English below, never to an empty heading.
 * Restyle it in the site's look; keep what it says and the link home.
 */
const FALLBACK: Record<string, string> = {
  "notFound.title": "This page is not here",
  "notFound.lede": "The address may be mistyped, or the page has moved. Everything else is where it was.",
  "notFound.home": "Back to the home page",
};

function Words({ k, as = "span", className }: { k: string; as?: ElementType; className?: string }) {
  const value = useContent<string>(k);
  return createElement(as, { className, "data-edit": value ? k : undefined }, value || FALLBACK[k]);
}

export default function NotFound() {
  usePageMeta("notFound.title");
  return (
    <section className="py-16" data-not-found>
      <Words k="notFound.title" as="h1" className="text-[length:var(--size-h1)] leading-[1.05] max-w-[16ch]" />
      <Words k="notFound.lede" as="p" className="mt-6 text-xl text-ink-soft max-w-[48ch]" />
      <Link to="/" className="mt-10 inline-block rounded bg-accent px-6 py-3 text-accent-ink">
        <Words k="notFound.home" />
      </Link>
    </section>
  );
}
