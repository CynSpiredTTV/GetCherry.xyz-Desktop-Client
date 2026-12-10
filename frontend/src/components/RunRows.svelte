<script lang="ts">
  import { api, type Row } from '../lib/api';
  import { act } from '../lib/state.svelte';
  let { rows }: { rows: Row[] } = $props();
  const tone = (t: string) => ({ sent: 'good', practice: 'accent', bad: 'bad' } as Record<string, string>)[t] ?? 'label';
</script>

<ul style="list-style:none" aria-live="polite">
  {#each rows as r (r.id)}
    <li class="line row">
      <span class="label">{r.time}</span>
      <span class="grow">
        <span class:muted={r.tone === 'quiet'}>{r.scenario}</span><br />
        <span class={tone(r.tone)} style="font-size:12px">{r.note}</span>
        {#if r.pb}<span class="newpb">★ New PB {r.pb}</span>{/if}
      </span>
      <b>{r.score}</b>
      {#each r.actions as a}
        <button class="btn small" aria-label="{a.label}: {r.scenario} {r.score}" onclick={() => act((api as any)[a.method](r.id))}>{a.label}</button>
      {/each}
    </li>
  {/each}
</ul>
