// Where the player stands on each scenario, worked out from every run on their account.
import type { Run } from './api';
import { addDays } from './format';

export function standings(runs: Run[], day: string) {
  const from = addDays(day, -6); // the week ending on the day shown
  const sorted = [...runs].sort((a, b) => a.date.localeCompare(b.date) || (a.played_at ?? a.ts) - (b.played_at ?? b.ts) || a.id - b.id);
  const pb: Record<string, number> = {};
  const records: Record<number, number> = {}; // run id → how far it beat the best before it
  const sums: Record<string, { total: number; n: number }> = {};
  for (const r of sorted) {
    const before = pb[r.scenario_id];
    // the first run of a scenario beats nothing, so it is not called a new PB
    if (before !== undefined && r.score > before) records[r.id] = r.score - before;
    if (before === undefined || r.score > before) pb[r.scenario_id] = r.score;
    if (r.date >= from && r.date <= day) {
      const s = (sums[r.scenario_id] ??= { total: 0, n: 0 });
      s.total += r.score;
      s.n++;
    }
  }
  const week: Record<string, number> = {};
  for (const id in sums) week[id] = sums[id].total / sums[id].n;
  return { pb, week, records };
}
