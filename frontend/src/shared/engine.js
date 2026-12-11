// @ts-nocheck
// Copied unchanged from the Cherry site (shared/engine.js), commit b8a0277. Do not edit here: copy it again.
// Cherry plan engine: session-based, so rest days never break the plan.
// Pure functions. `env` = { B, runs, settings, focus, practice, daynotes } where
//   B        a bench from makeBench()
//   runs     this user's runs on this bench: { date, scenario_id, block, run_no, score, ts }
//   settings { sens, kinds?: { [date]: kind }, goals: [...] }
//   focus    { [date]: { auto, subs, manual, ranks } }   practice  { [date]: [scenario_id] }
import { subKey, mean, rankInfo, bestsOf, computeRanks } from './ranks.js';

export const WINDOW = 7;          // days of "recent best" used for level and trend
export const STALE_SESSIONS = 4;  // a scenario this many sessions without a run is offered as an optional stale run
export const PLATEAU_SESSIONS = 7;
export const PLATEAU_MAX = 3;
export const CYCLE = ['Reactive', 'Tracking', 'Flick', 'Click', 'Focus', 'Light', 'Test'];
export const CUSTOM = 'Custom'; // a session the user builds themselves, stored in settings.custom[date]
export const KINDS = { Reactive: 'Reactive Tracking', Tracking: 'Control Tracking', Flick: 'Flick Tech', Click: 'Click Timing' };
export const BLOCK_ORDER = { 'Warm-up': 0, Test: 1, Custom: 1.5, Weakness: 2, Main: 3, Anchor: 4, Extra: 4.2, Stale: 4.5, Practice: 5 };
export const blockOrder = (b) => BLOCK_ORDER[b] ?? 9;
export const FOCUS_RUNS = { Focus: 8 };
export const TIME_OPTIONS = [30, 45, 60, 90]; // minutes a day can be fitted to; anything else is the full plan
export const DEFAULT_PACE = 1.8;              // minutes a run, until there is enough of the player's own timing
const WARM_GROUPS = [
  (s) => s.category === 'Control Tracking' || s.category === 'Reactive Tracking',
  (s) => s.category === 'Flick Tech',
  (s) => s.category === 'Click Timing',
];

// ---------- dates ----------
const utc = (s) => Date.parse(`${s}T00:00:00Z`);
export const addDays = (s, n) => new Date(utc(s) + n * 864e5).toISOString().slice(0, 10);
export const diffDays = (a, b) => Math.round((utc(a) - utc(b)) / 864e5);
export const todayStr = (d = new Date()) => `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`;

// ---------- sessions ----------
// A session is a calendar date on which the user trained (Practice-only days do not count).
export const sessionDates = (runs) => [...new Set(runs.filter((r) => r.block !== 'Practice').map((r) => r.date))].sort();
export function sessionNo(runs, date) {
  const ds = sessionDates(runs);
  const i = ds.indexOf(date);
  return i >= 0 ? i + 1 : ds.filter((d) => d < date).length + 1;
}
// Session 1 is a baseline Test; afterwards the week repeats: R, T, F, Click, Focus, Light, Test.
export const defaultKind = (n) => (n === 1 ? 'Test' : CYCLE[(n - 2) % CYCLE.length]);
export const kindFor = (env, date, n) => (env.settings.kinds || {})[date] || defaultKind(n);
// Test days in order, going by each day's own type, so a day set to another type (or kept as a Test) counts as it shows.
export const testNumbers = (runs, kinds = {}) => sessionDates(runs).map((d, i) => ({ d, n: i + 1 })).filter((x) => (kinds[x.d] || defaultKind(x.n)) === 'Test');

// ---------- weakness ----------
function refRuns(runs, date, inclusive) {
  return runs.filter((r) => r.date < date || (inclusive && r.date === date && (r.block === 'Test' || r.block === 'Warm-up')));
}

