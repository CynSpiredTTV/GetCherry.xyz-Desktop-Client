<script lang="ts">
  interface Point { x: number; y: number; title?: string }
  interface Level { y: number; label: string; color: string }
  let { points, levels = [], dots = false, line = true, height = 220, color = 'var(--cherry)', label, xLabels = [] }: {
    points: Point[]; levels?: Level[]; dots?: boolean; line?: boolean; height?: number; color?: string; label: string; xLabels?: string[];
  } = $props();

  let width = $state(600);
  const left = 54;
  const right = $derived(levels.length ? 64 : 8);

  const scale = $derived.by(() => {
    const ys = points.map((p) => p.y);
    let lo = Math.min(...ys), hi = Math.max(...ys);
    // show the rank line above and below the scores, not every rank there is
    const above = levels.filter((l) => l.y > hi).sort((a, b) => a.y - b.y)[0];
    const below = levels.filter((l) => l.y < lo).sort((a, b) => b.y - a.y)[0];
    if (above && above.y - hi < (hi - lo || hi * 0.1) * 1.5) hi = above.y;
    if (below && lo - below.y < (hi - lo || lo * 0.1) * 1.5) lo = below.y;
    if (hi === lo) { hi += 1; lo -= 1; }
    const pad = (hi - lo) * 0.06;
    const xs = points.map((p) => p.x);
    const x0 = Math.min(...xs), x1 = Math.max(...xs);
    return { lo: lo - pad, hi: hi + pad, x0, x1 };
  });
  const px = (x: number) => (scale.x1 === scale.x0 ? (left + width - right) / 2 : left + ((x - scale.x0) / (scale.x1 - scale.x0)) * (width - left - right));
  const py = (y: number) => 8 + (1 - (y - scale.lo) / (scale.hi - scale.lo)) * (height - 30);
  const path = $derived(points.map((p, i) => `${i ? 'L' : 'M'}${px(p.x).toFixed(1)} ${py(p.y).toFixed(1)}`).join(''));
  const ticks = $derived([0.1, 0.5, 0.9].map((f) => scale.lo + (scale.hi - scale.lo) * f));
  const fmt = (n: number) => (Math.abs(n) >= 100 ? Math.round(n).toLocaleString('en-US') : n.toFixed(1));
</script>

<div bind:clientWidth={width}>
  {#if points.length}
    <svg {width} {height} role="img" aria-label={label}>
      {#each ticks as t}
        <line x1={left} x2={width - right} y1={py(t)} y2={py(t)} stroke="var(--line)" />
        <text x="0" y={py(t) + 4} fill="var(--ink-3)" font-size="11">{fmt(t)}</text>
      {/each}
      {#each levels as l}
        {#if l.y >= scale.lo && l.y <= scale.hi}
          <line x1={left} x2={width - right} y1={py(l.y)} y2={py(l.y)} stroke={l.color} stroke-dasharray="5 5" />
          <text x={width - right + 4} y={py(l.y) + 4} fill={l.color} font-size="11">{l.label}</text>
        {/if}
      {/each}
      {#if line}<path d={path} fill="none" stroke={color} stroke-width="2.2" stroke-linejoin="round" />{/if}
      {#if dots}
        {#each points as p}
          <circle cx={px(p.x)} cy={py(p.y)} r="3.2" fill="var(--ink-2)"><title>{p.title ?? fmt(p.y)}</title></circle>
        {/each}
      {/if}
      {#if xLabels.length}
        <text x={left} y={height - 4} fill="var(--ink-3)" font-size="11">{xLabels[0]}</text>
        <text x={width - right} y={height - 4} fill="var(--ink-3)" font-size="11" text-anchor="end">{xLabels[xLabels.length - 1]}</text>
      {/if}
    </svg>
  {:else}
    <p class="muted">Nothing to draw yet.</p>
  {/if}
</div>
