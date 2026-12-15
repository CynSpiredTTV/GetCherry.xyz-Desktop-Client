<script lang="ts">
  // Add a benchmark: pick a family, then a difficulty, then (where there is one) a plan. It follows the website's
  // "Add a benchmark" page. Every benchmark keeps its own plan, runs, notes and rank.
  import { api, type Bench, type Catalog } from '../lib/api';
  import { act, app, go, say } from '../lib/state.svelte';
  import { benchTitle } from '../lib/format';

  const ui = $derived(app.ui!);
  let catalog = $state<Catalog | null>(null);
  let family = $state('');
  let chosen = $state('');
  let plan = $state('cherry');
  let busy = $state(false);

  $effect(() => {
    ui.dataRev;
    api.Benchmarks().then((c) => (catalog = c));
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
  const fam = $derived(families.find((f) => f.family === family));
  const B = $derived(chosen && catalog ? catalog.benches[chosen] : undefined);

  const strip = (b: Bench) => b.ranks.map((name, i) => ({ name, color: b.colors[i + 1] }));

  async function start() {
    if (!B || busy) return;
    busy = true;
    const key = chosen;
    const wanted = B.planList?.length ? plan : '';
    if (key === ui.bench.key || (await act(api.SetBench(key)))) {
      if (wanted) {
        const day = await api.Day('');
        if (day.plan !== wanted) {
          const res = await api.SwapPlan(day.today, wanted);
          if (res.problem) say(res.problem);
        }
      }
      family = chosen = '';
      plan = 'cherry';
      go('today');
    }
    busy = false;
  }
</script>

<div class="col" style="padding:24px 28px;gap:18px;max-width:900px">
  {#if !catalog}
    <p class="muted">Loading…</p>
  {:else if !fam}
    <div class="col" style="gap:6px">
      <h1>Add a benchmark</h1>
      <p class="muted">Each one keeps its own plan, runs, notes and rank. Your progress on the others stays where it is.</p>
    </div>
    <div class="fams">
      {#each families as f (f.family)}
        {@const added = f.benches.filter(([k]) => have.has(k))}
        <button class="card fam" onclick={() => { family = f.family; chosen = ''; plan = 'cherry'; }}>
          <span class="row"><h2>{f.label}</h2>{#if f.family === 'viscose'}<span class="chip">Suggested</span>{/if}</span>
          <span class="muted">{f.blurb}</span>
          <span class="strip">{#each strip(f.benches[f.benches.length - 1][1]) as s}<i style="background:{s.color}" title={s.name}></i>{/each}</span>
          <span class="label">{f.benches.map(([, b]) => b.label).join(', ')}</span>
          {#if added.length}<span class="label">Added: {added.map(([, b]) => b.label).join(', ')}</span>{/if}
        </button>
      {/each}
    </div>
    <p class="muted">Not sure? Viscose is what Cherry was built around, and the best place to start.</p>
  {:else}
    <div><button class="link" onclick={() => { family = chosen = ''; }}>All benchmarks</button></div>
    <div class="col" style="gap:6px"><h1>{fam.label}</h1><p class="muted">{fam.blurb}</p></div>
    <section class="card col">
      <h2>Pick your difficulty</h2>
      <div class="picks">
        {#each fam.benches as [key, b] (key)}
          <button class="pick" class:on={key === chosen} aria-pressed={key === chosen} onclick={() => { chosen = key; plan = 'cherry'; }}>
            <b>{b.label}</b>
            <span class="strip">{#each strip(b) as s}<i style="background:{s.color}" title={s.name}></i>{/each}</span>
            <span class="label">{(b.blurb as string) || `${b.scenarios.length} scenarios`}</span>
          </button>
        {/each}
      </div>
      {#if B?.planList?.length}
        <h2>How do you want to train it?</h2>
        <div class="picks">
          <button class="pick" class:on={plan === 'cherry'} aria-pressed={plan === 'cherry'} onclick={() => (plan = 'cherry')}>
            <b>Cherry's splits</b><span class="label">A focused session each day, built from your weakest benchmark scenarios.</span>
          </button>
          {#each B.planList as p (p.key)}
            <button class="pick" class:on={plan === p.key} aria-pressed={plan === p.key} onclick={() => (plan = p.key)}>
              <b>{p.label}</b><span class="label">{p.note || fam.planNote}</span>
            </button>
          {/each}
        </div>
      {/if}
      {#if B}
        <div class="row between">
          <span class="label">{have.has(chosen) ? 'On your list' : ''}</span>
          <button class="btn primary" disabled={busy} onclick={start}>Start training {benchTitle(B, chosen)}</button>
        </div>
      {/if}
      {#if fam.credit}<p class="label">{fam.credit}</p>{/if}
      {#if fam.links.length}
        <p class="row">{#each fam.links as l}<button class="link" onclick={() => act(api.OpenSite(l.url))}>{l.label}</button>{/each}</p>
      {/if}
    </section>
  {/if}
</div>

<style>
  .fams { display: grid; grid-template-columns: repeat(auto-fill, minmax(260px, 1fr)); gap: 14px; }
  .fam { display: flex; flex-direction: column; align-items: flex-start; gap: 8px; text-align: left; }
  .chip { padding: 1px 8px; border-radius: 999px; font-size: 12px; background: var(--cherry-wash); border: 1px solid var(--cherry-line); color: var(--cherry-ink); }
  .strip { display: flex; gap: 2px; }
  .strip i { display: block; width: 18px; height: 6px; border-radius: 3px; }
  .picks { display: grid; grid-template-columns: repeat(auto-fill, minmax(200px, 1fr)); gap: 10px; }
  .pick { display: flex; flex-direction: column; align-items: flex-start; gap: 6px; padding: 12px 14px; text-align: left; border: 1px solid var(--line); border-radius: var(--r); background: var(--bg-2); color: var(--ink); }
  .pick.on { border-color: var(--cherry-ink); background: var(--cherry-wash); }
</style>
