<script lang="ts">
  // Every run of one scenario, a column per day, with a line through each day's average. Pointing at a dot gives
  // that run; pointing anywhere else in a day's column gives the day's average.
  import type { Run } from '../lib/api';
  import { clock, score, shortDay } from '../lib/format';

  let { runs, levels = [], label, height = 290 }: {
    runs: Run[]; levels?: { y: number; label: string; color: string }[]; label: string; height?: number;
  } = $props();

  let width = $state(700);
  let hover = $state<{ day: number; run: number | null } | null>(null);
  const left = 54, top = 10, bottom = 24;
  const right = $derived(levels.length ? 68 : 10);

  // runs arrive oldest first
  const days = $derived.by(() => {
    const out: { date: string; runs: Run[]; avg: number; best: number }[] = [];
    for (const r of runs) {
      let d = out[out.length - 1];
      if (!d || d.date !== r.date) out.push((d = { date: r.date, runs: [], avg: 0, best: 0 }));
      d.runs.push(r);
    }
    for (const d of out) {
      d.avg = d.runs.reduce((n, r) => n + r.score, 0) / d.runs.length;
      d.best = Math.max(...d.runs.map((r) => r.score));
    }
    return out;
  });

  const range = $derived.by(() => {
    const ys = runs.map((r) => r.score);
    let lo = Math.min(...ys), hi = Math.max(...ys);
    // include the rank line just above and just below, when they are near
    const reach = (hi - lo || hi * 0.1) * 1.5;
    const above = levels.filter((l) => l.y > hi).sort((a, b) => a.y - b.y)[0];
    const below = levels.filter((l) => l.y < lo).sort((a, b) => b.y - a.y)[0];
    if (above && above.y - hi < reach) hi = above.y;
    if (below && lo - below.y < reach) lo = below.y;
    if (hi === lo) { hi += 1; lo -= 1; }
    const pad = (hi - lo) * 0.06;
    return { lo: lo - pad, hi: hi + pad };
  });

  const column = $derived((width - left - right) / Math.max(1, days.length));
  const py = (y: number) => top + (1 - (y - range.lo) / (range.hi - range.lo)) * (height - top - bottom);
  const centre = (d: number) => left + column * (d + 0.5);
  // runs of a day sit side by side, in the order they were played
  const px = (d: number, i: number) => centre(d) + (days[d].runs.length === 1 ? 0 : (i / (days[d].runs.length - 1) - 0.5) * column * 0.7);

  const ticks = $derived([0.08, 0.5, 0.92].map((f) => range.lo + (range.hi - range.lo) * f));
  const line = $derived(days.map((d, i) => `${i ? 'L' : 'M'}${centre(i).toFixed(1)} ${py(d.avg).toFixed(1)}`).join(''));
  // as many dates along the bottom as fit
  const every = $derived(Math.max(1, Math.ceil(56 / column)));

  function point(e: PointerEvent) {
    const box = (e.currentTarget as SVGElement).getBoundingClientRect();
    const x = e.clientX - box.left, y = e.clientY - box.top;
    if (!days.length) return;
    const d = Math.max(0, Math.min(days.length - 1, Math.floor((x - left) / column)));
    let run: number | null = null, near = 11;
    days[d].runs.forEach((r, i) => {
      const distance = Math.hypot(px(d, i) - x, py(r.score) - y);
      if (distance < near) { near = distance; run = i; }
    });
    // on the average's own marker the average wins, however close a run sits to it
    const toAverage = Math.hypot(centre(d) - x, py(days[d].avg) - y);
    if (toAverage < 8 && toAverage < near) run = null;
    hover = { day: d, run };
  }

  const tip = $derived.by(() => {
    if (!hover || !days[hover.day]) return null;
    const d = days[hover.day];
    if (hover.run !== null && d.runs[hover.run]) {
      const r = d.runs[hover.run];
      return {
        x: px(hover.day, hover.run), y: py(r.score),
        title: score(r.score),
        lines: [`${shortDay(r.date)}${r.played_at ? ' at ' + clock(r.played_at) : ''}`, r.stats?.accuracy != null ? `${r.stats.accuracy}% accuracy` : ''],
      };
    }
    return {
      x: centre(hover.day), y: py(d.avg),
      title: `Average ${score(d.avg)}`,
      lines: [`${shortDay(d.date)} · ${d.runs.length} ${d.runs.length === 1 ? 'run' : 'runs'}`, d.runs.length > 1 ? `Best ${score(d.best)}` : ''],
    };
  });
</script>

<div bind:clientWidth={width} style="position:relative">
  <svg {width} {height} role="img" aria-label={label} onpointermove={point} onpointerleave={() => (hover = null)}>
    {#each ticks as t}
      <line x1={left} x2={width - right} y1={py(t)} y2={py(t)} stroke="var(--line)" />
      <text x="0" y={py(t) + 4} fill="var(--ink-3)" font-size="11">{score(t)}</text>
    {/each}
    {#each levels as l}
      {#if l.y >= range.lo && l.y <= range.hi}
        <line x1={left} x2={width - right} y1={py(l.y)} y2={py(l.y)} stroke={l.color} stroke-dasharray="5 5" />
        <text x={width - right + 4} y={py(l.y) + 4} fill={l.color} font-size="11">{l.label}</text>
      {/if}
    {/each}
    {#if hover}<rect x={left + column * hover.day} y={top} width={column} height={height - top - bottom} fill="#ffffff0a" />{/if}
    {#each days as d, i (d.date)}
      {#each d.runs as r, j (r.id)}
        <circle cx={px(i, j)} cy={py(r.score)} r={hover?.day === i && hover.run === j ? 5.5 : 3.2} fill={hover?.day === i && hover.run === j ? 'var(--cherry-ink)' : 'var(--ink-3)'} />
      {/each}
      {#if i % every === 0}<text x={centre(i)} y={height - 6} fill="var(--ink-3)" font-size="11" text-anchor="middle">{shortDay(d.date)}</text>{/if}
    {/each}
    {#if days.length > 1}
      <path d={line} fill="none" stroke="var(--cherry)" stroke-width="2.4" stroke-linejoin="round" />
    {:else if days.length === 1}
      <line x1={left + column * 0.1} x2={left + column * 0.9} y1={py(days[0].avg)} y2={py(days[0].avg)} stroke="var(--cherry)" stroke-width="2.4" />
    {/if}
    {#each days as d, i (d.date)}
      <circle cx={centre(i)} cy={py(d.avg)} r={hover?.day === i && hover.run === null ? 6 : 4} fill="var(--surface)" stroke="var(--cherry)" stroke-width="2.2" />
    {/each}
  </svg>
  {#if tip}
    <div class="tip" style="left:{Math.max(0, Math.min(width - 160, tip.x + 12))}px;top:{Math.max(0, tip.y - 56)}px">
      <b>{tip.title}</b>
      {#each tip.lines.filter(Boolean) as t}<span>{t}</span>{/each}
    </div>
  {/if}
</div>

<style>
  svg { display: block; touch-action: none; }
  .tip { position: absolute; display: flex; flex-direction: column; min-width: 140px; padding: 7px 10px; background: var(--raise); border: 1px solid var(--line-2); border-radius: var(--r-sm); pointer-events: none; font-size: 12px; color: var(--ink-2); }
  .tip b { font-size: 14px; color: var(--ink); }
</style>
