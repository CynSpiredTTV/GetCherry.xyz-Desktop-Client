// @ts-nocheck
// Copied unchanged from the Cherry site (public/js/board.js), multi-benchmark build, uncommitted. Do not edit here: copy it again.
// The ladder board, shared by the Ladder page and every profile.
// One row per scenario with a pill for each rank. A pill shows that rank's threshold and fills as the best
// score climbs through it, so the empty part of a pill is the points still needed.
// High scores fills each pill to the best. Day by day keeps the best from before the range in a quiet base
// and lays each session's gain on top in its own colour, so you can see which day moved what.
import { h, fmt, signed, shortDate } from './h.js';
import * as store from './store.js';
import { cx } from './parts.js';
import { shortName } from '../shared/ranks.js';

// Distinct from each other and readable on the dark ground. The order runs oldest to newest.
const DAY_COLORS = ['#a98bff', '#f2a65a', '#5fd3a1', '#62b8ff', '#ff86b0', '#e6dc6a'];

// A longer range than that runs along one sweep instead, purple for the oldest session to orange for the
// newest, so any number of sessions fits and the first and last never share a colour.
const SWEEP = ['#a98bff', '#62b8ff', '#5fd3a1', '#e6dc6a', '#f2a65a'];

// Colour for session k of len in the range, always a plain hex so the share image can use it too.
export function dayColor(k, len) {
  if (len <= DAY_COLORS.length) return DAY_COLORS[k];
  const t = (k / (len - 1)) * (SWEEP.length - 1);
  const i = Math.min(SWEEP.length - 2, Math.floor(t));
  return mixHex(SWEEP[i], SWEEP[i + 1], t - i);
}

// a to b by w (0..1), mixed in Oklab so the middle of the sweep stays as bright as its ends
const toLin = (c) => { c /= 255; return c <= 0.04045 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4; };
const toSrgb = (c) => Math.round(255 * Math.min(1, Math.max(0, c <= 0.0031308 ? c * 12.92 : 1.055 * c ** (1 / 2.4) - 0.055)));
function oklab(hex) {
  const n = parseInt(hex.slice(1), 16);
  const [r, g, b] = [n >> 16, (n >> 8) & 255, n & 255].map(toLin);
  const l = Math.cbrt(0.4122214708 * r + 0.5363325363 * g + 0.0514459929 * b);
  const m = Math.cbrt(0.2119034982 * r + 0.6806995451 * g + 0.1073969566 * b);
  const s = Math.cbrt(0.0883024619 * r + 0.2817188376 * g + 0.6299787005 * b);
  return [0.2104542553 * l + 0.793617785 * m - 0.0040720468 * s, 1.9779984951 * l - 2.428592205 * m + 0.4505937099 * s, 0.0259040371 * l + 0.7827717662 * m - 0.808675766 * s];
}
export function mixHex(a, b, w) {
  if (w <= 0) return a;
  if (w >= 1) return b;
  const A = oklab(a); const B = oklab(b);
  const [L, x, y] = A.map((v, i) => v + (B[i] - v) * w);
  const l = (L + 0.3963377774 * x + 0.2158037573 * y) ** 3;
  const m = (L - 0.1055613458 * x - 0.0638541728 * y) ** 3;
  const s = (L - 0.0894841775 * x - 1.291485548 * y) ** 3;
  const rgb = [4.0767416621 * l - 3.3077115913 * m + 0.2309699292 * s, -1.2684380046 * l + 2.6097574011 * m - 0.3413193965 * s, -0.0041960863 * l - 0.7034186147 * m + 1.707614701 * s];
  return `#${rgb.map((c) => toSrgb(c).toString(16).padStart(2, '0')).join('')}`;
}

export const short = (sc, B = store.S.B) => shortName(B, sc.name);
export const num = (n) => (n == null ? '–' : Number.isInteger(n) ? fmt(n) : n.toLocaleString('en-GB', { maximumFractionDigits: 2 }));
const tiny = (n) => (n >= 10000 ? `${(n / 1000).toFixed(1).replace(/\.0$/, '')}k` : num(n));
const pct = (a, b) => (a ? `${((b - a) / a * 100).toFixed(1)}%` : '');

