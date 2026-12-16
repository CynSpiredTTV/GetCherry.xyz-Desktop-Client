<script lang="ts">
  import { api, type Catalog, type Doc, type Run, type Summary } from '../lib/api';
  import { app } from '../lib/state.svelte';
  import { addDays, rankColor, rankIdx, rankName, score, shortDay } from '../lib/format';
  import LineChart from '../components/LineChart.svelte';
  import ScoreChart from '../components/ScoreChart.svelte';
  import Icon from '../components/Icon.svelte';

  const ui = $derived(app.ui!);
  let catalog = $state<Catalog | null>(null);
  let summary = $state<Doc<Summary> | null>(null);
  let runs = $state<Run[]>([]);
  let query = $state('');
  let period = $state('all');
  const periods: [string, string][] = [['24h', '24h'], ['7', '7 days'], ['30', '30 days'], ['all', 'All']];

  const bench = $derived(catalog?.benches[catalog.bench]);
  const selected = $derived(bench?.scenarios.find((x) => x.id === app.scenario) ?? bench?.scenarios[0]);
  const info = $derived(summary?.body?.scenarios.find((x) => x.id === selected?.id));
  const sens = $derived(app.ui!.settings.sens);

  $effect(() => {
    ui.dataRev; ui.bench.key;
    Promise.all([api.Benchmarks(), api.Summary(90)]).then(([c, s]) => { catalog = c; summary = s; });
  });
  $effect(() => {
    ui.dataRev;
    const id = selected?.id;
    if (!id) return;
    api.Runs({ bench: '', query: '', scenarioId: id, from: '', to: '', offset: 0, limit: 0 }).then((p) => {
      if (id === selected?.id) runs = [...p.runs].reverse();
    });
  });

  const groups = $derived.by(() => {
    const out: { name: string; items: { id: string; name: string; rank: string; color: string }[] }[] = [];
    const q = query.trim().toLowerCase();
    for (const s of bench?.scenarios ?? []) {
      const name = `${s.category} · ${s.subcategory}`;
      if (q && !`${s.name} ${name}`.toLowerCase().includes(q)) continue;
      let g = out.find((x) => x.name === name);
      if (!g) out.push((g = { name, items: [] }));
      const si = summary?.body?.scenarios.find((x) => x.id === s.id);
      const color = s.thresholds.length && si ? rankColor(bench, si.idx) : 'var(--ink-3)';
      g.items.push({ id: s.id, name: s.name, rank: si?.rank ?? '', color });
    }
    return out;
  });
  const best = $derived(runs.length ? Math.max(...runs.map((r) => r.score)) : null);
  const ranked = $derived(!!selected?.thresholds.length); // a practice scenario has a score, a best and an average, never a rank
  const idx = $derived(best && selected && ranked ? rankIdx(selected.thresholds, best) : 0);
  const levels = $derived(bench && selected ? selected.thresholds.map((y, i) => ({ y, label: bench.ranks[i], color: bench.colors[i + 1] })) : []);
  const shown = $derived.by(() => {
    if (period === 'all') return runs;
    if (period === '24h') return runs.filter((r) => (r.played_at ?? r.ts) >= Date.now() - 864e5);
    const from = addDays(ui.days.today, 1 - Number(period));
    return runs.filter((r) => r.date >= from);
  });
  const periodName = $derived(period === '24h' ? 'the last 24 hours' : period === 'all' ? 'all time' : `the last ${period} days`);
  const withAccuracy = $derived(shown.filter((r) => r.stats?.accuracy != null));
  const accuracy = $derived(withAccuracy.slice(-60).map((r, i) => ({ x: i, y: r.stats!.accuracy, title: `${shortDay(r.date)}: ${r.stats!.accuracy}%` })));
  const accuracyAverage = $derived(withAccuracy.length ? (withAccuracy.reduce((n, r) => n + r.stats!.accuracy, 0) / withAccuracy.length).toFixed(1) : '');
  const lastPlayed = $derived(runs.length ? runs[runs.length - 1].date : '');
  const lastLabel = $derived(!lastPlayed ? '' : lastPlayed === ui.days.today ? 'Last played today' : `Last played ${shortDay(lastPlayed)}`);
  const trend = $derived(info?.trend_pct ?? 0);
  const toNext = $derived(ranked && best && selected && idx < selected.thresholds.length ? selected.thresholds[idx] - best : null);
  const progressToNext = $derived(ranked && best && selected && idx < selected.thresholds.length ? Math.min(100, (best / selected.thresholds[idx]) * 100) : null);
</script>

