/**
 * The API client behind src/data/index.ts: every request the data hooks and
 * writes send, and how a Query becomes the parameters of
 * GET /v1/<collection> (docs/architecture/services.md, "Site data").
 *
 * The base is the scaffold's own contract: VITE_API_URL, else "/api" (the
 * edge strips it). Every hook request goes through track() (src/lib/first-data.ts)
 * so the first load waits for it; a write is a click, not first data, and does not.
 */
import type { Filter, Query, Row } from "../data";
import { track } from "./first-data";

export const apiBase: string = import.meta.env.VITE_API_URL ?? "/api";

/** The most records the API answers in one page, whatever is asked. */
export const MAX_LIMIT = 100;

const LOAD_FAILED = "The data could not be loaded.";

export interface Answer<T> {
  status: number;
  ok: boolean;
  body: T | null;
}

export interface PageOf {
  items: Row[];
  total: number;
  page: number;
  limit: number;
}

export async function call<T>(
  method: string,
  path: string,
  init: { json?: unknown; form?: FormData; signal?: AbortSignal } = {},
): Promise<Answer<T>> {
  const headers: Record<string, string> = { Accept: "application/json" };
  let body: BodyInit | undefined;
  if (init.json !== undefined) {
    headers["Content-Type"] = "application/json";
    body = JSON.stringify(init.json);
  } else if (init.form) {
    body = init.form;
  }
  const res = await fetch(`${apiBase}/v1${path}`, { method, headers, body, credentials: "include", signal: init.signal });
  let parsed: unknown = null;
  if (res.status !== 204) {
    try {
      parsed = await res.json();
    } catch {
      parsed = null;
    }
  }
  return { status: res.status, ok: res.ok, body: parsed as T | null };
}

/** The server's own words for what went wrong, with the fields it names. */
export function failure(answer: Answer<unknown>, fallback: string): Error {
  const sent = (answer.body as { error?: { message?: string; details?: { field?: string }[] } } | null)?.error;
  const fields = [...new Set((sent?.details ?? []).map((d) => d.field).filter(Boolean))];
  const message = sent?.message ?? fallback;
  return new Error(fields.length > 0 ? `${message} (${fields.join(", ")})` : message);
}

export function asError(err: unknown): Error {
  return err instanceof Error ? err : new Error(LOAD_FAILED);
}

/** A write: the saved record, or an Error carrying the server's message. */
export async function write<T>(method: string, path: string, init: { json?: unknown; form?: FormData } = {}): Promise<T | null> {
  const answer = await call<T>(method, path, init);
  if (!answer.ok) throw failure(answer, "The change was not saved.");
  return answer.body;
}

const given = (v: unknown) => v !== undefined && v !== null && v !== "";

function addFilter(p: URLSearchParams, key: string, value: Filter | undefined) {
  if (!given(value)) return;
  if (Array.isArray(value)) {
    for (const one of value as (string | number)[]) if (given(one)) p.append(key, String(one));
  } else if (typeof value === "object") {
    const range = value as { from?: string | number; to?: string | number };
    if (given(range.from)) p.set(`${key}_from`, String(range.from));
    if (given(range.to)) p.set(`${key}_to`, String(range.to));
  } else {
    p.set(key, String(value));
  }
}

/** The whole Query as the API's parameters; the browser filters nothing itself. */
export function params(query: Query, page: number, limit: number): string {
  const p = new URLSearchParams({ page: String(page), limit: String(limit) });
  for (const [key, value] of Object.entries(query.where ?? {})) addFilter(p, key, value);
  if (query.q?.trim()) p.set("q", query.q.trim());
  if (query.search && query.search.length > 0) p.set("search", query.search.join(","));
  if (query.sort) p.set("sort", query.sort);
  return p.toString();
}

export async function loadPage(name: string, query: Query, page: number, limit: number, signal?: AbortSignal): Promise<PageOf> {
  const answer = await track(call<PageOf>("GET", `/${name}?${params(query, page, limit)}`, { signal }));
  if (!answer.ok || !answer.body) throw failure(answer, LOAD_FAILED);
  return answer.body;
}

/** One record, or undefined when the API says there is none. */
export async function loadOne(name: string, id: string, signal?: AbortSignal): Promise<Row | undefined> {
  const answer = await track(call<Row>("GET", `/${name}/${encodeURIComponent(id)}`, { signal }));
  if (answer.status === 404) return undefined;
  if (!answer.ok || !answer.body) throw failure(answer, LOAD_FAILED);
  return answer.body;
}

export interface Fetched {
  rows: Row[];
  total: number;
  page: number;
}

/**
 * What a list shows. With `paged`, that page alone — and the last page when
 * the filter narrowed while the visitor stood beyond it. Without, pages 1 to
 * `upTo` appended, which is how a list is asked again after a write.
 */
export async function fetchRows(
  name: string, query: Query, paged: number, upTo: number, limit: number, signal: AbortSignal,
): Promise<Fetched> {
  if (paged > 0) {
    let page = paged;
    let r = await loadPage(name, query, page, limit, signal);
    if (r.items.length === 0 && r.total > 0 && page > 1) {
      page = Math.ceil(r.total / limit);
      r = await loadPage(name, query, page, limit, signal);
    }
    return { rows: r.items, total: r.total, page };
  }
  let rows: Row[] = [];
  let total = 0;
  for (let p = 1; p <= upTo; p++) {
    const r = await loadPage(name, query, p, limit, signal);
    rows = rows.concat(r.items);
    total = r.total;
    if (rows.length >= total) break;
  }
  return { rows, total, page: 1 };
}
