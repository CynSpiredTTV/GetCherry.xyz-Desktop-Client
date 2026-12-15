<script lang="ts">
  import { api, type Catalog, type Doc, type Run, type Summary } from '../lib/api';
  import { app } from '../lib/state.svelte';
  import { addDays, rankColor, rankIdx, rankName, score, shortDay } from '../lib/format';
  import LineChart from '../components/LineChart.svelte';
  import ScoreChart from '../components/ScoreChart.svelte';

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
    const out: { name: string; items: { id: string; name: string }[] }[] = [];
    const q = query.trim().toLowerCase();
    for (const s of bench?.scenarios ?? []) {
      const name = `${s.category} · ${s.subcategory}`;
      if (q && !`${s.name} ${name}`.toLowerCase().includes(q)) continue;
      let g = out.find((x) => x.name === name);
      if (!g) out.push((g = { name, items: [] }));
      g.items.push(s);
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
</script>

<div style="display:flex;min-height:100%">
  <aside aria-label="Scenario list">
    <label class="field">Find a scenario<input type="search" placeholder="Name or category" bind:value={query} /></label>
    {#each groups as g (g.name)}
      <div class="label" style="padding:10px 8px 2px">{g.name}</div>
      {#each g.items as s (s.id)}
        <button class="pick" aria-pressed={selected?.id === s.id} onclick={() => (app.scenario = s.id)}>{s.name}</button>
      {/each}
    {/each}
  </aside>

  <div class="col grow" style="padding:24px 28px;gap:18px">
    {#if selected && bench}
      <div>
        <h1>{selected.name}</h1>
        <div class="muted">
          {#if ranked}<span style="color:{rankColor(bench, idx)}">{rankName(bench, idx)}</span> · {:else}Score only · {/if}{runs.length} {runs.length === 1 ? 'run' : 'runs'}{runs.length ? ` · last played ${shortDay(runs[runs.length - 1].date)}` : ''}
        </div>
      </div>
      <div class="tiles" style="grid-template-columns:repeat(auto-fit,minmax(130px,1fr))">
        <div class="card"><div class="label">Best</div><div class="big">{best ? score(best) : '–'}</div></div>
        <div class="card"><div class="label">Last 5 average</div><div class="big">{info?.recent_avg ? score(info.recent_avg) : '–'}</div></div>
        <div class="card"><div class="label">Trend</div><div class="big {(info?.trend_pct ?? 0) > 0 ? 'good' : (info?.trend_pct ?? 0) < 0 ? 'bad' : ''}">{info?.trend_pct != null ? `${info.trend_pct > 0 ? '+' : ''}${info.trend_pct}%` : '–'}</div><div class="label">per run, last 10</div></div>
        <div class="card"><div class="label">Spread</div><div class="big">{info?.spread_pct != null ? `${info.spread_pct}%` : '–'}</div><div class="label">lower is steadier</div></div>
        {#if ranked}<div class="card">
          <div class="label">{idx < bench.ranks.length ? `To ${bench.ranks[idx]}` : 'Top rank'}</div>
          <div class="big" style="color:{rankColor(bench, idx + 1)}">{best && idx < selected.thresholds.length ? score(selected.thresholds[idx] - best) : '–'}</div>
          {#if idx < selected.thresholds.length}<div class="label">at {score(selected.thresholds[idx])}</div>{/if}
        </div>{/if}
      </div>

      <section class="card">
        <div class="row between wrap">
          <h2>Every run{info?.stalled ? ' · stalled' : ''}</h2>
          <div class="segmented" role="group" aria-label="Period">
            {#each periods as [value, name]}
              <button aria-pressed={period === value} onclick={() => (period = value)}>{name}</button>
            {/each}
          </div>
        </div>
        {#if shown.length}
          <ScoreChart runs={shown} {levels} label="Scores on {selected.name} over {periodName}, with the average of each day" />
          <div class="row wrap label" style="gap:16px">
            <span><span class="swatch dot"></span> Each run</span>
            <span><span class="swatch line-key"></span> Average of each day</span>
            <span>Point at either for the number.</span>
          </div>
        {:else}
          <p class="muted">{runs.length ? `No runs in ${periodName}.` : 'No runs yet.'}</p>
        {/if}
      </section>

      <section class="card">
        <h2>Accuracy</h2>
        {#if accuracy.length}
          <LineChart points={accuracy} height={140} color="#38c3ea" label="Accuracy over {periodName}" />
          <div>Average <b>{accuracyAverage}%</b> <span class="label">over {periodName}</span></div>
        {:else}
          <p class="label">No accuracy for {periodName}. It arrives with runs sent from this app, or imported.</p>
        {/if}
      </section>
    {:else}
      <p class="muted">Loading the scenarios…</p>
    {/if}
  </div>
</div>

<style>
  .swatch { display: inline-block; vertical-align: middle; margin-right: 2px; }
  .line-key { width: 14px; height: 3px; background: var(--cherry); }
  aside { width: 240px; flex: none; padding: 16px 12px; border-right: 1px solid var(--line); display: flex; flex-direction: column; gap: 2px; position: sticky; top: 0; height: 100vh; overflow-y: auto; }
  .pick { min-height: 32px; text-align: left; padding: 4px 10px; border: 0; border-radius: 9px; background: transparent; color: var(--ink-2); flex: none; }
  .pick[aria-pressed='true'] { background: var(--raise); color: var(--ink); }
</style>
