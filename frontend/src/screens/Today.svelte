<script lang="ts">
  import { api, type Catalog, type DayInfo, type Doc, type Plan, type Run, type Task } from '../lib/api';
  import { act, app, go, say } from '../lib/state.svelte';
  import { addDays, blockName, kindPickName, longDay, rankColor, rankIdx, rankName, score, shortDay } from '../lib/format';
  import { benchFor } from '../lib/bench';
  import { kindsOf } from '../shared/engine.js';
  import { planSwap } from '../shared/days.js';
  import { preview, type PreviewTask } from '../lib/preview';
  import { withPlayOrder } from '../lib/order';
  import { standings } from '../lib/scores';
  import RunRows from '../components/RunRows.svelte';
  import Modal from '../components/Modal.svelte';
  import ScenarioPicker from '../components/ScenarioPicker.svelte';
  import CustomBuilder from '../components/CustomBuilder.svelte';
  import FocusPicker from '../components/FocusPicker.svelte';

  const ui = $derived(app.ui!);
  const sens = $derived(ui.settings.sens); // the player's own, per scenario; only on this PC
  let info = $state<DayInfo | null>(null);
  let doc = $state<Doc<Plan> | null>(null);
  let draft = $state<PreviewTask[]>([]);
  let catalog = $state<Catalog | null>(null);
  let B = $state<any>(null); // the benchmark as the website's code builds it: its week, its set plans, every scenario
  let swapping = $state<{ to: string; matched: number; kept: number } | null>(null);
  let bests = $state<Record<string, number>>({});
  let week = $state<Record<string, number>>({}); // average of the last seven days
  let records = $state<Record<number, number>>({}); // runs that set a new best, and by how much
  let dayRuns = $state<Run[]>([]);
  let note = $state('');
  let noteDate = '';
  let typing = false;

  let filling = $state(''); // a past day with no session that is being filled in
  let entry = $state<{ key: string; no: number; value: string } | null>(null);
  let editing = $state<{ run: Run; value: string } | null>(null);
  let building = $state(false);
  let focusing = $state(false);
  let practising = $state<string[] | null>(null);
  let saving = $state(false);

  const future = $derived(!!info && info.date > info.today);
  const past = $derived(!!info && info.date < info.today);
  const plan = $derived(withPlayOrder(!future && doc?.body && info && doc.body.date === info.date ? doc.body : null, ui.settings.autoRotate));
  const bench = $derived(catalog ? catalog.benches[catalog.bench] : undefined);
  const rest = $derived(past && !!info && !info.hasRuns && filling !== info.date);
  const locked = $derived(!!plan?.focus.locked);

  let wanted = 0;
  async function load() {
    const mine = ++wanted;
    const [i, c, all] = await Promise.all([
      api.Day(app.day),
      api.Benchmarks(),
      api.Runs({ bench: '', query: '', scenarioId: '', from: '', to: '', offset: 0, limit: 0 }),
    ]);
    const isFuture = i.date > i.today;
    // always by date: "the current plan" can be another day than the one shown, around midnight for one
    const d = isFuture ? null : await api.Plan(i.date);
    const made = await benchFor(c.bench);
    const t = isFuture && made ? await preview(i, c.bench) : [];
    const n = !typing || i.date !== noteDate ? await api.Note(i.date) : null;
    if (mine !== wanted) return; // a newer request is on its way
    info = i;
    catalog = c;
    B = made?.B ?? null;
    doc = d;
    draft = t;
    const stood = standings(all.runs, i.date);
    bests = stood.pb;
    week = stood.week;
    records = stood.records;
    dayRuns = all.runs.filter((r) => r.date === i.date && r.bench === c.bench);
    if (n !== null) { note = n; noteDate = i.date; }
  }
  $effect(() => {
    ui.dataRev; ui.days.today; ui.bench.key; app.day;
    load();
  });

  function show(date: string) {
    if (!info) return;
    entry = null;
    app.day = date === info.today ? '' : date;
  }

  function group<T extends { block: string }>(tasks: T[]) {
    const out: { name: string; tasks: T[] }[] = [];
    for (const t of tasks) {
      let b = out.find((x) => x.name === t.block);
      if (!b) out.push((b = { name: t.block, tasks: [] }));
      b.tasks.push(t);
    }
    return out;
  }
  const blocks = $derived(group(plan?.tasks ?? []));
  // a past day is only "up next" while the runs played now are being sent to it
  const live = $derived(!past || info?.date === ui.days.target);
  const upNext = $derived(live && plan?.next ? plan.tasks.find((t) => t.key === plan.next!.key) : undefined);
  const practiceLogged = $derived(new Set(dayRuns.filter((r) => r.block === 'Practice').map((r) => r.scenario_id)));

  // A scenario with no thresholds (a VDIM practice scenario) has a score, a PB and an average, never a rank.
  function standing(id: string) {
    const sc = B?.scById[id];
    const best = bests[id];
    if (!sc || !bench) return null;
    if (!sc.thresholds.length) return { best, idx: 0, name: '', ranked: false, next: undefined as number | undefined, nextName: '' };
    const idx = best ? rankIdx(sc.thresholds, best) : 0;
    return { best, idx, name: rankName(bench, idx), ranked: true, next: sc.thresholds[idx] as number | undefined, nextName: idx < bench.ranks.length ? bench.ranks[idx] : '' };
  }
  const share = (part: number, whole: number) => `${((part / whole) * 100).toFixed(1)}%`;
  const rankOf = (id: string, value: number) => {
    const sc = B?.scById[id];
    return sc?.thresholds.length && bench ? { idx: rankIdx(sc.thresholds, value), name: rankName(bench, rankIdx(sc.thresholds, value)) } : { idx: 0, name: '' };
  };
  // the session types this day can be: the benchmark's week and Custom on Cherry's splits, a set plan's routines and Test
  const kindList = $derived<string[]>(B && info ? [...new Set<string>(kindsOf(B, info.plan))] : []);
  const setPlan = $derived(!!info && info.plan !== 'cherry');
  const routine = $derived(setPlan && B && info ? B.plans[info.plan]?.byKey?.[info.kind] : undefined);
  const planChoices = $derived<{ key: string; label: string }[]>(B?.planList?.length ? [{ key: 'cherry', label: "Cherry's splits" }, ...B.planList] : []);
  const focusN = $derived(plan?.focus.subs.length ?? 3);

  // Switching the plan of a day keeps every run: each goes to the task it fits, the rest stay as extra.
  async function changePlan(to: string) {
    if (!info || !B || !catalog) return;
    if (!dayRuns.length) return void finishSwap(to);
    const [inputs, all] = await Promise.all([api.PlanInputs(), api.Runs({ bench: catalog.bench, query: '', scenarioId: '', from: '', to: '', offset: 0, limit: 0 })]);
    const env = { B, runs: all.runs, settings: inputs.settings ?? {}, focus: inputs.focus ?? {}, practice: inputs.practice ?? {} };
    const p = planSwap(env, info.date, to);
    if (p.error) return say(p.error);
    swapping = { to, matched: p.matched, kept: p.kept };
  }
  async function finishSwap(to: string) {
    swapping = null;
    if (!info) return;
    const res = await api.SwapPlan(info.date, to);
    if (res.problem) return say(res.problem);
    const n = (k: number) => `${k} ${k === 1 ? 'run' : 'runs'}`;
    say(res.matched || res.kept ? `Plan changed. ${n(res.matched)} ${res.matched === 1 ? 'fills' : 'fill'} in on the new plan, ${n(res.kept)} ${res.kept === 1 ? 'stays' : 'stay'} on the day as extra.` : 'Plan changed.');
  }
  // today's best try at the up-next task, and the biggest new PB among its runs
  const tries = $derived(upNext ? dayRuns.filter((r) => r.scenario_id === upNext.scenario_id) : []);
  const slots = (t: Task) => Array.from({ length: Math.max(t.runs, ...t.logged.map((r) => r.run_no)) }, (_, i) => t.logged.find((r) => r.run_no === i + 1) ?? null);
  function nextFree(t: Task) {
    const used = new Set(t.logged.map((r) => r.run_no));
    let n = 1;
    while (used.has(n)) n++;
    return n;
  }
  const inGrid = (t: Task, no: number) => no <= slots(t).length;

  const focusIn = (node: HTMLInputElement) => node.focus();
  async function saveEntry(t: Task) {
    if (!entry || !info || !catalog || saving) return;
    const value = Number(entry.value.replace(/[, ]/g, ''));
    if (!(value > 0)) return say('Enter a score above 0.');
    saving = true;
    if (await act(api.AddRun({ bench: catalog.bench, date: info.date, scenarioId: t.scenario_id, block: t.block, runNo: entry.no, score: value }))) entry = null;
    saving = false;
  }
  function openRun(id: number) {
    const run = dayRuns.find((r) => r.id === id);
    if (run) editing = { run, value: String(run.score) };
  }
  async function change(call: Promise<string>) {
    saving = true;
    if (await act(call)) editing = null;
    saving = false;
  }
  function remove() {
    if (editing && confirm(`Delete this run (${score(editing.run.score)})? It disappears from the website too.`)) change(api.RemoveRun(editing.run.id));
  }

  function pickKind(kind: string) {
    if (!info) return;
    if (kind === 'Custom') building = true;
    else act(api.SetKind(info.date, kind));
  }
  async function savePractice() {
    if (info && practising && (await act(api.SetPractice(info.date, $state.snapshot(practising))))) practising = null;
  }
  // a VDIM routine has its own playlist; otherwise the benchmark's
  const code = $derived(routine?.code || (setPlan ? '' : bench?.playlistCode) || '');
  async function copy() {
    if (code && (await act(api.Copy(code)))) say("Playlist code copied. Paste it into KovaaK's.");
  }
  async function play(id: string, name: string) {
    if (await act(api.Play(id))) say(`Opening ${name} in KovaaK's…`);
  }
  let starting = $state(false);
  async function startAuto() {
    starting = true;
    await act(api.StartAuto());
    starting = false;
  }
  async function saveNote() {
    typing = false;
    if (noteDate) await act(api.SaveNote(noteDate, note));
  }
  const ago = $derived(info ? Math.round((Date.parse(info.today) - Date.parse(info.date)) / 864e5) : 0);
  const minutes = $derived(plan?.fit.minutes ?? 0);
