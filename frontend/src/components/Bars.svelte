<script lang="ts">
  let { values, names, label, height = 90 }: { values: number[]; names: string[]; label: string; height?: number } = $props();
  const top = $derived(Math.max(1, ...values));
</script>

<div role="img" aria-label={label} style="display:flex;align-items:flex-end;gap:3px;height:{height}px">
  {#each values as v, i}
    <div title="{names[i]}: {v} runs" style="flex:1;height:{Math.max(2, (v / top) * 100)}%;border-radius:3px 3px 0 0;background:{v === top && v > 0 ? '#e0314b' : '#4a3f48'}"></div>
  {/each}
</div>
