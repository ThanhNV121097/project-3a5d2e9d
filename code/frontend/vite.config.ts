import tailwindcss from "@tailwindcss/vite";
import { defineConfig, type Plugin } from "vite";
import react from "@vitejs/plugin-react";
import { existsSync, readdirSync, readFileSync, writeFileSync } from "node:fs";
import { sizedBackgrounds } from "./build/sized-backgrounds";

// Served by `vite preview` behind the workspace's edge proxy, so every URL
// is host-relative and the app never assumes a port.

/**
 * sitemap.xml and robots.txt, from design/pages.json.
 *
 * The owner's form offers SEO — "SEO-friendly URLs, meta tags, sitemaps" —
 * and a run that chose it shipped meta tags and no sitemap, because a sitemap
 * is the one part of SEO that is not written while writing a page: nothing on
 * screen is missing without it, so nobody notices. It is also the part a
 * build can do by itself, from a list it already has.
 *
 * design/pages.json IS that list, and it is the only reliable one. The first
 * version of this read `<Route path="…">` out of src/App.tsx and found
 * nothing at all on a 28-page design, because that design built its routes
 * from an array — `{SITE.map(([path, Page]) => <Route path={path} …/>)}` —
 * which is perfectly ordinary React and invisible to a regex. A check keyed
 * on a shape a model may or may not write is a check that is off for the next
 * design. The page list is written by contract: the drawer, the walk and the
 * Studio all read it. App.tsx is kept only as a fallback for a design that
 * has not written the list yet.
 *
 * Only pages a stranger arriving from a search should land on. Pages behind
 * sign-in and the management area are left out — a crawler cannot reach them,
 * and listing them publishes the address of somebody's dashboard (run
 * 334be287 listed /admin/sign-in) — and so are the steps of a purchase and the
 * account's doors, which are nobody's search result.
 *
 * A pattern like /shop/:id is a page per RECORD, and those are the pages a
 * shop is searched for — that run's sitemap had none of its eighteen
 * bouquets. Its `example` names one record ("/shop/blush-rose"); the record
 * carrying that value in a field is found in src/data, and every record of
 * that collection is listed by the same field.
 *
 * Every address is written as `{{origin}}/path`, and the server that serves
 * the file fills in the site's own address as it answers (nginx's sub_filter
 * in the Dockerfile, the workspace's spaHandler): a sitemap's <loc> must be a
 * whole URL, and the site does not know its own domain when it is built.
 */
export const ORIGIN = "{{origin}}";

function sitemap(): Plugin {
  return {
    name: "sitemap",
    apply: "build",
    closeBundle() {
      const paths = publicPaths();
      if (paths.length === 0) return;
      const urls = paths.map((p) => `  <url><loc>${ORIGIN}${xml(p)}</loc></url>`).join("\n");
      writeFileSync("dist/sitemap.xml",
        `<?xml version="1.0" encoding="UTF-8"?>\n<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">\n${urls}\n</urlset>\n`);
      writeFileSync("dist/robots.txt", `User-agent: *\nAllow: /\nDisallow: /admin\nSitemap: ${ORIGIN}/sitemap.xml\n`);
    },
  };
}

interface PlannedPage {
  path?: string;
  example?: string;
  auth?: boolean;
  dashboard?: boolean;
  sitemap?: boolean;
}

/** A segment that marks a page nobody should land on from a search. */
const PRIVATE_SEGMENT = /^(admin|account|accounts|bag|cart|basket|checkout|order|orders|sign-in|signin|sign-up|signup|register|login|log-in|logout|reset-password|forgot-password)$/i;

/** The pages a crawler should list, sorted, from the page list or from App.tsx. */
// design/pages.json from the repository, or the copy the image build is handed:
// an image is built with code/frontend as its whole context, where ../../design
// does not exist, and without the list no record has an address in the sitemap
// (publish.yml and container.yml copy it in as design-pages.json).
const PAGE_LISTS = ["../../design/pages.json", "design-pages.json"];

// Where the records are once they live in the database. The data story moves
// every src/data/<collection>.json into a seed migration and deletes the file,
// so a sitemap read from src/data alone lost every record's page on every site
// with a backend — Mây Spa's listed none of its eight treatments. The image is
// built with code/frontend as its whole context, so publish.yml and
// container.yml hand the migrations in as seed-records.sql (gitignored).
const SEED_SOURCES = ["../backend/migrations", "seed-records.sql"];

