import { kvSet, useKv } from "./kv";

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
const KEY = "chot:profile";

export const useProfile = (): Profile => useKv(KEY, NO_PROFILE);
export const saveProfile = (p: Profile): void => kvSet(KEY, p);
