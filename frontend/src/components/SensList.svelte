<script lang="ts">
  // A sensitivity for any scenario the player likes, shown on Today. Kept on this PC; never sent.
  import { api, type Catalog } from '../lib/api';
  import { act, app } from '../lib/state.svelte';
  import { benchTitle, orderedBenches } from '../lib/format';

  let { catalog }: { catalog: Catalog } = $props();
  const sens = $derived(app.ui!.settings.sens);

  let picked = $state(''); // the benchmark chosen here, "" for the one being trained
  const key = $derived(picked || catalog.bench);
  let scenario = $state('');
  let value = $state('');

  const groups = $derived.by(() => {
    const out: { name: string; items: { id: string; name: string }[] }[] = [];
    for (const s of catalog.benches[key]?.scenarios ?? []) {
      const name = `${s.category} · ${s.subcategory}`;
      let g = out.find((x) => x.name === name);
      if (!g) out.push((g = { name, items: [] }));
      g.items.push(s);
    }
    return out;
  });
  // everything set, your own benchmarks first; a scenario that is in two benchmarks is listed once
  const set = $derived.by(() => {
    const seen = new Set<string>();
    return orderedBenches(catalog).flatMap(([k, b]) => b.scenarios.filter((s) => sens[s.id] && !seen.has(s.id) && seen.add(s.id)).map((s) => ({ id: s.id, name: s.name, bench: benchTitle(b, k) })));
  });

  async function add(e: Event) {
    e.preventDefault();
    if (scenario && value.trim() && (await act(api.SetSens(scenario, value)))) {
      scenario = '';
      value = '';
    }
  }
</script>

<section class="card col" style="gap:10px">
  <h2>Sensitivity per task</h2>
  <p class="label">Optional. Give a scenario its own sensitivity and Today shows it beside that task. Write it your way, such as 43cm or 1.52 Rivals. It stays on this PC.</p>

  <form class="row wrap" style="align-items:flex-end" onsubmit={add}>
    <label class="field">Benchmark
      <select value={key} onchange={(e) => { picked = e.currentTarget.value; scenario = ''; }}>
        {#each orderedBenches(catalog) as [k, b]}<option value={k}>{benchTitle(b, k)}</option>{/each}
      </select>
    </label>
    <label class="field grow" style="min-width:240px">Scenario
      <select bind:value={scenario} onchange={() => (value = sens[scenario] ?? '')}>
        <option value="">Pick one</option>
        {#each groups as g}
          <optgroup label={g.name}>
            {#each g.items as s}<option value={s.id}>{s.name}{sens[s.id] ? ` (${sens[s.id]})` : ''}</option>{/each}
          </optgroup>
        {/each}
      </select>
    </label>
    <label class="field">Sensitivity<input maxlength="24" placeholder="43cm or 1.52 Rivals" bind:value style="width:190px" /></label>
    <button class="btn primary" type="submit" disabled={!scenario || !value.trim()}>Set</button>
  </form>

  {#each set as s (s.id)}
    <div class="line row">
      <span class="grow">{s.name} <span class="label">{s.bench}</span></span>
      <input maxlength="24" aria-label="Sensitivity for {s.name}" value={sens[s.id]} style="width:190px"
        onchange={(e) => act(api.SetSens(s.id, e.currentTarget.value))} />
      <button class="btn small danger" aria-label="Remove the sensitivity for {s.name}" onclick={() => act(api.SetSens(s.id, ''))}>Remove</button>
    </div>
  {:else}
    <p class="label">None set.</p>
  {/each}
</section>