export function publicPaths(dataDir = "src/data", pagesFile: string | string[] = PAGE_LISTS, appFile = "src/App.tsx",
  seedSources: string[] = SEED_SOURCES): string[] {
  const out = new Set<string>();
  const hidden = (p: string) => p.split("/").some((seg) => PRIVATE_SEGMENT.test(seg));
  const keep = (p: string | undefined) => {
    if (!p) return;
    const path = p.startsWith("/") ? p : `/${p}`;
    if (!hidden(path)) out.add(path);
  };
  const list = readPageList(Array.isArray(pagesFile) ? pagesFile : [pagesFile]);
  if (list.length > 0) {
    const records = readRecords(dataDir);
    for (const [name, rows] of readSeedRecords(seedSources)) if (!records.has(name)) records.set(name, rows);
    for (const p of list) {
      if (!p.path || p.auth || p.dashboard || p.sitemap === false || p.path.includes("*")) continue;
      if (p.path.includes(":")) recordPaths(p.path, p.example, records).forEach(keep);
      else keep(p.path);
    }
  } else {
    try {
      const app = readFileSync(appFile, "utf8");
      for (const m of app.matchAll(/<Route\b[^>]*\bpath=["']([^"']+)["']/g)) {
        if (!m[1].includes(":") && !m[1].includes("*")) keep(m[1]);
      }
    } catch {
      return []; // nothing to list, and a build must never fail for it
    }
  }
  return [...out].sort();
}

/** The first page list that exists, or none: not written yet, or not reachable from here. */
function readPageList(files: string[]): PlannedPage[] {
  const file = files.find((f) => existsSync(f));
  if (!file) return [];
  try {
    const doc: unknown = JSON.parse(readFileSync(file, "utf8"));
    return (Array.isArray(doc) ? doc : ((doc as { pages?: unknown[] }).pages ?? [])) as PlannedPage[];
  } catch {
    return [];
  }
}

type Row = Record<string, unknown>;

function readRecords(dir: string): Map<string, Row[]> {
  const out = new Map<string, Row[]>();
  let names: string[] = [];
  try {
    names = readdirSync(dir).filter((n) => n.endsWith(".json") && n !== "schema.json");
  } catch {
    return out;
  }
  for (const name of names) {
    try {
      const doc: unknown = JSON.parse(readFileSync(`${dir}/${name}`, "utf8"));
      const rows = Array.isArray(doc) ? doc : (doc as { items?: unknown[] }).items;
      if (Array.isArray(rows)) out.set(name.replace(/\.json$/, ""), rows.filter((r): r is Row => !!r && typeof r === "object"));
    } catch {
      // One unreadable file costs its own pages, never the sitemap.
    }
  }
  return out;
}

/** The rows of every `INSERT INTO <table> (<columns>) VALUES (…), (…)` in the
 *  seed SQL, by table. Only plain values are read — a quoted string, a number,
 *  true, false, NULL; anything else (an ARRAY[…], a cast) is kept as its text,
 *  which is enough to find a record by its id or slug. Never throws. */
export function readSeedRecords(sources: string[]): Map<string, Row[]> {
  const out = new Map<string, Row[]>();
  for (const src of sources) {
    let files: string[] = [];
    try {
      files = existsSync(src) && !src.endsWith(".sql")
        ? readdirSync(src).filter((n) => n.endsWith(".up.sql")).sort().map((n) => `${src}/${n}`)
        : existsSync(src) ? [src] : [];
    } catch {
      continue;
    }
    for (const file of files) {
      try {
        for (const [table, rows] of parseInserts(readFileSync(file, "utf8"))) {
          out.set(table, [...(out.get(table) ?? []), ...rows]);
        }
      } catch {
        // One unreadable file costs its own pages, never the sitemap.
      }
    }
  }
  return out;
}

