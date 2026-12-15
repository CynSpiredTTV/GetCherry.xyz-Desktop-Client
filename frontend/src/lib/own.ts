// Where the player stands on each of their benchmarks: the overall rank (the weakest scenario) and how much they
// have played. Worked out here from their runs with the website's own rank code, so every benchmark is judged by its
// own thresholds.
import { bestsOf, computeRanks } from '../shared/ranks.js';
import { api, type Catalog } from './api';
import { buildBench } from './bench';

export interface Standing { idx: number; rank: string; color: string; sessions: number; runs: number }

export async function ownStandings(c: Catalog): Promise<Record<string, Standing>> {
  const keys = [c.bench, ...c.list.filter((x) => x.listed).map((x) => x.key)].filter((k, i, a) => c.benches[k] && a.indexOf(k) === i);
  const all = await api.Runs({ bench: '', query: '', scenarioId: '', from: '', to: '', offset: 0, limit: 0 });
  const out: Record<string, Standing> = {};
  for (const key of keys) {
    const runs = all.runs.filter((r) => r.bench === key);
    const B = buildBench(key, c.benches[key], null);
    const idx = computeRanks(B, bestsOf(runs)).overall;
    out[key] = {
      idx, rank: idx <= 0 ? 'Unranked' : B.ranks[idx - 1], color: idx > 0 ? B.colors[idx] : '#a2979c',
      sessions: new Set(runs.filter((r) => r.block !== 'Practice').map((r) => r.date)).size, runs: runs.length,
    };
  }
  return out;
}