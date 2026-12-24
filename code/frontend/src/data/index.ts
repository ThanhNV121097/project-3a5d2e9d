/**
 * The site's records — drinks, venues, menu items, meetups, survey answers and
 * orders — live in the database and are read ONLY through these hooks:
 *
 *   GET <base>/v1/<name>?page=&limit=&sort=&q=&search=&<field>=<value> → { items, total, page, limit }
 *   GET <base>/v1/<name>/<id>                                         → the record
 *
 * with base import.meta.env.VITE_API_URL ?? "/api" (src/lib/site-data.ts).
 * Search, filters and order are answered by the database: a page holds twelve
 * records, and a filter run over those twelve finds nothing on the others, so
 * the browser never filters or sorts what it has loaded. The fields are
 * described in schema.json.
 *
 * Every request a hook makes goes through track() (src/lib/first-data.ts), so
 * on the first load the page's content waits, hidden, until the records are
 * in. A write (saveRecord, deleteRecord, uploadPicture) goes with the session
 * cookie and, once it is accepted, every hook reading that collection asks
 * again: the site, the management area and the database show one record.
 */
import { useCallback, useEffect, useMemo, useReducer, useRef, useState, useSyncExternalStore } from "react";
import schemaFile from "./schema.json";
import { track } from "../lib/first-data";
import { MAX_LIMIT, asError, fetchRows, loadOne, loadPage, write } from "../lib/site-data";

/** Where a record came from: the owner's own data, a page on the web, an assumption, or the app. */
export type Source = "owner" | "assumed" | "app" | `web:${string}`;

export interface Row {
  id: string;
  _source?: Source;
  [field: string]: unknown;
}

export interface Field {
  key: string;
  label?: string;
  /** text | longtext | number | price | image | url | bool | ref:<collection> | list */
  type: string;
  currency?: string;
  /**
   * A closed set of values — a status, a size, a kind: ["draft", "live"], or
   * [["draft", "Draft"], ["live", "On sale"]] where the label differs. The
   * management area draws it as a list to choose from and a badge in a table,
   * instead of a box to type "live" into.
   */
  options?: readonly (string | readonly [string, string])[];
  /** A value only the design reads — a swatch token, a layout hint. Never
   *  shown on a management form: it is not the owner's content. */
  hidden?: boolean;
  /** Which tab of the record's page the field sits on. */
  section?: string;
  /** Saving is refused while this is empty. */
  required?: boolean;
  /** The most characters a text value may hold. The form stops typing there
   *  and the backend refuses longer; without it the type's own cap applies
   *  (src/lib/forms.ts MAX_LENGTH). */
  max?: number;
  /** One line under the control, for what a label cannot say. */
  hint?: string;
  /** Shown on the management form and never typed into: what the site works
   *  out (an order's total), what happened (when it was placed). A total the
   *  owner can retype is a total that no longer adds up. */
  readonly?: boolean;
}

export interface Collection {
  label?: string;
  fields: Field[];
}

export const schema = schemaFile as { collections: Record<string, Collection> };

/** The long-data pass's filler (stretched, below). Declared before anything
 *  reads it: read before its line, a const is a ReferenceError. */
export const LONG_WORD = "Supercalifragilisticexpialidocious";
const LONG_TAIL = ` ${LONG_WORD} with a far longer name than this place was drawn for, and more words after it`;

/**
 * THE WALK'S LONG-DATA PASS (apprun/uiwalk_checks_long.go). The design's
 * records are the examples it was drawn around; the owner's are not. With
 * `agentteam:long-data` in localStorage every text a record shows is made as
 * long as its field allows, with one word too long for any line, so the walk
 * can see what a long name does to a card, a table and a page.
 */
function flag(name: string): boolean {
  try {
    return typeof localStorage !== "undefined" && localStorage.getItem(name) === "1";
  } catch {
    return false;
  }
}

