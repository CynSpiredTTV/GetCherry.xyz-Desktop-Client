// @ts-nocheck
// Copied unchanged from the Cherry site (shared/days.js), multi-benchmark build, uncommitted. Do not edit here: copy it again.
// Which day the tracker treats as today, and the bookkeeping for changing an earlier day.
// Shared by the browser (the store) and the tests, so the rules are written once.
import { addDays, todayStr, sessionDates, buildSession, taskKey, walker, planOn, kindsOf } from './engine.js';

export const LATE_MS = 4 * 3600e3;   // a late session stays "today" until this long passes with nothing logged
export const MAX_RUN = 30;           // the API takes run numbers 1 to 30

// Past midnight, the session you were playing before midnight stays today while you keep logging into it.
// It moves on when you start the new day yourself (`started` is the date you did that on), when anything is
// logged on the new date, or after four hours with nothing logged. Runs filled in later never hold a day open:
// one of the day's runs has to have been logged on that day itself.
// `dayOf` turns a time into a calendar date: the browser's own clock by default, or dayAt(offset) on the server,
// which works out the day for the Cherry app from the UTC offset it sends.
const localDay = (t) => todayStr(new Date(t));
export const dayAt = (offsetMin) => (t) => new Date(t + offsetMin * 60_000).toISOString().slice(0, 10);
export function activeDay(runs, now = Date.now(), started = null, dayOf = localDay) {
  const real = dayOf(now);
  if (started === real) return real;
  const prev = addDays(real, -1);
  if (runs.some((r) => r.date === real)) return real;
  const mine = runs.filter((r) => r.date === prev && r.ts);
  if (!mine.some((r) => dayOf(r.ts) === prev)) return real;
  return now - Math.max(...mine.map((r) => r.ts)) <= LATE_MS ? prev : real;
}

// Filling in an earlier day, or emptying one, renumbers every session after it, and the type follows the number.
// So each session (and today) whose type would change keeps the one it had. Returns the new kinds, or null if none move.
// `env` gives the benchmark and the plan settings; without it the days follow Viscose's cycle.
export function keepKinds(before, after, kinds = {}, today = null, { B = null, settings = null } = {}) {
  const out = { ...kinds };
  const trained = { before: new Set(sessionDates(before)), after: new Set(sessionDates(after)) };
  const keep = new Set(trained.before);
  if (today) keep.add(today);
  const all = [...new Set([...keep, ...trained.after])].sort();
  const was = walker(B, settings, kinds); const now = walker(B, settings, out);
  let changed = false;
  for (const d of all) {
    const a = was(d, trained.before.has(d));
    if (!keep.has(d)) { now(d, trained.after.has(d)); continue; }
    // look first, then pin, then step: a pin moves a set plan's place for the days after it
    const pinned = out[d] && kindsOf(B, a.plan).includes(out[d]);
    if (!pinned && now(d, false).auto !== a.auto) { out[d] = a.auto; changed = true; }
    now(d, trained.after.has(d));
  }
  return changed ? out : null;
}

// Switching plan on a day that has been played: every run stays. A run whose scenario is in the new plan's session goes
// to that task; the rest are Kept, an optional block under it. Switching back puts them where they came from, because the
// first plan's session has their scenarios again. Returns the settings to save and the runs that change block or number.
export function planSwap(env, date, to) {
  const { B, runs } = env;
  const plan = { ...(env.settings.plan || {}) };
  delete plan[date];
  if (planOn({ plan }, date, B) !== planOn({ plan: { [date]: to } }, date, B)) plan[date] = to;
  const kinds = { ...(env.settings.kinds || {}) };
  delete kinds[date];
  const settings = { ...env.settings, plan, kinds };
  const mine = runs.filter((r) => r.date === date)
    .sort((a, b) => (a.ts || 0) - (b.ts || 0) || a.run_no - b.run_no);
  const rest = runs.filter((r) => r.date !== date);
  // the new session as it would be with nothing played yet, so the runs decide nothing about their own plan
  const ses = buildSession({ ...env, settings, runs: rest }, date);
  const blocks = new Map();
  for (const t of ses.tasks) if (t.block !== 'Practice') { if (!blocks.has(t.scenario_id)) blocks.set(t.scenario_id, []); blocks.get(t.scenario_id).push(t); }
  const top = new Map();
  const place = (r, block) => { const k = `${block}|${r.scenario_id}`; const no = (top.get(k) || 0) + 1; top.set(k, no); return { r, block, no }; };
  const count = (t) => top.get(taskKey(t)) || 0;
  const out = mine.map((r) => {
    const ts = blocks.get(r.scenario_id) || [];
    // a scenario can be in two blocks of a session: fill the planned runs of the first, then the next
    const t = ts.find((x) => !x.optional && count(x) < x.runs) || ts.find((x) => !x.optional) || ts[0];
    return place(r, t ? t.block : r.block === 'Practice' ? 'Practice' : 'Kept');
  });
  // the number of runs a scenario can hold is the same in every block, so only joining two blocks can go over
  const over = out.find((x) => x.no > MAX_RUN);
  if (over) return { error: `That would put more than ${MAX_RUN} runs of one scenario in one place, the most it holds.` };
  const moves = out.filter(({ r, block, no }) => r.block !== block || r.run_no !== no)
    .map(({ r, block, no }) => ({ block: r.block, scenario_id: r.scenario_id, run_no: r.run_no, to_block: block, to_run_no: no }));
  return { settings: { plan, kinds }, moves, matched: out.filter((x) => x.block !== 'Kept' && x.block !== 'Practice').length, kept: out.filter((x) => x.block === 'Kept').length,
    runs: [...rest, ...out.map(({ r, block, no }) => ({ ...r, block, run_no: no }))] };
}