</script>

<div class="col" style="padding:24px 28px;gap:18px">
  <div class="row between wrap" style="align-items:flex-start">
    <div class="col" style="gap:6px">
      <h1>{info ? longDay(info.date) : ''}</h1>
      {#if info && !rest}
        <div class="row wrap muted">
          <span>Session {info.n}</span>
          <select aria-label="Session type" value={info.kind} disabled={locked}
            title={locked ? "Runs are in, so this day's plan is fixed" : 'Change the type of this session'}
            onchange={(e) => { pickKind(e.currentTarget.value); e.currentTarget.value = info!.kind; }}>
            {#each kindList as k}<option value={k}>{kindPickName(B, k)}{k === info.base ? ' (planned)' : ''}</option>{/each}
          </select>
          <span>
            {past ? `${ago} ${ago === 1 ? 'day' : 'days'} ago` : future ? 'planned' : 'today'}
            {#if plan} · about {Math.round((plan.fit.runs * plan.fit.pace) / 5) * 5} minutes{/if}
            {#if doc?.stale}<span class="accent"> · offline copy</span>{/if}
          </span>
        </div>
        {#if ui.bench.multi && planChoices.length && !future && live}
          <div class="row wrap">
            <span class="label">Plan</span>
            <div class="segmented" role="group" aria-label="Plan">
              {#each planChoices as p (p.key)}
                <button aria-pressed={p.key === info.plan} onclick={() => p.key !== info!.plan && changePlan(p.key)}>{p.label}</button>
              {/each}
            </div>
          </div>
        {/if}
      {/if}
    </div>
    {#if info}
      <div class="col" style="gap:8px;align-items:flex-end">
        <div class="row">
          {#if info.date !== info.today}<button class="btn small" onclick={() => show(info!.today)}>Back to today</button>{/if}
          <button class="btn" aria-label="Previous day" onclick={() => show(addDays(info!.date, -1))}>‹</button>
          <input type="date" aria-label="Go to a day" value={info.date} min="2020-01-01" max={info.last}
            onchange={(e) => { const v = e.currentTarget.value; if (v >= '2020-01-01' && v <= info!.last) show(v); }} />
          <button class="btn" aria-label="Next day" disabled={info.date >= info.last} onclick={() => show(addDays(info!.date, 1))}>›</button>
        </div>
        {#if !rest && info.kind !== 'Custom' && !setPlan && (plan || future)}
          <div class="segmented" role="group" aria-label="Training time">
            {#each [30, 45, 60, 90, 0] as m}
              <button aria-pressed={minutes === m && !future} onclick={() => act(api.SetTime(info!.date, m))}>{m || 'Full'}{m === 60 ? ' min' : ''}</button>
            {/each}
          </div>
        {/if}
      </div>
    {/if}
  </div>

  {#if ui.days.late && !past && !future}
    <div class="card row between wrap">
      <span>{ui.days.late.text}</span>
      <button class="btn primary" onclick={() => act(api.StartNewDay())}>{ui.days.late.button}</button>
    </div>
  {/if}
  {#if info && past && info.date === ui.days.yesterday && !rest}
    <label class="check card" style="padding:8px 16px">
      <input type="checkbox" checked={ui.days.choice === 'yesterday'} onchange={(e) => act(api.SetDay(e.currentTarget.checked ? 'yesterday' : 'auto'))} />
      Send the runs I play now to this day
    </label>
  {:else if ui.days.choice !== 'auto'}
    <div class="card row between" style="padding:10px 16px">
      <span class="accent">New runs are going to {ui.days.choice}.</span>
      <button class="btn small" onclick={() => act(api.SetDay('auto'))}>Back to Auto</button>
    </div>
  {/if}
  {#if ui.days.armed}
    <div class="card row between" style="padding:10px 16px">
      <span>{ui.days.armed}</span>
      <button class="btn small" onclick={() => act(api.DisarmTask())}>Cancel</button>
    </div>
  {/if}

  {#if !info}
    <p class="muted">Loading…</p>
  {:else if rest}
    <div class="card col" style="align-items:flex-start">
      <h2>No session on this day</h2>
      <p class="muted">Played it anyway? Log it here and it becomes a session in its place. The sessions after it keep their types.</p>
      <button class="btn primary" onclick={() => (filling = info!.date)}>Log a session for this day</button>
    </div>
  {:else if future}
    <p class="muted">A draft: the tasks are worked out again from your bests when the day starts. You can set its type now.</p>
    {#if info.kind === 'Custom'}
      <div><button class="btn primary" onclick={() => (building = true)}>{info.custom.length ? 'Edit this session' : 'Build this session'}</button></div>
    {/if}
    {#each group(draft.filter((t) => !t.cut)) as b (b.name)}
      <section class="card" style="padding:6px 16px">
        <div class="row between label" style="padding:10px 0"><span>{blockName(b.name, draft.filter((x) => x.block === 'Weakness').length)}</span><span>{b.tasks.reduce((n, t) => n + t.runs, 0)} runs</span></div>
        {#each b.tasks as t, ti (t.scenario_id)}
          {#if t.stage && b.tasks[ti - 1]?.stage !== t.stage}<div class="label stage">{t.stage}</div>{/if}
          <div class="line row between"><span>{t.scenario}{t.optional ? ' · optional' : ''}{#if !t.ranked} <span class="label">· score only</span>{/if} {#if sens[t.scenario_id]}<span class="sens">Sens {sens[t.scenario_id]}</span>{/if}</span><span class="label">{t.runs} {t.runs === 1 ? 'run' : 'runs'}</span></div>
        {/each}
      </section>
    {/each}
  {:else if !plan}
    <p class="muted">{doc?.error || 'Loading the plan…'}</p>
  {:else}
    <section aria-label="Progress" class="row between wrap" style="gap:24px;padding:20px 22px;border-radius:14px;background:var(--cherry-wash);border:1px solid var(--cherry-line)">
      <div>
        {#if upNext}
          {@const s = standing(upNext.scenario_id)}
          <div style="font-size:12px;color:var(--cherry-ink)">Up next · {blockName(upNext.block, focusN)}{upNext.stage ? ` · ${upNext.stage.name}` : ''} · run {plan.next!.run_no} of {upNext.runs}</div>
          <div class="big">{upNext.scenario}</div>
          {#if sens[upNext.scenario_id]}<div style="margin:4px 0"><span class="sens big-sens">Use sens {sens[upNext.scenario_id]}</span></div>{/if}
          {#if s?.best}
            {@const avg = week[upNext.scenario_id]}
            {@const today = tries.length ? Math.max(...tries.map((r) => r.score)) : 0}
            {@const beaten = Math.max(0, ...tries.map((r) => records[r.id] ?? 0))}
            <div class="muted">PB <b style="color:var(--ink)">{score(s.best)}</b>{#if s.ranked}{' '}(<span style="color:{rankColor(bench, s.idx)}">{s.name}</span>){/if}.
              {#if s.next}{score(s.next - s.best)} more for <span style="color:{rankColor(bench, s.idx + 1)}">{s.nextName}</span>.{/if}
            </div>
            <div class="muted">{avg ? `7-day average ${score(avg)}, ${share(avg, s.best)} of your PB.` : 'No runs on it in the last 7 days.'}</div>
            {#if beaten}
              <div style="margin-top:4px"><span class="newpb">★ New PB today, +{score(beaten)}</span></div>
            {:else if today && today < s.best}
              <div class="muted">Best today {score(today)}: {score(s.best - today)} points to a new PB.</div>
            {:else if today}
              <div class="muted">You matched your PB today. Go past {score(s.best)} for a new one.</div>
            {/if}
          {:else}
            <div class="muted">No score yet on this one.</div>
          {/if}
          <div class="row wrap" style="margin-top:12px">
            <button class="btn primary" onclick={() => play(upNext.scenario_id, upNext.scenario)}>▶ Play</button>
            {#if info.date === ui.days.target}
              {#if ui.auto}
                <button class="btn" onclick={() => act(api.StopAuto())}>■ Stop auto</button>
              {:else}
                <span class="tipped">
                  <button class="btn" aria-describedby="auto-tip" disabled={starting} onclick={startAuto}>▶▶ Play Auto</button>
                  <span class="tip" role="tooltip" id="auto-tip">
                    Opens your next task in KovaaK's. When your score is sent, it opens the one after, until the session is done or you press Stop.
                    {#if ui.settings.mode === 'hotkey'}You send runs with a shortcut, so it moves on after you press it.{/if}
                  </span>
                </span>
              {/if}
            {/if}
          </div>
          {#if ui.auto}
            <div class="label" role="status" style="margin-top:8px">
              Play Auto is on. {ui.auto.loading ? 'Score in, opening the next one...' : `Waiting for your score on ${ui.auto.scenario}.`}
            </div>
          {/if}
        {:else}
          <div class="big">{past ? `${dayRuns.length} ${dayRuns.length === 1 ? 'run' : 'runs'} logged` : plan.total ? 'Plan complete' : 'Nothing planned'}</div>
          <div class="muted">{past ? 'Click a box to add a run you missed, or a score to fix or move it.' : 'Anything else you play is logged as practice.'}</div>
        {/if}
      </div>
      <div style="min-width:260px">
        <div class="row between"><b>{plan.done} of {plan.total} tasks done</b><span class="muted">{dayRuns.length} {dayRuns.length === 1 ? 'run' : 'runs'} logged</span></div>
        <div class="bar" style="margin:6px 0 12px"><div style="width:{plan.total ? (plan.done / plan.total) * 100 : 0}%"></div></div>
        {#if code && !past}<button class="btn" onclick={copy}>{routine ? 'Copy routine playlist code' : 'Copy benchmark playlist code'}</button>{/if}
      </div>
    </section>

    <div class="row wrap" style="align-items:flex-start;gap:18px">
      <div class="col" style="flex:3 1 440px">
        {#if info.kind === 'Custom'}
          <div class="card row between wrap">
            <span>{info.custom.length ? 'Your own session.' : 'Pick the scenarios and how many runs of each.'}</span>
            <button class="btn primary" onclick={() => (building = true)}>{info.custom.length ? 'Edit session' : 'Build it'}</button>
          </div>
        {/if}
        {#if routine}
          <div class="card row between wrap" style="padding:10px 16px">
            <span><b>{routine.name}</b> <span class="muted">· about {routine.minutes} minutes</span></span>
            {#if routine.code}
              <span class="row"><span class="label">Playlist code</span><code class="code">{routine.code}</code><button class="btn small" onclick={copy}>Copy</button></span>
            {/if}
          </div>
        {/if}
        {#each blocks as b (b.name)}
          <section class="card" style="padding:6px 16px">
            <div class="row between label" style="padding:10px 0">
              <span>{blockName(b.name, focusN)}</span>
              <span>{b.tasks.filter((t) => !t.cut).reduce((n, t) => n + Math.min(t.runs, t.logged.length), 0)} of {b.tasks.filter((t) => !t.cut).reduce((n, t) => n + t.runs, 0)} runs</span>
            </div>
            {#each b.tasks as t, ti (t.key)}
              {@const s = standing(t.scenario_id)}
              {#if t.stage && b.tasks[ti - 1]?.stage?.name !== t.stage.name}
                <div class="label stage">{t.stage.name}</div>
              {/if}
              <div class="line row wrap" style="gap:8px;opacity:{t.cut ? 0.55 : 1}">
                <button class="play" title="Play in KovaaK's" aria-label="Play {t.scenario} in KovaaK's" onclick={() => play(t.scenario_id, t.scenario)}>▶</button>
                <span style="flex:1 1 200px">
                  <button class="link" style="font-weight:500" onclick={() => go('scenarios', t.scenario_id)}>{t.scenario}</button><br />
                  <span style="font-size:12px;color:{rankColor(bench, s?.idx ?? 0)}">{s?.name ?? ''}</span>
                  {#if s && !s.ranked}<span class="label">Score only</span>{/if}
                  {#if t.optional && t.block !== 'Kept'}<span class="label"> · optional</span>{/if}
                  {#if t.cut}<span class="label"> · cut to fit your time</span>{/if}
                  {#if sens[t.scenario_id]}<span class="sens">Sens {sens[t.scenario_id]}</span>{/if}
                  <span class="form">
                    {#if s?.best}
                      <span>PB <b>{score(s.best)}</b></span>
                      {#if week[t.scenario_id]}
                        <span>7-day avg <b>{score(week[t.scenario_id])}</b></span>
                        <span title="Your 7-day average as a share of your PB"><b>{share(week[t.scenario_id], s.best)}</b> of PB</span>
                      {:else}
                        <span>no runs in 7 days</span>
                      {/if}
                    {:else}
                      <span>No scores yet</span>
                    {/if}
                  </span>
                </span>
                <span class="runs">
                {#each slots(t) as r, i}
                  {@const next = !past && plan.next?.key === t.key && plan.next.run_no === i + 1}
                  {#if r}
                    {@const reached = rankOf(t.scenario_id, r.score)}
                    {@const best = Math.max(bests[t.scenario_id] ?? 0, r.score)}
                    <button class="chip scored" class:record={records[r.id]} title="Edit, move or delete this run" onclick={() => openRun(r.id)}>
                      <b>{score(r.score)}</b>
                      <small style="color:{rankColor(bench, reached.idx)}">{reached.name}</small>
                      {#if records[r.id]}
                        <small class="newpb">★ New PB +{score(records[r.id])}</small>
                      {:else}
                        <small class="gap">{best > r.score ? `${score(best - r.score)} to PB` : 'your PB'}</small>
                      {/if}
                    </button>
                  {:else if entry?.key === t.key && entry.no === i + 1}
                    <input class="score" inputmode="decimal" aria-label="Score for run {i + 1}" bind:value={entry.value} {@attach focusIn}
                      onkeydown={(e) => { if (e.key === 'Enter') saveEntry(t); if (e.key === 'Escape') entry = null; }} />
                  {:else}
                    <button class="chip empty" class:next aria-label="Type a score for run {i + 1} of {t.scenario}" onclick={() => (entry = { key: t.key, no: i + 1, value: '' })}>{next ? 'next' : i + 1}</button>
                  {/if}
                {/each}
                {#if entry?.key === t.key && !inGrid(t, entry.no)}
                  <input class="score" inputmode="decimal" aria-label="Score for an extra run" bind:value={entry.value} {@attach focusIn}
                    onkeydown={(e) => { if (e.key === 'Enter') saveEntry(t); if (e.key === 'Escape') entry = null; }} />
                {:else if slots(t).length < 30}
                  <button class="chip empty" title="Add an extra run" aria-label="Add an extra run of {t.scenario}"
                    onclick={() => (entry = { key: t.key, no: slots(t).length + 1, value: '' })}>+</button>
                {/if}
                {#if entry?.key === t.key}
                  <button class="btn small primary" disabled={saving} onclick={() => saveEntry(t)}>Save</button>
                  <button class="btn small" onclick={() => (entry = null)}>Cancel</button>
                {:else if !past && !t.done}
                  <button class="btn small" title="Send your next run of this scenario to this task"
                    onclick={() => act(api.ArmTask(t.key, t.scenario, `${blockName(t.block, focusN)} ${nextFree(t)}/${t.runs}`))}>Send here</button>
                {/if}
                </span>
              </div>
            {/each}
          </section>
        {/each}
        <button class="card add" onclick={() => (practising = [...new Set([...info!.practice, ...practiceLogged])])}>
          <b>+ Add practice</b><span class="label">Any scenario on top of the plan. Practice counts towards your bests and ranks.</span>
        </button>
      </div>

      <div class="col" style="flex:2 1 280px">
        {#if !past}
          <section class="card" aria-label="This session">
            <h2>Latest runs</h2>
            {#if ui.waiting.length}
              <div class="row between"><span class="label">Waiting to send ({ui.waiting.length})</span>
                {#if ui.sendAll}<button class="btn small" onclick={() => act(api.SendAll())}>Send all</button>{/if}
              </div>
              <RunRows rows={ui.waiting} />
            {/if}
            {#if ui.session.length}
              <RunRows rows={ui.session.slice(0, 20)} />
            {:else if !ui.waiting.length}
              <p class="label">Runs you play from now on show up here.</p>
            {/if}
          </section>
        {/if}
        {#if plan.focus.subs.length && info.kind !== 'Custom' && !setPlan}
          <section class="card">
            <div class="row between"><h2>{blockName('Weakness', focusN)}</h2>
              {#if !locked}<button class="btn small" onclick={() => (focusing = true)}>Change</button>{/if}
            </div>
            {#each plan.focus.subs as sub}
              <div class="line">{sub.replace('|', ' · ')}<div class="label">{plan.focus.reasons[sub] ?? ''}</div></div>
            {/each}
          </section>
        {/if}
        <section class="card">
          <label for="note" style="display:block;font-weight:600;margin-bottom:8px">Note for {past ? shortDay(info.date) : 'today'}</label>
          <textarea id="note" rows="4" maxlength="4000" bind:value={note} onfocus={() => (typing = true)} onblur={saveNote}
            placeholder="How did it feel? Only you can see this."></textarea>
        </section>
      </div>
    </div>
  {/if}
</div>

{#if swapping}
  {@const n = (k: number) => `${k} ${k === 1 ? 'run' : 'runs'}`}
  <Modal title="Change plan for this session?" close={() => (swapping = null)}>
    <p>{n(swapping.matched)} {swapping.matched === 1 ? 'fills' : 'fill'} in on the new plan. {n(swapping.kept)} {swapping.kept === 1 ? 'stays' : 'stay'} on the day as extra.</p>
    <p class="label">Every run stays. Switching back puts them where they came from.</p>
    <div class="row">
      <button class="btn primary" onclick={() => finishSwap(swapping!.to)}>Change plan</button>
      <button class="btn" onclick={() => (swapping = null)}>Cancel</button>
    </div>
  </Modal>
{/if}
{#if editing && info}
  {@const run = editing.run}
  <Modal title="{run.scenario}, run {run.run_no}" close={() => (editing = null)}>
    <label class="field">Score<input inputmode="decimal" bind:value={editing.value}
      onkeydown={(e) => { if (e.key === 'Enter') change(api.EditRun(run.id, Number(editing!.value.replace(/[, ]/g, '')))); }} /></label>
    <div class="row wrap">
      <button class="btn" disabled={saving} onclick={() => change(api.MoveRun(run.id, addDays(run.date, -1)))}>Move to {shortDay(addDays(run.date, -1))}</button>
      <button class="btn" disabled={saving || addDays(run.date, 1) > info.today} onclick={() => change(api.MoveRun(run.id, addDays(run.date, 1)))}>Move to {shortDay(addDays(run.date, 1))}</button>
    </div>
    <p class="label">A moved run joins the same task on that day if there is one, otherwise Practice.</p>
    <div class="row between">
      <button class="btn danger" disabled={saving} onclick={remove}>Delete</button>
      <span class="row">
        <button class="btn" onclick={() => (editing = null)}>Cancel</button>
        <button class="btn primary" disabled={saving} onclick={() => change(api.EditRun(run.id, Number(editing!.value.replace(/[, ]/g, ''))))}>Save score</button>
      </span>
    </div>
  </Modal>
{/if}
{#if building && info && bench}
  <CustomBuilder {info} {bench} {B} {bests} {locked} close={() => (building = false)} />
{/if}
{#if focusing && plan && bench}
  <FocusPicker {plan} {bench} {B} close={() => (focusing = false)} />
{/if}
{#if practising && bench}
  <Modal title="Add practice" wide close={() => (practising = null)}>
    <p class="muted">Tap the scenarios to list under Practice on this day.</p>
    <ScenarioPicker {bench} {bests} isOn={(id) => practising!.includes(id)} locked={(id) => practiceLogged.has(id)}
      toggle={(id) => (practising = practising!.includes(id) ? practising!.filter((x) => x !== id) : [...practising!, id])} />
    <div class="row between">
      <span class="label">{practising.length} picked</span>
      <span class="row">
        <button class="btn" onclick={() => (practising = null)}>Cancel</button>
        <button class="btn primary" onclick={savePractice}>Save practice</button>
      </span>
    </div>
  </Modal>
{/if}

<style>
  .sens { display: inline-block; margin-left: 6px; padding: 0 8px; border-radius: 999px; background: #2a2118; border: 1px solid #6a5226; color: #e8bd6a; font-size: 12px; }
  .big-sens { margin-left: 0; padding: 3px 12px; font-size: 14px; font-weight: 600; }
  .play { flex: none; width: 30px; height: 30px; padding: 0 0 0 2px; border-radius: 50%; background: var(--raise); border: 1px solid var(--line-2); color: var(--cherry-ink); font-size: 11px; }
  .play:hover { background: var(--cherry-wash); border-color: var(--cherry-ink); }
  .tipped { position: relative; display: inline-flex; }
  .tip { position: absolute; left: 0; top: calc(100% + 8px); z-index: 20; width: 270px; padding: 10px 12px; border-radius: 10px; background: var(--raise); border: 1px solid var(--line-2); color: var(--ink); font-size: 12px; line-height: 1.5; box-shadow: 0 8px 24px rgba(0, 0, 0, .45); visibility: hidden; opacity: 0; pointer-events: none; }
  .tipped:hover .tip, .tipped:focus-within .tip { visibility: visible; opacity: 1; transition: opacity .12s; }
  .stage { padding: 12px 0 2px; color: var(--ink-2); font-weight: 600; }
  .code { padding: 2px 8px; border-radius: 6px; background: var(--bg-2); border: 1px solid var(--line); user-select: all; }
  .form { display: flex; flex-wrap: wrap; gap: 2px 12px; font-size: 12px; color: var(--ink-3); }
  .form b { color: var(--ink-2); font-weight: 600; }
  .runs { display: flex; flex-wrap: wrap; justify-content: flex-end; align-items: center; gap: 8px; margin-left: auto; }
  .chip.scored { display: flex; flex-direction: column; align-items: center; min-width: 84px; line-height: 1.35; }
  .chip.scored small { font-size: 11px; }
  .chip.scored .gap { color: var(--ink-3); }
  .chip.record { border-color: #f2c14e; background: #2d2410; box-shadow: 0 0 0 1px #f2c14e inset; }
  .chip { padding: 3px 10px; border-radius: 8px; background: var(--raise); border: 1px solid transparent; color: var(--ink); }
  .chip:hover { border-color: var(--line-2); }
  .chip.empty { background: transparent; border: 1px dashed var(--line-2); color: var(--ink-3); }
  .chip.next { border-color: var(--cherry-ink); color: var(--cherry-ink); }
  input.score { width: 90px; min-height: 28px; padding: 2px 8px; }
  .add { display: flex; flex-direction: column; align-items: flex-start; gap: 2px; color: var(--ink); text-align: left; border-style: dashed; }
</style>
