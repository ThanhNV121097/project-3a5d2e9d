import { useEffect, useSyncExternalStore } from "react";
import { demoMode } from "./demo";
import { sessionLost, useSession } from "./session";

/**
 * The organizer's account on the server: sign-up, sign-in, and the details the
 * Account page keeps (the bank account every transfer QR pays into, and how
 * reminders are sent). A failure comes back as data, never thrown: the form
 * draws one line for each.
 */
const apiBase: string = import.meta.env.VITE_API_URL ?? "/api";

export interface Account { email: string; name: string; role: "organizer" }
export type AuthFailure = "EMAIL_TAKEN" | "INVALID_CREDENTIALS" | "RATE_LIMITED" | "UNREACHABLE";
export type AuthResult = { ok: true; account: Account } | { ok: false; code: AuthFailure };

const fail = (code: AuthFailure): AuthResult => ({ ok: false, code });

async function readBody(res: Response): Promise<unknown> {
  try {
    return await res.json();
  } catch {
    return null;
  }
}

/** The first detail code of an error answer, e.g. EMAIL_TAKEN. */
function detailCode(body: unknown): string {
  const details = (body as { error?: { details?: { code?: unknown }[] } } | null)?.error?.details;
  const code = details?.[0]?.code;
  return typeof code === "string" ? code : "";
}

/**
 * A 422 or 400 is stopped first by the form's own required, minLength and
 * maxLength, and a 5xx is the server's, so every outcome the form has no word
 * for is UNREACHABLE: its text ("could not be completed") is true of them all.
 */
async function post(path: string, payload: object, okStatus: number): Promise<AuthResult> {
  try {
    const res = await fetch(`${apiBase}${path}`, {
      method: "POST",
      credentials: "include",
      headers: { "Content-Type": "application/json", Accept: "application/json" },
      body: JSON.stringify(payload),
    });
    const body = await readBody(res);
    if (res.status === okStatus) {
      const a = (body as { account?: { email?: unknown; name?: unknown } } | null)?.account;
      if (a && typeof a.email === "string" && typeof a.name === "string") {
        return { ok: true, account: { email: a.email, name: a.name, role: "organizer" } };
      }
      return fail("UNREACHABLE");
    }
    if (res.status === 429) return fail("RATE_LIMITED");
    if (res.status === 401) return fail("INVALID_CREDENTIALS");
    if (res.status === 409 && detailCode(body) === "EMAIL_TAKEN") return fail("EMAIL_TAKEN");
    return fail("UNREACHABLE");
  } catch {
    return fail("UNREACHABLE");
  }
}

export const createAccount = (input: { email: string; name: string; password: string }): Promise<AuthResult> =>
  post("/v1/accounts", { email: input.email, name: input.name.trim(), password: input.password }, 201);

/** The form's "Your name" is never sent: the account's own name is the one that is kept. */
export const checkCredentials = (input: { email: string; password: string }): Promise<AuthResult> =>
  post("/v1/sessions", { email: input.email, password: input.password }, 200);

/**
 * The organizer's own details: the bank account every QR code pays into
 * (typed once, never invented) and how they like to be reminded.
 */
export interface Profile {
  bank: string;
  account: string;
  holder: string;
  channel: "email" | "zalo";
  dayBefore: boolean;
  hourBefore: boolean;
}

export const NO_PROFILE: Profile = { bank: "", account: "", holder: "", channel: "email", dayBefore: true, hourBefore: true };

export type ProfileStatus = "loading" | "ready" | "failed";

interface View { owner: string; status: ProfileStatus; profile: Profile }

const LOADING: View = { owner: "", status: "loading", profile: NO_PROFILE };
/** Someone with no account of their own (a guest) has no details to fetch. */
const GUEST: View = { owner: "", status: "ready", profile: NO_PROFILE };

let cached: View = LOADING;
const listeners = new Set<() => void>();

function put(view: View) {
  cached = view;
  listeners.forEach((l) => l());
}

function subscribe(l: () => void) {
  listeners.add(l);
  return () => {
    listeners.delete(l);
  };
}

const text = (v: unknown) => (typeof v === "string" ? v : "");

function toProfile(body: unknown): Profile {
  const b = (body ?? {}) as Record<string, unknown>;
  return {
    bank: text(b.bank_code),
    account: text(b.bank_account_number),
    holder: text(b.bank_account_holder),
    channel: b.reminder_channel === "zalo" ? "zalo" : "email",
    dayBefore: b.remind_day_before !== false,
    hourBefore: b.remind_hour_before !== false,
  };
}

async function load(owner: string): Promise<void> {
  put({ owner, status: "loading", profile: NO_PROFILE });
  let next: View;
  try {
    const res = await fetch(`${apiBase}/v1/accounts/me`, { credentials: "include", headers: { Accept: "application/json" } });
    if (res.status === 401) {
      if (cached.owner === owner) put(LOADING);
      sessionLost();
      return;
    }
    next = res.ok
      ? { owner, status: "ready", profile: toProfile(await res.json()) }
      : { owner, status: "failed", profile: NO_PROFILE };
  } catch {
    next = { owner, status: "failed", profile: NO_PROFILE };
  }
  // Somebody else signed in while this was on its way: its answer is not theirs.
  if (cached.owner === owner) put(next);
}

function useProfileView(): View {
  const session = useSession();
  const owner = !demoMode() && session?.role === "organizer" ? session.email : "";
  const view = useSyncExternalStore(subscribe, () => cached, () => cached);
  useEffect(() => {
    if (owner && cached.owner !== owner) void load(owner);
    else if (!owner && cached.owner) put(LOADING);
  }, [owner]);
  if (!owner) return GUEST;
  return view.owner === owner ? view : LOADING;
}

/** The signed-in organizer's details; NO_PROFILE for anybody else, with nothing sent. */
export const useProfile = (): Profile => useProfileView().profile;

/** Whether the details have arrived: the Account page draws its panels only when they have. */
export const useProfileStatus = (): ProfileStatus => useProfileView().status;

/**
 * Saves one panel of the Account page. Only that panel's own fields are sent,
 * so "Save reminders" never overwrites a bank saved on another device with
 * this tab's older copy. True when the server stored it.
 */
export async function saveAccountProfile(panel: "bank" | "reminders", p: Profile): Promise<boolean> {
  const payload = panel === "bank"
    ? { bank_code: p.bank, bank_account_number: p.account, bank_account_holder: p.holder }
    : { reminder_channel: p.channel, remind_day_before: p.dayBefore, remind_hour_before: p.hourBefore };
  try {
    const res = await fetch(`${apiBase}/v1/accounts/me`, {
      method: "PATCH",
      credentials: "include",
      headers: { "Content-Type": "application/json", Accept: "application/json" },
      body: JSON.stringify(payload),
    });
    if (res.status === 401) {
      sessionLost();
      return false;
    }
    if (!res.ok) return false;
    if (cached.owner) put({ owner: cached.owner, status: "ready", profile: toProfile(await res.json()) });
    return true;
  } catch {
    return false;
  }
}