// Every run of `from` onto `to`, with nothing on `to` replaced.
// If `to` has no session yet, the day's plan goes with the runs (type, focus three, custom list), so each run lands
// in the same task. Otherwise each run joins the same task on `to` if it has one, else the same scenario in another
// block, else Practice, numbered after the runs already there. A run that would not show on `to` goes to Practice.
export function planMove(env, from, to, today = null) {
  const { B, runs } = env;
  const src = runs.filter((r) => r.date === from)
    .sort((a, b) => (a.block < b.block ? -1 : a.block > b.block ? 1 : a.scenario_id < b.scenario_id ? -1 : a.scenario_id > b.scenario_id ? 1 : a.run_no - b.run_no));
  if (!src.length) return { error: 'There are no runs on that day to move.' };
  const dst = runs.filter((r) => r.date === to);
  const fresh = !dst.some((r) => r.block !== 'Practice');
  const kinds = { ...(env.settings.kinds || {}) };
  const custom = { ...(env.settings.custom || {}) };
  const focus = {};
  const practice = [...new Set([...((env.practice || {})[to] || []), ...((env.practice || {})[from] || [])])];
  if (fresh) {
    if (kinds[from]) kinds[to] = kinds[from]; else delete kinds[to];
    if (custom[from]) custom[to] = custom[from];
    if ((env.focus || {})[from]) focus[to] = env.focus[from];
  }
  // the day takes the plan it was played on with it (Cherry's splits or a set plan), and the days around it keep theirs
  const planMap = { ...(env.settings.plan || {}) };
  const was = planOn(env.settings, from, B);
  const replan = fresh && planOn(env.settings, to, B) !== was;
  if (replan) {
    const next = addDays(to, 1);
    if (!planMap[next]) planMap[next] = planOn(env.settings, next, B);
    planMap[to] = was;
  }
  const withPlan = replan ? { plan: planMap } : {};
  const rest = runs.filter((r) => r.date !== from);
  const envTo = (list) => ({ ...env, runs: list, settings: { ...env.settings, ...withPlan, kinds, custom }, focus: { ...env.focus, ...focus }, practice: { ...env.practice, [to]: practice } });

  const ses = buildSession(envTo(rest), to);
  const have = new Set(ses.tasks.map(taskKey));
  const blockOf = new Map();
  for (const t of ses.tasks) if (!blockOf.has(t.scenario_id)) blockOf.set(t.scenario_id, t.block);
  const number = (picks) => {
    const top = new Map();
    for (const r of dst) { const k = `${r.block}|${r.scenario_id}`; top.set(k, Math.max(top.get(k) || 0, r.run_no)); }
    return picks.map(({ r, block }) => { const k = `${block}|${r.scenario_id}`; const no = (top.get(k) || 0) + 1; top.set(k, no); return { r, block, no }; });
  };
  const moved = (list) => list.map(({ r, block, no }) => ({ ...r, date: to, block, run_no: no }));

  let picks = src.map((r) => ({ r, block: fresh || have.has(`${r.block}|${r.scenario_id}`) ? r.block : blockOf.get(r.scenario_id) || 'Practice' }));
  // check the result the way the tracker draws it, and send anything that would be hidden to Practice
  const trial = number(picks);
  const shown = new Set();
  for (const t of buildSession(envTo([...rest, ...moved(trial)]), to).tasks) for (const x of Object.values(t.runMap)) shown.add(`${t.block}|${t.scenario_id}|${x.run_no}`);
  picks = trial.map(({ r, block, no }) => ({ r, block: shown.has(`${block}|${r.scenario_id}|${no}`) ? block : 'Practice' }));
  const final = number(picks);
  const over = final.find((x) => x.no > MAX_RUN);
  if (over) return { error: `That would put more than ${MAX_RUN} runs of one scenario on the day, the most it holds.` };

  const after = [...rest, ...moved(final)];
  const pinned = keepKinds(runs, after, kinds, today, { B, settings: { ...env.settings, ...withPlan } }) || kinds;
  delete pinned[from]; delete custom[from];
  return {
    fresh, count: src.length,
    moves: final.map(({ r, block, no }) => ({ block: r.block, scenario_id: r.scenario_id, run_no: r.run_no, to_block: block, to_run_no: no })),
    runs: after,
    plan: { settings: { kinds: pinned, custom, ...withPlan }, focus, practice: { [to]: practice } },
  };
}
