<script lang="ts">
  import { api, type Catalog, type Doc, type Summary } from '../lib/api';
  import { app, go } from '../lib/state.svelte';
  import { rankColor, score, shortDay, whole } from '../lib/format';
  import LineChart from '../components/LineChart.svelte';
  import Bars from '../components/Bars.svelte';
  import Icon from '../components/Icon.svelte';

  const ui = $derived(app.ui!);
  let days = $state(30);
  let doc = $state<Doc<Summary> | null>(null);
  let catalog = $state<Catalog | null>(null);
  const s = $derived(doc?.body ?? null);
  const bench = $derived(catalog?.benches[catalog.bench]);

  $effect(() => {
    ui.dataRev; ui.bench.key;
    const wanted = days;
    Promise.all([api.Summary(wanted), api.Benchmarks()]).then(([d, c]) => {
      if (wanted === days) { doc = d; catalog = c; }
    });
  });

  const points = $derived((s?.activity ?? []).map((a, i) => ({ x: i, y: a.points, title: `${shortDay(a.date)}: ${whole(a.points)}` })));
  const weekdays = ['Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday', 'Sunday'];
  const hours = Array.from({ length: 24 }, (_, i) => `${String(i).padStart(2, '0')}:00`);
  const busiest = (xs: number[]) => (xs.length ? xs.indexOf(Math.max(...xs)) : 0);
  // the summary counts weekdays Sunday-first; the habits chart reads Monday-first
  const byWeekday = $derived((s?.habits.by_weekday ?? []).length === 7 ? [...s!.habits.by_weekday.slice(1), s!.habits.by_weekday[0]] : s?.habits.by_weekday ?? []);
  const habitBars = (xs: number[], hot: number) => { const top = Math.max(1, ...xs); return xs.map((v, i) => ({ v, hot: v === top && v > 0, pct: Math.max(v ? 4 : 0, (v / top) * 100) })); };
  const hourBars = $derived(habitBars(s?.habits.by_hour ?? [], busiest(s?.habits.by_hour ?? [])));
  const dayBars = $derived(habitBars(byWeekday, busiest(byWeekday)));
  const windowName = $derived(days === 365 ? 'year' : `${days} days`);
  const falling = $derived(s?.highlights.falling ?? []);
  const stalled = $derived(s?.highlights.stalled ?? []);
  const close = $derived(s?.highlights.closest_to_rank_up ?? []);
  const pbGain = $derived((s?.personal_bests ?? []).reduce((n, p) => n + Math.max(0, p.to - p.from), 0));
  // the act card shows the few worth acting on; the rest are one click away
  let showAll = $state(false);
  const closeShown = $derived(close.slice(0, showAll ? 12 : 3));
  const attention = $derived([...falling.map((h) => ({ ...h, kind: 'falling' as const })), ...stalled.map((h) => ({ ...h, kind: 'stalled' as const }))]);
  const attentionShown = $derived(attention.slice(0, showAll ? 12 : 3));
</script>

