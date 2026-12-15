// @ts-nocheck
// Copied unchanged from the Cherry site (shared/ranks.js), multi-benchmark build, uncommitted. Do not edit here: copy it again.
// Rank maths. Pure functions, no globals, so the same file runs in the browser and on the server.
// A benchmark ("bench") is built once by makeBench() from its definition: Viscose's in seed/benchmarks.json,
// everything else's in seed/benches/*.json (see benches.js on the server for the format).

export const mean = (a) => (a.length ? a.reduce((x, y) => x + y, 0) / a.length : null);
export const subKey = (s) => `${s.category}|${s.subcategory}`;

// The label of a subcategory key. Some benchmarks have no level below the category, so both halves are the same word.
export const subName = (key, sep = ', ') => { const [a, b] = key.split('|'); return !b || a === b ? a : `${a}${sep}${b}`; };

// The training week. Viscose's is the default, so a definition that says nothing about days gets exactly this.
// A day trains the categories in `cats` as its Main block; Focus, Light and Test train none and are built the same everywhere.
const VISCOSE = {
  days: [
    { key: 'Reactive', cats: ['Reactive Tracking'], color: '#7fb4e8' },
    { key: 'Tracking', cats: ['Control Tracking'], color: '#6fd0b0' },
    { key: 'Flick', cats: ['Flick Tech'], color: '#e8a25c' },
    { key: 'Click', cats: ['Click Timing'], color: '#c79be8' },
  ],
  warm: [['Control Tracking', 'Reactive Tracking'], ['Flick Tech'], ['Click Timing']],
  cut: ' Viscose',
};
const COMMON = { Focus: '#e0314b', Light: '#a99da6', Test: '#f3ede9', Custom: '#e3cf6e' };

export function makeBench(key, def) {
  const scenarios = def.scenarios.slice().sort((a, b) => a.sort - b.sort);
  const subByKey = {};
  const subList = [];
  for (const s of scenarios) {
    const k = subKey(s);
    if (!subByKey[k]) { subByKey[k] = { key: k, cat: s.category, sub: s.subcategory, scen: [] }; subList.push(subByKey[k]); }
    subByKey[k].scen.push(s.id);
  }
  const days = {};
  for (const d of def.days || VISCOSE.days) days[d.key] = { ...d, name: d.name || d.cats.join(' and ') };
  for (const [k, color] of Object.entries(COMMON)) days[k] ||= { key: k, name: k, color, cats: [] };
  const extras = {};
  const plans = {};
  const B = {
    key, label: def.label, ranks: def.ranks, colors: def.colors, nRanks: def.ranks.length,
    // the KovaaK's share code that loads this difficulty's playlist; empty until it is known
    code: typeof def.playlistCode === 'string' ? def.playlistCode.trim() : '',
    scenarios, scById: Object.fromEntries(scenarios.map((s) => [s.id, s])), subList, subByKey,
    family: def.family || 'viscose', familyLabel: def.familyLabel || 'Viscose', level: def.level || def.label,
    // the full name, for pages that show more than one benchmark: "Viscose Hard", "Voltaic Novice"
    title: def.title || `${def.familyLabel || 'Viscose'} ${def.label}`,
    days, cycle: def.cycle || [...(def.days || VISCOSE.days).map((d) => d.key), 'Focus', 'Light', 'Test'],
    warm: def.warm || VISCOSE.warm, cut: def.cut ?? VISCOSE.cut, rankNote: def.rankNote || '',
    planList: def.planList || [], plans, extras,
  };
  if (def.plans) addPlans(B, def);
  return B;
}

