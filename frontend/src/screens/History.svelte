<script lang="ts">
  import { api, type Catalog, type Run } from '../lib/api';
  import { act, app } from '../lib/state.svelte';
  import { benchTitle, blockName, clock, orderedBenches, score, shortDay, sourceName, today } from '../lib/format';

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
</script>

<div class="col" style="padding:24px 28px;gap:16px">
  <div class="row between wrap">
    <div><h1>History</h1><div class="muted">{total.toLocaleString('en-US')} {total === 1 ? 'run' : 'runs'}</div></div>
    <button class="btn primary" aria-expanded={adding} onclick={() => (adding = !adding)}>Add a run</button>
  </div>

  {#if adding && catalog}
    <form class="card row wrap" style="align-items:flex-end" onsubmit={submit}>
      <label class="field">Benchmark
        <select bind:value={add.bench} onchange={() => (add.scenarioId = '')}>
          {#each orderedBenches(catalog) as [key, b]}<option value={key}>{benchTitle(b, key)}</option>{/each}
        </select>
      </label>
      <label class="field grow" style="min-width:220px">Scenario
        <select bind:value={add.scenarioId} required>
          <option value="" disabled>Pick one</option>
          {#each catalog.benches[add.bench]?.scenarios ?? [] as s}<option value={s.id}>{s.name}</option>{/each}
        </select>
      </label>
      <label class="field">Date<input type="date" bind:value={add.date} max={today()} required /></label>
      <label class="field">Score<input type="number" step="any" min="0" bind:value={add.score} required style="width:120px" /></label>
      <button class="btn primary" type="submit">Save as practice</button>
    </form>
  {/if}

  <div class="row wrap">
    <label class="field grow" style="min-width:220px">Scenario<input type="search" placeholder="All scenarios" bind:value={query} /></label>
    <label class="field">Benchmark
      <select bind:value={bench}>
        <option value="">All</option>
        {#if catalog}{#each orderedBenches(catalog) as [key, b]}<option value={key}>{benchTitle(b, key)}</option>{/each}{/if}
      </select>
    </label>
    <label class="field">From<input type="date" bind:value={from} /></label>
    <label class="field">To<input type="date" bind:value={to} /></label>
  </div>

  <div class="card" style="padding:0;overflow-x:auto">
    <table>
      <thead><tr><th scope="col">When</th><th scope="col">Scenario</th><th scope="col">Block</th><th scope="col">Score</th><th scope="col">Accuracy</th><th scope="col">From</th><th scope="col">Actions</th></tr></thead>
      <tbody>
        {#each runs as r (r.id)}
          <tr>
            <td style="white-space:nowrap">{when(r)}</td>
            <td>{r.scenario}</td>
            <td style="white-space:nowrap">{blockName(r.block)} {r.run_no}</td>
            <td>
              {#if editing === r.id}
                <input type="number" step="any" min="0" bind:value={editScore} aria-label="New score" style="width:110px"
                  onkeydown={(e) => { if (e.key === 'Enter') saveEdit(r); if (e.key === 'Escape') editing = 0; }} />
              {:else}<b>{score(r.score)}</b>{/if}
            </td>
            <td>{#if r.stats?.accuracy != null}{r.stats.accuracy}%{:else}<span class="label">none</span>{/if}</td>
            <td>{sourceName(r.src)}</td>
            <td style="white-space:nowrap">
              {#if editing === r.id}
                <button class="btn small primary" onclick={() => saveEdit(r)}>Save</button>
                <button class="btn small" onclick={() => (editing = 0)}>Cancel</button>
              {:else}
                <button class="btn small" aria-label="Edit {r.scenario} {when(r)}" onclick={() => { editing = r.id; editScore = String(r.score); }}>Edit</button>
                <button class="btn small danger" aria-label="Delete {r.scenario} {when(r)}" onclick={() => remove(r)}>Delete</button>
              {/if}
            </td>
          </tr>
        {/each}
      </tbody>
    </table>
    {#if !runs.length}<p class="label" style="padding:16px">No runs match.</p>{/if}
  </div>
  <div class="row between">
    <span class="label">Edits and deletes show up on the website too.</span>
    {#if runs.length < total}<button class="btn" onclick={() => (limit += 200)}>Load older runs</button>{/if}
  </div>
</div>
