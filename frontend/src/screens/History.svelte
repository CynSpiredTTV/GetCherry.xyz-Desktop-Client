<script lang="ts">
  import { api, type Catalog, type Run } from '../lib/api';
  import { act, app } from '../lib/state.svelte';
  import { benchTitle, blockName, clock, orderedBenches, score, shortDay, sourceName, today } from '../lib/format';
  import Icon from '../components/Icon.svelte';

  const ui = $derived(app.ui!);
  let catalog = $state<Catalog | null>(null);
  let bench = $state(app.ui!.bench.key);
  let query = $state('');
  let from = $state('');
  let to = $state('');
  let limit = $state(100);
  let total = $state(0);
  let runs = $state<Run[]>([]);

  let editing = $state(0);
  let editScore = $state('');
  let adding = $state(false);
  let add = $state({ bench: app.ui!.bench.key, scenarioId: '', date: today(), block: 'Practice', score: '' });

  $effect(() => {
    ui.dataRev;
    api.Benchmarks().then((c) => (catalog = c));
  });
  $effect(() => {
    ui.dataRev;
    api.Runs({ bench, query, scenarioId: '', from, to, offset: 0, limit }).then((p) => { total = p.total; runs = p.runs; });
  });

  const when = (r: Run) => `${shortDay(r.date)}${r.played_at ? ' ' + clock(r.played_at) : ''}`;
  const whenDay = (r: Run) => (r.date === ui.days.today ? 'Today' : shortDay(r.date));
  const whenTime = (r: Run) => (r.played_at ? clock(r.played_at) : '');
  // the scenario's subcategory, from whichever benchmark the run belongs to
  const subOf = $derived.by(() => {
    const map = new Map<string, string>();
    if (catalog) for (const key of Object.keys(catalog.benches)) for (const s of catalog.benches[key]?.scenarios ?? []) map.set(`${key}|${s.id}`, `${s.category} · ${s.subcategory}`);
    return map;
  });
  const srcClass = (s: string) => ({ app: 'desktop', api: 'desktop', site: 'cherryapp', import: 'imported' } as Record<string, string>)[s] ?? 'manual';

  async function saveEdit(r: Run) {
    if (await act(api.EditRun(r.id, Number(editScore)))) editing = 0;
  }
  async function remove(r: Run) {
    if (confirm(`Delete this ${r.scenario} run (${score(r.score)}) from Cherry? It disappears from the website too.`)) await act(api.RemoveRun(r.id));
  }
  async function submit(e: Event) {
    e.preventDefault();
    if (await act(api.AddRun({ ...add, score: Number(add.score) }))) {
      add.score = '';
      adding = false;
    }
  }
  const filtered = $derived(!!bench || !!query || !!from || !!to);
  function clear() {
    bench = '';
    query = '';
    from = '';
    to = '';
  }
</script>