export function weakness(env, date, inclusive = false) {
  const { B } = env;
  const pool = refRuns(env.runs, date, inclusive);
  const last = inclusive ? date : addDays(date, -1);
  const from = addDays(last, -(WINDOW - 1));
  const all = bestsOf(pool);
  const merged = new Map(all);
  for (const [id, b] of bestsOf(pool.filter((r) => r.date >= from))) merged.set(id, b);
  const R7 = computeRanks(B, merged);
  const Rn = computeRanks(B, all);
  const base = bestsOf(pool.filter((r) => r.date <= addDays(last, -WINDOW)));
  const Rb = computeRanks(B, base);
  const subOf = {};
  for (const sub of B.subList) for (const id of sub.scen) subOf[id] = sub.key;
  const lastTrained = {};
  for (const r of pool) { const k = subOf[r.scenario_id]; if (k && (!lastTrained[k] || r.date > lastTrained[k])) lastTrained[k] = r.date; }
  const hasBase = {};
  for (const id of base.keys()) if (subOf[id]) hasBase[subOf[id]] = true;
  const avg = mean(R7.subs.map((x) => x.value)) ?? 0;
  const list = R7.subs.map((x) => {
    const n = Rn.subByKey[x.key];
    const stuck = !!hasBase[x.key] && n.value <= Rb.subByKey[x.key].value + 1e-9;
    const stale = lastTrained[x.key] ? diffDays(date, lastTrained[x.key]) : 1;
    return { key: x.key, level: x.value, idx: n.idx, prog: n.prog, gap: Rn.scen[n.lowest].gap, atLow: n.atLow, stuck, stale, priority: avg - x.value + 0.15 * (n.atLow - 1) + (stuck ? 0.3 : 0) + 0.1 * Math.max(0, stale - 3) };
  });
  return { list, byKey: Object.fromEntries(list.map((p) => [p.key, p])), avg, Rn };
}

const shortSub = (key) => key.replace('|', ' ');
export function reasonOf(B, p) {
  const nm = (i) => (i <= 0 ? 'Unranked' : B.ranks[i - 1]);
  const gap = p.gap != null && p.idx < B.nRanks ? `, ${Math.round(p.gap * 10) / 10} to ${nm(p.idx + 1)}` : '';
  const why = p.stuck ? 'no gain in 7 days' : p.stale > 3 ? `${p.stale} days since trained` : 'weakest level';
  return `${shortSub(p.key)} · ${nm(p.idx)}${gap}, ${p.atLow} task${p.atLow === 1 ? '' : 's'} at ${nm(p.idx)}, ${why}`;
}

// ---------- focus three ----------
export function computeFocus(env, date, kind, mainSubs = new Set()) {
  const W = weakness(env, date, kind === 'Test');
  const pool = W.list.filter((p) => !mainSubs.has(p.key)).sort((a, b) => b.priority - a.priority);
  const prev = Object.keys(env.focus || {}).filter((k) => k < date && env.focus[k].auto).sort().reverse().map((k) => env.focus[k]);
  const sticky = [];
  for (const p of pool) {
    let streak = 0; let start = null;
    for (const rec of prev) { if (!rec.auto.includes(p.key)) break; streak++; start = rec.ranks?.[p.key]; }
    if (streak > 0 && streak < 3 && !(start != null && p.idx > start)) sticky.push(p);
  }
  const picks = sticky.slice(0, 3);
  for (const p of pool) if (picks.length < 3 && !picks.includes(p)) picks.push(p);
  return { auto: picks.map((p) => p.key), W, kept: new Set(sticky.map((p) => p.key)) };
}

// A day's focus freezes once its first run is entered (on a Test: once the Weakness block starts).
export function isFrozen(env, date, kind) {
  return env.runs.some((r) => r.date === date && (kind !== 'Test' || (r.block !== 'Test' && r.block !== 'Warm-up')));
}

// ---------- plateau ----------
export function stalledScenarios(env, date) {
  const { B, runs } = env;
  const dates = sessionDates(runs.filter((r) => r.date < date));
  if (dates.length < PLATEAU_SESSIONS) return [];
  const from = dates[dates.length - PLATEAU_SESSIONS];
  const out = [];
  for (const sc of B.scenarios) {
    const rs = runs.filter((r) => r.scenario_id === sc.id && r.date < date);
    const before = rs.filter((r) => r.date < from);
    const win = rs.filter((r) => r.date >= from);
    if (!before.length || win.length < 2) continue;
    const pb = Math.max(...before.map((r) => r.score));
    if (Math.max(...win.map((r) => r.score)) > pb) continue;
    if (rankInfo(sc.thresholds, Math.max(pb, ...win.map((r) => r.score))).idx >= B.nRanks) continue;
    out.push(sc.id);
  }
  return out;
}

