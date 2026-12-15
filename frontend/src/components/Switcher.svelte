<script lang="ts">
  // The benchmark switcher: your own benchmarks with where you stand on each, the difficulty of the one you are on,
  // and a way in to add another. It follows the website's picker (pages/benchmarks.js and picker.js).
  import { api, type Bench, type Catalog } from '../lib/api';
  import { act, app, go, say } from '../lib/state.svelte';
  import { benchTitle, orderedBenches } from '../lib/format';
  import { ownStandings, type Standing } from '../lib/own';

  const ui = $derived(app.ui!);
  let open = $state(false);
  let catalog = $state<Catalog | null>(null);
  let stand = $state<Record<string, Standing>>({});
  let busy = $state(false);

  async function toggle() {
    open = !open;
    if (!open) return;
    const c = await api.Benchmarks();
    catalog = c;
    stand = await ownStandings(c);
  }
  const mine = $derived(catalog ? orderedBenches(catalog).filter(([k]) => k === catalog!.bench || catalog!.list.some((x) => x.key === k && x.listed)) : []);
  // the difficulties of the family you are on, lowest first
  const levels = $derived(
    catalog ? catalog.order.filter((k) => catalog!.benches[k]?.family === catalog!.benches[catalog!.bench]?.family).map((k): [string, Bench] => [k, catalog!.benches[k]]) : [],
  );

  async function pick(key: string) {
    if (busy) return;
    busy = true;
    open = false;
    if (key !== ui.bench.key && (await act(api.SetBench(key)))) say(`Switched to ${benchTitle(catalog?.benches[key], key)}.`);
    busy = false;
  }
  const sessions = (s?: Standing) => (!s ? '' : s.sessions ? `${s.sessions} ${s.sessions === 1 ? 'session' : 'sessions'}` : 'No runs yet');
  const close = (e: KeyboardEvent) => { if (e.key === 'Escape') open = false; };
</script>

<svelte:window onkeydown={close} />

<div class="switcher">
  <button class="btn small current" aria-haspopup="dialog" aria-expanded={open} onclick={toggle}>
    <span>{ui.bench.title || 'Benchmark'}</span><span aria-hidden="true">▴</span>
  </button>
  {#if open}
    <button class="scrim" aria-label="Close" onclick={() => (open = false)}></button>
    <div class="picker" role="dialog" aria-label="Your benchmarks">
      <div class="label">Your benchmarks</div>
      {#each mine as [key, b] (key)}
        {@const on = key === ui.bench.key}
        {@const s = stand[key]}
        <button class="prow" class:on aria-pressed={on} onclick={() => pick(key)}>
          <b>{benchTitle(b, key)}</b>
          {#if s}<span class="rk" style="color:{s.color}">{s.rank}</span>{:else}<span></span>{/if}
          <span class="s">{sessions(s)}</span>
        </button>
        {#if on && levels.length > 1}
          <div class="lv"><span class="label">Difficulty</span>
            <div class="segmented" role="group" aria-label="Difficulty">
              {#each levels as [lk, lb]}
                <button aria-pressed={lk === key} onclick={() => pick(lk)}>{lb.label}</button>
              {/each}
            </div>
          </div>
        {/if}
      {/each}
      <hr />
      <button class="prow add" onclick={() => { open = false; go('benchmarks'); }}>+ Add a benchmark</button>
    </div>
  {/if}
</div>

<style>
  .switcher { position: relative; align-self: stretch; }
  .current { width: 100%; display: flex; justify-content: space-between; align-items: center; gap: 8px; text-align: left; }
  .scrim { position: fixed; inset: 0; z-index: 30; background: transparent; border: 0; cursor: default; }
  .picker { position: fixed; left: 224px; bottom: 12px; z-index: 31; width: 310px; max-height: calc(100vh - 24px); overflow-y: auto; display: flex; flex-direction: column; gap: 4px; padding: 12px; background: var(--raise); border: 1px solid var(--line-2); border-radius: var(--r); box-shadow: 0 8px 30px #0008; }
  .prow { display: grid; grid-template-columns: 1fr auto; gap: 2px 10px; align-items: baseline; padding: 8px 10px; border: 1px solid transparent; border-radius: 9px; background: transparent; color: var(--ink); text-align: left; }
  .prow:hover { background: var(--bg-2); }
  .prow.on { border-color: var(--cherry-line); background: var(--cherry-wash); }
  .prow .s { grid-column: 1 / -1; font-size: 12px; color: var(--ink-3); }
  .prow .rk { font-size: 13px; font-weight: 500; }
  .prow.add { display: block; color: var(--cherry-ink); font-weight: 500; }
  .lv { display: flex; flex-direction: column; gap: 6px; padding: 4px 10px 8px; }
  .lv :global(.segmented) { max-width: 100%; }
  .lv :global(.segmented button) { padding-inline: 10px; }
  hr { border: 0; border-top: 1px solid var(--line); width: 100%; margin: 4px 0; }
</style>