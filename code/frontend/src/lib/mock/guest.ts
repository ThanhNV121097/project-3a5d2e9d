import { kvSet, useKv } from "./kv";

/**
 * A guest has no account. For each invite link the browser remembers the name
 * they gave, and the email or phone they chose to leave so their usual drink
 * and free times can be recognised at the next meetup.
 */
export interface Guest { name: string; contact: string }
export const NO_GUEST: Guest = { name: "", contact: "" };

export const useGuest = (code: string): Guest => useKv(`chot:guest:${code}`, NO_GUEST);
export const saveGuest = (code: string, g: Guest): void => kvSet(`chot:guest:${code}`, g);

/** The invite link the visitor last opened, so the header's order button knows where to go. */
export const useActiveCode = (): string => useKv("chot:active", "");
export const setActiveCode = (code: string): void => kvSet("chot:active", code);