// ---------- time ----------
// The minutes a day is fitted to, or null for the full plan. A day's own pick wins over the usual time; 0 is "Full".
export function timeFor(settings, date) {
  const v = (settings?.time || {})[date];
  if (v != null) return TIME_OPTIONS.includes(v) ? v : null;
  return TIME_OPTIONS.includes(settings?.timeDefault) ? settings.timeDefault : null;
}

// How long a run takes this player: the median gap between runs logged one after another in their last five
// sessions before `date`. Gaps under 0.4 min (imports, edits) or over 6 min (breaks) are left out.
export function paceOf(runs, date) {
  const byDate = new Map();
  for (const r of runs) if (r.ts && r.date < date) (byDate.get(r.date) || byDate.set(r.date, []).get(r.date)).push(r.ts);
  const gaps = [];
  for (const d of [...byDate.keys()].sort().slice(-5)) {
    const ts = byDate.get(d).sort((a, b) => a - b);
    for (let i = 1; i < ts.length; i++) { const g = (ts[i] - ts[i - 1]) / 60e3; if (g >= 0.4 && g <= 6) gaps.push(g); }
  }
  if (gaps.length < 20) return DEFAULT_PACE;
  gaps.sort((a, b) => a - b);
  const m = gaps.length % 2 ? gaps[(gaps.length - 1) / 2] : (gaps[gaps.length / 2 - 1] + gaps[gaps.length / 2]) / 2;
  return Math.round(Math.min(3.5, Math.max(1.2, m)) * 10) / 10;
}
export const minutesFor = (runs, pace) => Math.max(5, Math.round((runs * pace) / 5) * 5);

