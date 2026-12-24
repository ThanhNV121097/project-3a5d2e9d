import { useSyncExternalStore } from "react";
import { demoMode } from "./demo";

/**
 * Who is signed in, on this browser, as the server knows it.
 *
 * The cookie that proves it is HttpOnly, so the page cannot read it: the
 * server is asked once (GET /v1/sessions/current, which answers null rather
 * than 401 for a visitor) and again when the window regains focus, so a
 * sign-out in another tab shows here. signIn only RECORDS what the server
 * just answered; the cookie came with that answer.
 *
 *   useSession()          the visitor signed in, or null. Every component
 *                         that reads it draws again the moment it changes.
 *   useSessionReady()     false until the server has been asked, so a guarded
 *                         page neither flashes nor redirects on a reload.
 *   signIn(email, name?, role?)  records a sign-in the server accepted.
 *   signOut()             signs out here at once and on the server.
 *   sessionLost()         the server answered 401 to a guarded call.
 *
 * In demo mode (the Studio, the walk) a visitor the tool wrote to
 * localStorage "agentteam:session" is the session, and nothing is asked.
 */

export interface Session {
  email: string;
  name: string;
  /** "organizer" or "admin"; absent on a demo visitor. */
  role?: string;
}

const apiBase: string = import.meta.env.VITE_API_URL ?? "/api";
const DEMO_KEY = "agentteam:session";
/**
 * What this tab last knew of an admin, so a reload while the server cannot say (the database is down) still
 * reaches the management pages, whose own requests are refused and which read "Nothing yet". It is only a hint
 * for drawing: every figure and every write is still checked by the server against the cookie.
 */
const ADMIN_HINT_KEY = "chot:admin-hint";
/** A focus does not ask the server again within this long of the last time. */
const REPROBE_MS = 60_000;

interface Store {
  session: Session | null;
  ready: boolean;
}

let store: Store = { session: null, ready: false };
/** Counts what the visitor did here, so an answer that was in flight before it is not applied after. */
let epoch = 0;
let lastProbe = 0;
let started = false;
const listeners = new Set<() => void>();

function emit() {
  listeners.forEach((l) => l());
}

/** "lan.tran@example.com" → "Lan Tran": a name to greet with when none was given. */
function nameFrom(email: string): string {
  const words = email.split("@")[0].split(/[._-]+/).filter(Boolean);
  return words.map((w) => w[0].toUpperCase() + w.slice(1)).join(" ") || email;
}

function parseDemo(raw: string | null): Session | null {
  if (!raw) return null;
  try {
    const v = JSON.parse(raw) as { email?: unknown; name?: unknown; role?: unknown } | null;
    const email = typeof v?.email === "string" ? v.email.trim() : "";
    if (!email) return null;
    const name = typeof v?.name === "string" ? v.name.trim() : "";
    const session: Session = { email, name: name || nameFrom(email) };
    const role = typeof v?.role === "string" ? v.role.trim().toLowerCase() : "";
    if (role) session.role = role;
    return session;
  } catch {
    return null;
  }
}

// The demo visitor as read last, kept while its text is the same: React asks
// for it on every render and must get the same object back when nothing changed.
let lastRaw: string | null | undefined;
let lastDemo: Session | null = null;

function readDemo(): Session | null {
  let raw: string | null = null;
  try {
    raw = localStorage.getItem(DEMO_KEY);
  } catch {
    raw = null;
  }
  if (raw !== lastRaw) {
    lastRaw = raw;
    lastDemo = parseDemo(raw);
  }
  return lastDemo;
}

function snapshot(): Session | null {
  if (demoMode()) {
    const demo = readDemo();
    if (demo) return demo;
  }
  return store.session;
}

function readyNow(): boolean {
  return store.ready || (demoMode() && readDemo() !== null);
}

const same = (a: Session | null, b: Session | null) => a?.email === b?.email && a?.name === b?.name && a?.role === b?.role;

function rememberAdmin(session: Session | null) {
  try {
    if (session?.role === "admin") sessionStorage.setItem(ADMIN_HINT_KEY, JSON.stringify(session));
    else sessionStorage.removeItem(ADMIN_HINT_KEY);
  } catch {
    // Storage refused: the hint is only a convenience.
  }
}

function adminHint(): Session | null {
  try {
    const raw = sessionStorage.getItem(ADMIN_HINT_KEY);
    const v = raw ? (JSON.parse(raw) as { email?: unknown; name?: unknown } | null) : null;
    return typeof v?.email === "string" && typeof v.name === "string" ? { email: v.email, name: v.name, role: "admin" } : null;
  } catch {
    return null;
  }
}