<div class="screen">
  <header class="page-head">
    <div>
      <span class="eyebrow"><i></i>Train · Progress</span>
      <h1>Progress</h1>
      <p class="sub">See what is moving, what is close, and what needs a session before it slips.{#if bench}{' '}Every number comes from your runs on {bench.title || `${bench.familyLabel} ${bench.label}`}.{/if}</p>
    </div>
    <div class="head-actions">
      <div class="seg" role="group" aria-label="Time window">
        {#each [[7, '7 days'], [30, '30 days'], [90, '90 days'], [365, 'Year']] as [n, name]}
          <button class:on={days === n} aria-pressed={days === n} onclick={() => (days = n as number)}>{name}</button>
        {/each}
      </div>
    </div>
  </header>

  {#if !s}
    <p class="muted">{doc?.error || 'Working it out…'}</p>
  {:else}
    {#if doc?.stale}<p class="note-box warn" style="margin-bottom:14px">Offline: this is the last copy.</p>{/if}

    <div class="kpi-row">
      <div class="kpi rank">
        <div class="k"><Icon name="ladder" />Overall rank</div>
        <div class="v" style="color:{rankColor(bench, s.overall.idx)}">{s.overall.rank}</div>
        <div class="d">{#if s.overall.next_rank}Next: <b style="color:var(--ink-2)">{s.overall.next_rank}</b> · {close.length} {close.length === 1 ? 'scenario' : 'scenarios'} close{:else}Top rank reached{/if}</div>
      </div>
      <div class="kpi">
        <div class="k"><Icon name="progress" />Cherry points</div>
        <div class="v">{whole(s.overall.points)}</div>
        <div class="d"><b class:good={s.overall.points_gained > 0} class:dim={s.overall.points_gained <= 0}>+{whole(s.overall.points_gained)}</b> in the last {windowName}</div>
      </div>
      <div class="kpi">
        <div class="k"><Icon name="clock" />Streak</div>
        <div class="v">{s.overall.streak.current} <small>{s.overall.streak.current === 1 ? 'day' : 'days'}</small></div>
        <div class="d">Longest: {s.overall.streak.longest} {s.overall.streak.longest === 1 ? 'day' : 'days'}</div>
      </div>
      <div class="kpi">
        <div class="k"><Icon name="today" />Sessions</div>
        <div class="v">{s.overall.sessions_window}</div>
        <div class="d">{#if s.overall.sessions_window}{s.overall.avg_runs_per_session ?? 0} runs each · {s.overall.pace_min_per_run.toFixed(1)} min a run{:else}Practice runs don't count as sessions{/if}</div>
      </div>
    </div>

    <section class="card act-card">
      <div class="card-head">
        <div><h2>What to act on</h2><p>Rank-ups within reach, plus anything slipping</p></div>
        {#if close.length + attention.length > 6}
          <button class="btn xs ghost" onclick={() => (showAll = !showAll)} aria-expanded={showAll}>
            {showAll ? 'Show fewer' : `Show all ${close.length + attention.length}`}
          </button>
        {/if}
      </div>
      <div class="act-cols">
        <div class="act-col">
          <div class="sub-head">Closest to a rank up <i class="line"></i><span class="act-count">{close.length}</span></div>
          <div class="insight-list">
            {#each closeShown as h}
              <button class="insight-row" onclick={() => go('scenarios', h.id)}>
                <span class="rk" style="--rc:var(--viridian)"><i></i></span>
                <div class="ir-main"><b>{h.name}</b><small>Within {h.gap_pct}% of the next rank</small></div>
                <div class="ir-val" style="color:var(--viridian)">{h.gap_pct}%<small>to go</small></div>
                <Icon name="arrow" cls="arrow" />
              </button>
            {:else}
              <p class="label" style="padding:6px 0">Play a few scenarios first.</p>
            {/each}
          </div>
        </div>
        <div class="act-col">
          <div class="sub-head">Needs attention <i class="line"></i><span class="act-count">{attention.length}</span></div>
          <div class="insight-list">
            {#each attentionShown as h}
              <button class="insight-row" onclick={() => go('scenarios', h.id)}>
                <span class="dot {h.kind === 'falling' ? 'bad' : 'warn'}"></span>
                <div class="ir-main"><b>{h.name}</b><small>{h.kind === 'falling' ? 'Last 10 runs vs the 10 before' : 'No new best in a while'}</small></div>
                {#if h.kind === 'falling'}
                  <div class="ir-val bad">−{Math.abs(h.trend_pct)}%<small>falling</small></div>
                {:else}
                  <div class="ir-val warn">Stalled<small>swap in a variant</small></div>
                {/if}
                <Icon name="arrow" cls="arrow" />
              </button>
            {:else}
              <p class="label" style="padding:6px 0">Nothing is slipping.</p>
            {/each}
          </div>
        </div>
      </div>
    </section>

    <div class="progress-grid one">
      <section class="chart-card">
        <div class="card-head">
          <div><h2>Points over time</h2><p>Cherry points across the last {s.activity.length} {s.activity.length === 1 ? 'session' : 'sessions'}</p></div>
          {#if s.overall.points_gained > 0}<span class="chip good">↑ {whole(s.overall.points_gained)} pts</span>{/if}
        </div>
        {#if points.length}
          <LineChart {points} color="var(--celadon)" height={232} label="Cherry points over the last {days} days"
            xLabels={[shortDay(s.activity[0].date), shortDay(s.activity[s.activity.length - 1].date)]} />
        {:else}
          <p class="muted">No sessions in this window yet.</p>
        {/if}
        <div class="chart-legend">
          <span><i></i>Points after each session</span>
          {#if s.activity.length}<span><i class="line"></i>Start of window: {whole(s.activity[0].points)}</span>{/if}
        </div>
      </section>
    </div>

    <div class="progress-grid">
      <section class="card">
        <div class="card-head">
          <div><h2>Ranks by category</h2><p>Every subcategory sits at its lowest scenario. Your overall rank is the lowest of these.</p></div>
          <span class="rk" style="--rc:{rankColor(bench, s.overall.idx)};font-size:12px"><i></i>Overall {s.overall.rank}</span>
        </div>
        <div class="cat-grid">
          {#each s.categories as c}
            <div class="cat-item" style="--rc:{rankColor(bench, c.idx)}">
              <div class="ci-top"><span>{c.cat.replace(' Tracking', '')} · {c.sub}</span><b>{c.rank}</b></div>
              <div class="bar"><i style="width:{Math.max(0, Math.min(1, c.progress)) * 100}%"></i></div>
            </div>
          {/each}
        </div>
        <div class="note-box" style="margin-top:15px;display:flex;align-items:center;justify-content:space-between;gap:10px;flex-wrap:wrap">
          <span>{s.categories.length} subcategories · overall {s.overall.rank}{#if s.overall.next_rank}, next {s.overall.next_rank}{/if}.</span>
          <button class="btn xs soft" onclick={() => go('ladder')}>Open the Ladder <Icon name="arrow" cls="sm" /></button>
        </div>
      </section>

      <div class="state-col">
        <section class="card">
          <div class="card-head"><div><h2>When you train</h2><p>Runs across the last {windowName}</p></div></div>
          <div class="habit-block">
            <div class="habit-title"><span>By hour of day</span>{#if Math.max(...(s.habits.by_hour.length ? s.habits.by_hour : [0])) > 0}<span>Peak: {hours[busiest(s.habits.by_hour)]}</span>{/if}</div>
            <Bars values={s.habits.by_hour} names={hours} label="Runs by hour of day" />
            <div class="habit-axis"><span>00</span><span>06</span><span>12</span><span>18</span><span>23</span></div>
          </div>
          <div class="habit-block">
            <div class="habit-title"><span>By weekday</span>{#if Math.max(...(byWeekday.length ? byWeekday : [0])) > 0}<span>Busiest: {weekdays[busiest(byWeekday)]}</span>{/if}</div>
            <Bars values={byWeekday} names={weekdays} label="Runs by weekday" height={54} />
            <div class="habit-axis"><span>Mon</span><span>Tue</span><span>Wed</span><span>Thu</span><span>Fri</span><span>Sat</span><span>Sun</span></div>
          </div>
        </section>

        <section class="card">
          <div class="card-head"><div><h2>New personal bests</h2><p>Top gains in the last {windowName}</p></div>{#if s.personal_bests.length}<span class="chip good">{s.personal_bests.length} set · +{whole(pbGain)}</span>{/if}</div>
          {#each s.personal_bests.slice(0, 8) as p}
            <button class="pb-row" onclick={() => go('scenarios', p.scenario_id)}>
              <span class="rk" style="--rc:var(--celadon)"><i></i></span>
              <div class="pb-main"><b>{p.name}</b><small>{shortDay(p.date)}</small></div>
              <div class="pb-val">{score(p.to)} <small>+{score(p.to - p.from)}</small></div>
            </button>
          {:else}
            <p class="label">None in this window yet.</p>
          {/each}
        </section>
      </div>
    </div>
  {/if}
</div>

<style>
  .act-card { margin-bottom: 14px; }
  .progress-grid.one { grid-template-columns: minmax(0, 1fr); }
  .act-cols { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 4px 24px; align-items: start; }
  .act-col { min-width: 0; }
  .act-count { flex: none; padding: 0 6px; border-radius: 99px; background: #ffffff0c; color: var(--ink-2); font-size: 10px; line-height: 1.5; letter-spacing: 0; }
  .act-card .insight-row { padding: 6px 0; gap: 8px; }
  .act-card .insight-row:first-child { padding-top: 2px; }
  .act-card .insight-row:last-child { padding-bottom: 2px; }
  .act-card .insight-row .ir-main small { margin-top: 0; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
  .act-card .insight-row .ir-val small { margin-top: 0; }
  @media (max-width: 900px) { .act-cols { grid-template-columns: 1fr; } }
  .insight-row { width: 100%; background: none; border: 0; border-bottom: 1px solid #ffffff08; text-align: left; color: var(--ink); cursor: pointer; padding-left: 0; padding-right: 0; }
  .insight-row:last-child { border-bottom: 0; }
  .insight-row:hover .ir-main b { color: var(--cherry-ink); }
  .pb-row { width: 100%; background: none; border: 0; border-bottom: 1px solid #ffffff08; text-align: left; color: var(--ink); cursor: pointer; }
  .pb-row:hover .pb-main b { color: var(--cherry-ink); }
  .cat-item .bar { height: 5px; }
  .cat-item .ci-top { margin-bottom: 5px; }
</style>