// Trims a built plan until its required runs fit the minutes, one cut at a time, cheapest first.
// The focus three are the core of the day and go last; warm-up stays so scores are comparable.
// A task with runs logged is never cut, and never cut below the runs it has, so changing the time mid-session
// hides nothing. Cut tasks stay in the plan as optional, under the same block, so their runs still match.
// Test runs are never cut: the test measures the week.
export function fitTime(tasks, { kind, adj, focusSubs, nFocus, minutes, pace, logged, prio = () => 0 }) {
  const live = (t) => !t.cut && !t.optional;
  const req = () => tasks.filter(live).reduce((a, t) => a + t.runs, 0);
  const fullRuns = req();
  const fits = () => req() * pace <= minutes + 1e-9;
  const setRuns = (t, n) => { const v = Math.max(n, logged(t)); if (v >= t.runs) return false; t.full ??= t.runs; t.runs = v; return true; };
  const drop = (t) => { if (logged(t) > 0) return false; t.cut = true; t.optional = true; return true; };
  const of = (pred) => tasks.filter((t) => live(t) && pred(t));
  // a focus subcategory down to `n` runs in all, taking from whichever scenario has the most
  const weakTo = (key, n) => () => {
    const ts = of((t) => t.block === 'Weakness' && t.group === key);
    let ch = false;
    for (let total = ts.reduce((a, t) => a + t.runs, 0); total > n; total--) {
      const t = ts.filter((x) => x.runs > 1 && x.runs > logged(x)).sort((x, y) => y.runs - x.runs)[0];
      if (!t || !setRuns(t, t.runs - 1)) break;
      ch = true;
    }
    return ch;
  };
  const plus = adj?.plus; const minus = new Set(adj?.minus || []);
  const back = focusSubs.slice().reverse();                        // the least pressing focus subcategory goes first
  const strongFirst = (ts) => ts.slice().sort((x, y) => (x.group === plus) - (y.group === plus) || prio(x.group) - prio(y.group));
  const mainSubs = (pred) => [...new Set(strongFirst(of((t) => t.block === 'Main' && pred(t))).map((t) => t.group))];
  const dropSub = (key) => () => of((t) => t.block === 'Main' && t.group === key).map(drop).some(Boolean);
  const big = nFocus >= 8;
  // each step is a label and a list of small cuts; the plan is checked after every one, so it stops as close to the time as it can
  const steps = {
    anchor1: ['anchor down to 1 run', () => of((t) => t.block === 'Anchor').map((t) => () => setRuns(t, 1))],
    mainLess: ['one run fewer on each Main scenario', () => strongFirst(of((t) => t.block === 'Main' && t.group !== plus)).map((t) => () => setRuns(t, Math.max(1, t.runs - 1)))],
    warm1: ['warm-up down to 1 run each', () => of((t) => t.block === 'Warm-up').reverse().map((t) => () => setRuns(t, 1))],
    anchor0: ['no anchor', () => of((t) => t.block === 'Anchor').map((t) => () => drop(t))],
    mainAhead: ['Main without the subcategories you are ahead in', () => mainSubs((t) => minus.has(t.group)).map(dropSub)],
    weak4: [`focus three down to ${big ? 6 : 4} runs each`, () => back.map((k) => weakTo(k, big ? 6 : 4))],
    main1: ['Main down to 1 run each', () => strongFirst(of((t) => t.block === 'Main')).map((t) => () => setRuns(t, 1))],
    mainPlus: [`Main only on ${plus ? plus.split('|')[1] : 'the weakest subcategory'}`, () => mainSubs((t) => t.group !== plus).map(dropSub)],
    weak3: [`focus three down to ${big ? 4 : 3} runs each`, () => back.map((k) => weakTo(k, big ? 4 : 3))],
    main0: ['no Main block', () => mainSubs(() => true).map(dropSub)],
    weak2: ['focus two, not three', () => (focusSubs[2] != null ? [() => of((t) => t.block === 'Weakness' && t.group === focusSubs[2]).map(drop).some(Boolean)] : [])],
    warm2: ['warm-up on two scenarios', () => { const w = of((t) => t.block === 'Warm-up'); return w.length > 2 ? [() => drop(w[w.length - 1])] : []; }],
    weak0: ['no focus block', () => back.map((k) => () => of((t) => t.block === 'Weakness' && t.group === k).map(drop).some(Boolean))],
  };
  const ladder = kind === 'Test' ? ['warm1', 'weak4', 'weak3', 'weak2', 'weak0']
    : ['anchor1', 'mainLess', 'warm1', 'anchor0', 'mainAhead', 'weak4', 'main1', 'mainPlus', 'weak3', 'main0', 'weak2', 'warm2'];
  const applied = [];
  for (const k of ladder) {
    if (fits()) break;
    let ch = false;
    for (const act of steps[k][1]()) { if (fits()) break; if (act()) ch = true; }
    if (ch) applied.push(k);
  }
  // a deeper cut says it all: "no anchor" needs no "anchor down to 1 run" before it
  const OVER = { anchor0: ['anchor1'], main1: ['mainLess'], mainPlus: ['mainLess'], main0: ['mainLess', 'mainAhead', 'main1', 'mainPlus'], weak3: ['weak4'], weak0: ['weak4', 'weak3', 'weak2'] };
  const gone = new Set(applied.flatMap((k) => OVER[k] || []));
  const said = applied.filter((k) => !gone.has(k)).map((k) => steps[k][0]);
  for (const t of tasks) if (t.full != null && !t.cut) t.notes = [...t.notes, `${t.runs} of ${t.full} runs for time`];
  const runs = req();
  const short = runs * pace > minutes + 1e-9;
  return { minutes, pace, fullRuns, runs, steps: said, cut: tasks.filter((t) => t.cut).length, short, need: short ? minutesFor(runs, pace) : null };
}

// ---------- the session ----------
function warmup(env, date, exclude) {
  const { B, runs } = env;
  const last = (id) => { let d = ''; for (const r of runs) if (r.scenario_id === id && r.date < date && r.date > d) d = r.date; return d; };
  const used = new Set();
  return WARM_GROUPS.map((g) => {
    const all = B.scenarios.filter(g);
    const free = all.filter((x) => !exclude.has(x.id) && !used.has(x.id));
    const cand = (free.length ? free : all).map((sc, i) => ({ sc, i, last: last(sc.id) })).sort((a, b) => (a.last < b.last ? -1 : a.last > b.last ? 1 : a.sc.sort - b.sc.sort))[0];
    if (cand) used.add(cand.sc.id);
    return cand;
  }).filter(Boolean).map((x) => x.sc);
}

function playOrder(tasks) {
  const out = []; const seen = new Set();
  for (const t of tasks) {
    if (seen.has(t)) continue;
    if (t.group) {
      const g = tasks.filter((x) => x.block === t.block && x.group === t.group);
      g.forEach((x) => seen.add(x));
      const maxR = Math.max(...g.map((x) => x.runs));
      for (let r = 1; r <= maxR; r++) for (const x of g) if (r <= x.runs) out.push({ task: x, runNo: r, round: r });
    } else {
      seen.add(t);
      for (let r = 1; r <= t.runs; r++) out.push({ task: t, runNo: r });
    }
  }
  return out;
}
export const taskKey = (t) => `${t.block}|${t.scenario_id}`;