<div class="screen">
  <header class="page-head">
    <div>
      <span class="eyebrow"><i></i>Manage · History</span>
      <h1>History <span class="thin">{total.toLocaleString('en-US')} {total === 1 ? 'run' : 'runs'}</span></h1>
      <p class="sub">Search, filter, fix or add any run. Changes you make here show up on the website and in Cherry app too.</p>
    </div>
    <div class="head-actions">
      <button class="btn primary" aria-expanded={adding} onclick={() => (adding = !adding)}><Icon name="plus" cls="sm" />{adding ? 'Close the form' : 'Add a run'}</button>
    </div>
  </header>

  {#if adding && catalog}
    <form class="add-form" onsubmit={submit}>
      <label class="field"><span>Benchmark</span>
        <select bind:value={add.bench} onchange={() => (add.scenarioId = '')}>
          {#each orderedBenches(catalog) as [key, b]}<option value={key}>{benchTitle(b, key)}</option>{/each}
        </select>
      </label>
      <label class="field"><span>Scenario</span>
        <select bind:value={add.scenarioId} required>
          <option value="" disabled>Pick one</option>
          {#each catalog.benches[add.bench]?.scenarios ?? [] as s}<option value={s.id}>{s.name} · {s.category} / {s.subcategory}</option>{/each}
        </select>
      </label>
      <label class="field"><span>Date</span><input type="date" bind:value={add.date} max={today()} required /></label>
      <label class="field score-field"><span>Score</span><input type="number" step="any" min="0" bind:value={add.score} placeholder="e.g. 3412" aria-label="Score" required /></label>
      <div class="form-actions">
        <button class="btn primary" type="submit">Save as practice</button>
        <button class="btn sm ghost" type="button" onclick={() => (adding = false)}>Cancel</button>
      </div>
    </form>
    <p class="tiny dim" style="margin:-4px 2px 14px">Added runs are saved as Practice with the date you pick. A run can only be added to a day you have a session on.</p>
  {/if}

  <div class="filter-bar">
    <div class="search-pill">
      <Icon name="search" />
      <input type="search" placeholder="Search scenario" aria-label="Search scenario" bind:value={query} />
    </div>
    <select aria-label="Benchmark" bind:value={bench}>
      <option value="">All benchmarks</option>
      {#if catalog}{#each orderedBenches(catalog) as [key, b]}<option value={key}>{benchTitle(b, key)}</option>{/each}{/if}
    </select>
    <input type="date" aria-label="From date" bind:value={from} />
    <span class="dim small">to</span>
    <input type="date" aria-label="To date" bind:value={to} />
    <span class="spacer"></span>
    {#if filtered}<button class="btn sm ghost" onclick={clear}>Clear filters</button>{/if}
  </div>

  <div class="table-card table-wrap">
    <table class="data">
      <thead>
        <tr>
          <th>When</th><th>Scenario</th><th>Block</th><th>Score</th><th class="r">Accuracy</th><th>From</th><th class="r">Actions</th>
        </tr>
      </thead>
      <tbody>
        {#each runs as r (r.id)}
          <tr class:editing={editing === r.id}>
            <td class="nowrap"><b>{whenDay(r)}</b>{#if whenTime(r)} <span class="dim">{whenTime(r)}</span>{/if}</td>
            <td>
              <span class="scenario">{r.scenario}</span>
              {#if subOf.get(`${r.bench}|${r.scenario_id}`)}<span class="sub">{subOf.get(`${r.bench}|${r.scenario_id}`)}</span>{/if}
            </td>
            <td class="nowrap">{blockName(r.block)} {r.run_no}</td>
            <td>
              {#if editing === r.id}
                <input type="number" step="any" min="0" bind:value={editScore} aria-label="New score" style="width:96px;min-height:32px;padding:3px 8px;font-weight:600;border-color:var(--cherry)"
                  onkeydown={(e) => { if (e.key === 'Enter') saveEdit(r); if (e.key === 'Escape') editing = 0; }} />
              {:else}
                <span class="score-cell"><b>{score(r.score)}</b></span>
              {/if}
            </td>
            <td class="r">{#if r.stats?.accuracy != null}{r.stats.accuracy}%{:else}<span class="dim">none</span>{/if}</td>
            <td><span class="source-chip {srcClass(r.src)}"><i></i>{sourceName(r.src)}</span></td>
            <td>
              <div class="row-actions">
                {#if editing === r.id}
                  <button class="btn primary" onclick={() => saveEdit(r)}>Save</button>
                  <button class="btn soft" onclick={() => (editing = 0)}>Cancel</button>
                {:else}
                  <button class="btn soft" aria-label="Edit {r.scenario} {when(r)}" onclick={() => { editing = r.id; editScore = String(r.score); }}>Edit</button>
                  <button class="btn danger" aria-label="Delete {r.scenario} {when(r)}" onclick={() => remove(r)}>Delete</button>
                {/if}
              </div>
            </td>
          </tr>
        {:else}
          <tr><td colspan="7"><p class="label" style="padding:8px 2px">{filtered ? 'No runs match these filters.' : 'No runs yet. Play a session or add one by hand.'}</p></td></tr>
        {/each}
      </tbody>
    </table>
    <div class="table-foot">
      <span class="state-row"><Icon name="sync" cls="sm" />Edits and deletes show up on the website too.</span>
      <span class="state-row">
        <span>Showing {runs.length} of {total.toLocaleString('en-US')} runs</span>
        {#if runs.length < total}<button class="btn sm soft" onclick={() => (limit += 200)}>Load 200 older runs</button>{/if}
      </span>
    </div>
  </div>

  <div class="card tight" style="margin-top:16px">
    <h3 style="font:600 13px/1.2 var(--ui);letter-spacing:0;margin-bottom:7px">Good to know</h3>
    <ul class="warn-list" style="--list:1">
      <li style="color:var(--ink-2)"><b style="color:var(--ink)">Editing a score</b> updates your PB, ranks, points and leaderboard places straight away.</li>
      <li style="color:var(--ink-2)"><b style="color:var(--ink)">No accuracy shown?</b> Runs imported without stats or added by hand show <span class="dim">none</span>. Run stats are never made up.</li>
      <li style="color:var(--ink-2)"><b style="color:var(--ink)">Filters</b> search every benchmark you have runs on. Pick a benchmark above to narrow the list.</li>
    </ul>
  </div>
</div>

<style>
  tr.editing td { background: #e0314b08; }
  .filter-bar select { max-width: 230px; }
  .state-row :global(.ic) { color: var(--good); }
  .warn-list li::before { background: var(--ink-3); }
</style>
