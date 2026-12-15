<script lang="ts">
  import type { Bench } from '../lib/api';
  import { rankColor, rankIdx, rankName } from '../lib/format';

  let { bench, bests, isOn, toggle, locked = () => false }: {
    bench: Bench; bests: Record<string, number>; isOn: (id: string) => boolean; toggle: (id: string) => void; locked?: (id: string) => boolean;
  } = $props();

  let query = $state('');
  let category = $state('');
  const categories = $derived([...new Set(bench.scenarios.map((s) => s.category))]);
  const groups = $derived.by(() => {
    const out: { name: string; items: Bench['scenarios'] }[] = [];
    const q = query.trim().toLowerCase();
    for (const s of bench.scenarios) {
      const name = `${s.category} · ${s.subcategory}`;
      if (category && s.category !== category) continue;
      if (q && !`${s.name} ${name}`.toLowerCase().includes(q)) continue;
      let g = out.find((x) => x.name === name);
      if (!g) out.push((g = { name, items: [] }));
      g.items.push(s);
    }
    return out;
  });
  const standing = (id: string, thresholds: number[]) => (bests[id] && thresholds.length ? rankIdx(thresholds, bests[id]) : 0);
</script>

<div class="row wrap">
  <input type="search" class="grow" placeholder="Search scenarios" aria-label="Search scenarios" bind:value={query} />
  <select aria-label="Category" bind:value={category}>
    <option value="">All categories</option>
    {#each categories as c}<option value={c}>{c}</option>{/each}
  </select>
</div>
<div class="list">
  {#each groups as g (g.name)}
    <div class="label">{g.name}</div>
    <div class="row wrap" style="gap:6px">
      {#each g.items as s (s.id)}
        {@const idx = standing(s.id, s.thresholds)}
        <button type="button" class="chip" aria-pressed={isOn(s.id)} disabled={locked(s.id)}
          title={locked(s.id) ? 'Already has runs on this day, so it stays' : s.thresholds.length ? rankName(bench, idx) : 'Score only'} onclick={() => toggle(s.id)}>
          {#if s.thresholds.length}<span class="dot" style="background:{rankColor(bench, idx)}"></span>{/if}{s.name}
        </button>
      {/each}
    </div>
  {:else}
    <p class="label">No scenario matches.</p>
  {/each}
</div>

<style>
  .list { max-height: 300px; overflow-y: auto; display: flex; flex-direction: column; gap: 6px; }
  .chip { display: flex; align-items: center; gap: 7px; min-height: 30px; padding: 0 10px; border-radius: 999px; background: var(--bg-2); border: 1px solid var(--line); color: var(--ink-2); }
  .chip[aria-pressed='true'] { background: var(--cherry-wash); border-color: var(--cherry); color: var(--ink); }
  .chip:disabled { cursor: default; opacity: 0.7; }
</style>
