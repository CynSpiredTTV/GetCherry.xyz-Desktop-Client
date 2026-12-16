<script lang="ts">
  import { api, type Row } from '../lib/api';
  import { act } from '../lib/state.svelte';
  let { rows }: { rows: Row[] } = $props();
  const tone = (t: string) => ({ sent: 'good', practice: 'accent', bad: 'bad' } as Record<string, string>)[t] ?? 'label';
</script>

<ul class="run-feed" aria-live="polite">
  {#each rows as r (r.id)}
    <li class="feed-row wrap">
      <span class="feed-time">{r.time}</span>
      <div class="feed-main">
        <b class:muted={r.tone === 'quiet'} title={r.scenario}>{r.scenario}</b>
        <small>
          <span class={tone(r.tone)}>{r.note}</span>
          {#if r.pb}<span class="feed-tag">★ New PB {r.pb}</span>{/if}
        </small>
      </div>
      <div class="feed-right">
        <b>{r.score}</b>
        {#each r.actions as a}
          <button class="mini-btn" aria-label="{a.label}: {r.scenario} {r.score}" onclick={() => act((api as any)[a.method](r.id))}>{a.label}</button>
        {/each}
      </div>
    </li>
  {/each}
</ul>

<style>
  .feed-row.wrap { grid-template-columns: 38px minmax(0, 1fr); }
  .feed-row.wrap .feed-right { grid-column: 2; justify-content: flex-start; flex-wrap: wrap; }
</style>
