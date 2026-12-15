// @ts-nocheck
// Copied unchanged from the Cherry site (public/js/pages/ladder.js), multi-benchmark build, uncommitted, plus the two lines marked APP at the end. To update: copy it again and keep those.
// Aim Tracker, Ladder. Every scenario as a row of rank pills that fill as the best climbs, either as high scores
// or day by day, plus the session-by-session grid.
import { h, fmt, signed, shortDate, seg } from '../h.js';
import * as store from '../store.js';
import { rankChip, subnav, cx, redraw } from '../parts.js';
import { ladderBoard, boardControls, defaultRange, clampRange } from '../board.js';
import { buildSession } from '../../shared/engine.js';
import { shortName } from '../../shared/ranks.js';
import { openShare } from '../shot.js';

const S = store.S;
let view = 'ranks';
let mode = 'high';
let range = null;
let filter = 'all';
let cat = 'all';
let q = '';

export default function ladder() {
  const B = S.B;
  const R = store.ranksNow();
  const ses = store.session(S.today);
  const inPlan = new Set(ses.tasks.map((t) => t.scenario_id));
  const cats = [...new Set(B.scenarios.map((s) => s.category))];
  const match = (sc) => (cat === 'all' || sc.category === cat) && (!q || sc.name.toLowerCase().includes(q.toLowerCase()) || sc.subcategory.toLowerCase().includes(q.toLowerCase()));
  const hist = store.history(store.meAsPlayer());
  range = clampRange(hist, range || defaultRange(hist));
  if (mode === 'high' && filter === 'moved') filter = 'all';
  const filters = [['all', 'All'], ['close', 'Close to a rank-up'], ...(mode === 'day' ? [['moved', 'Moved']] : []), ['plan', "In today's plan"]];

  return h('div', { class: 'wrap page' },
    subnav('ladder'),
    h('div', { class: 'pagehead' }, h('div', null, h('h1', null, 'Ladder'),
      h('p', null, `Each pill is a rank and shows the score it needs. It fills as your best climbs, so the empty part is what is left. Your overall rank is the lowest of your ${B.subList.length} subcategories, and a subcategory sits at its lowest scenario.`))),
    h('div', { class: 'controls' },
      seg([['ranks', 'Ladder'], ['grid', 'Day grid']], view, (v) => { view = v; redraw(); }, 'View'),
      seg([['all', 'All'], ...cats.map((c) => [c, c])], cat, (v) => { cat = v; redraw(); }, 'Category'),
      h('input', { id: 'ladderq', type: 'search', placeholder: 'Find a scenario', value: q, 'aria-label': 'Find a scenario', oninput: (e) => { q = e.target.value; redraw(); } })),
    view === 'ranks'
      ? [boardControls({ hist, mode, range, filter, filters,
        onMode: (v) => { mode = v; redraw(); }, onRange: (r) => { range = r; redraw(); }, onFilter: (v) => { filter = v; redraw(); } }),
      shareBar(B, hist),
      ladderBoard({ B, hist, mode, range, filter, match, inPlan })]
      : gridView(R, match));
}

// Share the ladder as an image, the same one the profile makes. Day by day uses the sessions picked above.
function shareBar(B, hist) {
  if (!S.user) return null;
  const day = mode === 'day' && hist.days.length > 0;
  const user = { username: S.user.username, display_name: S.user.profile?.display_name || null, avatar: S.user.profile?.avatar || null };
  return h('div', { class: 'shotbar' },
    h('button', { class: 'btn sm', type: 'button', onclick: () => openShare({ user, B, hist, mode: day ? 'day' : 'high', range, hue: store.hueOf(S.user.username), whose: 'your' }) },
      day ? 'Share image of these sessions' : 'Share image of high scores'));
}