export function focusFor(env, date, kind) {
  const rec = (env.focus || {})[date];
  const frozen = isFrozen(env, date, kind);
  const mainSubs = mainSubsOf(env.B, kind);
  const live = computeFocus(env, date, kind, mainSubs);
  const reasons = Object.fromEntries(live.W.list.map((p) => [p.key, reasonOf(env.B, p) + (live.kept.has(p.key) ? ' (kept)' : '')]));
  let subs; let auto; let manual; let ranks;
  if (rec && rec.subs && frozen) { subs = rec.subs; auto = rec.auto || rec.subs; manual = !!rec.manual; ranks = rec.ranks; }
  else { auto = live.auto; manual = !!(rec && rec.manual && rec.subs); subs = manual ? rec.subs : auto; }
  ranks = ranks || Object.fromEntries(auto.map((k) => [k, live.W.byKey[k].idx]));
  return { subs, auto, reasons, manual, locked: frozen, kept: live.kept, W: live.W, rec: { auto, subs, manual, ranks } };
}

function mainSubsOf(B, kind) {
  const cat = KINDS[kind];
  return new Set(cat ? B.subList.filter((s) => s.cat === cat).map((s) => s.key) : []);
}

export function buildSession(env, date) {
  const { B, runs } = env;
  const home = env.settings.sens || null;
  const n = sessionNo(runs, date);
  const kind = kindFor(env, date, n);
  const focus = focusFor(env, date, kind);
  const W = focus.W;
  const Rn = W.Rn;
  const tasks = [];
  const add = (o) => tasks.push({ date, notes: [], optional: false, group: null, sens: home, ...o });
  const custom = kind === CUSTOM;

  // Custom: exactly what the user put in, plus anything already logged under it that has since been taken out
  if (custom) {
    const list = ((env.settings.custom || {})[date] || []).filter((x) => B.scById[x.id]);
    for (const x of list) add({ block: 'Custom', scenario_id: x.id, runs: x.runs });
    const extra = new Set(runs.filter((r) => r.date === date && r.block === 'Custom' && !list.some((x) => x.id === r.scenario_id)).map((r) => r.scenario_id));
    for (const id of extra) if (B.scById[id]) add({ block: 'Custom', scenario_id: id, runs: 1, notes: ['taken out of the plan'] });
  }

  if (kind === 'Test') for (const s of B.scenarios) add({ block: 'Test', scenario_id: s.id, runs: 1 });

  // Weakness: the focus three, every scenario once and the rest of the runs to whatever holds the subcategory back
  const nFocus = FOCUS_RUNS[kind] ?? 5;
  for (const key of custom ? [] : focus.subs) {
    const sub = B.subByKey[key];
    if (!sub) continue;
    const byLow = sub.scen.slice().sort((a, b) => Rn.scen[a].value - Rn.scen[b].value);
    const runsBy = Object.fromEntries(byLow.map((id) => [id, nFocus >= byLow.length ? 1 : 0]));
    const lowIdx = Rn.scen[byLow[0]].idx;
    let pool = byLow.filter((id) => Rn.scen[id].idx === lowIdx);
    if (pool.length < 2 && byLow.length > 2) pool = byLow.slice(0, 2);
    let left = nFocus - (nFocus >= byLow.length ? byLow.length : 0);
    if (nFocus < byLow.length) byLow.slice(0, nFocus).forEach((id) => { runsBy[id] = 1; left = 0; });
    for (let i = 0; left > 0; i++, left--) runsBy[pool[i % pool.length]]++;
    const rem = pool.length < byLow.length ? 1 : 0;
    for (const id of sub.scen) if (runsBy[id] > 0) add({ block: 'Weakness', scenario_id: id, runs: runsBy[id], group: key, notes: rem > 0 && id === byLow[0] ? ['extra run'] : [] });
  }

  // Main: the category of the day, every scenario in it. The weakest subcategory gets +1 run, comfortably-ahead ones -1.
  let adj = null;
  const cat = KINDS[kind];
  if (cat) {
    const subs = B.subList.filter((s) => s.cat === cat);
    const base = subs.reduce((t, s) => t + s.scen.length, 0) <= 6 ? 3 : 2;
    const plus = subs.map((s) => s.key).sort((a, b) => (W.byKey[b]?.priority ?? 0) - (W.byKey[a]?.priority ?? 0))[0];
    const minus = new Set();
    for (const s of subs) {
      if (s.key === plus) continue;
      const r = Rn.subByKey[s.key];
      if (r && (r.idx >= Rn.overall + 2 || s.scen.every((id) => Rn.scen[id].idx >= B.nRanks))) minus.add(s.key);
    }
    for (const s of subs) for (const id of s.scen) {
      const r = Math.max(1, base + (s.key === plus ? 1 : minus.has(s.key) ? -1 : 0));
      add({ block: 'Main', scenario_id: id, runs: r, group: s.key, notes: s.key === plus && r > base ? ['+1 weakest'] : minus.has(s.key) ? ['-1 ahead'] : [] });
    }
    adj = { plus, minus: [...minus] };
  }

  // Extra (optional): the lowest scenarios the focus three did not already cover
  if (!custom) {
    const taken = new Set(tasks.filter((t) => t.block === 'Weakness' || t.block === 'Main').map((t) => t.scenario_id));
    const lowest = B.scenarios.filter((sc) => !taken.has(sc.id)).sort((a, b) => Rn.scen[a.id].value - Rn.scen[b.id].value).slice(0, 3);
    for (const sc of lowest) add({ block: 'Extra', optional: true, scenario_id: sc.id, runs: 2, notes: ['optional'] });
  }

  // Anchor: the user's strongest scenarios in rotation (not on Test days)
  if (kind !== 'Test' && !custom) {
    const busy = new Set(tasks.filter((t) => !t.optional).map((t) => t.scenario_id));
    const strong = B.scenarios.filter((x) => Rn.scen[x.id].score != null && !busy.has(x.id)).sort((a, b) => Rn.scen[b.id].value - Rn.scen[a.id].value || a.sort - b.sort).slice(0, 7);
    if (strong.length) add({ block: 'Anchor', scenario_id: strong[(n - 1) % strong.length].id, runs: 3, notes: [`rotation ${((n - 1) % strong.length) + 1}/${strong.length}`] });
  }

  // Plateau: a stalled scenario keeps all its reps; one sibling joins as an optional extra
  if (kind !== 'Test' && !custom) {
    const stalled = stalledScenarios(env, date).sort((a, b) => Rn.scen[a].value - Rn.scen[b].value).slice(0, PLATEAU_MAX);
    for (const id of stalled) {
      const sc = B.scById[id];
      const sibs = B.subByKey[subKey(sc)].scen.filter((x) => x !== id).sort((a, b) => Rn.scen[a].value - Rn.scen[b].value);
      const sib = sibs.find((x) => !stalled.includes(x)) || sibs[0];
      if (!sib || tasks.some((t) => t.scenario_id === sib && !t.optional)) continue;
      const note = `plateau: sibling of ${sc.name}`;
      const ex = tasks.find((t) => t.scenario_id === sib && t.optional);
      if (ex) ex.notes = [...ex.notes.filter((x) => x !== 'optional'), note];
      else add({ block: 'Extra', optional: true, scenario_id: sib, runs: 2, notes: [note], plateau: id });
    }
  }

  // Stale runs: a scenario that has gone more than three sessions without a run is offered again, as an optional
  // block of its own after the rest of the plan. Anything already in the plan is left where it is.
  if (kind !== 'Test' && !custom) {
    const ds = sessionDates(runs.filter((r) => r.date < date));
    const idxOf = Object.fromEntries(ds.map((d, i) => [d, i + 1]));
    const lastIdx = {};
    for (const r of runs) if (r.date < date && idxOf[r.date] && (!lastIdx[r.scenario_id] || idxOf[r.date] > lastIdx[r.scenario_id])) lastIdx[r.scenario_id] = idxOf[r.date];
    for (const sc of B.scenarios) {
      const gap = (n - 1) - (lastIdx[sc.id] || 0);
      if (gap < STALE_SESSIONS) continue;
      if (tasks.some((t) => t.scenario_id === sc.id)) continue;
      add({ block: 'Stale', optional: true, stale: gap, scenario_id: sc.id, runs: 2, notes: [`${gap} sessions without a run`] });
    }
  }

  // Warm-up: chosen last so it avoids anything already scheduled
  if (!custom) {
    const sched = new Set(tasks.filter((t) => t.block !== 'Test' && t.block !== 'Stale').map((t) => t.scenario_id));
    for (const sc of warmup(env, date, sched)) {
      // a stale scenario picked as warm-up is played there, so it leaves the stale block
      const st = tasks.findIndex((t) => t.block === 'Stale' && t.scenario_id === sc.id);
      if (st >= 0) tasks.splice(st, 1);
      add({ block: 'Warm-up', scenario_id: sc.id, runs: 2, notes: ['warm-up'] });
    }
  }

  // Practice: any scenario, chosen by the user. Optional, but its runs count like every other run.
  const pr = new Set([...((env.practice || {})[date] || []), ...runs.filter((r) => r.date === date && r.block === 'Practice').map((r) => r.scenario_id)]);
  for (const id of pr) if (B.scById[id]) add({ block: 'Practice', optional: true, scenario_id: id, runs: 1 });

  const idx = {};
  for (const r of runs) if (r.date === date) (idx[`${r.block}|${r.scenario_id}`] ||= {})[r.run_no] = r;
  // Time: fit the plan to the minutes the player has today. Custom sessions are theirs, so they stay as built.
  const pace = paceOf(runs, date);
  const minutes = custom ? null : timeFor(env.settings, date);
  const fullReq = tasks.filter((t) => !t.optional).reduce((a, t) => a + t.runs, 0);
  const fit = minutes
    ? fitTime(tasks, { kind, adj, focusSubs: focus.subs, nFocus, minutes, pace, prio: (k) => W.byKey[k]?.priority ?? 0, logged: (t) => Object.keys(idx[taskKey(t)] || {}).length })
    : { minutes: null, pace, fullRuns: fullReq, runs: fullReq, steps: [], cut: 0, short: false, need: null };

  // stable: keeps group order inside a block. In Extra, plateau siblings come before the lowest scenarios.
  const platFirst = (t) => (t.block === 'Extra' && t.notes.some((x) => x.startsWith('plateau:')) ? 0 : 1);
  tasks.sort((a, b) => blockOrder(a.block) - blockOrder(b.block) || platFirst(a) - platFirst(b));
  for (const t of tasks) {
    t.runMap = idx[taskKey(t)] || {};
    t.done = Object.keys(t.runMap).length >= t.runs;
  }
  const order = playOrder(tasks);
  const nxt = order.find((x) => !x.task.runMap[x.runNo]);
  const req = tasks.filter((t) => !t.optional);
  const done = req.filter((t) => t.done).length;
  return { date, n, kind, focus, adj, fit, tasks, order, nextKey: nxt ? `${taskKey(nxt.task)}|${nxt.runNo}` : null, done, total: req.length, frac: req.length ? done / req.length : 0 };
}

