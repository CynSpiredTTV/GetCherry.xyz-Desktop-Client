// @ts-nocheck
// Not from the site. The website's ladder code asks its store for data; this answers the same calls from the
// app's cached copy of your account. Only what pages/ladder.js, board.js and shot.draw.js use is here.
import { makeBench, bestsOf, rankInfo, rankName, rankColor, pointsOf } from '../shared/ranks.js';
import { addDays } from '../shared/engine.js';
import { makeActivity } from '../shared/activity.js';

export { bestsOf, rankInfo, pointsOf, addDays };

export const S = { B: null, runs: [], settings: {}, focus: {}, practice: {}, today: '', user: null };
let act = null;

// d: { key, bench, plans, runs, inputs, today, user }; plans is the benchmark's set plans, when it has some
export function load(d) {
  const settings = d.inputs.settings ?? {};
  Object.assign(S, {
    B: makeBench(d.key, d.plans ? { ...d.bench, plans: d.plans.plans, extras: d.plans.extras } : d.bench), runs: d.runs, settings, focus: d.inputs.focus ?? {}, practice: d.inputs.practice ?? {},
    today: d.today, user: d.user, sens: d.inputs.sens,
  });
  act = null;
}

export const env = () => ({ B: S.B, runs: S.runs, settings: { ...S.settings, sens: S.sens ?? S.settings.sens }, focus: S.focus, practice: S.practice });
const A = () => (act ??= makeActivity(env(), S.today));

export const session = (date) => A().session(date);
export const ranksNow = () => A().ranksNow();
export const timeline = (planned = 4) => A().timeline(planned);
export const history = () => A().history(14); // the site's ladder looks back 14 sessions
export const meAsPlayer = () => null; // only passed back to history()
export const rname = (idx, B = S.B) => rankName(B, idx);
export const rcolor = (idx, B = S.B) => rankColor(B, idx);
export const hueOf = (name) => { let x = 0; for (const c of String(name || '').toLowerCase()) x = (x * 31 + c.charCodeAt(0)) % 360; return x; };