<div class="screen">
  <header class="page-head">
    <div>
      <span class="eyebrow"><i></i>Train · Scenarios</span>
      <h1>Scenarios</h1>
      <p class="sub">One page per scenario: every run, daily averages, accuracy and how far the next rank is.</p>
    </div>
  </header>

  {#if selected && bench}
    <div class="scenario-shell">
      <aside class="scenario-list" aria-label="Scenario list">
        <div class="search-pill">
          <Icon name="search" />
          <input type="search" placeholder="Name or category" aria-label="Find a scenario" bind:value={query} />
        </div>
        {#each groups as g (g.name)}
          <div class="sc-group">{g.name}</div>
          {#each g.items as s (s.id)}
            <button class="sc-pick" class:on={selected.id === s.id} aria-pressed={selected.id === s.id} onclick={() => (app.scenario = s.id)}>
              <span>{s.name}</span><i class="dot" style="background:{s.color}" title={s.rank || 'Score only'}></i>
            </button>
          {/each}
        {/each}
        {#if !groups.length}<p class="label" style="padding:10px 8px">No scenario matches “{query}”.</p>{/if}
      </aside>

      <div class="sc-detail">
        <div class="sc-detail-head">
          <div>
            <div class="crumb">Scenarios / {selected.category} · {selected.subcategory}</div>
            <h1>{selected.name}</h1>
            <div class="sc-sub">
              {#if ranked}<span class="rk" style="--rc:{rankColor(bench, idx)};font-weight:600"><i></i>{rankName(bench, idx)}</span>{:else}<span class="chip warn">Score only</span>{/if}
              <span>{runs.length} {runs.length === 1 ? 'run' : 'runs'}</span>
              {#if lastLabel}<span>·</span><span>{lastLabel}</span>{/if}
            </div>
          </div>
          <div class="head-actions">
            {#if sens[selected.id]}<span class="sens-pill">Sens {sens[selected.id]}</span>{/if}
            {#if !ranked}<span class="dim small">Counts towards your PB and average, never your rank.</span>{/if}
            {#if info?.stalled}<span class="chip warn"><i class="dot warn"></i>Stalled</span>{/if}
          </div>
        </div>

        <div class="stat-tiles" style="grid-template-columns:repeat({ranked ? 5 : 4},minmax(0,1fr))">
          <div class="stat-tile">
            <div class="k">Best</div>
            <div class="v">{best ? score(best) : '–'}</div>
            <div class="d" style="color:{rankColor(bench, idx)}">{#if ranked}{rankName(bench, idx)}{:else}Personal best{/if}</div>
          </div>
          <div class="stat-tile">
            <div class="k">Last 5 average</div>
            <div class="v">{info?.recent_avg ? score(info.recent_avg) : '–'}</div>
            <div class="d">{#if info?.recent_avg && best}{((info.recent_avg / best) * 100).toFixed(1)}% of your PB{:else}&nbsp;{/if}</div>
          </div>
          <div class="stat-tile">
            <div class="k">Trend</div>
            <div class="v" class:good={trend > 0} class:bad={trend < 0}>{info?.trend_pct != null ? `${trend > 0 ? '+' : ''}${info.trend_pct}%` : '–'}</div>
            <div class="d">per run, last 10</div>
          </div>
          <div class="stat-tile">
            <div class="k">Spread</div>
            <div class="v">{info?.spread_pct != null ? `${info.spread_pct}%` : '–'}</div>
            <div class="d">lower is steadier</div>
          </div>
          {#if ranked}
            <div class="stat-tile">
              <div class="k">{idx < bench.ranks.length ? `To ${bench.ranks[idx]}` : 'Top rank'}</div>
              <div class="v" style="color:{rankColor(bench, idx + 1)}">{#if toNext != null}{score(toNext)} <small>pts</small>{:else}–{/if}</div>
              <div class="d">{#if toNext != null && progressToNext != null}at {score(selected.thresholds[idx])} · {Math.round(progressToNext)}% there{:else}&nbsp;{/if}</div>
            </div>
          {/if}
        </div>

        <section class="panel-card">
          <div class="pc-head">
            <h2>Every run{info?.stalled ? ' · stalled' : ''}</h2>
            <div class="seg" role="group" aria-label="Period">
              {#each periods as [value, name]}
                <button class:on={period === value} aria-pressed={period === value} onclick={() => (period = value)}>{name}</button>
              {/each}
            </div>
          </div>
          {#if shown.length}
            <ScoreChart runs={shown} {levels} label="Scores on {selected.name} over {periodName}, with the average of each day" />
            <div class="chart-legend">
              <span><i style="background:{ranked ? 'var(--celadon)' : '#38c3ea'}"></i>Each run{ranked ? ', coloured by rank' : ''}</span>
              <span><i class="line"></i>Average of each day</span>
              {#if ranked}<span><i style="width:13px;height:0;border-top:2px dashed var(--viridian);border-radius:0;background:none"></i>Rank thresholds</span>{/if}
              <span style="margin-left:auto">Point at a dot for its score</span>
            </div>
          {:else}
            <p class="muted">{runs.length ? `No runs in ${periodName}.` : 'No runs yet.'}</p>
          {/if}
        </section>

        <section class="panel-card">
          <div class="pc-head">
            <h2>Accuracy</h2>
            <span class="dim small">Runs sent with run stats</span>
          </div>
          {#if accuracy.length}
            <LineChart points={accuracy} height={140} color="#38c3ea" label="Accuracy over {periodName}" />
            <div class="state-row" style="justify-content:space-between;margin-top:5px">
              <span class="small muted">Average <b class="strong">{accuracyAverage}%</b> <span class="dim">over {period === 'all' ? 'all time' : periodName}</span></span>
              <span class="tiny dim">No accuracy for runs logged by hand or imported without stats.</span>
            </div>
          {:else}
            <p class="label">No accuracy for {periodName}. It arrives with runs sent from this app, or imported.</p>
          {/if}
        </section>
      </div>
    </div>
  {:else}
    <p class="muted">Loading the scenarios…</p>
  {/if}
</div>

<style>
  .scenario-list .search-pill { margin-bottom: 2px; }
  .scenario-list .sc-pick { border: 0; background: transparent; width: 100%; text-align: left; cursor: pointer; }
  .scenario-list .sc-pick:hover { background: #ffffff05; }
  .scenario-list .sc-pick.on { background: linear-gradient(90deg, #2d2028, #241c23); box-shadow: inset 0 0 0 1px #46333d; }
  .scenario-list { max-height: none; }
  @media (max-width: 760px) {
    .scenario-list { max-height: 210px; overflow: auto; }
    .stat-tiles { grid-template-columns: 1fr 1fr !important; }
  }
</style>
