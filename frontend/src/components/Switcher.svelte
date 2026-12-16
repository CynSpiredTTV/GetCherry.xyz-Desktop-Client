<script lang="ts">
  // The benchmark switcher: your own benchmarks with where you stand on each, the difficulty of the one you are on,
  // and a way in to add another. It follows the website's picker (pages/benchmarks.js and picker.js).
  import { api, type Bench, type Catalog } from '../lib/api';
  import { act, app, go, say } from '../lib/state.svelte';
  import { benchTitle, orderedBenches } from '../lib/format';
  import { ownStandings, type Standing } from '../lib/own';
  import Icon from './Icon.svelte';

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
  const initials = $derived((ui.bench.title || ui.bench.label || 'B').split(/\s+/).map((w) => w[0]).join('').slice(0, 2).toUpperCase());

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
  <button class="bench-switch current" aria-haspopup="dialog" aria-expanded={open} onclick={toggle}>
    <span class="bs-mark">{initials}</span>
    <span class="bs-text"><b>{ui.bench.title || 'Benchmark'}</b><small><i class="dot cherry"></i>{ui.bench.multi ? 'Switch benchmark' : 'Current benchmark'}</small></span>
    <Icon name="chev" />
  </button>
  {#if open}
    <button class="scrim" aria-label="Close" onclick={() => (open = false)}></button>
    <div class="switcher-card picker" role="dialog" aria-label="Your benchmarks">
      <div class="sw-label">Your benchmarks</div>
      {#each mine as [key, b] (key)}
        {@const on = key === ui.bench.key}
        {@const s = stand[key]}
        <button class="sw-row prow" class:on aria-pressed={on} onclick={() => pick(key)}>
          <span class="sw-main"><b>{benchTitle(b, key)}</b><small>{sessions(s)}</small></span>
          {#if s}<span class="rk" style="--rc:{s.color}"><i></i>{s.rank}</span>{/if}
        </button>
        {#if on && levels.length > 1}
          <div class="sw-levels lv"><div class="swl-top"><span>Difficulty</span></div>
            <div class="seg" role="group" aria-label="Difficulty">
              {#each levels as [lk, lb]}
                <button class:on={lk === key} aria-pressed={lk === key} onclick={() => pick(lk)}>{lb.label}</button>
              {/each}
            </div>
          </div>
        {/if}
      {/each}
      <hr />
      <button class="sw-add prow add" onclick={() => { open = false; go('benchmarks'); }}><Icon name="plus" cls="sm" />Add a benchmark</button>
    </div>
  {/if}
</div>

<style>
  .switcher { position: relative; }
  .current { width: 100%; text-align: left; color: var(--ink); }
  .scrim { position: fixed; inset: 0; z-index: 30; background: transparent; border: 0; cursor: default; }
  .picker { position: fixed; left: 224px; bottom: 12px; z-index: 31; width: 310px; max-height: calc(100vh - 24px); overflow-y: auto; display: flex; flex-direction: column; gap: 2px; }
  .lv { padding: 3px 8px 8px 17px; }
  .lv :global(.seg) { flex-wrap: wrap; }
  .lv :global(.seg button) { padding-inline: 10px; }
  @media (max-width: 1260px) { .picker { left: 204px; } }
  @media (max-width: 1080px) { .picker { left: 186px; } }
  @media (max-width: 980px) { .picker { left: 72px; } }
</style>
