// Makes testdata/schedule.json: what the website's own schedule code (the copy in frontend/src/shared) says about
// many made-up histories, for internal/core/schedule_test.go to match. Run it again after the shared files change:
//   node testdata/gen-schedule.mjs
// It reads the sample answers of the site in Desktop-Client-Multibench/samples when they are there, else the
// copies kept in testdata/samples.
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { makeBench, addPlans } from '../frontend/src/shared/ranks.js';
import { sessionNo, sessionDates, plannedKind, kindFor, planOn, kindsOf, walker, addDays, CHERRY } from '../frontend/src/shared/engine.js';
import { keepKinds } from '../frontend/src/shared/days.js';
import { makeActivity } from '../frontend/src/shared/activity.js';

const here = path.dirname(fileURLToPath(import.meta.url));
const samples = [path.join(here, 'samples'), path.join(here, '..', 'Desktop-Client-Multibench', 'samples')].find((d) => fs.existsSync(path.join(d, 'benchmarks.json')));
const read = (name) => JSON.parse(fs.readFileSync(path.join(samples, name), 'utf8'));
const defs = read('benchmarks.json').benches;

// the benchmarks the cases run on: a Viscose, a Voltaic with VDIM, a Jade Palace with one subcategory
const PICK = [
  { key: 'medium' },
  { key: 'voltaic_intermediate', plans: 'plans-voltaic_intermediate.json' },
  { key: 'voltaic_novice', plans: 'plans-voltaic_novice.json' },
  { key: 'jadeair_fundamentals' },
  { key: 'jadeair_hard' },
];

// a small seeded random, so the file only changes when the code under test does
let seed = 20261215;
const rnd = () => { seed = (seed * 1664525 + 1013904223) % 4294967296; return seed / 4294967296; };
const int = (n) => Math.floor(rnd() * n);
const pick = (a) => a[int(a.length)];

const START = '2026-03-01';
const cases = [];
for (const { key, plans } of PICK) {
  const B = makeBench(key, defs[key]);
  const planFile = plans ? read(plans) : null;
  if (planFile) addPlans(B, planFile);
  const planKeys = Object.keys(B.plans);
  for (let i = 0; i < 30; i++) {
    const today = addDays(START, 25 + int(15));
    // session days and practice-only days
    const runs = [];
    for (let d = START; d <= today; d = addDays(d, 1)) {
      const r = rnd();
      if (r < 0.55) runs.push({ date: d, block: pick(['Main', 'Test', 'Routine', 'Anchor']) });
      else if (r < 0.65) runs.push({ date: d, block: 'Practice' });
    }
    // plan switches: none, or one to three, and the set plan only if the benchmark has one
    const plan = {};
    const withPlan = planKeys.length > 0 && rnd() < 0.7;
    if (withPlan) for (let k = 0, n = 1 + int(3); k < n; k++) plan[addDays(START, int(30))] = rnd() < 0.3 ? CHERRY : pick([...planKeys, 'not_a_plan']);
    const settings = { plan: withPlan ? plan : undefined, kinds: {} };
    if (!withPlan && rnd() < 0.2) settings.plan = undefined;
    // pins: usually valid for the day's plan, sometimes another plan's or not a type at all
    const pool = [...new Set([...kindsOf(B, CHERRY), ...planKeys.flatMap((p) => kindsOf(B, p)), 'Nonsense'])];
    for (let k = 0, n = int(5); k < n; k++) {
      const d = addDays(START, int(32));
      settings.kinds[d] = rnd() < 0.7 ? pick(kindsOf(B, planOn(settings, d, B))) : pick(pool);
    }
    const env = { B, runs, settings, focus: {}, practice: {} };

    // each day up to today, then the days after it the way the timeline plans them
    const probes = [];
    const step = walker(B, settings);
    const ds = new Set(sessionDates(runs));
    const tl = makeActivity(env, today).timeline(5);
    const future = tl.filter((t) => t.state === 'plan');
    const stepAuto = {};
    for (let d = START; d <= today; d = addDays(d, 1)) if (ds.has(d) || d === today) step(d);
    for (const t of future) stepAuto[t.date] = step(t.date);
    for (let d = START; d <= today; d = addDays(d, 1)) {
      const n = sessionNo(runs, d);
      probes.push({ date: d, n, base: plannedKind(env, d, n), kind: kindFor(env, d, n), plan: planOn(settings, d, B) });
    }
    for (const t of future) probes.push({ date: t.date, n: t.n, base: stepAuto[t.date].auto, kind: t.kind, plan: stepAuto[t.date].plan });

    // a change to the runs of some days: the types each day keeps
    const after = runs.filter(() => rnd() < 0.85);
    if (rnd() < 0.6) after.push({ date: addDays(START, int(20)), block: 'Main' });
    const kept = keepKinds(runs, after, settings.kinds, today, { B, settings });
    cases.push({
      bench: key, plans: plans || '', today,
      settings: { plan: withPlan ? plan : null, kinds: settings.kinds },
      runs, probes, keep: { after, expect: kept },
    });
  }
}

const out = path.join(here, 'schedule.json');
fs.writeFileSync(out, JSON.stringify(cases));
console.log(`${cases.length} cases, ${cases.reduce((a, c) => a + c.probes.length, 0)} days, ${cases.filter((c) => c.keep.expect).length} with moved types -> ${path.relative(process.cwd(), out)}`);
