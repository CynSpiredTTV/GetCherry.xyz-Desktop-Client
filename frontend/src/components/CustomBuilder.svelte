<script lang="ts">
  import { untrack } from 'svelte';
  import { api, type Bench, type DayInfo } from '../lib/api';
  import { act } from '../lib/state.svelte';
  import { kindPickName, shortDay } from '../lib/format';
  import Modal from './Modal.svelte';
  import ScenarioPicker from './ScenarioPicker.svelte';

  let { info, bench, B, bests, locked, close }: { info: DayInfo; bench: Bench; B: any; bests: Record<string, number>; locked: boolean; close: () => void } = $props();

  let list = $state(untrack(() => info.custom.map((x) => ({ ...x }))));
  let error = $state('');
  const byId = $derived(new Map(bench.scenarios.map((s) => [s.id, s])));
  const runs = $derived(list.reduce((n, x) => n + x.runs, 0));

  const has = (id: string) => list.some((x) => x.id === id);
  const toggle = (id: string) => (list = has(id) ? list.filter((x) => x.id !== id) : [...list, { id, runs: 2 }]);
  function move(i: number, d: number) {
    const j = i + d;
    if (j < 0 || j >= list.length) return;
    const next = [...list];
    [next[i], next[j]] = [next[j], next[i]];
    list = next;
  }
  async function save() {
    if (!list.length) return void (error = 'Add at least one scenario.');
    if (await act(api.SetCustom(info.date, $state.snapshot(list)))) close();
  }
</script>

<Modal title="Build your session" wide {close}>
  <p class="muted">Pick the scenarios, set the runs, and put them in the order you want to play.</p>
  <div class="row wrap between">
    <span><b style="font-weight:500">Your session</b> <span class="label">{list.length} scenarios, {runs} runs</span></span>
    <span class="row">
      {#if info.lastCustomDate}
        <button type="button" class="btn xs" onclick={() => (list = info.lastCustom.filter((x) => byId.has(x.id)).map((x) => ({ ...x })))}>Copy {shortDay(info.lastCustomDate)}'s session</button>
      {/if}
      {#if list.length}<button type="button" class="btn xs" onclick={() => (list = [])}>Clear</button>{/if}
    </span>
  </div>
  <ol class="custom-list">
    {#each list as x, i (x.id)}
      {@const s = byId.get(x.id)}
      <li class="custom-row row">
        <span class="grow"><b style="font-weight:500">{s?.name ?? x.id}</b> <span class="label">{s?.subcategory}</span></span>
        <button type="button" class="btn xs" aria-label="Move {s?.name} up" disabled={i === 0} onclick={() => move(i, -1)}>↑</button>
        <button type="button" class="btn xs" aria-label="Move {s?.name} down" disabled={i === list.length - 1} onclick={() => move(i, 1)}>↓</button>
        <button type="button" class="btn xs" aria-label="One run fewer of {s?.name}" disabled={x.runs <= 1} onclick={() => x.runs--}>−</button>
        <span style="width:52px;text-align:center;font-size:12px">{x.runs} {x.runs === 1 ? 'run' : 'runs'}</span>
        <button type="button" class="btn xs" aria-label="One run more of {s?.name}" disabled={x.runs >= 10} onclick={() => x.runs++}>+</button>
        <button type="button" class="btn xs danger" aria-label="Take {s?.name} out" onclick={() => toggle(x.id)}>✕</button>
      </li>
    {:else}
      <li class="label" style="padding:8px 0">Tap scenarios below to add them.</li>
    {/each}
  </ol>
  <ScenarioPicker {bench} {bests} isOn={has} {toggle} />
  {#if error}<p class="bad" role="alert">{error}</p>{/if}
  <div class="modal-foot">
    <span>
      {#if info.kind === 'Custom' && !locked}
        <button type="button" class="btn sm" onclick={async () => { if (await act(api.SetKind(info.date, ''))) close(); }}>Back to {kindPickName(B, info.base)}</button>
      {/if}
    </span>
    <span class="right">
      <button type="button" class="btn sm" onclick={close}>Cancel</button>
      <button type="button" class="btn sm primary" onclick={save}>Save session</button>
    </span>
  </div>
</Modal>

<style>
  .custom-list { max-height: 200px; overflow-y: auto; }
</style>
