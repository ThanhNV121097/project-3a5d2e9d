/**
 * The survey, read by time slot: who is free when, which slot is the best
 * answer, and what the group said about area, budget and what they cannot eat.
 */
export interface Answer {
  name: string;
  free_slots?: readonly string[];
  area?: string;
  budget?: string;
  favourite?: string;
  dietary?: string;
}

export interface SlotTally { slot: string; names: string[]; count: number; share: number; best: boolean }

const same = (a: string, b: string) => new Date(a).getTime() === new Date(b).getTime();

export function tallySlots(slots: readonly string[], answers: readonly Answer[]): SlotTally[] {
  const rows = slots.map((slot) => {
    const names = answers.filter((a) => (a.free_slots ?? []).some((s) => same(s, slot))).map((a) => a.name);
    return { slot, names, count: names.length, share: answers.length ? names.length / answers.length : 0, best: false };
  });
  const top = Math.max(0, ...rows.map((r) => r.count));
  return rows.map((r) => ({ ...r, best: top > 0 && r.count === top }));
}

/** The earliest slot that most people can make, or undefined when nobody answered. */
export function bestSlot(tally: readonly SlotTally[]): SlotTally | undefined {
  return [...tally].filter((t) => t.best).sort((a, b) => new Date(a.slot).getTime() - new Date(b.slot).getTime())[0];
}

const ranked = (values: readonly string[]): [string, number][] => {
  const counts = new Map<string, number>();
  values.filter(Boolean).forEach((v) => counts.set(v, (counts.get(v) ?? 0) + 1));
  return [...counts.entries()].sort((a, b) => b[1] - a[1] || a[0].localeCompare(b[0]));
};

export function summariseSurvey(answers: readonly Answer[]) {
  return {
    areas: ranked(answers.map((a) => a.area ?? "")),
    budgets: ranked(answers.map((a) => a.budget ?? "")),
    drinks: ranked(answers.map((a) => a.favourite ?? "")),
    dietary: answers.filter((a) => (a.dietary ?? "").trim()).map((a) => ({ name: a.name, text: a.dietary as string })),
  };
}

/** A date and a clock time in Vietnam as one moment: toSlot("2026-12-26", "15:00"). */
export function toSlot(day: string, time: string): string {
  return `${day}T${time}:00+07:00`;
}
