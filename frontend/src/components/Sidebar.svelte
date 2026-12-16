<script lang="ts">
  import { api } from '../lib/api';
  import { act, app, go, type Route } from '../lib/state.svelte';
  import UpdateNote from './UpdateNote.svelte';
  import Switcher from './Switcher.svelte';
  import Icon from './Icon.svelte';

  const items: [Route, string, string][] = [
    ['today', 'Today', 'today'], ['ladder', 'Ladder', 'ladder'], ['progress', 'Progress', 'progress'], ['scenarios', 'Scenarios', 'scenarios'],
    ['history', 'History', 'history'], ['import', 'Import old runs', 'import'], ['settings', 'Settings', 'settings'],
  ];
  const train = items.slice(0, 4);
  const manage = items.slice(4);
  const ui = $derived(app.ui!);
  const sync = $derived(
    ui.sync.state === 'loading' ? 'Loading your data…'
      : ui.sync.state === 'waiting' ? 'Reconnecting to Cherry…'
        : ui.sync.at ? `Synced ${ui.sync.at}` : 'Connecting…',
  );
  // "Watching" is the normal state; anything else shows its own sentence so the rail never claims to be watching when it is not.
  const watching = $derived(ui.status.tone !== 'bad' && ui.status.tone !== 'quiet' && !ui.status.action);
</script>

<nav class="rail" aria-label="Main">
  <div class="rail-head">
    <a class="brand" href="#today" onclick={(e) => { e.preventDefault(); go('today'); }}>
      <img src="/img/cherry.svg" alt="" /><span>Cherry</span><em>Desktop</em>
    </a>
    <Switcher />
  </div>

  {#if ui.devServer}<div class="dev">Development server</div>{/if}

  <div class="rail-nav">
    <div class="nav-label">Train</div>
    {#each train as [route, name, icon]}
      <a href="#{route}" class:active={app.route === route} aria-current={app.route === route ? 'page' : undefined} onclick={(e) => { e.preventDefault(); go(route); }}>
        <Icon name={icon} /><span>{name}</span>
        {#if route === 'today' && ui.waiting.length}<span class="nav-badge">{ui.waiting.length}</span>{/if}
      </a>
    {/each}
    <div class="nav-label">Manage</div>
    {#each manage as [route, name, icon]}
      <a href="#{route}" class:active={app.route === route} aria-current={app.route === route ? 'page' : undefined} onclick={(e) => { e.preventDefault(); go(route); }}>
        <Icon name={icon} /><span>{name}</span>
      </a>
    {/each}
    <a href="#benchmarks" class:active={app.route === 'benchmarks'} aria-current={app.route === 'benchmarks' ? 'page' : undefined} onclick={(e) => { e.preventDefault(); go('benchmarks'); }}>
      <Icon name="target" /><span>Benchmarks</span>
    </a>
  </div>

  <div class="rail-foot">
    <UpdateNote />
    <div class="link-card">
      <div class="link-row">
        <span class="watching" title={ui.status.text}>
          <i class="dot {ui.status.tone === 'quiet' ? 'warn' : ui.status.tone}"></i><span>{ui.status.text}</span>
        </span>
        {#if ui.status.action}
          <button class="mini-btn keep" onclick={() => act((api as any)[ui.status.action!.method]())}>{ui.status.action.label}</button>
        {:else if watching}
          <button class="mini-btn keep" title="Stop watching for new runs. Files that appear while paused are never sent." onclick={() => act(api.Pause())}>Pause</button>
        {:else if ui.status.tone === 'quiet'}
          <button class="mini-btn keep" onclick={() => act(api.Resume())}>Resume</button>
        {/if}
      </div>
      {#if ui.auto}
        <div class="auto-line">
          <span>Play Auto on{ui.auto.scenario ? ` · ${ui.auto.scenario}` : ''}</span>
          <button class="mini-btn cherry" onclick={() => act(api.StopAuto())}>Stop</button>
        </div>
      {/if}
      <div class="link-meta"><span>{sync}</span><span>@{ui.user.username}</span></div>
      <div class="link-foot">
        <a href="#site" onclick={(e) => { e.preventDefault(); act(api.OpenSite('/tracker')); }}>Open website <Icon name="external" cls="sm" /></a>
        <a href="#settings" onclick={(e) => { e.preventDefault(); go('settings'); }}>Settings</a>
      </div>
    </div>
  </div>
</nav>

<style>
  .brand { background: none; border: 0; }
  .dev { position: relative; z-index: 1; margin: 0 4px; background: #f07d5e1c; color: var(--bad); border: 1px solid #f07d5e55; border-radius: 99px; padding: 3px 10px; font-size: 10.5px; font-weight: 600; text-align: center; }
  .link-foot a { display: inline-flex; align-items: center; gap: 3px; }
  .rail-nav a { background: none; border: 0; text-align: left; width: 100%; cursor: pointer; }
  .rail-nav a .nav-badge { margin-left: auto; }
  /* near the smallest window, tighten up so everything still fits without scrolling */
  @media (max-height: 740px) {
    .rail { gap: 9px; padding-top: 11px; padding-bottom: 10px; }
    .rail-nav a { min-height: 33px; }
    .nav-label { padding-top: 8px; }
    .update-note { display: none; }
    .link-card { gap: 5px; padding: 8px 9px; }
  }
</style>
