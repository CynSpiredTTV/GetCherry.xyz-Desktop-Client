<script module lang="ts">
  let seen = ''; // the sessions the page last had, kept while you are on other tabs
</script>

<script lang="ts">
  // The website's Ladder page, run here on the app's copy of your account. The page itself is the site's code
  // (site/pages/ladder.js); this feeds it and redraws it.
  import { api } from '../lib/api';
  import { app } from '../lib/state.svelte';
  import ladder, { resetRange } from '../site/pages/ladder.js';
  import * as store from '../site/store.js';
  import { onShare } from '../site/shot.js';
  import ShareImage from '../components/ShareImage.svelte';
  import '../site/ladder.css';

  const ui = $derived(app.ui!);
  let host: HTMLDivElement;
  let phase = $state<'loading' | 'ready' | 'empty'>('loading');
  let failed = $state('');
  let share = $state<any>(null);
  let asked = 0;

  async function load(key: string) {
    const mine = ++asked;
    try {
      const [catalog, all, inputs, doc, day] = await Promise.all([
        api.Benchmarks(),
        api.Runs({ bench: key, query: '', scenarioId: '', from: '', to: '', offset: 0, limit: 0 }),
        api.PlanInputs(),
        api.Profile() as Promise<any>,
        api.Day(''),
      ]);
      if (mine !== asked) return;
      const bench = catalog.benches[key];
      const plans = bench?.planList?.length ? await api.BenchPlans(key) : null;
      if (!bench) {
        phase = 'empty';
        host.replaceChildren();
        return;
      }
      const user = { username: doc.username ?? ui.user.username, profile: doc.profile ?? {} };
      // oldest first by day then time logged, as the website's own run list is
      const runs = all.runs.slice().sort((a, b) => a.date.localeCompare(b.date) || a.ts - b.ts);
      store.load({ key, bench, plans, runs, inputs, today: day.today, user });
      const sessions = key + store.history().days.map((d: any) => d.date).join();
      if (sessions !== seen) resetRange();
      seen = sessions;
      phase = 'ready';
      failed = '';
      draw();
    } catch (e) {
      failed = String(e);
    }
  }

  // the site rebuilds the page on every change; keep the caret in the search box while it does
  function draw() {
    if (phase !== 'ready') return;
    const box = document.activeElement as HTMLInputElement | null;
    const caret = box && host.contains(box) && box.id ? { id: box.id, start: box.selectionStart, end: box.selectionEnd } : null;
    host.replaceChildren(ladder());
    explainNoSessions();
    if (caret) {
      const next = host.querySelector<HTMLInputElement>(`#${caret.id}`);
      next?.focus({ preventScroll: true });
      if (caret.start != null) next?.setSelectionRange(caret.start, caret.end);
    }
  }

  // With no sessions yet (only imported or practice runs) the site's day-by-day view prints a bare "0".
  function explainNoSessions() {
    const on = [...host.querySelectorAll('.boardctl button.on')].some((b) => b.textContent === 'Day by day');
    const board = host.querySelector('.board');
    if (!on || !board || store.history().days.length) return;
    if (board.firstChild?.textContent === '0') board.firstChild.remove();
    const note = document.createElement('p');
    note.className = 'empty';
    note.textContent = 'Day by day compares training sessions, and there are none yet. Imported and practice runs count towards your high scores, but not as a session.';
    board.prepend(note);
  }

  // as separate values, so a status change does not rebuild the page under your cursor
  const rev = $derived(ui.dataRev);
  const benchKey = $derived(ui.bench.key);
  $effect(() => {
    rev;
    load(benchKey);
  });

  $effect(() => {
    window.addEventListener('redraw', draw);
    onShare((opts: any) => (share = opts));
    return () => {
      window.removeEventListener('redraw', draw);
      onShare(null);
    };
  });
</script>

{#if phase !== 'ready'}
  <p class="muted" style="padding:24px 28px">{failed || (phase === 'empty' ? 'Your data is still loading from Cherry.' : 'Working it out…')}</p>
{/if}
<div class="site" style="padding:24px 28px 64px;max-width:1240px" bind:this={host}></div>

{#if share}<ShareImage opts={share} close={() => (share = null)} />{/if}
