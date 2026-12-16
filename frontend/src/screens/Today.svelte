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
  import Icon from '../components/Icon.svelte';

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
  let typing = $state(false);
  let saved = $state(false);

  let filling = $state(''); // a past day with no session that is being filled in
  let entry = $state<{ key: string; no: number; value: string } | null>(null);
  let editing = $state<{ run: Run; value: string } | null>(null);
  let building = $state(false);
  let focusing = $state(false);
  let practising = $state<string[] | null>(null);
  let saving = $state(false);
  let expanded = $state<Record<string, boolean>>({});
  let tab = $state<'session' | 'focus' | 'note'>('session');
  let peek = $state(''); // a task key the player clicked to preview in the Up next card
  let peekDate = $state(''); // the day that preview belongs to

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
    allRuns = all.runs;
    dayRuns = all.runs.filter((r) => r.date === i.date && r.bench === c.bench);
    if (n !== null) { note = n; noteDate = i.date; saved = false; }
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
  const currentBlock = $derived(blocks.find((b) => plan?.next && b.tasks.some((t) => t.key === plan!.next!.key))?.name ?? '');
  const blockSub: Record<string, string> = {
    'Warm-up': 'Easy, recent scenarios', Weakness: 'Your weakest subcategories', Main: 'This session’s focus',
    Anchor: 'One strong scenario, so it does not slip', Extra: 'If you have time left', Stale: 'Not played in a few sessions',
    Routine: 'One routine at a time', Kept: 'Runs from your other plan', Practice: 'On top of the plan', Custom: 'Scenarios you picked',
  };
  const blockColor: Record<string, string> = {
    'Warm-up': '#8d8186', Weakness: 'var(--cherry)', Main: 'var(--tracking)', Anchor: 'var(--accent)',
    Extra: '#5d5359', Stale: '#7d93ab', Routine: 'var(--lavender)', Kept: 'var(--cerulean)', Practice: 'var(--tracking)', Custom: 'var(--cherry-ink)',
  };
  const blockInfo = (name: string) => blockName(name, focusN);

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
  // the task the Up next card shows: the one clicked in the plan, or the next one due
  const peekTask = $derived(peek && peekDate === info?.date ? (plan?.tasks.find((t) => t.key === peek) ?? null) : null);
  const cardTask = $derived(peekTask ?? upNext ?? null);
  const previewing = $derived(!!peekTask && peekTask.key !== upNext?.key);
  // today's best try at the task on the card, and the biggest new PB among its runs
  const tries = $derived(cardTask ? dayRuns.filter((r) => r.scenario_id === cardTask.scenario_id) : []);
  // all runs of the card's scenario, newest last, for the last-5 average and mini chart
  let allRuns = $state<Run[]>([]);
  const cardRunsAll = (id: string) => allRuns.filter((r) => r.scenario_id === id).sort((a, b) => a.date.localeCompare(b.date) || (a.played_at ?? a.ts) - (b.played_at ?? b.ts) || a.id - b.id);
  const lastFive = (id: string) => { const xs = cardRunsAll(id).slice(-5).map((r) => r.score); return xs.length ? xs.reduce((n, v) => n + v, 0) / xs.length : 0; };
  const beforeBest = (id: string) => { let m = 0; for (const r of allRuns) if (r.scenario_id === id && r.date < (info?.date ?? '')) m = Math.max(m, r.score); return m; };
  const cardSpark = (id: string) => cardRunsAll(id).slice(-16).map((r) => r.score);
  const sparkPath = (ys: number[]) => {
    const lo = Math.min(...ys), hi = Math.max(...ys);
    const range = hi - lo || 1;
    return ys.map((y, i) => `${i ? 'L' : 'M'}${((i / (ys.length - 1)) * 300).toFixed(1)} ${(40 - ((y - lo) / range) * 34).toFixed(1)}`).join('');
  };
  const cardThresholds = $derived<number[]>(B?.scById[cardTask?.scenario_id ?? '']?.thresholds ?? []);
  // the card's own run slot: the next free one for a task being previewed, else the planned one
  const cardRunNo = $derived.by(() => {
    if (!cardTask) return 0;
    if (previewing) return nextFree(cardTask);
    return plan?.next?.key === cardTask.key ? plan.next.run_no : nextFree(cardTask);
  });
  function selectTask(t: Task) {
    if (!info) return;
    if (peek === t.key && peekDate === info.date) peek = '';
    else { peek = t.key; peekDate = info.date; }
  }
  // "Skip for now" on the site: jump the preview to the next run still due on the plan.
  function skipNext() {
    if (!plan || !info) return;
    const order = plan.order ?? [];
    const cur = plan.next;
    const i = cur ? order.findIndex((o) => o.key === cur.key && o.run_no === cur.run_no) : -1;
    const after = order.slice(i + 1).find((o) => {
      const t = plan.tasks.find((x) => x.key === o.key);
      return t && !t.optional && !t.cut && !t.logged.some((r) => r.run_no === o.run_no);
    });
    const first = order.find((o) => {
      const t = plan.tasks.find((x) => x.key === o.key);
      return t && !t.optional && !t.cut && !t.logged.some((r) => r.run_no === o.run_no);
    });
    const nx = after ?? first;
    if (!nx) { say('This is the last run left.'); return; }
    if (cur && nx.key === cur.key && nx.run_no === cur.run_no) { peek = ''; return; }
    peek = nx.key; peekDate = info.date;
  }
  const slots = (t: Task) => Array.from({ length: Math.max(t.runs, ...t.logged.map((r) => r.run_no)) }, (_, i) => t.logged.find((r) => r.run_no === i + 1) ?? null);
  function nextFree(t: Task) {
    const used = new Set(t.logged.map((r) => r.run_no));
    let n = 1;
    while (used.has(n)) n++;
    return n;
  }
  // Collapse a long tail of empty boxes, but never hide a logged run.
  function shownSlots(t: Task) {
    const all = slots(t);
    if (expanded[t.key] || all.length <= 5) return all.map((_, i) => i);
    const last = all.reduce((m, r, i) => (r ? i : m), -1);
    const cut = Math.max(4, last + 1);
    return all.map((_, i) => i).filter((i) => i < cut);
  }
  const hiddenFrom = (t: Task) => (expanded[t.key] ? 0 : shownSlots(t).length < slots(t).length ? shownSlots(t).length + 1 : 0);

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
    if (noteDate) saved = await act(api.SaveNote(noteDate, note));
  }
  const addPrompt = (text: string) => { note = note ? `${note}\n${text}` : text; typing = true; saved = false; };
  const ago = $derived(info ? Math.round((Date.parse(info.today) - Date.parse(info.date)) / 864e5) : 0);
  const minutes = $derived(plan?.fit.minutes ?? 0);
  const left = $derived(plan ? Math.max(0, Math.round((plan.fit.runs * plan.fit.pace) / 5) * 5) : 0);
  const upNextSens = $derived(upNext ? sens[upNext.scenario_id] : undefined);
  const cardSens = $derived(cardTask ? sens[cardTask.scenario_id] : undefined);
  const stateTone = $derived(ui.status.tone);