// position on the ladder in pill units: 2.4 is 40% of the way through the third pill
export function pos(thr, score) {
  if (score == null) return 0;
  const r = store.rankInfo(thr, score);
  return r.idx + (r.prog ?? 0);
}

// The default range: the last four sessions.
export function defaultRange(hist) {
  const n = hist.days.length;
  return [Math.max(0, n - 4), n - 1];
}
export function clampRange(hist, [a, b]) {
  const n = hist.days.length;
  b = Math.max(0, Math.min(n - 1, b));
  a = Math.max(0, Math.min(b, a));
  return [a, b];
}

// Controls: what to show, the session range in day-by-day, and which rows.
export function boardControls({ hist, mode, range, filter, filters, onMode, onRange, onFilter }) {
  const [a, b] = range;
  const opt = (i) => h('option', { value: i, selected: null }, `${hist.days[i].label}, ${shortDate(hist.days[i].date)}`);
  const sel = (val, lo, hi, on, label) => h('select', { 'aria-label': label, onchange: (e) => on(Number(e.target.value)) },
    hist.days.map((_, i) => i).filter((i) => i >= lo && i <= hi).map((i) => { const o = opt(i); if (i === val) o.selected = true; return o; }));
  return h('div', { class: 'controls boardctl' },
    segOf([['high', 'High scores'], ['day', 'Day by day']], mode, onMode, 'Show'),
    mode === 'day' && hist.days.length > 1 && h('div', { class: 'range' },
      h('span', { class: 'mute' }, 'From'), sel(a, 0, b, (v) => onRange(clampRange(hist, [v, Math.max(b, v)])), 'First session'),
      h('span', { class: 'mute' }, 'to'), sel(b, a, hist.days.length - 1, (v) => onRange(clampRange(hist, [Math.min(a, v), v])), 'Last session')),
    filters && segOf(filters, filter, onFilter, 'Rows'));
}
function segOf(options, value, onChange, label) {
  return h('div', { class: 'seg', role: 'group', 'aria-label': label },
    options.map(([v, l]) => h('button', { type: 'button', class: v === value ? 'on' : null, 'aria-pressed': String(v === value), onclick: () => onChange(v) }, l)));
}

// What changed across the range, for the legend and the filters.
// A range that starts at the very first session (S1) uses that session as the before,
// since there is nothing earlier to compare it with.
export function rangeInfo(B, hist, [a, b]) {
  const first = a === 0 && hist.days[0].n === 1;
  const start = first ? 1 : a;
  const before = first ? hist.days[0].R : a > 0 ? hist.days[a - 1].R : hist.R0;
  const baseLabel = first ? `First session (${hist.days[0].label})` : `Best before ${hist.days[a].label}`;
  const steps = [];
  let prev = before;
  for (let i = start; i <= b; i++) {
    const R = hist.days[i].R;
    let bests = 0; let ups = 0; let firsts = 0;
    for (const sc of B.scenarios) {
      const x = prev.scen[sc.id]; const y = R.scen[sc.id];
      if (y.score == null) continue;
      if (x.score == null) firsts++;
      else if (y.score > x.score) { bests++; if (y.idx > x.idx) ups++; }
    }
    steps.push({ i, day: hist.days[i], R, prev, bests, ups, firsts, color: dayColor(i - start, b - start + 1), overallUp: R.overall > prev.overall ? R.overall : 0 });
    prev = R;
  }
  return { before, after: hist.days[b].R, steps, first, baseLabel };
}

