import { useMemo, useSyncExternalStore } from "react";

/**
 * Small things the design keeps on this browser: who a guest said they are
 * for one invite link, the organizer's bank account for the QR, a reminder
 * choice. For the design only — the backend story replaces it, name for name,
 * and nothing else on the site reads localStorage.
 */
const memory = new Map<string, string>();
const listeners = new Set<() => void>();

function raw(key: string): string | null {
  try {
    return localStorage.getItem(key);
  } catch {
    return memory.get(key) ?? null;
  }
}

export function kvSet(key: string, value: unknown): void {
  const text = JSON.stringify(value);
  memory.set(key, text);
  try {
    localStorage.setItem(key, text);
  } catch {
    // Storage refused: the value lasts this page.
  }
  listeners.forEach((l) => l());
}

/** The value under `key` now, for code that is not drawing it. `fallback` must be a constant. */
export function kvGet<T>(key: string, fallback: T): T {
  const text = raw(key);
  if (!text) return fallback;
  try {
    return JSON.parse(text) as T;
  } catch {
    return fallback;
  }
}

function subscribe(l: () => void) {
  listeners.add(l);
  return () => { listeners.delete(l); };
}

/** The value under `key`, drawn again when it changes. `fallback` must be a constant. */
export function useKv<T>(key: string, fallback: T): T {
  const text = useSyncExternalStore(subscribe, () => raw(key), () => null);
  return useMemo(() => {
    if (!text) return fallback;
    try {
      return JSON.parse(text) as T;
    } catch {
      return fallback;
    }
  }, [text, fallback]);
}
