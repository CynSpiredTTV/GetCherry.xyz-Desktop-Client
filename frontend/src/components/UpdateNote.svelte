<script lang="ts">
  import { api } from '../lib/api';
  import { act, app } from '../lib/state.svelte';
</script>

{#if app.ui?.newVersion}
  <div class="update" role="status">
    <div style="font-weight:600">Version {app.ui.newVersion} is out</div>
    <button class="btn small primary" title="Opens the download page. You have version {app.ui.version}." onclick={() => act(api.Download())}>Get the update</button>
  </div>
{/if}

<style>
  .update { display: flex; flex-direction: column; align-items: flex-start; gap: 6px; padding: 10px 12px; background: var(--raise); border: 1px solid var(--cherry); border-radius: var(--r); }
</style>