export function boardLegend(B, hist, range) {
  const info = rangeInfo(B, hist, range);
  const gain = store.pointsOf(info.after) - store.pointsOf(info.before);
  // a long range lists only the sessions that moved something, and counts the rest
  const long = info.steps.length > DAY_COLORS.length;
  const shown = long ? info.steps.filter((s) => s.bests || s.firsts) : info.steps;
  const quiet = info.steps.length - shown.length;
  return h('div', { class: 'blegend' },
    h('span', null, h('i', { class: 'sw base' }), info.baseLabel),
    quiet > 0 && h('span', { class: 'mute' }, `${quiet} session${quiet === 1 ? '' : 's'} with no new bests`),
    shown.map((s) => h('span', null, h('i', { class: 'sw', style: { '--d': s.color } }),
      h('b', null, s.day.label), h('span', { class: 'mute' }, ` ${shortDate(s.day.date)}`), ' ',
      s.bests || s.firsts ? [s.bests ? `${s.bests} new best${s.bests === 1 ? '' : 's'}` : '', s.bests && s.ups ? `, ${s.ups} rank-up${s.ups === 1 ? '' : 's'}` : '', s.firsts ? `${s.bests ? ', ' : ''}${s.firsts} first run${s.firsts === 1 ? '' : 's'}` : ''].join('')
        : h('span', { class: 'mute' }, 'no new bests'))),
    h('span', { class: 'total' }, gain > 0 ? h('b', { class: 'good' }, `${signed(gain)} points`) : h('span', { class: 'mute' }, 'no points gained'),
      info.after.overall > info.before.overall ? [' and ', h('b', { style: { color: store.rcolor(info.after.overall, B) } }, `${store.rname(info.after.overall, B)} overall`)] : null));
}

// rows: which scenarios to show. inPlan marks today's tasks. mine draws your own best as a thin line above (compare).
export function ladderBoard({ B, hist, mode = 'high', range = null, filter = 'all', match = () => true, inPlan = null, mine = null, mineName = 'You', current = null }) {
  const n = B.nRanks;
  const day = mode === 'day' && hist.days.length;
  const info = day ? rangeInfo(B, hist, range) : null;
  // APP: 'high' mode shows where you stand right now, not as of the last qualifying session -
  // hist.days only has entries for days with a non-Practice run, so a same-day Practice PB
  // would otherwise be invisible here until a Main/Test run also lands that day.
  const R = day ? info.after : (current ?? (hist.days.length ? hist.days[hist.days.length - 1].R : hist.R0));
  const Rshow = R;
  const moved = (sid) => day && (info.before.scen[sid].score ?? -1) !== (info.after.scen[sid].score ?? -1);
  const keep = (sc) => {
    if (!match(sc)) return false;
    const r = Rshow.scen[sc.id];
    if (filter === 'close') return r.score != null && r.idx < n && r.prog >= 0.7;
    if (filter === 'moved') return day ? moved(sc.id) : true;
    if (filter === 'plan') return inPlan ? inPlan.has(sc.id) : true;
    return true;
  };

  const cats = [...new Set(B.scenarios.map((s) => s.category))];
  const out = [];
  for (const c of cats) {
    const subs = B.subList.filter((s) => s.cat === c && s.scen.some((id) => keep(B.scById[id])));
    if (!subs.length) continue;
    out.push(h('section', { class: 'bcat', 'aria-label': c },
      h('div', { class: 'bhead' }, h('h2', null, c),
        h('div', { class: 'bnames', style: { '--n': n }, 'aria-hidden': 'true' }, B.ranks.map((nm, i) => h('span', { style: { '--c': store.rcolor(i + 1, B) } }, nm)))),
      subs.map((sub) => [subHead(B, sub, Rshow, info), ...sub.scen.map((id) => B.scById[id]).filter(keep).map((sc) => row(B, sc, Rshow, info, inPlan, mine, mineName))])));
  }
  if (day) queueSpread();
  return h('div', { class: cx('board', day && 'daymode') },
    day && boardLegend(B, hist, range),
    out.length ? out : h('p', { class: 'empty' }, filter === 'moved' ? 'Nothing moved in those sessions. Widen the range to see more.' : filter === 'close' ? 'Nothing is within 30% of its next rank right now.' : 'No scenario matches that.'));
}

