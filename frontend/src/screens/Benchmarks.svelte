<script lang="ts">
  // Add a benchmark: pick a family, then a difficulty, then (where there is one) a plan. It follows the website's
  // "Add a benchmark" page. Every benchmark keeps its own plan, runs, notes and rank.
  import { api, type Bench, type BenchInfo, type Catalog } from '../lib/api';
  import { act, app, go, say } from '../lib/state.svelte';
  import { benchTitle } from '../lib/format';
  import { ownStandings, type Standing } from '../lib/own';
  import Icon from '../components/Icon.svelte';

  const ui = $derived(app.ui!);
  let catalog = $state<Catalog | null>(null);
  let stand = $state<Record<string, Standing>>({});
  let family = $state('');
  let chosen = $state('');
  let plan = $state('cherry');
  let busy = $state(false);
  let addPanel: HTMLElement | undefined = $state();

  $effect(() => {
    ui.dataRev;
    api.Benchmarks().then(async (c) => {
      catalog = c;
      stand = await ownStandings(c);
    });
  });

  // every benchmark grouped by family, Viscose first (the one Cherry was built around)
  const families = $derived.by(() => {
    const by = new Map<string, { family: string; label: string; order: number; blurb: string; credit: string; links: { label: string; url: string }[]; planNote: string; benches: [string, Bench][] }>();
    for (const key of catalog?.order ?? []) {
      const b = catalog!.benches[key];
      if (!b) continue;
      const f = b.family || 'viscose';
      if (!by.has(f)) by.set(f, { family: f, label: b.familyLabel, order: b.familyOrder ?? 99, blurb: b.familyBlurb ?? '', credit: b.credit ?? '', links: b.links ?? [], planNote: b.planNote ?? '', benches: [] });
      by.get(f)!.benches.push([key, b]);
    }
    return [...by.values()].sort((a, b) => a.order - b.order);
  });
  const have = $derived(new Set(catalog?.list.filter((x) => x.listed).map((x) => x.key) ?? []));
  const mine = $derived<BenchInfo[]>(
    (catalog?.list ?? []).filter((x) => x.listed).sort((a, b) => (a.key === catalog!.bench ? -1 : b.key === catalog!.bench ? 1 : 0)),
  );
  const fam = $derived(families.find((f) => f.family === family));
  const B = $derived(chosen && catalog ? catalog.benches[chosen] : undefined);

  const strip = (b: Bench) => b.ranks.map((name, i) => ({ name, color: b.colors[i + 1] }));
  const initials = (title: string) => (title || '').split(/\s+/).map((w) => w[0]).join('').slice(0, 2).toUpperCase();
  const sessions = (key: string) => (!stand[key] ? '' : stand[key].sessions ? `${stand[key].sessions} ${stand[key].sessions === 1 ? 'session' : 'sessions'}` : 'No runs yet');
  const planName = (info: BenchInfo) => info.plans.find((p) => p.key === info.plan)?.label ?? (info.plan === 'cherry' ? "Cherry's splits" : info.plan);

  async function apply(key: string, wanted: string) {
    if (busy) return false;
    busy = true;
    let ok = false;
    if (key === ui.bench.key || (await act(api.SetBench(key)))) {
      ok = true;
      if (wanted) {
        const day = await api.Day('');
        if (day.plan !== wanted) {
          const res = await api.SwapPlan(day.today, wanted);
          if (res.problem) say(res.problem);
        }
      }
    }
    busy = false;
    return ok;
  }
  async function start() {
    if (!B || busy) return;
    const key = chosen;
    const wanted = B.planList?.length ? plan : '';
    if (await apply(key, wanted)) {
      family = chosen = '';
      plan = 'cherry';
      go('today');
    }
  }
  async function use(key: string) {
    if (key === ui.bench.key || busy) return;
    const current = catalog?.list.find((x) => x.key === key);
    if (await apply(key, current?.plan && current.plan !== 'cherry' ? current.plan : '')) go('today');
  }
  function pickFamily(f: string) {
    family = f;
    chosen = '';
    plan = 'cherry';
    addPanel?.scrollIntoView({ behavior: 'smooth', block: 'start' });
  }
  // default the difficulty to the first one not already on the list
  const firstNew = (benches: [string, Bench][]) => benches.find(([k]) => !have.has(k))?.[0] ?? benches[0]?.[0] ?? '';
</script>

