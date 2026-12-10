<script lang="ts">
  import { api, type Catalog, type Doc, type Summary } from '../lib/api';
  import { app, go } from '../lib/state.svelte';
  import { rankColor, score, shortDay, whole } from '../lib/format';
  import LineChart from '../components/LineChart.svelte';
  import Bars from '../components/Bars.svelte';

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
  const weekdays = ['Sunday', 'Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday'];
  const hours = Array.from({ length: 24 }, (_, i) => `${String(i).padStart(2, '0')}:00`);
  const busiest = (xs: number[]) => xs.indexOf(Math.max(...xs));
</script>

<div class="col" style="padding:24px 28px;gap:18px">
  <div class="row between wrap">
    <h1>Progress</h1>
    <div class="segmented" role="group" aria-label="Time window">
      {#each [[7, '7 days'], [30, '30 days'], [90, '90 days'], [365, 'Year']] as [n, name]}
        <button aria-pressed={days === n} onclick={() => (days = n as number)}>{name}</button>
      {/each}
    </div>
  </div>

  {#if !s}
    <p class="muted">{doc?.error || 'Working it out…'}</p>
  {:else}
    {#if doc?.stale}<p class="accent">Offline: this is the last copy.</p>{/if}
    <div class="tiles">
      <div class="card"><div class="label">Overall rank</div><div class="big" style="color:{rankColor(bench, s.overall.idx)}">{s.overall.rank}</div><div class="label">{s.overall.next_rank ? `Next: ${s.overall.next_rank}` : 'Top rank'}</div></div>
      <div class="card"><div class="label">Points</div><div class="big">{whole(s.overall.points)}</div><div class={s.overall.points_gained > 0 ? 'good' : 'label'} style="font-size:12px">+{whole(s.overall.points_gained)} in {days} days</div></div>
      <div class="card"><div class="label">Streak</div><div class="big">{s.overall.streak.current} {s.overall.streak.current === 1 ? 'day' : 'days'}</div><div class="label">Longest {s.overall.streak.longest}</div></div>
      <div class="card">
        <div class="label">Sessions</div>
        <div class="big">{s.overall.sessions_window}</div>
        <div class="label">
          {#if s.overall.sessions_window}{s.overall.avg_runs_per_session ?? 0} runs each · {s.overall.pace_min_per_run.toFixed(1)} min a run{:else}Practice runs don't count as sessions{/if}
        </div>
      </div>
    </div>

    <div class="row wrap" style="align-items:stretch;gap:18px">
      <section class="card" style="flex:3 1 440px;min-width:0">
        <h2>Points over time</h2>
        <LineChart {points} label="Points over the last {days} days" xLabels={[shortDay(s.activity[0].date), shortDay(s.activity[s.activity.length - 1].date)]} />
      </section>
      <section class="card" style="flex:2 1 280px">
        <h2>Closest to a rank up</h2>
        {#each s.highlights.closest_to_rank_up as h}
          <button class="link line row between" style="width:100%" onclick={() => go('scenarios', h.id)}><span>{h.name}</span><span class="good">{h.gap_pct}% to go</span></button>
        {:else}<p class="label">Play a few scenarios first.</p>{/each}
        <h2 style="margin-top:14px">Needs attention</h2>
        {#each s.highlights.falling as h}
          <button class="link line row between" style="width:100%" onclick={() => go('scenarios', h.id)}><span>{h.name}</span><span class="bad">Falling {Math.abs(h.trend_pct)}%</span></button>
        {/each}
        {#each s.highlights.stalled.slice(0, 5) as h}
          <button class="link line row between" style="width:100%" onclick={() => go('scenarios', h.id)}><span>{h.name}</span><span class="accent">Stalled</span></button>
        {/each}
        {#if !s.highlights.falling.length && !s.highlights.stalled.length}<p class="label">Nothing is slipping.</p>{/if}
      </section>
    </div>

    <div class="row wrap" style="align-items:flex-start;gap:18px">
      <section class="card" style="flex:3 1 440px">
        <h2>Ranks by category</h2>
        <div style="display:grid;grid-template-columns:repeat(auto-fit,minmax(220px,1fr));gap:10px 22px">
          {#each s.categories as c}
            <div>
              <div class="row between"><span>{c.cat.replace(' Tracking', '')} · {c.sub}</span><span style="color:{rankColor(bench, c.idx)}">{c.rank}</span></div>
              <div class="bar"><div style="width:{Math.max(0, Math.min(1, c.progress)) * 100}%;background:{rankColor(bench, c.idx)}"></div></div>
            </div>
          {/each}
        </div>
      </section>
      <div class="col" style="flex:2 1 280px">
        <section class="card">
          <h2>When you train</h2>
          <div class="label">By hour</div>
          <Bars values={s.habits.by_hour} names={hours} label="Runs by hour of day" />
          <div class="row between label"><span>00</span><span>06</span><span>12</span><span>18</span><span>23</span></div>
          <div class="label" style="margin-top:10px">By weekday</div>
          <Bars values={s.habits.by_weekday} names={weekdays} label="Runs by weekday" height={60} />
          {#if Math.max(...s.habits.by_hour) > 0}
            <div class="label" style="margin-top:6px">Busiest hour {hours[busiest(s.habits.by_hour)]}. Busiest day {weekdays[busiest(s.habits.by_weekday)]}.</div>
          {/if}
        </section>
        <section class="card">
          <h2>New personal bests</h2>
          {#each s.personal_bests.slice(0, 8) as p}
            <button class="link line row between" style="width:100%" onclick={() => go('scenarios', p.scenario_id)}>
              <span class="grow">{p.name}<br /><span class="label">{shortDay(p.date)}</span></span>
              <span><b>{score(p.to)}</b> <span class="good">+{score(p.to - p.from)}</span></span>
            </button>
          {:else}<p class="label">None in this window yet.</p>{/each}
        </section>
      </div>
    </div>
  {/if}
</div>
