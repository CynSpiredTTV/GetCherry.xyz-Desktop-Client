// @ts-nocheck
// Copied unchanged from the Cherry site (shared/activity.js), multi-benchmark build, uncommitted. Do not edit here: copy it again.
// What a training history looks like day by day: the thread of sessions, per-session highlights, recent events.
// Shared by the tracker in the browser and by the server (Community, profiles), so both tell the same story from the same runs.
// env is the engine's { B, runs, settings, focus, practice }; notes is optional and only ever passed for your own tracker.
import { bestsOf, computeRanks, pointsOf, rankInfo } from './ranks.js';
import { buildSession, sessionDates, addDays, diffDays, walker } from './engine.js';

// seed: results from an earlier makeActivity to start from (the browser passes past days along when only today changed).
export function makeActivity(env, today, notes = {}, seed = null) {
  const { B, runs } = env;
  const memo = new Map(seed || []);
  const cached = (k, fn) => { if (!memo.has(k)) memo.set(k, fn()); return memo.get(k); };
  const dates = () => cached('dates', () => sessionDates(runs));
  // Every day with a run of any kind, Practice included - unlike dates(), which only counts a day as a
  // session once a non-Practice run lands on it. The ladder's day-by-day view needs this: someone who
  // grinds one scenario in Practice all day, without doing their normal split, still wants to see that
  // day's PBs as their own entry instead of folded into whenever their next real session happens.
  const activityDates = () => cached('adates', () => [...new Set(runs.map((r) => r.date))].sort());

  const session = (date) => cached(`s|${date}`, () => buildSession(env, date));
  // Bests and ranks as of the end of a day, each worked out once per day however many views ask for it.
  const bestsThrough = (date) => cached(`b|${date}`, () => bestsOf(runs, date ? { through: date } : {}));
  const ranksThrough = (date) => cached(`r|${date}`, () => computeRanks(B, bestsThrough(date)));
  const ranksNow = () => ranksThrough(null);

  // Every calendar day from the first session to today, then the planned sessions after it.
  function timeline(planned = 4) {
    return cached(`tl|${planned}`, () => {
      const ds = new Set(dates());
      const first = dates()[0] && dates()[0] < today ? dates()[0] : today;
      const out = [];
      let n = 0;
      const step = walker(B, env.settings); // the same types buildSession would give, without building the sessions
      for (let d = first; d <= today; d = addDays(d, 1)) {
        if (ds.has(d) || d === today) { n++; out.push({ date: d, n, kind: step(d).kind, state: d === today ? 'today' : 'past' }); }
        else out.push({ date: d, rest: true });
      }
      for (let i = 1; i <= planned; i++) out.push({ date: addDays(today, i), n: n + i, kind: step(addDays(today, i)).kind, state: 'plan' });
      return out;
    });
  }

  // Highlights of one session: new bests, rank-ups, completion and where the overall rank ended.
  function dayStats(date) {
    return cached(`d|${date}`, () => {
      const ses = session(date);
      const prevB = bestsThrough(addDays(date, -1));
      const nowB = bestsThrough(date);
      const pbs = []; const ups = []; const firsts = [];
      for (const sc of B.scenarios) {
        const a = prevB.get(sc.id); const b = nowB.get(sc.id);
        if (!b || b.date !== date) continue;
        if (!a) { firsts.push(sc.id); continue; }
        if (b.score > a.score) {
          pbs.push({ sid: sc.id, score: b.score, delta: b.score - a.score });
          const i0 = rankInfo(sc.thresholds, a.score).idx; const i1 = rankInfo(sc.thresholds, b.score).idx;
          if (i1 > i0) ups.push({ sid: sc.id, to: i1 });
        }
      }
      const R0 = ranksThrough(addDays(date, -1)); const R1 = ranksThrough(date);
      return {
        date, n: ses.n, kind: ses.kind, frac: ses.frac, done: ses.done, total: ses.total, runs: runs.filter((r) => r.date === date).length,
        pbs: pbs.sort((x, y) => y.delta - x.delta), ups, firsts, overall: R1.overall, overallUp: R1.overall > R0.overall,
        points: pointsOf(R1), gain: pointsOf(R1) - pointsOf(R0), note: notes[date] || '',
        subsUp: R1.subs.filter((x, i) => x.idx > R0.subs[i].idx).length,
      };
    });
  }

  // The last `days` calendar days, oldest first: before the first session, rest days, or a session summary.
  function thread(days = 14) {
    return cached(`th|${days}`, () => {
      const ds = new Set(dates());
      const first = dates()[0];
      const out = [];
      for (let k = days - 1; k >= 0; k--) {
        const d = addDays(today, -k);
        if (!first || d < first) out.push({ none: true, date: d });
        else if (!ds.has(d)) out.push({ rest: true, date: d });
        else { const st = dayStats(d); out.push({ date: d, n: st.n, kind: st.kind, frac: st.frac, idx: st.overall, pb: st.pbs.length }); }
      }
      return out;
    });
  }

  // Rank-ups, new bests, sessions and overall rank-ups over the last `days` days, newest first.
  function events(days = 7) {
    return cached(`ev|${days}`, () => {
      const out = [];
      const sessionDays = new Set(dates());
      for (const d of activityDates()) {
        if (diffDays(today, d) > days || d > today) continue;
        const st = dayStats(d);
        const dayRuns = runs.filter((r) => r.date === d);
        const last = Math.max(...dayRuns.map((r) => r.ts || 0));
        const tsOf = (sid) => Math.max(...dayRuns.filter((r) => r.scenario_id === sid).map((r) => r.ts || 0));
        for (const u of st.ups) out.push({ type: 'rankup', sid: u.sid, to: u.to, ts: tsOf(u.sid), date: d });
        for (const b of st.pbs.filter((x) => !st.ups.some((u) => u.sid === x.sid)).slice(0, 2)) out.push({ type: 'best', sid: b.sid, score: b.score, delta: b.delta, ts: tsOf(b.sid), date: d });
        // a "session" card means the planned session itself: skip it on a day that was Practice only, so the feed
        // doesn't claim a session happened when the player just grinded, while still surfacing their PBs above.
        if (sessionDays.has(d) && (st.frac >= 1 || d !== today)) out.push({ type: 'session', n: st.n, kind: st.kind, frac: st.frac, ts: last, date: d });
        if (st.overallUp) out.push({ type: 'overall', to: st.overall, ts: last, date: d });
      }
      return out.sort((a, b) => b.ts - a.ts);
    });
  }

  // Ranks after each of the last `n` days with any activity, and just before the first of them: the ladder's day-by-day view.
  function history(n = 14) {
    return cached(`h|${n}`, () => {
      const past = activityDates().filter((d) => d <= today); // sorted, so a date's position is its place in the thread
      const days = past.map((d, i) => ({ date: d, n: i + 1 })).slice(-n).map((t) => ({ ...t, label: `S${t.n}`, R: ranksThrough(t.date) }));
      return { days, R0: ranksThrough(days.length ? addDays(days[0].date, -1) : today) };
    });
  }

  // The same history in a compact form for sending over the wire: bests before the window and what each day improved.
  function historyDelta(n = 14) {
    return cached(`hd|${n}`, () => {
      const ds = activityDates().slice(-n);
      if (!ds.length) return { base: {}, days: [] };
      const base = {};
      for (const [id, b] of bestsOf(runs, { through: addDays(ds[0], -1) })) base[id] = b.score;
      const total = activityDates().length;
      const days = ds.map((d, i) => {
        const best = {};
        const from = i ? ds[i - 1] : addDays(ds[0], -1);
        for (const r of runs) if (r.date > from && r.date <= d && !(r.score <= (best[r.scenario_id] ?? -Infinity))) best[r.scenario_id] = r.score;
        return { date: d, n: total - ds.length + i + 1, best };
      });
      return { base, days };
    });
  }

  return { session, ranksThrough, ranksNow, timeline, dayStats, thread, events, history, historyDelta, dates, points: () => pointsOf(ranksNow()), memo };
}

// Same rule as history.js: days in a row with a session, live while the last one was today or yesterday.
export function streakOf(dates, today) {
  const ds = [...new Set(dates)].sort();
  let run = 0; let prev = null;
  for (const d of ds) { run = prev != null && diffDays(d, prev) === 1 ? run + 1 : 1; prev = d; }
  const gap = prev == null ? 99 : diffDays(today, prev);
  return gap >= 0 && gap <= 1 ? run : 0;
}

// Rebuild the ladder history from historyDelta: the client side of the compact form.
export function historyFromDelta(B, delta) {
  const toMap = (o) => new Map(Object.entries(o).map(([id, score]) => [id, { score, date: '', ts: 0 }]));
  const carry = { ...delta.base };
  const R0 = computeRanks(B, toMap(carry));
  const days = delta.days.map((d) => {
    for (const [id, s] of Object.entries(d.best)) if (!(carry[id] >= s)) carry[id] = s;
    return { date: d.date, n: d.n, label: `S${d.n}`, R: computeRanks(B, toMap(carry)) };
  });
  return { days, R0 };
}