export function stretched(all: Record<string, Row[]>): Record<string, Row[]> {
  const out: Record<string, Row[]> = {};
  for (const [name, rows] of Object.entries(all)) {
    const fields = (schema.collections[name]?.fields ?? []).filter((f) =>
      (f.type === "text" || f.type === "longtext") && !f.hidden && !f.options && !f.key.startsWith("_") &&
      !f.key.endsWith("_at") && f.key !== "id");
    out[name] = rows.map((row) => {
      const next: Row = { ...row };
      for (const f of fields) {
        const v = row[f.key];
        if (typeof v !== "string" || !v.trim() || /^(\/|https?:|#|var\()/.test(v)) continue;
        const limit = Math.min(f.max ?? (f.type === "longtext" ? 600 : 200), f.type === "longtext" ? 600 : 200);
        let long = v + LONG_TAIL;
        while (long.length < limit) long += LONG_TAIL;
        next[f.key] = long.slice(0, limit);
      }
      return next;
    });
  }
  return out;
}

/**
 * THE WALK'S SLOW-DATA PASS (apprun/uiwalk_checks_shift.go). With
 * `agentteam:slow-data` in localStorage every hook answers as the API does at
 * first — nothing, and loading — for SLOW_DATA_MS, so the walk can measure how
 * far the page moves when the records land.
 */
export const SLOW_DATA_MS = 1200;

let arrived = !flag("agentteam:slow-data");

const listeners = new Set<() => void>();
const versions = new Map<string, number>();
let store: Record<string, Row[]> = {};
// The Studio's frame draws the rows it is sent and asks the API for nothing.
const canvas = typeof window !== "undefined" && new URLSearchParams(window.location.search).has("canvas");
const sentByStudio = new Set<string>();

function notify() {
  listeners.forEach((l) => l());
}

function subscribe(l: () => void) {
  listeners.add(l);
  return () => {
    listeners.delete(l);
  };
}

if (!arrived) {
  void track(new Promise<void>((resolve) => window.setTimeout(() => {
    arrived = true;
    notify();
    resolve();
  }, SLOW_DATA_MS)));
}

/** The records loaded so far, per collection, merged by id. */
export function collections(): Record<string, Row[]> {
  return store;
}

/** The Studio's unsaved edits, shown live in its frame. */
export function setCollection(name: string, rows: Row[]) {
  store = { ...store, [name]: rows };
  if (canvas) sentByStudio.add(name);
  notify();
}

function remember(name: string, rows: Row[]) {
  const byId = new Map((store[name] ?? []).map((r) => [r.id, r] as const));
  for (const r of rows) byId.set(r.id, r);
  store = { ...store, [name]: [...byId.values()] };
}

/** After a write every hook reading the collection asks again. A menu item
 *  moves its venue's "drinks from", which the venue's record carries. */
function invalidate(name: string) {
  for (const n of name === "menu_items" ? [name, "venues"] : [name]) versions.set(n, (versions.get(n) ?? 0) + 1);
  notify();
}

/** Asks every hook reading a collection to read it again, for a write another module made. */
export function refresh(name: string): void {
  invalidate(name);
}

let made = 0;

/** A new record's id: a counter as well as the time, so two in one millisecond differ.
 *  The server makes the real id; this is for a form that needs a key before saving. */
export function newId(collection: string): string {
  made += 1;
  return `${collection}-${Date.now().toString(36)}-${made}`;
}

/** The fields of a row the server accepts: the schema's writable ones, plus where it came from. */
function writable(name: string, row: Row): Record<string, unknown> {
  const out: Record<string, unknown> = {};
  for (const f of schema.collections[name]?.fields ?? []) {
    if (!f.readonly && row[f.key] !== undefined) out[f.key] = row[f.key];
  }
  if (row._source !== undefined) out._source = row._source;
  return out;
}

/** Adds (no id) or replaces (an id) a record, and answers it as stored. Throws the server's message when refused. */
export async function saveRecord(name: string, row: Row): Promise<Row> {
  const id = typeof row.id === "string" ? row.id : "";
  const path = id ? `/${name}/${encodeURIComponent(id)}` : `/${name}`;
  const saved = await write<Row>(id ? "PUT" : "POST", path, { json: writable(name, row) });
  invalidate(name);
  return saved ?? row;
}

export async function deleteRecord(name: string, id: string): Promise<void> {
  await write<null>("DELETE", `/${name}/${encodeURIComponent(id)}`);
  store = { ...store, [name]: (store[name] ?? []).filter((r) => r.id !== id) };
  invalidate(name);
}

/** Keeps a picture and answers the URL a record stores for it. */
export async function uploadPicture(file: File): Promise<string> {
  const form = new FormData();
  form.append("file", file);
  const saved = await write<{ url: string }>("POST", "/uploads", { form });
  if (!saved?.url) throw new Error("The picture was not saved.");
  return saved.url;
}

/**
 * One condition on a field. A plain value is an exact match; a list is "any
 * of" (a status filter with three boxes ticked); a range is from/to
 * inclusive, for dates and prices.
 *
 * An empty value — "", an empty list, a range with neither end — filters
 * nothing. A filter the person has not set yet must not empty the table.
 */
export type Filter =
  | string
  | number
  | boolean
  | readonly (string | number)[]
  | { from?: string | number; to?: string | number };

export interface Query {
  /** Records whose field matches, e.g. { category: "iphone", status: ["pending", "rejected"] }. */
  where?: Record<string, Filter | undefined>;
  /** Free text, matched against `search` fields — accents and case ignored. */
  q?: string;
  /** Which fields `q` searches. Every text field when not given. */
  search?: readonly string[];
  /** "price" ascending, "-created_at" descending. */
  sort?: string;
  /**
   * The page to return, 1-based. Given, `items` is THAT page alone — the
   * shape a table needs. Left out, `items` grows with loadMore(), which is
   * what a catalogue's "Show more" needs.
   */
  page?: number;
  /** How many a page holds (the API answers at most 100). */
  pageSize?: number;
}

// A collection with a ref field shows the referenced record's name, and the
// management area reads it from collections(): the first list of such a
// collection loads the first page of each collection it points at.
const preloaded = new Set<string>();

async function preloadRefs(name: string): Promise<void> {
  const targets = (schema.collections[name]?.fields ?? [])
    .map((f) => (f.type.startsWith("ref:") ? f.type.slice(4) : ""))
    .filter((t) => t && !preloaded.has(t) && !sentByStudio.has(t));
  await Promise.all(targets.map(async (t) => {
    preloaded.add(t);
    try {
      remember(t, (await loadPage(t, {}, 1, MAX_LIMIT)).items);
    } catch {
      preloaded.delete(t);
    }
  }));
}

interface Loaded {
  rows: Row[];
  total: number;
  page: number;
  error: Error | null;
  loading: boolean;
}

const START: Loaded = { rows: [], total: 0, page: 1, error: null, loading: true };
const NONE: Row[] = [];

function useVersion(name: string): number {
  return useSyncExternalStore(subscribe, () => versions.get(name) ?? 0, () => 0);
}

function useArrived(): boolean {
  return useSyncExternalStore(subscribe, () => arrived, () => true);
}

/** The pages the API has answered for one query, kept as the answer to the
 *  latest request only: a query that changed, or an unmount, drops the old one. */
function useRows(name: string, query: Query, limit: number, paged: number) {
  const version = useVersion(name);
  const [, redraw] = useReducer((n: number) => n + 1, 0);
  const [state, setState] = useState<Loaded>(START);
  const fed = useRef({ key: "", pages: 1 });
  const latest = useRef(0);
  const current = useRef(query);
  current.current = query;
  const key = JSON.stringify([name, query.where ?? {}, query.q ?? "", query.search ?? null, query.sort ?? "", limit, paged]);

  useEffect(() => {
    if (sentByStudio.has(name)) return undefined;
    const mine = ++latest.current;
    const ctl = new AbortController();
    const again = fed.current.key === key;
    if (!again) {
      setState(START);
      fed.current = { key, pages: 1 };
    }
    fetchRows(name, current.current, paged, fed.current.pages, limit, ctl.signal).then(
      (r) => {
        if (mine !== latest.current) return;
        remember(name, r.rows);
        setState({ rows: r.rows, total: r.total, page: r.page, error: null, loading: false });
      },
      (err) => {
        if (mine !== latest.current || ctl.signal.aborted) return;
        setState((prev) => ({ ...(again ? prev : START), error: asError(err), loading: false }));
      },
    );
    void preloadRefs(name).then(redraw);
    return () => ctl.abort();
  }, [key, version, name, limit, paged]);

  const loadMore = useCallback(() => {
    if (paged > 0 || state.loading || state.rows.length >= state.total) return;
    const mine = latest.current;
    const next = fed.current.pages + 1;
    setState((p) => ({ ...p, loading: true }));
    loadPage(name, current.current, next, limit).then(
      (r) => {
        if (mine !== latest.current) return;
        fed.current.pages = next;
        remember(name, r.items);
        setState((p) => {
          const have = new Set(p.rows.map((x) => x.id));
          return { ...p, rows: [...p.rows, ...r.items.filter((x) => !have.has(x.id))], total: r.total, loading: false };
        });
      },
      (err) => {
        if (mine === latest.current) setState((p) => ({ ...p, error: asError(err), loading: false }));
      },
    );
  }, [name, limit, paged, state.loading, state.rows.length, state.total]);

  return { state, loadMore };
}

/**
 * A page at a time: `items` grows by `pageSize` with each `loadMore()` — wire
 * it to a "Show more" button or an IntersectionObserver for lazy loading.
 *
 * Returns { items, total, pages, page, hasMore, loading, error, loadMore }:
 * - `items` — the page asked for, or the records loaded so far;
 * - `total` — how many records match in all, loaded or not. A count the
 *   visitor reads ("24 products", "1–20 of 137") is `total`, never
 *   `items.length`, which is only the page: it is the API's `total`;
 * - `pages` — how many pages of `pageSize` those matches make;
 * - `page` — the page `items` holds, clamped into range: a filter narrowed
 *   while standing on page 7 shows the last page, not an empty table;
 * - `error` — why the last request failed; the list is then empty (or, for a
 *   failed `loadMore`, what was already shown).
 *
 * Pass `page` for a dashboard list — a table's footer is "1–20 of 137" with
 * numbers to click — and leave it out for a catalogue, where `loadMore()`
 * appends the next page to the ones already shown.
 */
// T is the record's shape as the page reads it. Any shape with an id will do —
// an interface included: `T extends Row` asked for Row's index signature,
// which no interface has, and a design turn spent 24 builds on the error.
export function useCollection<T extends { id: string } = Row>(name: string, query: Query = {}) {
  const limit = Math.min(Math.max(1, Math.floor(query.pageSize ?? 12)), MAX_LIMIT);
  const paged = query.page === undefined ? 0 : Math.max(1, Math.floor(query.page));
  const ready = useArrived();
  const everything = useSyncExternalStore(subscribe, () => store, () => store);
  const { state, loadMore } = useRows(name, query, limit, paged);
  const drawn = sentByStudio.has(name);
  const all = drawn ? everything[name] ?? NONE : state.rows;
  const total = drawn ? all.length : state.total;
  const pages = Math.max(1, Math.ceil(total / limit));
  const page = drawn ? Math.min(paged || 1, pages) : state.page;
  const shown = drawn && paged > 0 ? all.slice((page - 1) * limit, page * limit) : all;
  const rows = useMemo(() => (flag("agentteam:long-data") ? stretched({ [name]: shown })[name] : shown), [name, shown]);
  return {
    items: (ready ? rows : NONE) as unknown as T[],
    total,
    pages,
    page,
    hasMore: paged === 0 && rows.length < total,
    loading: !drawn && (state.loading || !ready),
    error: drawn ? null : state.error,
    loadMore,
  };
}

/** One record by id: no item (and no error) when there is none. */
export function useRecord<T extends { id: string } = Row>(name: string, id: string | undefined) {
  const version = useVersion(name);
  const ready = useArrived();
  const everything = useSyncExternalStore(subscribe, () => store, () => store);
  const [state, setState] = useState<{ id?: string; item?: Row; loading: boolean; error: Error | null }>({ loading: true, error: null });

  useEffect(() => {
    if (!id || sentByStudio.has(name)) {
      setState({ loading: false, error: null });
      return undefined;
    }
    const ctl = new AbortController();
    setState((p) => (p.id === id ? p : { id, loading: true, error: null }));
    loadOne(name, id, ctl.signal).then(
      (item) => setState({ id, item, loading: false, error: null }),
      (err) => {
        if (!ctl.signal.aborted) setState({ id, loading: false, error: asError(err) });
      },
    );
    return () => ctl.abort();
  }, [name, id, version]);

  const drawn = sentByStudio.has(name);
  const item = drawn ? (everything[name] ?? NONE).find((r) => r.id === id) : state.item;
  return { item: item as unknown as T | undefined, loading: !drawn && !!id && (state.loading || !ready), error: drawn ? null : state.error };
}
