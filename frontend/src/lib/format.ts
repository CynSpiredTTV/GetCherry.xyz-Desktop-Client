import type { Bench } from './api';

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

export const blockName = (b: string) => ({ Weakness: 'Focus three', Extra: 'Extras' } as Record<string, string>)[b] ?? b;
export const kindName = (k: string) =>
  ({ Reactive: 'Reactive Tracking', Tracking: 'Control Tracking', Flick: 'Flick Tech', Click: 'Click Timing' } as Record<string, string>)[k] ?? k;
export const sourceName = (s: string) => ({ site: 'Website', app: 'App', api: 'Typed here', import: 'Import' } as Record<string, string>)[s] ?? s;

export const addDays = (date: string, n: number) => new Date(Date.parse(`${date}T00:00:00Z`) + n * 864e5).toISOString().slice(0, 10);
// the website's session types, in the order of its week, then your own
export const kinds = ['Reactive', 'Tracking', 'Flick', 'Click', 'Focus', 'Light', 'Test', 'Custom'];
export const kindPickName = (k: string) =>
  ({ Test: 'Test day', Reactive: 'Reactive Tracking day', Tracking: 'Control Tracking day', Flick: 'Flick Tech day', Click: 'Click Timing day', Focus: 'Focus day', Light: 'Light day', Custom: 'Custom session' } as Record<string, string>)[k] ?? k;
export const mainCategory = (k: string) =>
  ({ Reactive: 'Reactive Tracking', Tracking: 'Control Tracking', Flick: 'Flick Tech', Click: 'Click Timing' } as Record<string, string>)[k] ?? '';