<div class="screen">
  <header class="page-head">
    <div>
      <span class="eyebrow"><i></i>Benchmarks · Your list</span>
      <h1>Your benchmarks</h1>
      <p class="sub">Every benchmark keeps its own plan, runs, notes and rank. Switching never moves or merges your progress. Changing it here also changes it on the website.</p>
    </div>
    <div class="head-actions">
      <button class="btn primary" onclick={() => addPanel?.scrollIntoView({ behavior: 'smooth', block: 'start' })}><Icon name="plus" cls="sm" /> Add a benchmark</button>
    </div>
  </header>

  {#if !catalog}
    <p class="muted">Loading…</p>
  {:else}
    <div class="bench-layout">
      <section class="my-bench">
        <div class="card-head" style="padding:14px 14px 0;margin-bottom:10px">
          <div><h2>On your list</h2><p>{mine.length} {mine.length === 1 ? 'benchmark' : 'benchmarks'} · pick one to switch</p></div>
          <span class="chip good"><i class="dot good"></i>Synced with website</span>
        </div>
        {#each mine as info (info.key)}
          {@const b = catalog.benches[info.key]}
          {@const on = info.key === ui.bench.key}
          {@const s = stand[info.key]}
          <div class="mb-row" class:on>
            <span class="mb-mark">{initials(benchTitle(b, info.key))}</span>
            <div class="mb-main">
              <b>{benchTitle(b, info.key)}{#if on}<span class="chip cherry">Training now</span>{/if}</b>
              <small>{#if s}<span style="color:{s.color}">{s.rank}</span> · {/if}{planName(info)}</small>
            </div>
            <span class="mb-strip">
              {#each strip(b) as c, i}
                <i class:on={!s || s.idx > i} style="--rc:{c.color}" title={c.name}></i>
              {/each}
            </span>
            {#if on}
              <button class="btn sm soft" disabled>Active</button>
            {:else}
              <button class="btn sm" disabled={busy} onclick={() => use(info.key)}>Switch</button>
            {/if}
          </div>
        {/each}
        {#if !mine.length}
          <p class="label" style="padding:14px">No benchmarks on your list yet. Add one below.</p>
        {/if}
      </section>

      <aside class="switcher-card" aria-label="Benchmark switcher">
        <div class="sw-label">Switcher · opened from the sidebar</div>
        {#each mine as info (info.key)}
          {@const b = catalog.benches[info.key]}
          {@const on = info.key === ui.bench.key}
          {@const s = stand[info.key]}
          <button class="sw-row" class:on disabled={busy} onclick={() => use(info.key)}>
            <span class="sw-main"><b>{benchTitle(b, info.key)}</b><small>{planName(info)}</small></span>
            {#if s}<span class="rk" style="--rc:{s.color}"><i></i>{s.rank}</span>{/if}
          </button>
          {#if on && b.planList?.length}
            <div class="sw-levels">
              <div class="swl-top"><span>Training plan</span><span>{b.familyLabel}</span></div>
              <div class="seg grow" style="display:flex;width:100%">
                {#each [{ key: 'cherry', label: "Cherry's splits" }, ...b.planList] as p (p.key)}
                  <span class:on={info.plan === p.key}>{p.label}</span>
                {/each}
              </div>
            </div>
          {/if}
        {/each}
        <hr>
        <button class="sw-add" onclick={() => addPanel?.scrollIntoView({ behavior: 'smooth', block: 'start' })}><Icon name="plus" cls="sm" /> Add a benchmark</button>
        <p class="tiny dim" style="padding:2px 8px 3px">Changing the benchmark changes Today, Ladder, Progress, Scenarios and the plan on the website together.</p>
      </aside>
    </div>

    <section class="card" id="add" bind:this={addPanel} style="margin-top:16px;scroll-margin-top:16px">
      <div class="add-bench-panel">
        {#if !fam}
          <div class="ab-head">
            <div>
              <span class="eyebrow" style="margin-bottom:5px"><i></i>Add a benchmark · Step 1</span>
              <h2>Pick a family</h2>
              <p>Each one keeps its own plan, runs, notes and rank. Your progress on the others stays where it is.</p>
            </div>
            <span class="chip cherry">Viscose is suggested for new players</span>
          </div>

          <div class="family-grid">
            {#each families as f (f.family)}
              {@const added = f.benches.filter(([k]) => have.has(k))}
              <button class="family-card" type="button" onclick={() => pickFamily(f.family)}>
                <div class="fc-top">
                  <h3>{f.label}</h3>
                  {#if f.family === 'viscose'}<span class="chip cherry">Suggested</span>{:else if f.benches.some(([, b]) => b.planList?.length)}<span class="chip">2 ways to train</span>{/if}
                </div>
                <p>{f.blurb}</p>
                {#if f.benches.length}
                  <span class="mb-strip" style="margin:2px 0">
                    {#each strip(f.benches[f.benches.length - 1][1]) as s}<i class="on" style="--rc:{s.color}" title={s.name}></i>{/each}
                  </span>
                {/if}
                <span class="fc-levels">{f.benches.map(([, b]) => b.label).join(', ')}</span>
                {#if added.length}<span class="fc-added">Added: {added.map(([, b]) => b.label).join(', ')}</span>{/if}
              </button>
            {/each}
          </div>
          <p class="tiny dim">Not sure? Viscose is what Cherry was built around, and the best place to start.</p>
        {:else}
          <div class="ab-head">
            <div>
              <button class="link" style="font-size:11.5px;margin-bottom:6px" onclick={() => { family = chosen = ''; }}>← All benchmarks</button>
              <span class="eyebrow" style="margin-bottom:5px"><i></i>{fam.label} · Step 2 &amp; 3</span>
              <h2>Pick your difficulty and how to train it</h2>
              <p>{fam.blurb}</p>
            </div>
          </div>

          <div>
            <div class="set-label"><span>Difficulty</span><span>{fam.benches[0][1].scenarios.length} scenarios per level</span></div>
            <div class="pick-grid">
              {#each fam.benches as [key, b] (key)}
                <button class="bpick" class:on={key === chosen} type="button" aria-pressed={key === chosen}
                  onclick={() => { chosen = key; plan = 'cherry'; }}>
                  <b>{b.label}{#if have.has(key)} <span class="chip" style="margin-left:4px">Already on your list</span>{/if}</b>
                  <span class="strip">{#each strip(b) as s}<i style="--rc:{s.color}" title={s.name}></i>{/each}</span>
                  <small>{(b.blurb as string) || `${b.scenarios.length} scenarios`}{b.ranks.length ? ` · ${b.ranks[0]} → ${b.ranks[b.ranks.length - 1]}` : ''}</small>
                </button>
              {/each}
            </div>
          </div>

          {#if B?.planList?.length}
            <div>
              <div class="set-label"><span>How do you want to train it?</span><span>Switch any time from Today</span></div>
              <div class="pick-grid">
                <button class="bpick" class:on={plan === 'cherry'} type="button" aria-pressed={plan === 'cherry'} onclick={() => (plan = 'cherry')}>
                  <b>Cherry's splits</b>
                  <small>A focused session each day, built from your weakest benchmark scenarios.</small>
                </button>
                {#each B.planList as p (p.key)}
                  <button class="bpick" class:on={plan === p.key} type="button" aria-pressed={plan === p.key} onclick={() => (plan = p.key)}>
                    <b>{p.label}</b>
                    <small>{p.note || fam.planNote}</small>
                  </button>
                {/each}
              </div>
            </div>
          {/if}

          <div class="note-box" style="display:flex;align-items:center;justify-content:space-between;gap:10px;flex-wrap:wrap">
            <span><b style="color:var(--ink);font-weight:500">A run from another benchmark never switches by itself.</b> Each benchmark keeps its own plan, runs, notes and rank, ready for when you switch back.</span>
          </div>

          <div class="state-row" style="justify-content:space-between;gap:12px">
            <div>
              {#if fam.credit}<span class="tiny dim">{fam.credit}</span>{/if}
              {#if fam.links.length}
                <div class="state-row" style="margin-top:4px">
                  {#each fam.links as l}
                    <button class="btn xs ghost" style="color:var(--cherry-ink)" onclick={() => act(api.OpenSite(l.url))}>{l.label} <Icon name="external" cls="sm" /></button>
                  {/each}
                </div>
              {/if}
            </div>
            <div class="state-row">
              {#if chosen && have.has(chosen)}<span class="chip">Already on your list</span>{/if}
              <button class="btn soft" onclick={() => { family = chosen = ''; }}>Back to all benchmarks</button>
              <button class="btn primary" disabled={!B || busy} onclick={start}>Start training {B ? benchTitle(B, chosen) : ''} <Icon name="arrow" cls="sm" /></button>
            </div>
          </div>
        {/if}
      </div>
    </section>
  {/if}
</div>
