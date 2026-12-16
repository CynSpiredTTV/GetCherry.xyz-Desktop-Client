<script lang="ts">
  // A sensitivity for any scenario the player likes, shown on Today. Kept on this PC; never sent.
  import { api, type Catalog } from '../lib/api';
  import { act, app } from '../lib/state.svelte';
  import { benchTitle, orderedBenches } from '../lib/format';
  import Icon from '../components/Icon.svelte';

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
    return orderedBenches(catalog).flatMap(([k, b]) => b.scenarios.filter((s) => sens[s.id] && !seen.has(s.id) && seen.add(s.id)).map((s) => ({ id: s.id, name: s.name, bench: benchTitle(b, k), cat: `${s.category} · ${s.subcategory}` })));
  });

  async function add(e: Event) {
    e.preventDefault();
    if (scenario && value.trim() && (await act(api.SetSens(scenario, value)))) {
      scenario = '';
      value = '';
    }
  }
</script>

<section class="settings-card" id="sensitivity">
  <div class="sc-head">
    <span class="sc-ic"><Icon name="target" /></span>
    <div><h2>Sensitivity per task</h2><p>Optional. Give a scenario its own sensitivity and Today shows it beside that task and in Up next. It stays on this PC and is never sent.</p></div>
  </div>

  <form class="sens-form" onsubmit={add}>
    <label class="field"><span>Benchmark</span>
      <select value={key} onchange={(e) => { picked = e.currentTarget.value; scenario = ''; }}>
        {#each orderedBenches(catalog) as [k, b]}<option value={k}>{benchTitle(b, k)}</option>{/each}
      </select>
    </label>
    <label class="field"><span>Scenario</span>
      <select bind:value={scenario} onchange={() => (value = sens[scenario] ?? '')}>
        <option value="">Pick one</option>
        {#each groups as g}
          <optgroup label={g.name}>
            {#each g.items as s}<option value={s.id}>{s.name}{sens[s.id] ? ` (${sens[s.id]})` : ''}</option>{/each}
          </optgroup>
        {/each}
      </select>
    </label>
    <label class="field"><span>Sensitivity</span><input type="text" maxlength="24" placeholder="43cm or 1.52 Rivals" bind:value /></label>
    <button class="btn primary" type="submit" disabled={!scenario || !value.trim()} style="min-height:36px">Set</button>
  </form>

  {#if set.length}
    <div class="sens-list">
      {#each set as s (s.id)}
        <div class="sens-item">
          <div class="si-main"><b>{s.name}</b><small>{s.bench} · {s.cat}</small></div>
          <input type="text" maxlength="24" aria-label="Sensitivity for {s.name}" value={sens[s.id]}
            onchange={(e) => act(api.SetSens(s.id, e.currentTarget.value))} />
          <button class="btn sm danger" aria-label="Remove the sensitivity for {s.name}" onclick={() => act(api.SetSens(s.id, ''))}>Remove</button>
        </div>
      {/each}
    </div>
  {:else}
    <div class="note-box" style="display:flex;align-items:center;gap:8px"><span class="dim">None set yet.</span></div>
  {/if}
  <p class="tiny dim" style="margin-top:9px">Write it your way: <b style="color:var(--ink-2);font-weight:500">43cm</b>, <b style="color:var(--ink-2);font-weight:500">28.5 cm/360</b> or <b style="color:var(--ink-2);font-weight:500">1.52 Rivals</b>. {#if set.length}{set.length} set.{/if}</p>
</section>

<style>
  .sens-item input { width: 170px; }
  .sens-form { margin: 0 0 12px; }
</style>
