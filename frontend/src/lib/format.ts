import type { Bench, Catalog } from './api';

export const score = (n: number | null | undefined) => (n == null ? '' : Math.round(n).toLocaleString('en-US'));
export const whole = (n: number) => Math.round(n).toLocaleString('en-US');

const at = (date: string) => new Date(`${date}T00:00:00`);
export const shortDay = (date: string) => at(date).toLocaleDateString('en-GB', { day: 'numeric', month: 'short' });
export const longDay = (date: string) => at(date).toLocaleDateString('en-GB', { weekday: 'long', day: 'numeric', month: 'long' });
export const clock = (ms: number) => new Date(ms).toLocaleTimeString('en-GB', { hour: '2-digit', minute: '2-digit' });
export const today = () => {
  const d = new Date();
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`;
};

export const rankIdx = (thresholds: number[], s: number) => thresholds.filter((t) => s >= t).length;
export const rankName = (b: Bench, idx: number) => (idx <= 0 ? 'Unranked' : b.ranks[idx - 1]);
// the site's grey for "Unranked" is too faint for text here
export const rankColor = (b: Bench | undefined, idx: number) => (idx > 0 && b?.colors[idx]) || '#a2979c';

// Block names as the website prints them. The focus block is "Focus three" unless the benchmark has fewer subcategories.
const BLOCK_NAMES: Record<string, string> = { Extra: 'Extras', Stale: 'Stale runs', Routine: 'VDIM routine', Kept: 'From your other plan' };
export const blockName = (b: string, focusCount = 3) =>
  b === 'Weakness' ? (focusCount === 3 ? 'Focus three' : 'Focus') : BLOCK_NAMES[b] ?? b;
export const sourceName = (s: string) => ({ site: 'Website', app: 'App', api: 'Typed here', import: 'Import' } as Record<string, string>)[s] ?? s;

export const addDays = (date: string, n: number) => new Date(Date.parse(`${date}T00:00:00Z`) + n * 864e5).toISOString().slice(0, 10);

// The full name of a benchmark, "Voltaic Novice": the label alone ("Easy") could be four different benchmarks.
export const benchTitle = (b: Bench | undefined, key = '') => (b ? b.title || `${b.familyLabel || 'Viscose'} ${b.label}` : key);

// Benchmarks for a list: the player's own first (the one they are on at the top), then the rest by family and name.
export function orderedBenches(c: Catalog): [string, Bench][] {
  const own = c.list.filter((x) => x.listed).map((x) => x.key);
  const first = [c.bench, ...own.filter((k) => k !== c.bench)].filter((k) => c.benches[k]);
  const rest = c.order.filter((k) => c.benches[k] && !first.includes(k));
  return [...first, ...rest].map((k) => [k, c.benches[k]]);
}

// The name of a session type, as the benchmark calls it: "Reactive Tracking day", "Test day", "Custom session", or a
// VDIM routine's own name ("Clicking I").
export function kindPickName(B: any, k: string) {
  if (k === 'Custom') return 'Custom session';
  const d = B?.days?.[k];
  return d?.routine ? d.name : `${d?.name || k} day`;
}
// What a day's main block trains, for leaving it out of the focus picker.
export const mainCats = (B: any, kind: string): string[] => B?.days?.[kind]?.cats ?? [];