// @ts-nocheck
// Copied unchanged from the Cherry site (shared/ranks.js), commit 9eb7997. Do not edit here: copy it again.
// Rank maths. Pure functions, no globals, so the same file runs in the browser and on the server.
// A benchmark ("bench") is built once from seed/benchmarks.json by makeBench().

export const mean = (a) => (a.length ? a.reduce((x, y) => x + y, 0) / a.length : null);
export const subKey = (s) => `${s.category}|${s.subcategory}`;

export function makeBench(key, def) {
  const scenarios = def.scenarios.slice().sort((a, b) => a.sort - b.sort);
  const subByKey = {};
  const subList = [];
  for (const s of scenarios) {
    const k = subKey(s);
    if (!subByKey[k]) { subByKey[k] = { key: k, cat: s.category, sub: s.subcategory, scen: [] }; subList.push(subByKey[k]); }
    subByKey[k].scen.push(s.id);
  }
  return {
    key, label: def.label, ranks: def.ranks, colors: def.colors, nRanks: def.ranks.length,
    // the KovaaK's share code that loads this difficulty's playlist; empty until it is known
    code: typeof def.playlistCode === 'string' ? def.playlistCode.trim() : '',
    scenarios, scById: Object.fromEntries(scenarios.map((s) => [s.id, s])), subList, subByKey,
  };
}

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
