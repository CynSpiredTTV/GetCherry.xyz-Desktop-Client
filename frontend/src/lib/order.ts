import type { Plan } from './api';

// "Up next" as Play Auto picks it. The site takes a group of scenarios one run each in turn; by default the app plays
// every run of a scenario before the next one (internal/core/auto.go, playOrder and pick). Same rule here, so the two
// agree: required runs first, then optional ones, tasks cut for time and kept runs skipped.
export function withPlayOrder(plan: Plan | null, rotate: boolean): Plan | null {
  if (!plan || rotate || !plan.order) return plan;
  const by = new Map<string, number[]>();
  for (const o of plan.order) (by.get(o.key) ?? by.set(o.key, []).get(o.key)!).push(o.run_no);
  const tasks = new Map(plan.tasks.map((t) => [t.key, t]));
  for (const optional of [false, true]) {
    for (const [key, runs] of by) {
      const t = tasks.get(key);
      if (!t || t.done || t.cut || t.optional !== optional || t.block === 'Kept') continue;
      for (const run_no of runs) {
        if (!t.logged.some((r) => r.run_no === run_no)) return { ...plan, next: { key, run_no } };
      }
    }
  }
  return { ...plan, next: null };
}