function subHead(B, sub, R, info) {
  const rs = R.subByKey[sub.key];
  let note;
  if (info) {
    const was = info.before.subByKey[sub.key].idx;
    note = rs.idx > was
      ? h('span', { class: 'chg up' }, h('span', { style: { color: store.rcolor(was, B) } }, store.rname(was, B)), ' → ', h('b', { style: { color: store.rcolor(rs.idx, B) } }, store.rname(rs.idx, B)))
      : h('span', { class: 'mute' }, 'no change');
  } else {
    note = h('span', { class: 'mute' }, rs.idx >= B.nRanks ? 'top of the ladder' : `${rs.atLow} of ${sub.scen.length} at ${store.rname(rs.idx, B)}, lift ${rs.atLow === 1 ? 'that one' : 'those'} for ${store.rname(rs.idx + 1, B)}`);
  }
  const up = info && rs.idx > info.before.subByKey[sub.key].idx;
  return h('div', { class: 'bsub' },
    h('b', null, sub.sub), !up && h('span', { class: 'rk', style: { '--c': store.rcolor(rs.idx, B) } }, store.rname(rs.idx, B)), note);
}

function row(B, sc, R, info, inPlan, mine, mineName) {
  const n = B.nRanks;
  const thr = sc.thresholds;
  const r = R.scen[sc.id];
  // the fill: one segment for high scores, or a base and a segment per session for day by day
  let segs;
  let line;
  if (info) {
    const base = info.before.scen[sc.id].score;
    segs = [{ from: 0, to: pos(thr, base), base: true }];
    for (const s of info.steps) {
      const x = s.prev.scen[sc.id].score; const y = s.R.scen[sc.id].score;
      if (y != null && (x == null || y > x)) segs.push({ from: pos(thr, x), to: pos(thr, y), color: s.color, label: s.day.label, x, y });
    }
    const end = r.score;
    line = base == null && end == null ? h('span', null, 'No runs yet')
      : base == null ? [h('span', { class: 'good' }, num(end)), h('span', null, 'first runs in this range')]
        : end > base ? [h('span', null, num(base), ' → ', h('b', { class: 'good' }, num(end))), h('span', { class: 'good' }, `▲ ${signed(end - base)} (${pct(base, end)})`)]
          : [h('span', null, `Best ${num(end)}`), h('span', { class: 'mute' }, 'no change')];
  } else {
    segs = [{ from: 0, to: pos(thr, r.score), rank: true }];
    line = r.score == null ? h('span', null, 'No runs yet') : h('span', null, 'Best ', h('b', { class: 'good' }, num(r.score)));
  }
  const gap = r.score != null && r.next != null
    ? h('span', { class: r.prog >= 0.7 ? 'close' : null }, h('b', null, fmt(r.gap)), ` to ${store.rname(r.idx + 1, B)}`, h('span', { class: 'mute' }, ` (${Math.floor(r.prog * 100)}%)`))
    : r.score != null ? h('span', { style: { color: store.rcolor(n, B) } }, 'top rank') : null;
  const you = mine ? mine.get(sc.id)?.score ?? null : null;
  const youAt = you != null ? pos(thr, you) : null;

  const pills = B.ranks.map((name, i) => {
    const full = Math.min(1, Math.max(0, pos(thr, r.score) - i));
    const parts = segs.map((s) => {
      const lo = Math.min(1, Math.max(0, s.from - i)); const hi = Math.min(1, Math.max(0, s.to - i));
      if (hi <= lo) return null;
      return h('i', { class: cx(s.base && 'base', s.rank && 'rank'), style: { left: `calc(${lo * 100}% - var(--sk))`, width: `calc(${(hi - lo) * 100}% + var(--sk))`, '--d': s.color || null } });
    });
    const state = full >= 1 ? 'on' : full > 0 ? 'part' : null;
    return h('span', {
      class: cx('bpill', state), style: { '--c': store.rcolor(i + 1, B) },
      title: `${name} at ${num(thr[i])}${state === 'part' ? `: ${fmt(thr[i] - r.score)} to go` : state === 'on' ? ': reached' : ''}`,
    }, parts, h('span', { class: 'v' }, num(thr[i])), h('span', { class: 'vs', 'aria-hidden': 'true' }, tiny(thr[i])));
  });

  // compare: a thin line above their pills, filled to your own best
  const mineLine = mine ? h('div', { class: 'bmine', style: { '--n': n }, title: you != null ? `${mineName}: ${num(you)}` : `${mineName}: no runs yet` },
    B.ranks.map((_, i) => {
      const f = youAt == null ? 0 : Math.min(1, Math.max(0, youAt - i));
      return h('span', { style: { '--c': store.rcolor(i + 1, B) } }, f > 0 && h('i', { style: { width: `${f * 100}%` } }));
    })) : null;
  const vs = !mine ? null
    : you == null ? h('span', { class: 'mute' }, `${mineName}: no runs`)
      : r.score == null || you > r.score ? h('span', { class: 'ahead' }, `${mineName} ${num(you)}`, r.score != null ? h('span', { class: 'mute' }, ` (${fmt(you - r.score)} ahead)`) : null)
        : you < r.score ? h('span', { class: 'behind' }, `${mineName} ${num(you)}`, h('span', { class: 'mute' }, ` (${fmt(r.score - you)} behind)`))
          : h('span', null, `${mineName} ${num(you)}`, h('span', { class: 'mute' }, ' (level)'));

  // day by day: a small session tag above where each improvement ends
  const tags = info && segs.filter((s) => s.label).map((s) => h('span', {
    class: 'btag', style: { '--d': s.color, left: at(s.to, n) }, 'data-at': at(s.to, n), title: `${s.label}: ${num(s.y)}`,
  }, s.label));

  return h('div', { class: cx('brow', inPlan && inPlan.has(sc.id) && 'plan') },
    h('div', { class: 'bname' },
      h('div', { class: 'nm' }, short(sc, B)),
      h('div', { class: 'info' }, line, gap, vs)),
    h('div', { class: 'bbar' }, tags && tags.length ? h('div', { class: 'btags', 'aria-hidden': 'true' }, tags) : info ? h('div', { class: 'btags' }) : null,
    mineLine,
    h('div', { class: 'bpills', style: { '--n': n }, role: 'img', 'aria-label': `${short(sc, B)}: ${r.score == null ? 'no runs yet' : `best ${num(r.score)}, ${store.rname(r.idx, B)}${r.next != null ? `, ${fmt(r.gap)} to ${store.rname(r.idx + 1, B)}` : ''}`}` }, pills)));
}

