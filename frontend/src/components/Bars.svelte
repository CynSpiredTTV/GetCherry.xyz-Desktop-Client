<script lang="ts">
  let { values, names, label, height = 46, week = false }: { values: number[]; names: string[]; label: string; height?: number; week?: boolean } = $props();
  const top = $derived(Math.max(1, ...values));
  const pct = (v: number) => Math.max(v > 0 ? 4 : 0, (v / top) * 100);
</script>

<div class="habit-bars" class:week role="img" aria-label={label} style="height:{height}px">
  {#each values as v, i}
    <i class:hot={v === top && v > 0} title="{names[i]}: {v} runs" style="--h:{Math.min(100, pct(v))}%"></i>
  {/each}
</div>