export function parseInserts(sql: string): Map<string, Row[]> {
  const out = new Map<string, Row[]>();
  const head = /INSERT\s+INTO\s+("?[\w.]+"?)\s*\(([^)]*)\)\s*VALUES\s*/gi;
  let m: RegExpExecArray | null;
  while ((m = head.exec(sql))) {
    const table = m[1].replace(/"/g, "").split(".").pop() as string;
    const cols = m[2].split(",").map((c) => c.trim().replace(/"/g, ""));
    let i = head.lastIndex;
    const rows: Row[] = [];
    // Tuples until the statement ends.
    for (;;) {
      while (i < sql.length && /\s/.test(sql[i])) i++;
      if (sql[i] !== "(") break;
      const [values, next] = tuple(sql, i);
      i = next;
      const row: Row = {};
      cols.forEach((c, k) => { row[c] = values[k]; });
      rows.push(row);
      while (i < sql.length && /\s/.test(sql[i])) i++;
      if (sql[i] !== ",") break;
      i++;
    }
    head.lastIndex = i;
    if (rows.length) out.set(table, [...(out.get(table) ?? []), ...rows]);
  }
  return out;
}

/** One parenthesised tuple starting at `at`: its top-level values and the index after it. */
function tuple(sql: string, at: number): [unknown[], number] {
  const values: unknown[] = [];
  let depth = 0, cur = "", quoted: string | null = null, i = at;
  const push = () => {
    const t = cur.trim();
    if (quoted !== null && /^'.*'(::[\w[\] ]+)?$/s.test(t)) values.push(quoted);
    else if (/^-?\d+(\.\d+)?$/.test(t)) values.push(Number(t));
    else if (/^(true|false)$/i.test(t)) values.push(t.toLowerCase() === "true");
    else if (/^null$/i.test(t)) values.push(null);
    else values.push(t);
    cur = ""; quoted = null;
  };
  for (; i < sql.length; i++) {
    const ch = sql[i];
    if (ch === "'") {
      let j = i + 1, text = "";
      for (; j < sql.length; j++) {
        if (sql[j] === "'" && sql[j + 1] === "'") { text += "'"; j++; continue; }
        if (sql[j] === "'") break;
        text += sql[j];
      }
      if (depth === 1 && cur.trim() === "") quoted = text;
      cur += sql.slice(i, j + 1);
      i = j;
      continue;
    }
    if (ch === "(" || ch === "[") { depth++; if (depth === 1) continue; }
    if (ch === ")" || ch === "]") {
      depth--;
      if (depth === 0) { push(); return [values, i + 1]; }
    }
    if (ch === "," && depth === 1) { push(); continue; }
    cur += ch;
  }
  return [values, i];
}

const UNLISTED = new Set(["draft", "hidden", "archived", "deleted", "unlisted"]);

/**
 * Every record's page of a one-parameter pattern, found through its example:
 * "/shop/:id" with example "/shop/blush-rose" is the collection holding a
 * record whose field equals "blush-rose", listed by that field. Nothing when
 * the example names no record — one guessed page is worse than none.
 */
export function recordPaths(pattern: string, example: string | undefined, records: Map<string, Row[]>): string[] {
  const parts = pattern.split("/");
  const params = parts.filter((s) => s.startsWith(":"));
  if (params.length !== 1 || !example) return [];
  const at = parts.findIndex((s) => s.startsWith(":"));
  const sample = example.split("?")[0].split("/");
  if (sample.length !== parts.length) return [];
  const value = decodeURIComponent(sample[at] ?? "");
  if (!value) return [];
  for (const [, rows] of records) {
    for (const key of ["slug", "id", ...Object.keys(rows[0] ?? {})]) {
      if (!rows.some((r) => String(r[key] ?? "") === value)) continue;
      return rows
        .filter((r) => r[key] !== undefined && r[key] !== null && r[key] !== "" && !UNLISTED.has(String(r.status ?? "").toLowerCase()))
        .slice(0, 5000)
        .map((r) => parts.map((s, i) => (i === at ? encodeURIComponent(String(r[key])) : s)).join("/"));
    }
  }
  return [];
}

function xml(s: string): string {
  return s.replace(/&/g, "&amp;").replace(/</g, "&lt;").replace(/>/g, "&gt;");
}

/** CSS backgrounds of the site's own pictures, sized for phones in the built
 *  stylesheet (build/sized-backgrounds.ts) — only when the copies are made. */
function backgrounds(): Plugin {
  return {
    name: "sized-backgrounds",
    apply: "build",
    generateBundle(_options, bundle) {
      if (process.env.VITE_PICTURE_SIZES !== "1") return;
      for (const file of Object.values(bundle)) {
        if (file.type === "asset" && file.fileName.endsWith(".css")) {
          file.source = sizedBackgrounds(String(file.source));
        }
      }
    },
  };
}

export default defineConfig({
  plugins: [tailwindcss(), react(), sitemap(), backgrounds()],
  base: "/",
  preview: { allowedHosts: true },
  server: { allowedHosts: true },
});
