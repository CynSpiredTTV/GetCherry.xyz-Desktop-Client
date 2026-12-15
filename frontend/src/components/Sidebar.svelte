<script lang="ts">
  import { api } from '../lib/api';
  import { act, app, go, type Route } from '../lib/state.svelte';
  import UpdateNote from './UpdateNote.svelte';
  import Switcher from './Switcher.svelte';

  const items: [Route, string][] = [
    ['today', 'Today'], ['ladder', 'Ladder'], ['progress', 'Progress'], ['scenarios', 'Scenarios'],
    ['history', 'History'], ['import', 'Import old runs'], ['settings', 'Settings'],
  ];
  const ui = $derived(app.ui!);
  const sync = $derived(
    ui.sync.state === 'loading' ? 'Loading your data…'
      : ui.sync.state === 'waiting' ? 'Reconnecting to Cherry…'
        : ui.sync.at ? `Synced ${ui.sync.at}` : 'Connecting…',
  );
</script>

<nav aria-label="Main">
  <div class="row" style="padding:0 8px 16px">
    <img src="/img/cherry.svg" alt="" width="30" height="30" />
    <span style="font:700 20px Bricolage, sans-serif">Cherry</span>
  </div>
  {#if ui.devServer}<div class="dev">Development server</div>{/if}
  {#each items as [route, name]}
    <button class="item" aria-current={app.route === route ? 'page' : undefined} onclick={() => go(route)}>
      {name}
      {#if route === 'today' && ui.waiting.length}<span class="count">{ui.waiting.length}</span>{/if}
    </button>
  {/each}

  <div class="bottom">
  <UpdateNote />
  <div class="status">
    <div class="row" style="align-items:flex-start">
      <span class="dot {ui.status.tone}" style="margin-top:5px"></span>
      <span role="status" style="font-weight:500">{ui.status.text}</span>
    </div>
    {#if ui.status.action}
      <button class="btn small" onclick={() => act((api as any)[ui.status.action!.method]())}>{ui.status.action.label}</button>
    {/if}
    {#if ui.auto}
      <div class="row" style="align-items:center">
        <span style="color:var(--cherry-ink);font-weight:500">Play Auto on</span>
        <button class="btn small" onclick={() => act(api.StopAuto())}>Stop</button>
      </div>
    {/if}
    <div class="label">{sync}</div>
    <div class="label">@{ui.user.username}{!ui.bench.multi && ui.bench.label ? ` · Viscose ${ui.bench.label}` : ''}</div>
    {#if ui.bench.multi}<Switcher />{/if}
    <button class="btn small" onclick={() => act(api.OpenSite('/tracker'))}>Open website</button>
  </div>
  </div>
</nav>

<style>
  nav { width: 212px; flex: none; display: flex; flex-direction: column; gap: 3px; padding: 16px 12px; background: var(--bg-2); border-right: 1px solid var(--line); overflow-y: auto; }
  .item { display: flex; justify-content: space-between; align-items: center; min-height: 40px; padding: 0 12px; border: 0; border-radius: 9px; background: transparent; color: var(--ink-2); text-align: left; }
  .item:hover { color: var(--ink); }
  .item[aria-current='page'] { background: var(--raise); color: var(--ink); font-weight: 500; }
  .count { background: var(--cherry); color: #fff; border-radius: 999px; padding: 0 8px; font-size: 12px; }
  .dev { margin: 0 8px 8px; background: var(--bad); color: var(--bg-2); border-radius: 999px; padding: 2px 10px; font-size: 12px; font-weight: 600; text-align: center; }
  .bottom { margin-top: auto; display: flex; flex-direction: column; gap: 8px; }
  .status { display: flex; flex-direction: column; align-items: flex-start; gap: 6px; padding: 12px; border: 1px solid var(--line); border-radius: var(--r); }
  /* near the smallest window, tighten up so everything still fits without scrolling */
  @media (max-height: 700px) {
    nav { padding-block: 10px; gap: 1px; }
    .item { min-height: 32px; }
    .status { gap: 4px; padding: 9px 12px; }
  }
</style>
