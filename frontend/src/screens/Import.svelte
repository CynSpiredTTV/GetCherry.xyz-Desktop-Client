<script lang="ts">
  import { onMount } from 'svelte';
  import { api, type Scan } from '../lib/api';
  import { act, app } from '../lib/state.svelte';
  import { clock, score, shortDay, whole } from '../lib/format';

  const ui = $derived(app.ui!);
  const p = $derived(ui.import);
  let scan = $state<Scan | null>(null);
  let off = $state<Record<string, boolean>>({});
  let preview = $state(false);
  let reading = $state(false);

  async function read() {
    reading = true;
    scan = await api.ScanOld();
    reading = false;
  }
  onMount(read);
  // read again when an import or undo finishes, and when the account's data first arrives
  let wasRunning = false;
  $effect(() => {
    if (wasRunning && !p.running) read();
    wasRunning = p.running;
  });
  $effect(() => {
    if (ui.sync.state === 'live' && scan?.error && !reading) read();
  });

  const chosen = $derived((scan?.benches ?? []).filter((b) => !off[b.bench]));
  const count = $derived(chosen.reduce((n, b) => n + b.new, 0));

  async function start() {
    if (confirm(`Import ${whole(count)} runs as Practice? Your ranks, points and leaderboard places will change. You can remove imported runs afterwards.`)) {
      await act(api.StartImport(chosen.map((b) => b.bench)));
    }
  }
  async function remove() {
    if (confirm(`Remove all ${whole(ui.imported)} imported runs from Cherry? Runs logged any other way stay.`)) {
      if (await act(api.RemoveImported())) read();
    }
  }
</script>

<div style="padding:24px 28px">
  <div class="col" style="max-width:820px;gap:18px">
    <div>
      <h1>Import old runs</h1>
      <div class="muted">Add the runs you played before using Cherry. Nothing is sent until you press Import.</div>
    </div>

    <section class="card">
      <div class="row between"><h2>Found in your stats folder</h2><button class="btn small" disabled={reading || p.running} onclick={read}>Check again</button></div>
      {#if reading && !scan}
        <p class="muted">Reading your stats folder…</p>
      {:else if scan?.error}
        <p class="bad">{scan.error}</p>
      {:else if scan}
        <div class="tiles" style="margin-top:8px">
          <div><div class="big">{whole(scan.total)}</div><div class="label">runs</div></div>
          <div><div class="big">{scan.days}</div><div class="label">days{scan.since ? `, since ${shortDay(scan.since)}` : ''}</div></div>
          <div><div class="big">{whole(scan.total - scan.new)}</div><div class="label">already on Cherry, will be skipped</div></div>
        </div>
        <div style="margin-top:12px">
          {#each scan.benches as b (b.bench)}
            <label class="check line"><input type="checkbox" checked={!off[b.bench]} onchange={(e) => (off[b.bench] = !e.currentTarget.checked)} />
              {b.label} · {whole(b.new)} to import of {whole(b.runs)}</label>
          {/each}
        </div>
      {/if}
    </section>

    <section class="card" style="background:#2a2118;border-color:#6a5226">
      <h2 style="color:#e8bd6a">Before you import</h2>
      <ul style="padding-left:18px">
        <li>Runs are added as <b>Practice</b>, with the date and time you played them.</li>
        <li>Your ranks, points and personal bests <b>will change</b>, here and on the website, including leaderboards.</li>
        <li>Your session count and plan days stay as they are.</li>
        <li>You can remove everything you imported later. Runs you logged any other way are never touched.</li>
        <li>{ui.settings.sendStats ? 'Accuracy and other run stats go with them (you can turn this off in Settings).' : 'Run stats are turned off in Settings, so only scores go.'}</li>
      </ul>
    </section>

    {#if p.running}
      <section class="card" aria-live="polite">
        <div class="row between"><b>Importing {whole(p.done)} of {whole(p.total)}</b><span class="muted">You can keep playing</span></div>
        <div class="bar" style="margin:8px 0"><div style="width:{p.total ? (p.done / p.total) * 100 : 0}%"></div></div>
        {#if p.message}<p class="label">{p.message}</p>{/if}
        <button class="btn" style="margin-top:8px" onclick={() => act(api.StopImport())}>Stop</button>
      </section>
    {:else}
      {#if p.message}<p role="status">{p.message}</p>{/if}
      {#if scan && !scan.supported && !scan.error}<p class="accent">This Cherry server can't import old runs yet.</p>{/if}
      <div class="row wrap">
        <button class="btn primary" style="min-height:44px" disabled={!scan?.supported || !count || reading} onclick={start}>Import {whole(count)} runs</button>
        <button class="btn" style="min-height:44px" disabled={!scan?.preview.length} aria-expanded={preview} onclick={() => (preview = !preview)}>{preview ? 'Hide' : 'Preview'} the list</button>
      </div>
    {/if}

    {#if preview && scan}
      <section class="card" style="padding:0;max-height:360px;overflow-y:auto">
        <table>
          <thead><tr><th scope="col">Played</th><th scope="col">Scenario</th><th scope="col">Score</th><th scope="col">On Cherry</th></tr></thead>
          <tbody>
            {#each scan.preview as r}
              <tr><td>{shortDay(r.when.slice(0, 10))} {clock(Date.parse(r.when))}</td><td>{r.scenario}</td><td>{score(r.score)}</td><td class="label">{r.onCherry ? 'Already there' : 'No'}</td></tr>
            {/each}
          </tbody>
        </table>
        {#if scan.total > scan.preview.length}<p class="label" style="padding:10px 12px">The newest {scan.preview.length} of {whole(scan.total)}.</p>{/if}
      </section>
    {/if}

    <div class="row between wrap" style="border-top:1px solid var(--line);padding-top:14px">
      <span class="label">Imported runs on Cherry: {ui.imported ? whole(ui.imported) : 'none'}</span>
      <button class="btn danger" disabled={!ui.imported || p.running} onclick={remove}>Remove imported runs</button>
    </div>
  </div>
</div>