// Session by session: each cell is that day's best on the scenario. Green is a new best, filled is a rank-up.
function gridView(R, match) {
  const B = S.B;
  const tl = store.timeline(1).filter((t) => !t.rest).slice(-11);
  const bestBefore = new Map();
  const cols = tl.map((t) => {
    if (t.state === 'plan') {
      const env = store.env();
      const draft = buildSession({ ...env, settings: { ...env.settings, kinds: { [t.date]: t.kind } } }, t.date);
      return { t, plan: new Set(draft.tasks.map((x) => x.scenario_id)) };
    }
    const runs = S.runs.filter((r) => r.date === t.date);
    return { t, runs };
  });
  // running best up to the first column
  const first = tl[0].date;
  for (const [id, b] of store.bestsOf(S.runs, { through: store.addDays(first, -1) })) bestBefore.set(id, b.score);

  const rowsFor = (sc) => {
    let best = bestBefore.get(sc.id) ?? null;
    return cols.map(({ t, runs, plan }) => {
      if (plan) return h('td', null, plan.has(sc.id) ? h('div', { class: 'dpill plan', title: 'In the draft plan for the next session' }, 'planned') : h('div', { class: 'dpill none' }, '·'));
      const mine = runs.filter((r) => r.scenario_id === sc.id);
      if (!mine.length) return h('td', null, h('div', { class: 'dpill none', 'aria-label': 'not played' }, '·'));
      const top = Math.max(...mine.map((r) => r.score));
      const i0 = best == null ? 0 : store.rankInfo(sc.thresholds, best).idx;
      const i1 = store.rankInfo(sc.thresholds, Math.max(top, best ?? 0)).idx;
      const pb = best == null || top > best;
      const cls = i1 > i0 ? 'up' : pb ? 'pb' : 'flat';
      const delta = best == null ? null : top - best;
      if (pb) best = top;
      return h('td', null, h('div', { class: cx('dpill', cls), style: { '--c': store.rcolor(i1) }, title: `${shortDate(t.date)}: ${fmt(top)}${i1 > i0 ? `, up to ${store.rname(i1)}` : pb ? ', new best' : ''}` },
        h('span', null, fmt(top)), h('small', null, cls === 'up' ? store.rname(i1) : delta == null ? 'first' : signed(delta))));
    });
  };

  const body = [];
  for (const sub of B.subList) {
    const scs = sub.scen.map((id) => B.scById[id]).filter(match);
    if (!scs.length) continue;
    body.push(h('tr', { class: 'subrow' }, h('th', { colspan: cols.length + 1 }, `${sub.cat}, ${sub.sub} `, rankChip(R.subByKey[sub.key].idx))));
    for (const sc of scs) body.push(h('tr', null, h('th', { class: 'nm', scope: 'row' }, shortName(B, sc.name), h('small', null, store.rname(R.scen[sc.id].idx))), rowsFor(sc)));
  }
  // scenarios a set plan adds (VDIM): no rank, but their scores belong on the grid once you have played them
  const extras = Object.values(B.extras).filter((sc) => cat === 'all' && match(sc) && (bestBefore.has(sc.id) || cols.some((c) => c.runs?.some((r) => r.scenario_id === sc.id))));
  if (extras.length) {
    body.push(h('tr', { class: 'subrow' }, h('th', { colspan: cols.length + 1 }, 'VDIM practice, score only')));
    for (const sc of extras) body.push(h('tr', null, h('th', { class: 'nm', scope: 'row' }, shortName(B, sc.name)), rowsFor(sc)));
  }
  return [
    h('p', { class: 'mute small', style: { 'margin-top': '10px' } }, 'Each pill is your best on that scenario in that session. Green is a new best, a filled pill is a rank-up, an empty slot means it was not in the plan.'),
    h('div', { class: 'dgrid' }, h('table', null,
      h('thead', null, h('tr', null, h('th', { class: 'nm' }, 'Scenario'), cols.map(({ t }) => h('th', { class: t.state === 'today' ? 'today' : null }, t.state === 'plan' ? 'Next' : t.state === 'today' ? 'Today' : `S${t.n}`, h('br'), h('span', { class: 'tiny' }, shortDate(t.date)))))),
      h('tbody', null, body.length ? body : h('tr', null, h('td', { colspan: cols.length + 1, class: 'empty' }, 'No scenario matches that.'))))),
  ];
}

// APP: the app stays open for days, so it puts the range back to the latest sessions when a new one appears
export const resetRange = () => { range = null; };