</script>

<div class="screen">
  <header class="page-head">
    <div>
      <span class="eyebrow"><i></i>Train · Today</span>
      <h1>{info ? longDay(info.date) : 'Today'}</h1>
      {#if info && !rest}
        <p class="sub">
          {past ? `${ago} ${ago === 1 ? 'day' : 'days'} ago` : future ? 'A draft of the day ahead' : 'Today'} · session {info.n}
          {#if plan} · {minutes ? `${minutes} of ${left} minutes` : `about ${left} minutes`}{/if}
          {#if doc?.stale}<span class="accent"> · offline copy</span>{/if}
        </p>
      {/if}
    </div>
    <div class="head-actions">
      <span class="chip" class:good={stateTone !== 'bad' && stateTone !== 'quiet'} class:bad={stateTone === 'bad'} class:warn={stateTone === 'quiet'}>
        <i class="dot {stateTone === 'quiet' ? 'warn' : stateTone}"></i>{ui.status.text}
      </span>
      <a class="btn sm ghost" href="#site" onclick={(e) => { e.preventDefault(); act(api.OpenSite('/tracker')); }}>Open website <Icon name="external" cls="sm" /></a>
    </div>
  </header>

  {#if !info}
    <p class="muted">Loading…</p>
  {:else if rest}
    <div class="card col" style="align-items:flex-start">
      <h2>No session on this day</h2>
      <p class="muted">Played it anyway? Log it here and it becomes a session in its place. The sessions after it keep their types.</p>
      <button class="btn primary" onclick={() => (filling = info!.date)}>Log a session for this day</button>
    </div>
  {:else}
    <div class="today-top">
      <div class="session-bar">
        <div class="date-nav">
          <button class="icon-btn sm" aria-label="Previous day" onclick={() => show(addDays(info!.date, -1))}><Icon name="left" cls="sm" /></button>
          <div class="date-label">
            <b>{shortDay(info.date)} {info.date.slice(0, 4)}</b>
            <small>{future ? 'Planned' : past ? `${ago} ${ago === 1 ? 'day' : 'days'} ago` : 'Today'} · session {info.n}</small>
          </div>
          <button class="icon-btn sm" aria-label="Next day" disabled={info.date >= info.last} onclick={() => show(addDays(info!.date, 1))}><Icon name="right" cls="sm" /></button>
          {#if info.date !== info.today}<button class="btn xs ghost keep" onclick={() => show(info!.today)}>Today</button>{/if}
        </div>
        <span class="vr"></span>
        <div class="session-id">
          {#if info.kind === 'Custom' || !kindList.length}
            <button class="type-btn" onclick={() => (building = true)}>{kindPickName(B, info!.kind)} <Icon name="chev" /></button>
          {:else}
            <select class="type-btn" aria-label="Session type" value={info.kind} disabled={locked}
              title={locked ? "Runs are in, so this day's plan is fixed" : 'Change the type of this session'}
              onchange={(e) => { pickKind(e.currentTarget.value); e.currentTarget.value = info!.kind; }}>
              {#each kindList as k}<option value={k}>{kindPickName(B, k)}{k === info.base ? ' (planned)' : ''}</option>{/each}
            </select>
          {/if}
          <span>{future ? 'Planned' : past ? `${ago} ${ago === 1 ? 'day' : 'days'} ago` : 'Today'}{plan ? ` · about ${left} minutes` : ''}</span>
          <input class="date-pick" type="date" aria-label="Go to a day" value={info.date} min="2020-01-01" max={info.last}
            onchange={(e) => { const v = e.currentTarget.value; if (v >= '2020-01-01' && v <= info!.last) show(v); }} />
        </div>
        <div class="bar-progress">
          <div class="bar-meta">
            <span><b>{plan ? `${plan.done} of ${plan.total}` : '0 of 0'}</b> tasks done</span>
            <span><b>{dayRuns.length}</b> {dayRuns.length === 1 ? 'run' : 'runs'} logged</span>
          </div>
          <div class="bar"><i style="--w:{plan && plan.total ? (plan.done / plan.total) * 100 : 0}%"></i></div>
        </div>
      </div>

      {#if !rest}
        <div class="subbar">
          <div class="time-set">
            {#if info.kind !== 'Custom' && !setPlan && (plan || future)}
              <span class="k">Time today</span>
              <div class="seg" role="group" aria-label="Training time">
                {#each [30, 45, 60, 90, 0] as m}
                  <button class:on={minutes === m && !future} aria-pressed={minutes === m && !future} onclick={() => act(api.SetTime(info!.date, m))}>{m || 'Full'}{m === 60 ? ' min' : ''}</button>
                {/each}
              </div>
              <span class="time-note">{minutes ? `Cut from about ${left} minutes at your pace.` : 'The whole session, however long it takes.'}</span>
            {:else if info.kind === 'Custom'}
              <button class="btn sm" onclick={() => (building = true)}>{info.custom.length ? 'Edit your session' : 'Build your session'}</button>
            {/if}
            {#if ui.bench.multi && planChoices.length && !future && live}
              <span class="prep-item">Plan
                <select aria-label="Plan" value={info.plan} onchange={(e) => { const v = e.currentTarget.value; e.currentTarget.value = info!.plan; if (v !== info!.plan) changePlan(v); }}>
                  {#each planChoices as p (p.key)}<option value={p.key}>{p.label}</option>{/each}
                </select>
              </span>
            {/if}
          </div>
          <div class="prep-bar">
            {#if code}
              <span class="prep-item">Playlist <span class="code">{code}<button class="icon-copy" aria-label="Copy playlist code" title="Copy the playlist code" onclick={copy}><Icon name="copy" cls="sm" /></button></span></span>
            {/if}
            {#if routine}<span class="prep-item"><b>{routine.name}</b> · about {routine.minutes} min</span>{/if}
            <span class="prep-item">Sensitivity <b>{upNextSens ? `${upNextSens} cm/360` : 'not set'}</b>
              <a class="link-quiet" href="#settings" onclick={(e) => { e.preventDefault(); go('settings'); }}>Change</a></span>
          </div>
        </div>
      {/if}
    </div>

    {#if ui.days.late && !past && !future}
      <div class="banner cherry" style="margin-bottom:14px">
        <span>{ui.days.late.text}</span>
        <button class="btn sm primary" onclick={() => act(api.StartNewDay())}>{ui.days.late.button}</button>
      </div>
    {/if}
    {#if past && info.date === ui.days.yesterday && !rest}
      <label class="check banner" style="margin-bottom:14px;cursor:pointer">
        <input type="checkbox" checked={ui.days.choice === 'yesterday'} onchange={(e) => act(api.SetDay(e.currentTarget.checked ? 'yesterday' : 'auto'))} />
        <span>Send the runs I play now to this day</span>
      </label>
    {:else if ui.days.choice !== 'auto'}
      <div class="banner warn" style="margin-bottom:14px">
        <span>New runs are going to {ui.days.choice}.</span>
        <button class="btn sm" onclick={() => act(api.SetDay('auto'))}>Back to Auto</button>
      </div>
    {/if}
    {#if ui.days.armed}
      <div class="banner cherry" style="margin-bottom:14px">
        <span>{ui.days.armed}</span>
        <button class="btn sm" onclick={() => act(api.DisarmTask())}>Cancel</button>
      </div>
    {/if}

    {#if future}
      <p class="note-box" style="margin-bottom:14px">A draft: the tasks are worked out again from your bests when the day starts. You can set its type now.</p>
      <div class="plan-col">
        {#each group(draft.filter((t) => !t.cut)) as b (b.name)}
          <section class="block">
            <div class="block-head" style="--bc:{blockColor[b.name] ?? 'var(--ink-3)'}">
              <span class="bh-mark"></span><h3>{blockInfo(b.name)}</h3>
              <span class="bh-right"><b>{b.tasks.reduce((n, t) => n + t.runs, 0)}</b> runs · {b.tasks.length} scenarios</span>
            </div>
            {#each b.tasks as t, ti (t.scenario_id)}
              {#if t.stage && b.tasks[ti - 1]?.stage !== t.stage}<div class="stage">{t.stage}</div>{/if}
              <div class="task">
                <span class="run empty" style="width:26px;min-width:26px;min-height:26px">·</span>
                <div class="task-info">
                  <div class="task-name">{t.scenario}{#if !t.ranked}<span class="chip plan">Score only</span>{/if}{#if t.optional}<span class="chip plan">Optional</span>{/if}
                    {#if sens[t.scenario_id]}<span class="sens-pill">Sens {sens[t.scenario_id]}</span>{/if}</div>
                  <div class="task-meta"><span>Planned draft</span></div>
                </div>
                <div class="runs"><span class="run next">{t.runs} {t.runs === 1 ? 'run' : 'runs'}</span></div>
              </div>
            {/each}
          </section>
        {/each}
        {#if info.kind === 'Custom'}
          <button class="add-practice" onclick={() => (building = true)}><span class="plus">+</span> {info.custom.length ? 'Edit this session' : 'Build this session'}</button>
        {/if}
      </div>
    {:else if !plan}
      <p class="muted">{doc?.error || 'Loading the plan…'}</p>
    {:else}
      <div class="today-grid">
        <div class="plan-col">
          {#each blocks as b (b.name)}
            {@const shown = b.tasks.filter((t) => !t.cut)}
            {@const runs = shown.reduce((n, t) => n + t.runs, 0)}
            {@const logged = shown.reduce((n, t) => n + Math.min(t.runs, t.logged.length), 0)}
            <section class="block" class:current={b.name === currentBlock} class:optional-block={b.name === 'Extra' || b.name === 'Stale'}>
              <div class="block-head" style="--bc:{blockColor[b.name] ?? 'var(--ink-3)'}">
                <span class="bh-mark"></span>
                <h3>{blockInfo(b.name)}{#if b.name === 'Extra' || b.name === 'Stale'}<span class="dim" style="font-weight:400"> · optional</span>{/if}</h3>
                {#if blockSub[b.name]}<span class="bh-sub">{blockSub[b.name]}</span>{/if}
                <span class="bh-right"><b>{logged} of {runs}</b> runs · {shown.length} {shown.length === 1 ? 'scenario' : 'scenarios'}</span>
              </div>

              {#each b.tasks as t, ti (t.key)}
                {@const s = standing(t.scenario_id)}
                {@const isNext = !past && plan.next?.key === t.key}
                {@const done = t.done || t.logged.length >= t.runs}
                {#if t.stage && b.tasks[ti - 1]?.stage?.name !== t.stage.name}
                  <div class="stage">{t.stage.name}</div>
                {/if}
                <div class="task" class:done class:current={isNext} class:peek={previewing && cardTask?.key === t.key} style:opacity={t.cut ? 0.55 : 1}
                  role="group" aria-label={t.scenario} title="Click the row to preview it in Up next">
                  <button class="play-btn" title="Play in KovaaK's" aria-label="Play {t.scenario} in KovaaK's" onclick={() => play(t.scenario_id, t.scenario)}><Icon name="play" cls="sm" /></button>
                  <div class="task-info" role="button" tabindex="0" aria-pressed={peek === t.key && peekDate === info.date}
                    onclick={() => selectTask(t)}
                    onkeydown={(e) => { if (e.key === 'Enter' || e.key === ' ') { e.preventDefault(); selectTask(t); } }}>
                    <div class="task-name">
                      <button class="link" title="Open {t.scenario} on the Scenarios screen" onclick={(e) => { e.stopPropagation(); go('scenarios', t.scenario_id); }}>{t.scenario}</button>
                      {#if s?.ranked && s.idx > 0}<span class="rk" style="--rc:{rankColor(bench, s.idx)}"><i></i>{s.name}</span>{:else if s && !s.ranked}<span class="chip plan">Score only</span>{/if}
                      {#if sens[t.scenario_id]}<span class="sens-pill">Sens {sens[t.scenario_id]}</span>{/if}
                      {#if t.optional && t.block !== 'Extra' && t.block !== 'Stale'}<span class="chip plan">Optional</span>{/if}
                    </div>
                    <div class="task-meta">
                      {#if s?.best}
                        <span>PB <b>{score(s.best)}</b></span><span class="sep">·</span>
                        {#if week[t.scenario_id]}
                          <span>7-day avg <b>{score(week[t.scenario_id])}</b></span><span class="sep">·</span>
                          <span class="form-pct">{share(week[t.scenario_id], s.best)} of PB</span>
                        {:else}
                          <span>no runs in 7 days</span>
                        {/if}
                      {:else}
                        <span>No scores yet</span>
                      {/if}
                      {#if t.cut}<span class="sep">·</span><span>cut to fit your time</span>{/if}
                      {#if t.stage}<span class="sep">·</span><span>{t.stage.name}</span>{/if}
                      {#if done && !isNext}<span class="sep">·</span><span class="done-flag">done</span>{/if}
                    </div>
                  </div>
                  <div class="runs">
                    {#each shownSlots(t) as i}
                      {@const r = slots(t)[i]}
                      {@const no = i + 1}
                      {@const next = isNext && plan.next!.run_no === no}
                      {#if r}
                        {@const reached = rankOf(t.scenario_id, r.score)}
                        {@const best = Math.max(bests[t.scenario_id] ?? 0, r.score)}
                        <button class="run" class:record={!!records[r.id]} title="Edit, move or delete this run" onclick={() => openRun(r.id)}>
                          <b>{score(r.score)}</b>
                          {#if reached.name}<small class="r" style="color:{rankColor(bench, reached.idx)}">{reached.name}</small>{/if}
                          {#if records[r.id]}
                            <small class="pb">★ New PB +{score(records[r.id])}</small>
                          {:else}
                            <small>{best > r.score ? `${score(best - r.score)} to PB` : 'your PB'}</small>
                          {/if}
                        </button>
                      {:else if entry?.key === t.key && entry.no === no}
                        <input class="score" inputmode="decimal" aria-label="Score for run {no}" bind:value={entry.value} {@attach focusIn}
                          onkeydown={(e) => { if (e.key === 'Enter') saveEntry(t); if (e.key === 'Escape') entry = null; }} />
                      {:else}
                        <button class="run empty" class:next aria-label="Type a score for run {no} of {t.scenario}" onclick={() => (entry = { key: t.key, no, value: '' })}>{next ? 'next' : no}</button>
                      {/if}
                    {/each}
                    {#if hiddenFrom(t)}
                      <button class="run more" title="Show the rest of the runs" onclick={() => (expanded[t.key] = true)}>{hiddenFrom(t)}–{slots(t).length}</button>
                    {/if}
                    {#if entry?.key === t.key && !shownSlots(t).includes(entry.no - 1)}
                      <input class="score" inputmode="decimal" aria-label="Score for an extra run" bind:value={entry.value} {@attach focusIn}
                        onkeydown={(e) => { if (e.key === 'Enter') saveEntry(t); if (e.key === 'Escape') entry = null; }} />
                      <button class="btn xs primary" disabled={saving} onclick={() => saveEntry(t)}>Save</button>
                    {:else if slots(t).length < 30}
                      <button class="run add" title="Add an extra run" aria-label="Add an extra run of {t.scenario}"
                        onclick={() => (entry = { key: t.key, no: slots(t).length + 1, value: '' })}>+</button>
                    {/if}
                    {#if entry?.key === t.key && shownSlots(t).includes(entry.no - 1)}
                      <button class="btn xs primary" disabled={saving} onclick={() => saveEntry(t)}>Save</button>
                      <button class="btn xs ghost" onclick={() => (entry = null)}>Cancel</button>
                    {:else if !past && !t.done}
                      <button class="btn xs soft send-here" title="Send your next run of this scenario to this task"
                        onclick={() => act(api.ArmTask(t.key, t.scenario, `${blockInfo(t.block)} ${nextFree(t)}/${t.runs}`))}>Send here</button>
                    {/if}
                  </div>
                </div>
              {/each}
            </section>
          {/each}

          <button class="add-practice" onclick={() => (practising = [...new Set([...info!.practice, ...practiceLogged])])}>
            <span class="plus">+</span> Add practice <small>· Any scenario on top of the plan. Practice counts towards your bests and ranks.</small>
          </button>
        </div>

        <div class="cockpit-col">
          <section class="cockpit" aria-label="Up next">
            {#if cardTask}
              {@const s = standing(cardTask.scenario_id)}
              {@const today = tries.length ? Math.max(...tries.map((r) => r.score)) : 0}
              {@const beaten = Math.max(0, ...tries.map((r) => records[r.id] ?? 0))}
              {@const before = beforeBest(cardTask.scenario_id)}
              {@const last5 = lastFive(cardTask.scenario_id)}
              {@const hasRanks = s?.ranked && !!bench && (bench.ranks?.length ?? 0) > 0}
              <div class="cockpit-top">
                <div>
                  <div class="up-label">
                    <span class="live-dot" class:peek={previewing}></span>
                    {previewing ? 'Preview' : 'Up next'}
                    <span class="path">· {blockInfo(cardTask.block)} · run {cardRunNo} of {cardTask.runs}</span>
                  </div>
                  <h2>{cardTask.scenario}</h2>
                  <div class="tag-row">
                    {#if s?.ranked && s.idx > 0}<span class="rank-pill" style="--rc:{rankColor(bench, s.idx)}">{s.name}</span>{:else}<span class="chip plan">No rank yet</span>{/if}
                    {#if cardSens}<span class="sens-pill">Use sens {cardSens}</span>{/if}
                    {#if cardTask.stage}<span class="chip">{cardTask.stage.name}</span>{/if}
                  </div>
                </div>
                <div class="run-counter"><b>{String(cardRunNo).padStart(2, '0')}</b><small>of {cardTask.runs}</small></div>
              </div>

              {#if hasRanks}
                <div class="rank-strip" style="--rc:{rankColor(bench, s!.idx)}">
                  <div class="rs-steps" style="--n:{bench!.ranks.length}">
                    {#each bench!.ranks as _, i}
                      <i class:on={i < s!.idx} class:part={i === s!.idx && !!s!.best}
                        style="--c:{rankColor(bench, i + 1)};--p:{i === s!.idx && cardThresholds[i] ? Math.min(100, ((s!.best ?? 0) / cardThresholds[i]) * 100) : 0}%"></i>
                    {/each}
                  </div>
                  <div class="rs-names" style="--n:{bench!.ranks.length}">
                    {#each bench!.ranks as nm, i}<span class:on={i < s!.idx}>{nm.slice(0, 3)}</span>{/each}
                  </div>
                  <p class="rs-line">
                    {#if s!.best}
                      <b style="color:{rankColor(bench, s!.idx)}">{s!.name}</b> at {score(s!.best)}{#if s!.idx < bench!.ranks.length && s!.next}, <b>{score(s!.next - s!.best)}</b> above your best{/if}
                    {:else}
                      No runs yet. <b>{bench!.ranks[0]}</b> starts at {score(cardThresholds[0])}.
                    {/if}
                  </p>
                </div>
              {/if}

              <div class="cockpit-tiles">
                <div class="ct"><div class="k">Best before {past ? shortDay(info.date) : 'today'}</div><div class="v">{before ? score(before) : '—'}</div><div class="d">{#if before && s?.ranked && s.idx >= 0}{rankOf(cardTask.scenario_id, before).name}{:else}no run yet{/if}</div></div>
                <div class="ct"><div class="k">Last 5 average</div><div class="v">{last5 ? score(last5) : '—'}</div><div class="d">{cardRunsAll(cardTask.scenario_id).length} {cardRunsAll(cardTask.scenario_id).length === 1 ? 'run' : 'runs'} in all</div></div>
                <div class="ct"><div class="k">{past ? shortDay(info.date) : 'Today'}</div><div class="v">{today ? score(today) : '—'}</div><div class="d">{today ? rankOf(cardTask.scenario_id, today).name : (past ? 'no runs that day' : 'first run today')}</div></div>
              </div>

              {@const spark = cardSpark(cardTask.scenario_id)}
              {#if spark.length > 1}
                <div class="cockpit-spark">
                  <svg viewBox="0 0 300 44" preserveAspectRatio="none" role="img" aria-label="Recent scores on {cardTask.scenario}">
                    <path d={sparkPath(spark)} fill="none" stroke="var(--viridian)" stroke-width="1.6" stroke-linejoin="round" stroke-linecap="round" vector-effect="non-scaling-stroke" />
                  </svg>
                </div>
              {/if}

              <div class="gap-line">
                <span>Best {past ? 'that day' : 'today'} <b>{today ? score(today) : '—'}</b></span>
                <span class="spacer"></span>
                {#if beaten}
                  <span><b>New PB</b> · +{score(beaten)}</span>
                {:else if today && s?.best && today < s.best}
                  <span><b>{score(s.best - today)} pts</b> to a new PB</span>
                {:else if today && s?.best}
                  <span><b>Matched</b> your PB · go past it</span>
                {:else}
                  <span class="dim">First run on it {past ? 'that day' : 'today'} sets the mark</span>
                {/if}
              </div>
              {#if s?.best && s.next && s.ranked}
                <div class="gap-line">
                  <span><b>{score(s.next - s.best)} pts</b> to <span class="rk" style="--rc:{rankColor(bench, s.idx + 1)}"><i></i>{s.nextName}</span></span>
                  <span class="mini-bar"><i style="--w:{Math.min(100, (s.best / s.next) * 100)}%"></i></span>
                  <span class="dim">{score(s.next)}</span>
                </div>
              {/if}

              <div class="cockpit-actions">
                <button class="btn primary" onclick={() => play(cardTask.scenario_id, cardTask.scenario)}><Icon name="play" cls="sm fill" />Play</button>
                {#if info.date === ui.days.target}
                  {#if ui.auto}
                    <button class="btn" onclick={() => act(api.StopAuto())}><Icon name="stop" cls="sm" />Stop auto</button>
                  {:else}
                    <span class="tipped">
                      <button class="btn" aria-describedby="auto-tip" disabled={starting} onclick={startAuto}><Icon name="play" cls="sm fill" />Play Auto</button>
                      <span class="tip" role="tooltip" id="auto-tip">
                        Opens your next task in KovaaK's. When your score is sent, it opens the one after, until the session is done or you press Stop.
                        {#if ui.settings.mode === 'hotkey'}You send runs with a shortcut, so it moves on after you press it.{/if}
                      </span>
                    </span>
                  {/if}
                {/if}
                {#if previewing}
                  <button class="btn xs ghost keep" title="Back to the task due now" onclick={() => (peek = '')}><Icon name="x" cls="sm" /> Back to up next</button>
                {:else if upNext && info.date === ui.days.target}
                  <button class="btn xs ghost keep" title="Jump to the next run still due" onclick={() => skipNext()}>Skip for now</button>
                {/if}
                <a class="btn xs ghost keep" href="#ladder" onclick={(e) => { e.preventDefault(); go('ladder'); }}>See it on the ladder <Icon name="external" cls="sm" /></a>
              </div>
              {#if ui.auto}
                <div class="auto-state" role="status">
                  <span class="pulse"></span>
                  <div><b>Play Auto is on{ui.auto.scenario ? ` · ${ui.auto.scenario}` : ''}</b>{ui.auto.loading ? 'Score in, opening the next one…' : `Waiting for your score on ${ui.auto.scenario}.`}</div>
                  <button class="mini-btn cherry" onclick={() => act(api.StopAuto())}>Stop</button>
                </div>
              {:else}
                <div class="cockpit-foot">
                  <Icon name="info" />
                  <span><b>Play</b> opens this scenario in KovaaK's through Steam. <b>Play Auto</b> opens the next task each time a score is sent, until the session is done or you press Stop.</span>
                </div>
              {/if}
            {:else}
              <div class="cockpit-top">
                <div>
                  <div class="up-label"><span class="live-dot"></span> {past ? 'Session done' : 'Session'}</div>
                  <h2>{past ? `${dayRuns.length} ${dayRuns.length === 1 ? 'run' : 'runs'} logged` : plan.total ? 'Plan complete' : 'Nothing planned'}</h2>
                  <div class="tag-row"><span class="chip">{plan.done} of {plan.total} tasks done</span></div>
                </div>
                <div class="run-counter"><b>{String(plan.done).padStart(2, '0')}</b><small>of {plan.total}</small></div>
              </div>
              <div class="cockpit-foot">
                <Icon name="info" />
                <span>{past ? 'Click a box on any task to add a run you missed, or a score to fix or move it.' : 'Anything else you play is logged as practice.'}</span>
              </div>
            {/if}
          </section>

          <div class="side-panel">
            <div class="tab-row" role="tablist" aria-label="Session details">
              <button role="tab" aria-selected={tab === 'session'} class:on={tab === 'session'} onclick={() => (tab = 'session')}>
                Session {#if ui.waiting.length}<span class="count">{ui.waiting.length}</span>{/if}
              </button>
              {#if plan.focus.subs.length && info.kind !== 'Custom' && !setPlan}
                <button role="tab" aria-selected={tab === 'focus'} class:on={tab === 'focus'} onclick={() => (tab = 'focus')}>{blockName('Weakness', focusN)}</button>
              {/if}
              <button role="tab" aria-selected={tab === 'note'} class:on={tab === 'note'} onclick={() => (tab = 'note')}>Note</button>
            </div>

            {#if tab === 'session'}
              <div class="tab-panel">
                {#if !past}
                  {#if ui.waiting.length}
                    <div class="queue-box">
                      <div class="panel-title"><h3>Waiting to send ({ui.waiting.length})</h3>
                        {#if ui.sendAll}<button class="mini-btn" onclick={() => act(api.SendAll())}>Send all</button>{/if}
                      </div>
                      {#each ui.waiting as r (r.id)}
                        <div class="queue-row"><span>{r.scenario}</span><b>{r.score}</b><small>{r.note} · {r.time}</small></div>
                      {/each}
                    </div>
                  {/if}
                  <div class="panel-title"><h3>Latest runs</h3><span class="dim">Sent · {ui.session.length} this session</span></div>
                  {#if ui.session.length}
                    <RunRows rows={ui.session.slice(0, 20)} />
                  {:else if !ui.waiting.length}
                    <p class="label">Runs you play from now on show up here.</p>
                  {/if}
                {:else}
                  <div class="panel-title"><h3>Runs on this day</h3><span class="dim">{dayRuns.length} logged</span></div>
                  {#if dayRuns.length}
                    <div class="run-feed">
                      {#each dayRuns as r (r.id)}
                        <div class="feed-row">
                          <span class="feed-time">{r.block}</span>
                          <div class="feed-main"><b title={r.scenario}>{r.scenario}</b><small>{score(r.score)}{r.run_no ? ` · run ${r.run_no}` : ''}</small></div>
                          <div class="feed-right"><button class="mini-btn" onclick={() => openRun(r.id)}>Edit</button></div>
                        </div>
                      {/each}
                    </div>
                  {:else}
                    <p class="label">No runs on this day.</p>
                  {/if}
                {/if}
              </div>
            {:else if tab === 'focus'}
              <div class="tab-panel">
                <div class="panel-title"><h3>{blockName('Weakness', focusN)} today</h3>
                  {#if !locked}<button class="mini-btn" onclick={() => (focusing = true)}>Change</button>{/if}
                </div>
                {#each plan.focus.subs as sub}
                  <div class="focus-item">
                    <div class="focus-top"><b>{sub.replace('|', ' · ')}</b></div>
                    <div class="focus-why">{plan.focus.reasons[sub] ?? ''}</div>
                  </div>
                {/each}
                <div class="note-box" style="margin-top:10px">Picked by Cherry from your scores. {locked ? 'Runs are in, so this day’s plan is fixed.' : 'You can swap any of them before the first run goes in.'}</div>
              </div>
            {:else}
              <div class="tab-panel">
                <div class="panel-title"><h3>Note for {past ? shortDay(info.date) : 'today'}</h3><span class="dim">Only you can see this</span></div>
                <textarea class="note-area" aria-label="Note for {past ? shortDay(info.date) : 'today'}" maxlength="4000" bind:value={note}
                  onfocus={() => { typing = true; saved = false; }} onblur={saveNote}
                  placeholder="How did it feel? Only you can see this."></textarea>
                <div class="note-prompts">
                  <button onclick={() => addPrompt('Felt good: ')}>+ Felt good</button>
                  <button onclick={() => addPrompt('Arm tired: ')}>+ Arm tired</button>
                  <button onclick={() => addPrompt('Sens change: ')}>+ Sens change</button>
                </div>
                <div class="note-foot">
                  {#if typing}<span>Editing…</span>{:else if saved}<span class="good">✓ Saved</span>{:else}<span>Saved automatically</span>{/if}
                  <span>Syncs with the website</span>
                </div>
              </div>
            {/if}
          </div>
        </div>
      </div>
    {/if}
  {/if}
</div>

{#if swapping}
  {@const n = (k: number) => `${k} ${k === 1 ? 'run' : 'runs'}`}
  <Modal title="Change plan for this session?" close={() => (swapping = null)}>
    <p class="muted">{n(swapping.matched)} {swapping.matched === 1 ? 'fills' : 'fill'} in on the new plan. {n(swapping.kept)} {swapping.kept === 1 ? 'stays' : 'stay'} on the day as extra.</p>
    <p class="label">Every run stays. Switching back puts them where they came from.</p>
    <div class="modal-foot right">
      <button class="btn" onclick={() => (swapping = null)}>Cancel</button>
      <button class="btn primary" onclick={() => finishSwap(swapping!.to)}>Change plan</button>
    </div>
  </Modal>
{/if}
{#if editing && info}
  {@const run = editing.run}
  <Modal title="{run.scenario}, run {run.run_no}" close={() => (editing = null)}>
    <label class="field"><span>Score</span><input inputmode="decimal" bind:value={editing.value}
      onkeydown={(e) => { if (e.key === 'Enter') change(api.EditRun(run.id, Number(editing!.value.replace(/[, ]/g, '')))); }} /></label>
    <div class="row wrap">
      <button class="btn sm" disabled={saving} onclick={() => change(api.MoveRun(run.id, addDays(run.date, -1)))}>Move to {shortDay(addDays(run.date, -1))}</button>
      <button class="btn sm" disabled={saving || addDays(run.date, 1) > info.today} onclick={() => change(api.MoveRun(run.id, addDays(run.date, 1)))}>Move to {shortDay(addDays(run.date, 1))}</button>
    </div>
    <p class="label">A moved run joins the same task on that day if there is one, otherwise Practice.</p>
    <div class="modal-foot">
      <button class="btn danger" disabled={saving} onclick={remove}>Delete</button>
      <span class="right">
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
    <div class="modal-foot">
      <span class="label">{practising.length} picked</span>
      <span class="right">
        <button class="btn" onclick={() => (practising = null)}>Cancel</button>
        <button class="btn primary" onclick={savePractice}>Save practice</button>
      </span>
    </div>
  </Modal>
{/if}

<style>
  .date-pick { width: 0; min-width: 0; padding: 0; border: 0; opacity: 0; position: absolute; pointer-events: none; }
  .icon-copy { display: inline-grid; place-items: center; border: 0; background: none; color: var(--ink-3); padding: 0; cursor: pointer; }
  .icon-copy:hover { color: var(--ink); }
  .code { padding-right: 4px; }
  .plus { font-size: 17px; line-height: 1; }
  .tipped { position: relative; display: inline-flex; }
  .tip { position: absolute; left: 0; top: calc(100% + 8px); z-index: 20; width: 280px; padding: 10px 12px; border-radius: 10px; background: var(--raise); border: 1px solid var(--line-2); color: var(--ink); font-size: 12px; line-height: 1.5; box-shadow: 0 8px 24px rgba(0, 0, 0, .45); visibility: hidden; opacity: 0; pointer-events: none; }
  .tipped:hover .tip, .tipped:focus-within .tip { visibility: visible; opacity: 1; transition: opacity .12s; }
  .stage { padding: 10px 14px 2px; color: var(--ink-2); font-size: 11.5px; font-weight: 600; }
  .side-panel .tab-row { padding: 0; }
  .side-panel .tab-row button { flex: 1; display: flex; align-items: center; justify-content: center; gap: 6px; min-height: 41px; padding: 0 8px; border: 0; border-bottom: 2px solid transparent; margin-bottom: -1px; background: transparent; color: var(--ink-3); font-size: 12px; font-weight: 500; white-space: nowrap; }
  .side-panel .tab-row button:hover { color: var(--ink-2); }
  .side-panel .tab-row button.on { color: var(--ink); border-bottom-color: var(--cherry); }
  .side-panel .tab-row button .count { padding: 0 5px; border-radius: 99px; background: var(--cherry); color: #fff; font-size: 10px; font-weight: 600; line-height: 1.45; }
  /* The mockup's CSS-only tabs rely on radio inputs this screen does not use, so its base rule hides every panel. */
  .side-panel .tab-panel { display: block; padding: 14px; }
  .task .runs .btn.xs { min-height: 27px; }
  .task .runs input.score { width: 84px; min-height: 34px; padding: 2px 7px; font-size: 12px; }
  .check.banner { justify-content: flex-start; }
  .check.banner input { margin: 0; }
  .block.optional-block .block-head h3 { font-size: 13px; }
  .task-name .link { border: 0; padding: 0; background: none; font: inherit; color: inherit; text-align: left; }
  .task-name .link:hover { color: var(--cherry-ink); text-decoration: underline; text-underline-offset: 3px; }
  /* Clicking a row previews that task in the Up next card; the scenario name still opens its page. */
  .task .task-info { cursor: pointer; border-radius: 8px; outline-offset: 3px; }
  .task .task-info:focus-visible { outline: 2px solid var(--cherry-ink); }
  .task.peek { background: linear-gradient(90deg, #ffffff0a, transparent 70%); }
  .task.peek::after { content: ""; position: absolute; left: 0; top: 8px; bottom: 8px; width: 3px; border-radius: 0 3px 3px 0; background: var(--celadon); }

  /* rank ladder strip in the Up next card, as on the site */
  .rank-strip { margin-top: 12px; position: relative; z-index: 1; }
  .rs-steps { display: grid; grid-template-columns: repeat(var(--n, 8), minmax(0, 1fr)); gap: 3px; }
  .rs-steps i { height: 7px; border-radius: 2px; background: #ffffff14; position: relative; overflow: hidden; }
  .rs-steps i.on { background: var(--c, var(--ink-3)); }
  .rs-steps i.part::after { content: ""; position: absolute; inset: 0 auto 0 0; width: var(--p, 0%); background: var(--c, var(--ink-3)); }
  .rs-names { display: grid; grid-template-columns: repeat(var(--n, 8), minmax(0, 1fr)); gap: 3px; margin-top: 4px; }
  .rs-names span { font-size: 9.5px; color: var(--ink-3); text-align: center; letter-spacing: .02em; }
  .rs-names span.on { color: var(--ink-2); }
  .rs-line { margin-top: 7px; font-size: 11.5px; color: var(--ink-2); line-height: 1.45; }
  .rs-line b { color: var(--ink); font-weight: 600; }

  /* three small stat tiles, like the site's card */
  .cockpit-tiles { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 1px; margin-top: 12px; border-radius: 11px; overflow: hidden; border: 1px solid #ffffff12; background: #ffffff12; position: relative; z-index: 1; }
  .cockpit-tiles .ct { background: #1a1319e6; padding: 8px 9px; min-width: 0; display: flex; flex-direction: column; }
  .cockpit-tiles .k { font-size: 9px; letter-spacing: .05em; text-transform: uppercase; color: var(--ink-3); font-weight: 500; line-height: 1.25; }
  .cockpit-tiles .v { margin-top: 3px; font: 700 16px/1.15 var(--display); letter-spacing: -.01em; }
  .cockpit-tiles .d { margin-top: auto; padding-top: 3px; font-size: 10px; color: var(--ink-3); line-height: 1.3; }

  .cockpit-spark { margin-top: 10px; height: 44px; position: relative; z-index: 1; }
  .cockpit-spark svg { display: block; width: 100%; height: 44px; }
  .up-label .live-dot.peek { background: var(--celadon); box-shadow: 0 0 0 3px #3c9c8730; }
  @media (max-width: 1080px) {
    .cockpit-col { grid-template-columns: minmax(0, 1.05fr) minmax(0, .95fr); }
  }
</style>
