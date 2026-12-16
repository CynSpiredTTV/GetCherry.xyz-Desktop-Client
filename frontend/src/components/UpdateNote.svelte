<script lang="ts">
  import { api } from '../lib/api';
  import { act, app } from '../lib/state.svelte';
  import Icon from './Icon.svelte';
  let { signin = false }: { signin?: boolean } = $props();

  let ui = $derived(app.ui);
  const updating = $derived(!!ui?.update?.version);
  const problem = $derived(ui?.update?.error ?? '');
  // A build without the updater (a dev build, or one with no release key) can only open the downloads page.
  const canInstall = $derived(!!ui?.canUpdate);

  function go() {
    act(canInstall ? api.UpdateNow() : api.Download());
  }
</script>

{#if ui && (ui.newVersion || updating)}
  <div class="update-note" class:signin-update={signin} role="status">
    <span class="up-ic"><Icon name="update" /></span>
    <div>
      {#if ui.update.version}
        <b>Updating to {ui.update.version}…</b>
        <small>The app will restart when it is ready.</small>
      {:else}
        <b>Version {ui.newVersion} is out</b>
        <small>
          You have {ui.version}{#if problem} — the last try stopped: {problem}{/if}
          {#if !signin} · <button class="link-inline" title={canInstall ? 'Downloads and installs the update.' : 'Opens the download page.'} onclick={go}>{canInstall ? 'Update now' : 'Get update'}</button>{/if}
        </small>
      {/if}
    </div>
    {#if signin && !updating}
      <a href="#update" role="button" title={canInstall ? 'Downloads and installs the update. You have version ' + ui.version + '.' : 'Opens the download page. You have version ' + ui.version + '.'} onclick={(e) => { e.preventDefault(); go(); }}>{canInstall ? 'Update now' : 'Get update'}</a>
    {/if}
  </div>
{/if}

<style>
  .link-inline { background: none; border: 0; padding: 0; color: var(--cherry-ink); font: inherit; text-decoration: underline; text-underline-offset: 2px; cursor: pointer; }
</style>