// Set plans (VDIM) are loaded apart from the ranks because they are big and only their players need them.
// { plans: [{ key, label, note, routines: [{ key, name, color, minutes, code, stages: [{ name, rows: [{ id, runs }] }] }] }], extras: [{ id, name }] }
// extras are scenarios the plan uses that the benchmark does not rank: they have a name and scores, never a rank.
export function addPlans(B, { plans = [], extras = [] }) {
  for (const x of extras) if (!B.scById[x.id]) B.scById[x.id] = B.extras[x.id] = { ...x, category: '', subcategory: '', thresholds: [], sort: 1e6, unranked: true };
  for (const p of plans) {
    B.plans[p.key] = { ...p, byKey: Object.fromEntries(p.routines.map((r) => [r.key, r])) };
    for (const r of p.routines) B.days[r.key] ||= { key: r.key, name: r.name, color: r.color, cats: [], routine: true };
  }
  B.plansLoaded = true;
  return B;
}
export const dayName = (B, kind) => B?.days[kind]?.name || kind;
export const dayColor = (B, kind) => B?.days[kind]?.color || '#a99da6';
export const isRanked = (sc) => !!sc && sc.thresholds.length > 0;
// A scenario's name without the part every name in the benchmark repeats ("Whisphere Viscose Hard" is "Whisphere").
export const shortName = (B, name) => { const i = B?.cut ? name.indexOf(B.cut) : -1; return i > 0 ? name.slice(0, i) : name; };

export const rankName = (B, idx) => (idx <= 0 ? 'Unranked' : B.ranks[idx - 1]);
export const rankColor = (B, idx) => B.colors[idx] || B.colors[0];
export const rankIdxByName = (B, name) => B.ranks.indexOf(name) + 1;

// idx = number of thresholds met (0 = Unranked); prog = progress towards the next rank (0..1).
export function rankInfo(thr, score) {
  const n = thr.length;
  const idx = thr.filter((t) => score >= t).length;
  let prog = null; let next = null;
  if (idx < n) {
    const lower = idx === 0 ? 0 : thr[idx - 1];
    next = thr[idx];
    prog = Math.max(0, (score - lower) / (next - lower));
  }
  return { idx, prog, next, gap: next == null ? null : next - score, value: idx + (prog ?? 0) };
}

// bests: Map scenario_id -> {score, date, ts}
export function bestsOf(runs, { through = null } = {}) {
  const best = new Map();
  for (const r of runs) {
    if (through && r.date > through) continue;
    const b = best.get(r.scenario_id);
    if (!b || r.score > b.score || (r.score === b.score && r.ts < b.ts)) best.set(r.scenario_id, { score: r.score, date: r.date, ts: r.ts });
  }
  return best;
}

export function computeRanks(B, bests) {
  const scen = {};
  for (const s of B.scenarios) {
    const b = bests.get(s.id);
    if (!b) { scen[s.id] = { score: null, idx: 0, prog: 0, next: s.thresholds[0], gap: null, value: 0, date: null }; continue; }
    let info = rankInfo(s.thresholds, b.score);
    if (info.idx === 0) { const p = Math.min(1, b.score / s.thresholds[0]); info = { ...info, prog: p, value: p * 0.999 }; }
    scen[s.id] = { ...info, score: b.score, date: b.date };
  }
  // A subcategory sits at the rank of its weakest scenario; `atLow` counts the scenarios holding it back.
  const subs = B.subList.map((sub) => {
    let lead = null; let low = null;
    for (const id of sub.scen) {
      const v = scen[id];
      if (!lead || v.value > scen[lead].value) lead = id;
      if (!low || v.value < scen[low].value) low = id;
    }
    const L = scen[low];
    const lows = sub.scen.filter((id) => scen[id].idx === L.idx);
    return { key: sub.key, cat: sub.cat, sub: sub.sub, scen: sub.scen, idx: L.idx, prog: L.prog ?? 1, value: L.idx + (L.prog ?? 0), lowest: low, best: lead, lows, atLow: lows.length };
  });
  const overall = subs.length ? Math.min(...subs.map((x) => x.idx)) : 0;
  const countAt = Array.from({ length: B.nRanks + 1 }, (_, r) => subs.filter((x) => x.idx >= r).length);
  const lowScen = subs.flatMap((x) => (x.idx === overall ? x.lows : []));
  return { lowScen, scen, subs, subByKey: Object.fromEntries(subs.map((x) => [x.key, x])), overall, countAt, total: subs.length };
}

// Cherry points: every scenario is worth 100 per rank reached plus its progress to the next one.
export function pointsOf(R) {
  return Math.round(Object.values(R.scen).reduce((t, s) => t + s.value * 100, 0));
}