/** The account a session endpoint answers, or null when it answers none. A server that is down throws: it has not said "nobody". */
async function whoAmI(path: string): Promise<Session | null> {
  const res = await fetch(`${apiBase}${path}`, { credentials: "include", headers: { Accept: "application/json" } });
  if (res.status >= 500) throw new Error(`session probe answered ${res.status}`);
  if (!res.ok) return null;
  const body = (await res.json()) as { account?: { email?: unknown; name?: unknown; role?: unknown } | null };
  const a = body.account;
  if (!a || typeof a.email !== "string" || typeof a.name !== "string") return null;
  const session: Session = { email: a.email, name: a.name };
  if (typeof a.role === "string" && a.role) session.role = a.role;
  return session;
}

async function refresh(): Promise<void> {
  const mark = epoch;
  lastProbe = Date.now();
  let next = store.session;
  try {
    // The two doors have two cookies. In the management area only the admin's
    // is asked about, so a browser that also holds an organizer's is still the
    // admin there; everywhere else the organizer's is asked first.
    if (window.location.pathname.startsWith("/admin")) {
      next = await whoAmI("/v1/admin/sessions/current");
    } else {
      next = await whoAmI("/v1/sessions/current");
      if (!next && store.session?.role === "admin") next = await whoAmI("/v1/admin/sessions/current");
    }
    if (window.location.pathname.startsWith("/admin")) rememberAdmin(next);
  } catch {
    // The server could not be asked: what was known stays, and in the management area so does this tab's admin.
    if (!next && window.location.pathname.startsWith("/admin")) next = adminHint();
  }
  if (mark !== epoch) return;
  store = { session: same(next, store.session) ? store.session : next, ready: true };
  emit();
}

function start() {
  if (started) return;
  started = true;
  if (demoMode()) {
    store = { session: null, ready: true };
    return;
  }
  void refresh();
  window.addEventListener("focus", () => {
    if (Date.now() - lastProbe > REPROBE_MS) void refresh();
  });
}

function subscribe(onChange: () => void) {
  listeners.add(onChange);
  start();
  // The Studio's frame setting the visitor.
  const onStorage = (e: StorageEvent) => {
    if (e.key === DEMO_KEY || e.key === null) onChange();
  };
  window.addEventListener("storage", onStorage);
  return () => {
    listeners.delete(onChange);
    window.removeEventListener("storage", onStorage);
  };
}

/** The visitor signed in, or null. */
export function useSession(): Session | null {
  return useSyncExternalStore(subscribe, snapshot, () => null);
}

/** True once the server has said whether anybody is signed in. */
export function useSessionReady(): boolean {
  return useSyncExternalStore(subscribe, readyNow, () => false);
}

/**
 * Records a sign-in the server accepted, as the account it answered. `role` is
 * the role they act as.
 */
export function signIn(email: string, name?: string, role?: string): void {
  const address = email.trim();
  if (!address) return;
  const session: Session = { email: address, name: name?.trim() || nameFrom(address) };
  const acting = role?.trim().toLowerCase();
  if (acting) session.role = acting;
  epoch += 1;
  store = { session, ready: true };
  rememberAdmin(session);
  emit();
}

/**
 * Signs the visitor out here at once, then on the server. A delete that fails
 * leaves a row that expires by itself; the page does not wait for it.
 */
export function signOut(): void {
  const was = store.session;
  epoch += 1;
  store = { session: null, ready: true };
  rememberAdmin(null);
  try {
    if (demoMode()) localStorage.removeItem(DEMO_KEY);
  } catch {
    // Storage refused: nothing was kept there.
  }
  emit();
  const path = was?.role === "admin" ? "/v1/admin/sessions/current" : "/v1/sessions/current";
  fetch(`${apiBase}${path}`, { method: "DELETE", credentials: "include" }).catch(() => undefined);
}

/** The server refused a guarded call with 401: the session is over, and every guarded page redirects. */
export function sessionLost(): void {
  epoch += 1;
  store = { session: null, ready: true };
  rememberAdmin(null);
  emit();
}

/**
 * The role the visitor acts as, lowercased, or "" when nobody is signed in or
 * the site has one kind of visitor.
 */
export function useRole(): string {
  return useSession()?.role ?? "";
}

/**
 * Whether the visitor may enter an area open to `roles`.
 *
 * An empty list is open to anyone signed in. Nobody signed in is never
 * allowed: a role check is not a sign-in check, and a page open to
 * ["supplier"] must refuse a visitor with no role exactly as it refuses a
 * buyer.
 */
export function allowed(session: Session | null, roles?: readonly string[]): boolean {
  if (!session) return false;
  if (!roles || roles.length === 0) return true;
  const role = session.role ?? "";
  return roles.some((r) => r.trim().toLowerCase() === role);
}