// where a ladder position sits across the bar, allowing for the gaps between pills
const at = (p, n) => `calc((100% - (${n} - 1) * var(--g)) * ${(p / n).toFixed(5)} + ${Math.min(n - 1, Math.floor(p))} * var(--g))`;

// Tags are centred on the end of their segment, then nudged apart so neighbours never overlap.
function spreadTags(root = document) {
  for (const row of root.querySelectorAll('.btags')) {
    const tags = [...row.children];
    if (!tags.length) continue;
    tags.forEach((t) => { t.style.left = t.dataset.at; t.style.transform = ''; });
    const W = row.clientWidth;
    const box = tags.map((t) => ({ t, w: t.offsetWidth, x: t.offsetLeft - t.offsetWidth / 2 }));
    for (let i = 0; i < box.length; i++) {
      box[i].x = Math.max(0, Math.min(W - box[i].w, box[i].x));
      if (i) box[i].x = Math.max(box[i].x, box[i - 1].x + box[i - 1].w + 3);
    }
    // anything pushed off the right end slides back, pushing its neighbours left
    for (let i = box.length - 1; i >= 0; i--) {
      const lim = i === box.length - 1 ? W : box[i + 1].x - 3;
      box[i].x = Math.max(0, Math.min(box[i].x, lim - box[i].w));
    }
    box.forEach((b) => { b.t.style.left = `${b.x}px`; b.t.style.transform = 'none'; });
  }
}
let spreadQueued = false;
function queueSpread() {
  if (spreadQueued) return;
  spreadQueued = true;
  requestAnimationFrame(() => requestAnimationFrame(() => { spreadQueued = false; spreadTags(); }));
}
addEventListener('resize', queueSpread);
