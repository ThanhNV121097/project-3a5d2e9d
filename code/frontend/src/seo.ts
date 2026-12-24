import { useEffect } from "react";
import { useLocation } from "react-router-dom";
import { useContent } from "./editable";
import { siteCurrency } from "./lib/format";

/**
 * Each page's title and description, for search results and for the card a
 * link shows when it is shared (Facebook, Zalo). index.html carries the
 * home page's; every other page calls this with its own content keys:
 *
 *   usePageMeta("pages.menu.title", "pages.menu.description");
 */
export function usePageMeta(titleKey: string, descriptionKey?: string) {
  const title = useContent(titleKey);
  const description = useContent(descriptionKey ?? "site.description");
  const name = useContent("site.name");
  useEffect(() => {
    // A title that already carries the site's name ("Chốt admin") is the whole title.
    const full = title && title !== name && !title.includes(name) ? `${title} — ${name}` : title || name;
    if (full) {
      document.title = full;
      titled();
    }
    setMeta("name", "description", description);
    setMeta("property", "og:title", full);
    setMeta("property", "og:description", description);
  }, [title, description, name]);
}

/** What a record's own page needs to say about itself; every field optional. */
export interface RecordMeta {
  name?: string;
  title?: string;
  description?: string;
  summary?: string;
  fact?: string;
  image?: string;
  price?: number;
  currency?: string;
}

/**
 * A record's own page — one product, one room, one course — titled by the
 * record: "Blush Rose Bouquet — Cỏ May". usePageMeta takes content keys and a
 * record's name is not one, so on run 334be287 all eighteen bouquets' pages
 * said "Flowers — Cỏ May", in a search result and on every shared link. The
 * walk reports a record's page whose tab does not carry its name.
 *
 *   const { item } = useRecord<Product>("products", id);
 *   useRecordMeta(item);
 *
 * With a price it also writes the schema.org Product a search engine shows a
 * price from, in the site's own currency.
 */
export function useRecordMeta(record: RecordMeta | null | undefined, descriptionKey?: string) {
  const fallback = useContent(descriptionKey ?? "site.description");
  const site = useContent("site.name");
  const name = (record?.name || record?.title || "").trim();
  const description = (record?.description || record?.summary || record?.fact || fallback || "").trim().slice(0, 160);
  const image = record?.image ? absolute(record.image) : "";
  const price = typeof record?.price === "number" && Number.isFinite(record.price) ? record.price : undefined;
  const currency = record?.currency;
  useEffect(() => {
    if (!name) return;
    const full = site && site !== name ? `${name} — ${site}` : name;
    document.title = full;
    titled();
    setMeta("name", "description", description);
    setMeta("property", "og:title", full);
    setMeta("property", "og:description", description);
    setMeta("property", "og:image", image);
    setMeta("property", "og:type", price === undefined ? "website" : "product");
    setProductData(price === undefined ? null : {
      "@context": "https://schema.org",
      "@type": "Product",
      name,
      ...(description ? { description } : {}),
      ...(image ? { image } : {}),
      offers: { "@type": "Offer", price, priceCurrency: (currency || siteCurrency()).toUpperCase() },
    });
    return () => setProductData(null);
  }, [name, site, description, image, price, currency]);
}

function absolute(src: string): string {
  try {
    return new URL(src, window.location.origin).href;
  } catch {
    return src;
  }
}

const productDataId = "record-product-data";

function setProductData(data: object | null) {
  document.getElementById(productDataId)?.remove();
  if (!data) return;
  const el = document.createElement("script");
  el.type = "application/ld+json";
  el.id = productDataId;
  el.textContent = JSON.stringify(data).replace(/</g, "\\u003c");
  document.head.appendChild(el);
}

function setMeta(attr: "name" | "property", key: string, value: string) {
  if (!value) return;
  let el = document.head.querySelector<HTMLMetaElement>(`meta[${attr}="${key}"]`);
  if (!el) {
    el = document.createElement("meta");
    el.setAttribute(attr, key);
    document.head.appendChild(el);
  }
  el.content = value;
}

/* EVERY PAGE HAS A TITLE, WHETHER OR NOT IT ASKED FOR ONE.
 *
 * The walk reports a tab that still says index.html's "Site", and a design
 * turn reliably leaves it on a page or three — the policy pages, the bag, the
 * account — because usePageMeta is one line every page must remember. Run
 * a1fd7e47's first walk reported it three times. So the default is the
 * scaffold's, not the page's: <RouteTitle /> (mounted once in main.tsx, AFTER
 * <App />, so its effect runs after every page's own) names the page from its
 * path — "/delivery" is "Delivery — Lửa Nhỏ", "/" is the site's name — unless
 * the page set a title of its own on this path, which always wins. A record's
 * page, titled later when its record arrives, replaces the default then. */
let titledPath = "";

function titled() {
  titledPath = window.location.pathname;
}

/** The title a page gets when it gives none: its last path segment, in words. */
export function routeTitle(pathname: string, site: string): string {
  const last = pathname.split("/").filter(Boolean).pop() ?? "";
  let words = last;
  try {
    words = decodeURIComponent(last);
  } catch {
    // a malformed escape is shown as it is
  }
  words = words.replace(/[-_]+/g, " ").trim();
  if (!words) return site;
  const label = words[0].toUpperCase() + words.slice(1);
  return site && site !== label ? `${label} — ${site}` : label;
}

export function RouteTitle() {
  const { pathname } = useLocation();
  const site = useContent("site.name");
  useEffect(() => {
    if (titledPath === pathname) return;
    const title = routeTitle(pathname, site);
    if (title) document.title = title;
  }, [pathname, site]);
  return null;
}
