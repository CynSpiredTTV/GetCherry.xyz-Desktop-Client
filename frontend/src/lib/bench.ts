// A benchmark built with the website's own code (shared/ranks.js), set plans included. Several screens need the
// same thing: the ladder, the preview of a day that has not come, and anything that names a session type.
import { makeBench } from '../shared/ranks.js';
import { api, type Bench, type SetPlans } from './api';

// The benchmark as the website's code builds it, with its set plans when it has some. Null when the key is unknown.
export async function benchFor(key: string): Promise<{ B: any; def: Bench; plans: SetPlans | null } | null> {
  const catalog = await api.Benchmarks();
  const def = catalog.benches[key];
  if (!def) return null;
  const plans = (def.planList?.length ?? 0) > 0 ? await api.BenchPlans(key) : null;
  return { B: buildBench(key, def, plans), def, plans };
}

export function buildBench(key: string, def: Bench, plans: SetPlans | null) {
  return makeBench(key, plans ? { ...def, plans: plans.plans, extras: plans.extras } : def);
}
