<script lang="ts">
  import { untrack } from 'svelte';
  import { api, type Bench, type Plan } from '../lib/api';
  import { act } from '../lib/state.svelte';
  import { mainCats } from '../lib/format';
  import Modal from './Modal.svelte';

  let { plan, bench, B, close }: { plan: Plan; bench: Bench; B: any; close: () => void } = $props();

  let picks = $state(untrack(() => [...plan.focus.subs]));
  let error = $state('');
  // subcategories of the day's main block get played anyway, so they are left out
  const options = $derived.by(() => {
    const skip = mainCats(B, plan.kind);
    return [...new Set(bench.scenarios.filter((s) => !skip.includes(s.category)).map((s) => `${s.category}|${s.subcategory}`))];
  });
  const name = (key: string) => key.replace('|', ' · ');

  async function save(subs: string[]) {
    if (subs.length && new Set(subs).size !== subs.length) return void (error = 'Pick different subcategories.');
    if (await act(api.SetFocus(plan.date, subs))) close();
  }
</script>

<Modal title={picks.length === 3 ? 'Pick your focus three' : 'Pick your focus'} {close}>
  <p class="muted">Cherry picks the {picks.length === 3 ? 'three ' : ''}subcategories holding your rank back. Swap any of them for this session. The pick locks when the first run goes in.</p>
  {#each picks as pick, i}
    <label class="field">Focus {i + 1}
      <select bind:value={picks[i]}>
        {#each options as o}<option value={o} disabled={o !== pick && picks.includes(o)}>{name(o)}</option>{/each}
      </select>
      {#if plan.focus.auto[i]}<span class="label">Cherry's pick: {name(plan.focus.auto[i])}</span>{/if}
    </label>
  {/each}
  {#if error}<p class="bad" role="alert">{error}</p>{/if}
  <div class="row between">
    <button type="button" class="btn" onclick={() => save([])}>Back to automatic</button>
    <span class="row">
      <button type="button" class="btn" onclick={close}>Cancel</button>
      <button type="button" class="btn primary" onclick={() => save($state.snapshot(picks))}>Save focus</button>
    </span>
  </div>
</Modal>
