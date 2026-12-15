<script lang="ts">
  import { onMount } from 'svelte';
  import { app, say, start } from './lib/state.svelte';
  import Sidebar from './components/Sidebar.svelte';
  import UpdateNote from './components/UpdateNote.svelte';
  import SignIn from './screens/SignIn.svelte';
  import Today from './screens/Today.svelte';
  import Progress from './screens/Progress.svelte';
  import Ladder from './screens/Ladder.svelte';
  import Scenarios from './screens/Scenarios.svelte';
  import History from './screens/History.svelte';
  import Import from './screens/Import.svelte';
  import Settings from './screens/Settings.svelte';
  import Benchmarks from './screens/Benchmarks.svelte';

  onMount(start);
  const screens = { today: Today, ladder: Ladder, progress: Progress, scenarios: Scenarios, history: History, import: Import, settings: Settings, benchmarks: Benchmarks };
  const Screen = $derived(screens[app.route]);
</script>

{#if app.ui}
  {#if !app.ui.signedIn}
    <SignIn />
    <div class="corner"><UpdateNote /></div>
  {:else}
    <div style="display:flex;height:100%">
      <Sidebar />
      <main style="flex:1;min-width:0;overflow-y:auto">
        <Screen />
      </main>
    </div>
  {/if}
{/if}

{#if app.message}
  <div class="toast" role="alert">
    <span>{app.message}</span>
    <button class="btn small" onclick={() => say('')}>Close</button>
  </div>
{/if}

<style>
  .corner { position: fixed; left: 12px; bottom: 12px; max-width: 220px; }
  .toast { position: fixed; right: 16px; bottom: 16px; max-width: 420px; display: flex; gap: 12px; align-items: center; padding: 12px 14px; background: var(--raise); border: 1px solid var(--line-2); border-radius: var(--r); box-shadow: 0 8px 30px #0008; }
</style>
