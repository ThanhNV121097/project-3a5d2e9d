import { saveProfile, type Profile } from "./profile";

/**
 * The accounts the server will keep, for the design only: the backend story deletes this file and
 * replaces each function with POST /v1/accounts, POST /v1/sessions and PATCH /v1/accounts/me.
 * A failure comes back as data, the way the server's 409, 401, 429 and an unreachable network do.
 */
export interface Account { email: string; name: string; role: "organizer" }
export type AuthFailure = "EMAIL_TAKEN" | "INVALID_CREDENTIALS" | "RATE_LIMITED" | "UNREACHABLE";
export type AuthResult = { ok: true; account: Account } | { ok: false; code: AuthFailure };

interface Stored { email: string; name: string; secret: string }

const KEY = "chot:accounts";
const LIMIT = 10;
const WINDOW_MS = 15 * 60 * 1000;
const failures = new Map<string, number[]>();

const clean = (email: string) => email.trim().toLowerCase();

/** A stand-in for the salted bcrypt hash: the typed password is never stored as typed. */
function secretOf(email: string, password: string): string {
  let h = 2166136261;
  for (const ch of `${email}\u0000${password}`) h = Math.imul(h ^ ch.codePointAt(0)!, 16777619);
  return (h >>> 0).toString(16);
}

/** "lan.tran@example.com" → "Lan Tran", the name the server gives when none was typed. */
function nameFrom(email: string): string {
  const words = email.split("@")[0].split(/[._-]+/).filter(Boolean);
  return words.map((w) => w[0].toUpperCase() + w.slice(1)).join(" ") || email;
}

function read(): Stored[] {
  const raw = localStorage.getItem(KEY);
  return raw ? (JSON.parse(raw) as Stored[]) : [];
}

const offline = () => typeof navigator !== "undefined" && navigator.onLine === false;
const fail = (code: AuthFailure): AuthResult => ({ ok: false, code });
const accountOf = (s: Stored): Account => ({ email: s.email, name: s.name, role: "organizer" });

export async function createAccount(input: { email: string; name: string; password: string }): Promise<AuthResult> {
  const email = clean(input.email);
  try {
    if (offline()) return fail("UNREACHABLE");
    const all = read();
    if (all.some((a) => a.email === email)) return fail("EMAIL_TAKEN");
    const stored = { email, name: input.name.trim() || nameFrom(email), secret: secretOf(email, input.password) };
    localStorage.setItem(KEY, JSON.stringify([...all, stored]));
    return { ok: true, account: accountOf(stored) };
  } catch {
    return fail("UNREACHABLE");
  }
}

export async function checkCredentials(input: { email: string; password: string }): Promise<AuthResult> {
  const email = clean(input.email);
  try {
    if (offline()) return fail("UNREACHABLE");
    const now = Date.now();
    const recent = (failures.get(email) ?? []).filter((t) => now - t < WINDOW_MS);
    if (recent.length >= LIMIT) return fail("RATE_LIMITED");
    const found = read().find((a) => a.email === email);
    if (found && found.secret === secretOf(email, input.password)) return { ok: true, account: accountOf(found) };
    failures.set(email, [...recent, now]);
    return fail("INVALID_CREDENTIALS");
  } catch {
    return fail("UNREACHABLE");
  }
}

/** The server's PATCH checks: a bank and its number come together, the number is at most 20 digits. */
export async function saveAccountProfile(p: Profile): Promise<boolean> {
  const half = Boolean(p.bank) !== Boolean(p.account);
  if (half || !/^[0-9]{0,20}$/.test(p.account) || p.holder.length > 60 || offline()) return false;
  saveProfile(p);
  return true;
}
