<script lang="ts">
  import { onMount } from 'svelte';
  import { api, type Scan } from '../lib/api';
  import { act, app } from '../lib/state.svelte';
  import { clock, score, shortDay, whole } from '../lib/format';
  import Icon from '../components/Icon.svelte';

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
  const onCherry = $derived((scan?.preview ?? []).filter((r) => r.onCherry).length);
  const unsupported = $derived(!!scan && !scan.supported && !scan.error);
  const step = $derived(p.running || (scan && !scan.error && !reading && scan.total > 0 && count === 0) ? 2 : scan && !scan.error && !reading && scan.total > 0 ? 1 : 0);
  const pct = $derived(p.total ? Math.round((p.done / p.total) * 100) : 0);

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

<div class="screen">
  <header class="page-head">
    <div>
      <span class="eyebrow"><i></i>Manage · Import old runs</span>
      <h1>Import old runs</h1>
      <p class="sub">Add the runs you played before using Cherry. Nothing is sent until you press Import, and you can remove imported runs again later.</p>
    </div>
    <div class="head-actions">
      {#if scan?.error}
        <span class="chip bad"><i class="dot bad"></i>Stats folder problem</span>
      {:else if unsupported}
        <span class="chip warn"><i class="dot warn"></i>Not supported by this server</span>
      {:else if scan}
        <span class="chip good"><i class="dot good"></i>Stats folder found</span>
      {:else}
        <span class="chip"><i class="dot"></i>Reading the stats folder…</span>
      {/if}
    </div>
  </header>

  <div class="stepper-flow" aria-label="Import steps">
    <span class="step" class:done={step > 0}><span class="n">{#if step > 0}<Icon name="check" cls="sm" />{:else}1{/if}</span>Scan</span>
    <i class="step-line"></i>
    <span class="step" class:on={step === 1} class:done={step > 1}><span class="n">{#if step > 1}<Icon name="check" cls="sm" />{:else}2{/if}</span>Review what will change</span>
    <i class="step-line"></i>
    <span class="step" class:on={step === 2}><span class="n">3</span>Import</span>
  </div>

  <div class="import-grid">
    <div class="state-col">
      <section class="card">
        <div class="card-head">
          <div><h2>Found in your stats folder</h2><p>KovaaK's stats read on this PC · nothing has been sent yet</p></div>
          <button class="btn sm soft" disabled={reading || p.running} onclick={read}><Icon name="refresh" cls="sm" />Check again</button>
        </div>
        {#if reading && !scan}
          <p class="muted">Reading your stats folder…</p>
        {:else if scan?.error}
          <p class="note-box bad">{scan.error}</p>
        {:else if scan}
          {#if scan.total}
            <div class="scan-stats" style="margin-top:0">
              <div class="scan-stat"><b>{whole(scan.total)}</b><small>runs in the stats folder</small></div>
              <div class="scan-stat"><b>{scan.days}</b><small>days{scan.since ? `, since ${shortDay(scan.since)}` : ''}</small></div>
              <div class="scan-stat"><b class="dim">{whole(scan.total - scan.new)}</b><small>already on Cherry, will be skipped</small></div>
            </div>
          {/if}
          {#if scan.benches.length}
            <div>
              {#each scan.benches as b (b.bench)}
                <label class="bench-check" style:opacity={b.new ? 1 : 0.6}>
                  <input type="checkbox" checked={!off[b.bench]} disabled={!b.new || p.running} onchange={(e) => (off[b.bench] = !e.currentTarget.checked)} />
                  <span class="bc-main"><b>{b.label}</b><small>{whole(b.runs)} runs</small></span>
                  <span class="bc-count">{#if b.new}{whole(b.new)} to import of {whole(b.runs)}{:else}{whole(b.runs)} already there · all skipped{/if}</span>
                </label>
              {/each}
            </div>
          {:else}
            <p class="label">No runs in your stats folder are for a benchmark Cherry knows.</p>
          {/if}
        {/if}
      </section>

      <section class="note-box warn">
        <h3 style="color:#f7dda7;font:600 13px/1.2 var(--ui);letter-spacing:0;margin-bottom:8px">Before you import</h3>
        <ul class="warn-list">
          <li>Runs are added as <b>Practice</b>, with the date and time you played them.</li>
          <li>Your ranks, points and personal bests <b>will change</b>, here and on the website, including leaderboards.</li>
          <li>Your session count and plan days stay as they are.</li>
          <li>You can remove everything you imported later. Runs you logged any other way are never touched.</li>
          <li>{#if ui.settings.sendStats}Accuracy and other run stats go with them, because <b>Send run stats</b> is on in Settings.{:else}Run stats are turned off in Settings, so only scores go.{/if}</li>
        </ul>
      </section>

      {#if p.running}
        <section class="import-progress" aria-live="polite">
          <div class="ip-top"><b>Importing {whole(p.done)} of {whole(p.total)}</b><small>You can keep playing</small></div>
          <div class="bar cherry" style="height:7px"><i style="width:{pct}%"></i></div>
          <div class="state-row" style="justify-content:space-between;margin-top:9px">
            <span class="tiny dim">{p.message || `Adding runs · ${pct}%`}</span>
            <button class="btn xs" onclick={() => act(api.StopImport())}>Stop</button>
          </div>
          <p class="tiny dim" style="margin-top:9px">Stopping keeps the runs already imported. Press Import again later to add the rest; runs Cherry already has are skipped.</p>
        </section>
      {:else}
        {#if p.message}<div class="note-box good" role="status" style="display:flex;gap:8px;align-items:flex-start"><Icon name="check" cls="sm" /><span>{p.message}</span></div>{/if}
        {#if unsupported}<p class="note-box warn">This Cherry server can't import old runs yet.</p>{/if}
        <div class="import-actions" style="margin-top:0">
          <button class="btn primary lg" disabled={!scan?.supported || !count || reading} onclick={start}>Import {whole(count)} {count === 1 ? 'run' : 'runs'}</button>
          <button class="btn lg" disabled={!scan?.preview.length} aria-expanded={preview} onclick={() => (preview = !preview)}>{preview ? 'Hide' : 'Preview'} the list</button>
          {#if scan && scan.benches.length && !scan.error}
            <span class="tiny dim" style="margin-left:4px">You picked {chosen.length} {chosen.length === 1 ? 'benchmark' : 'benchmarks'} · {whole(scan.total - scan.new)} {scan.total - scan.new === 1 ? 'run is' : 'runs are'} already on Cherry and skipped.</span>
          {/if}
        </div>
      {/if}
    </div>

    <div class="state-col">
      {#if preview && scan}
        <section class="card flush">
          <div class="card-head" style="padding:14px 14px 0;margin-bottom:9px">
            <div><h2>Preview the list</h2><p>The newest {scan.preview.length} of {whole(scan.total)} runs found</p></div>
            {#if onCherry}<span class="chip">{onCherry} of {scan.preview.length} already there</span>{/if}
          </div>
          <div class="preview-scroll table-wrap">
            <table class="data">
              <thead><tr><th>Played</th><th>Scenario</th><th class="r">Score</th><th class="r">On Cherry</th></tr></thead>
              <tbody>
                {#each scan.preview as r}
                  <tr>
                    <td class="nowrap dim">{shortDay(r.when.slice(0, 10))} {clock(Date.parse(r.when))}</td>
                    <td><span class="scenario" style="font-weight:400">{r.scenario}</span></td>
                    <td class="r"><b>{score(r.score)}</b></td>
                    <td class="r" class:good={r.onCherry} class:dim={!r.onCherry}>{r.onCherry ? 'Already there' : 'No'}</td>
                  </tr>
                {/each}
              </tbody>
            </table>
          </div>
          <div class="table-foot"><span>Newest {scan.preview.length} of {whole(scan.total)} runs.</span><span>Old runs are added as Practice.</span></div>
        </section>
      {:else}
        <section class="card tight">
          <h3 style="font:600 13px/1.2 var(--ui);letter-spacing:0;margin-bottom:7px">Good to know</h3>
          <ul class="warn-list">
            <li style="color:var(--ink-2)"><b style="color:var(--ink)">Nothing is sent yet.</b> Cherry Desktop reads the stats files on this PC and shows you what it found. You decide what to import.</li>
            <li style="color:var(--ink-2)"><b style="color:var(--ink)">Already there?</b> Runs Cherry already has on your account are skipped, so pressing Import again never doubles a run.</li>
            <li style="color:var(--ink-2)"><b style="color:var(--ink)">Played before Cherry?</b> Open the preview to check the newest runs before you import the rest.</li>
          </ul>
        </section>
      {/if}
    </div>
  </div>

  <section class="card" style="margin-top:16px">
    <div class="card-head">
      <div><h2>After the import</h2><p>Imported runs can always be removed again</p></div>
    </div>
    <div class="imported-bar">
      <span>Imported runs on Cherry <b>{ui.imported ? whole(ui.imported) : 'none'}</b></span>
      <button class="btn sm danger" disabled={!ui.imported || p.running} onclick={remove}><Icon name="trash" cls="sm" />Remove imported runs</button>
    </div>
    <p class="tiny dim" style="margin-top:9px">Removing imported runs only removes runs added by this screen. Runs you logged any other way, played in Cherry app or added by hand stay. Your ranks, points and personal bests go back to what they were without them.</p>
  </section>
</div>

<style>
  .bench-check { cursor: pointer; }
  .bench-check input:disabled { cursor: default; }
  .import-progress { padding: 12px 13px; border: 1px solid var(--line); border-radius: 11px; background: #181318; }
  .note-box.good :global(.ic) { flex: none; }
  .warn-list li::before { background: var(--accent); }
</style>