// ---------- weekly test goals ----------
// A goal: { id, test: <k>, rank: <rank name> }  "every subcategory at <rank> or better by the k-th Test".
// k = 1 is the baseline test (session 1), k = 2 is the end of week one, and so on.
export function evalGoals(env) {
  const { B, runs } = env;
  const tests = testNumbers(runs, env.settings.kinds);
  const today = todayStr();
  const nextTest = tests.length + 1;
  return (env.settings.goals || []).slice().sort((a, b) => a.test - b.test).map((g) => {
    const ri = B.ranks.indexOf(g.rank) + 1;
    const t = tests[g.test - 1];
    const R = computeRanks(B, bestsOf(runs, { through: t ? t.d : null }));
    const hit = ri > 0 && R.countAt[ri] >= R.total;
    const status = hit ? 'hit' : t ? 'missed' : g.test < nextTest ? 'missed' : 'pending';
    return { ...g, ri, date: t ? t.d : null, hit, status, count: R.countAt[ri], total: R.total, today };
  });
}

// What to aim for next: one rank above where every subcategory already is (or the same rank if the ladder is full).
export function suggestGoal(B, runs) {
  const R = computeRanks(B, bestsOf(runs));
  const next = Math.min(B.nRanks, R.overall + 1);
  return { rank: B.ranks[next - 1], current: R.overall };
}
