<script lang="ts">
  import { api, type Catalog, type Profile } from '../lib/api';
  import { act, app } from '../lib/state.svelte';
  import { benchTitle, orderedBenches } from '../lib/format';
  import SensList from '../components/SensList.svelte';
  import Icon from '../components/Icon.svelte';

  const ui = $derived(app.ui!);
  let profile = $state<Profile>({});
  let catalog = $state<Catalog | null>(null);
  let recording = $state(false);
  let section = $state('profile');

  $effect(() => {
    ui.dataRev;
    Promise.all([api.Profile(), api.Benchmarks()]).then(([p, c]) => { profile = p; catalog = c; });
  });

  // highlight the section in view as the page scrolls
  const looked = (node: HTMLElement) => {
    const ids = ['profile', 'sending', 'device', 'sensitivity'];
    const seen = new IntersectionObserver((entries) => {
      for (const e of entries) if (e.isIntersecting) section = e.target.id;
    }, { root: node.closest('.main') ?? null, rootMargin: '0px 0px -70% 0px' });
    for (const id of ids) { const el = node.querySelector(`#${id}`); if (el) seen.observe(el); }
    return () => seen.disconnect();
  };
  const jump = (id: string) => {
    section = id;
    document.getElementById(id)?.scrollIntoView({ behavior: 'smooth', block: 'start' });
  };

  const privacy: [string, string, string][] = [
    ['daily', 'Daily progress', 'Your last two weeks of sessions, filled by how much of each plan got done.'],
    ['runs', 'Every run', 'Each run listed on your profile, with its score and accuracy.'],
    ['plan', "Today's plan", 'The scenario you are working on right now, and your next task.'],
    ['targets', 'Targets', 'Your weekly test targets and whether you are ahead or behind them.'],
    ['focus', 'Focus', 'The three subcategories Cherry picked for you to train.'],
  ];

  // a failed save puts the field back to what Cherry has
  async function save(fields: Record<string, unknown>) {
    if (!(await act(api.SaveProfile(fields)))) profile = await api.Profile();
  }
  async function toggle(call: Promise<string>, box: HTMLInputElement) {
    const wanted = box.checked;
    if (!(await act(call))) box.checked = !wanted;
  }

  function combo(e: KeyboardEvent) {
    const code = e.code;
    let key = '';
    if (/^Key[A-Z]$/.test(code)) key = code.slice(3);
    else if (/^Digit\d$/.test(code)) key = code.slice(5);
    else if (/^(F\d{1,2}|Numpad\d|Space|Insert|Delete|Home|End|PageUp|PageDown)$/.test(code)) key = code;
    else if (/^Arrow/.test(code)) key = code.slice(5);
    if (!key) return '';
    const mods = [e.ctrlKey && 'Ctrl', e.altKey && 'Alt', e.shiftKey && 'Shift', e.metaKey && 'Win'].filter(Boolean);
    return [...mods, key].join('+');
  }
  function keydown(e: KeyboardEvent) {
    if (!recording) return;
    e.preventDefault();
    if (e.key === 'Escape') { recording = false; return; }
    const c = combo(e);
    if (!c) return;
    recording = false;
    act(api.SetHotkey(c));
  }
  async function disconnect() {
    if (confirm('Sign this PC out? Cherry Desktop forgets your data here. To remove the device from your account too, use Settings > Connected devices on the website.')) await act(api.Disconnect());
  }
  const keys = $derived(ui.settings.hotkey ? ui.settings.hotkey.split('+') : []);
</script>

<svelte:window onkeydowncapture={keydown} />

<div class="screen">
  <header class="page-head">
    <div>
      <span class="eyebrow"><i></i>Manage · Settings</span>
      <h1>Settings</h1>
      <p class="sub">Changes save as you make them. Profile and privacy go to your Cherry account; folder, sending and sensitivity stay on this PC.</p>
    </div>
    <div class="head-actions">
      <span class="chip good"><i class="dot good"></i>All changes saved</span>
    </div>
  </header>

  <div class="settings-layout">
    <nav class="settings-nav" aria-label="Settings sections">
      <div class="sn-label">This profile</div>
      <a href="#profile" class:on={section === 'profile'} onclick={(e) => { e.preventDefault(); jump('profile'); }}><Icon name="user" /> Profile &amp; privacy</a>
      <a href="#sending" class:on={section === 'sending'} onclick={(e) => { e.preventDefault(); jump('sending'); }}><Icon name="folder" /> KovaaK's &amp; sending</a>
      <div class="sn-label">This PC</div>
      <a href="#device" class:on={section === 'device'} onclick={(e) => { e.preventDefault(); jump('device'); }}><Icon name="monitor" /> This device</a>
      <a href="#sensitivity" class:on={section === 'sensitivity'} onclick={(e) => { e.preventDefault(); jump('sensitivity'); }}><Icon name="target" /> Sensitivity per task</a>
      <div class="note-box" style="margin-top:14px">
        <b style="color:var(--ink);font-weight:500;display:block;margin-bottom:3px">Sign-in and devices</b>
        Add or remove app keys and connected PCs on the website under <a href="#site" style="color:var(--cherry-ink)" onclick={(e) => { e.preventDefault(); act(api.OpenSite('/settings')); }}>Settings › Connected devices</a>
      </div>
    </nav>

    <div class="settings-content" {@attach looked}>
      <section class="settings-card" id="profile">
        <div class="sc-head">
          <span class="sc-ic"><Icon name="user" /></span>
          <div><h2>Profile &amp; privacy</h2><p>What other players see on your public profile and the leaderboards.</p></div>
        </div>
        <div class="form-grid">
          <label class="field"><span>Display name</span><input type="text" maxlength="40" value={profile.profile?.display_name ?? ''} onchange={(e) => save({ display_name: e.currentTarget.value })} /></label>
          <label class="field"><span>Country</span><input type="text" maxlength="2" style="width:92px;text-transform:uppercase" value={profile.profile?.country ?? ''} onchange={(e) => save({ country: e.currentTarget.value.toUpperCase() })} /></label>
          <label class="field"><span>Sensitivity (cm/360)</span><input type="number" step="any" min="0" value={profile.profile?.sens_cm ?? ''} onchange={(e) => save({ sens_cm: e.currentTarget.value === '' ? null : Number(e.currentTarget.value) })} /></label>
          <label class="field"><span>Benchmark you train on</span>
            <select value={ui.bench.key} onchange={(e) => save({ bench: e.currentTarget.value })}>
              {#if catalog}{#each orderedBenches(catalog) as [key, b]}<option value={key}>{benchTitle(b, key)}</option>{/each}{/if}
            </select>
          </label>
        </div>
        <hr class="divider">
        <div class="card-head" style="margin-bottom:8px">
          <div><h3 style="font:600 13px/1.2 var(--ui);letter-spacing:0">What others see on your profile</h3><p>Off means the section is hidden from everyone but you. Peaks and overall rank are always public.</p></div>
        </div>
        {#each privacy as [key, name, hint]}
          <div class="set-row">
            <div class="sr-main"><b>{name}</b><small>{hint}</small></div>
            <div class="sr-control">
              <label class="switch" aria-label="Show {name.toLowerCase()}">
                <input type="checkbox" checked={profile.profile?.privacy?.[key] ?? false}
                  onchange={(e) => save({ privacy: { ...profile.profile?.privacy, [key]: e.currentTarget.checked } })} /><i></i>
              </label>
            </div>
          </div>
        {/each}
      </section>

      <section class="settings-card" id="sending">
        <div class="sc-head">
          <span class="sc-ic"><Icon name="folder" /></span>
          <div><h2>KovaaK's &amp; sending</h2><p>Where your runs come from and how they reach Cherry. These settings stay on this PC.</p></div>
        </div>

        <div class="set-block">
          <div class="set-label">
            <span>Stats folder</span>
            {#if ui.folder.found}
              <span class="chip good" style="letter-spacing:0;text-transform:none"><i class="dot good"></i>{ui.folder.manual ? 'Chosen by you' : 'Found automatically'}</span>
            {:else}
              <span class="chip warn" style="letter-spacing:0;text-transform:none"><i class="dot warn"></i>Not found</span>
            {/if}
          </div>
          <div class="folder-path"><Icon name="folder" /><span>{ui.folder.path}</span></div>
          <div class="state-row" style="margin-top:8px">
            <button class="btn sm soft" onclick={() => act(api.BrowseFolder())}>Browse…</button>
            <button class="btn sm soft" onclick={() => act(api.FindFolder())}>Find automatically</button>
            <span class="tiny dim" style="margin-left:5px">Cherry Desktop only reads this folder. It never changes or deletes your stats files.</span>
          </div>
        </div>

        <div class="set-block">
          <div class="set-label"><span>Sending mode</span><span>Run stats: {ui.settings.sendStats ? 'on' : 'off'}</span></div>
          <div class="radio-cards">
            <label class="radio-card" class:on={ui.settings.mode === 'auto'}>
              <input type="radio" name="mode" checked={ui.settings.mode === 'auto'} onchange={() => act(api.SetMode('auto'))} />
              <div><b>Send runs automatically</b><small>Each finished run is sent as soon as it appears in the stats folder.</small></div>
            </label>
            <label class="radio-card" class:on={ui.settings.mode === 'hotkey'}>
              <input type="radio" name="mode" checked={ui.settings.mode === 'hotkey'} onchange={() => act(api.SetMode('hotkey'))} />
              <div><b>Only when I press a shortcut</b><small>The run waits for you. Press the shortcut to send it into today's plan.</small></div>
            </label>
          </div>
          {#if ui.settings.mode === 'hotkey'}
            <div class="shortcut-box">
              <div class="shortcut-line">
                <span class="label">Shortcut</span>
                {#if recording}
                  <span class="mono" style="font-size:12px">Press the new shortcut (Esc cancels)</span>
                {:else}
                  {#each keys as k, i}{#if i}<span class="dim">+</span>{/if}<kbd>{k}</kbd>{/each}
                {/if}
                <span class="spacer"></span>
                <button class="btn xs" onclick={() => (recording = !recording)}>{recording ? 'Cancel' : 'Record new shortcut'}</button>
              </div>
              {#if ui.settings.hotkeyError}<div class="field-error">{ui.settings.hotkeyError}</div>{/if}
              <span class="tiny dim">Play Auto moves on after you press the shortcut, not when the run ends.</span>
            </div>
          {/if}
        </div>

        <div style="margin-top:4px">
          <div class="set-row">
            <div class="sr-main"><b>Send accuracy and other run stats</b><small>Shots, hits, accuracy, damage, time to kill, target size, in-game sensitivity, FOV and resolution. Only you can see them. Turn off to send the score only.</small></div>
            <div class="sr-control"><label class="switch" aria-label="Send run stats"><input type="checkbox" checked={ui.settings.sendStats} onchange={(e) => toggle(api.SetSendStats(e.currentTarget.checked), e.currentTarget)} /><i></i></label></div>
          </div>
          <div class="set-row">
            <div class="sr-main"><b>Rotate between scenarios, as the website does</b><small>Off: Play Auto and Up next finish every run of one scenario before the next. On: they take a group of scenarios one run each in turn.</small></div>
            <div class="sr-control"><label class="switch" aria-label="Rotate between scenarios"><input type="checkbox" checked={ui.settings.autoRotate} onchange={(e) => toggle(api.SetAutoRotate(e.currentTarget.checked), e.currentTarget)} /><i></i></label></div>
          </div>
          <div class="set-row">
            <div class="sr-main"><b>Sounds</b><small>A short sound when a run is sent, and when a new session starts.</small></div>
            <div class="sr-control"><label class="switch" aria-label="Sounds"><input type="checkbox" checked={ui.settings.sound} onchange={(e) => toggle(api.SetSound(e.currentTarget.checked), e.currentTarget)} /><i></i></label></div>
          </div>
          <div class="set-row">
            <div class="sr-main"><b>Notifications</b><small>A Windows toast when a run lands, with the scenario, score and new PB if you set one.</small></div>
            <div class="sr-control"><label class="switch" aria-label="Notifications"><input type="checkbox" checked={ui.settings.toasts} onchange={(e) => toggle(api.SetToasts(e.currentTarget.checked), e.currentTarget)} /><i></i></label></div>
          </div>
          <div class="set-row">
            <div class="sr-main"><b>Start with Windows</b><small>Open Cherry Desktop when you sign in, so it starts watching KovaaK's straight away. Untick and tick again if you move the .exe.</small></div>
            <div class="sr-control"><label class="switch" aria-label="Start with Windows"><input type="checkbox" checked={ui.settings.autostart} onchange={(e) => toggle(api.SetAutostart(e.currentTarget.checked), e.currentTarget)} /><i></i></label></div>
          </div>
        </div>
      </section>

      <section class="settings-card" id="device">
        <div class="sc-head">
          <span class="sc-ic"><Icon name="monitor" /></span>
          <div><h2>This device</h2><p>The PC signed in to Cherry Desktop, and how much it is allowed to do.</p></div>
        </div>
        <div class="device-strip">
          <span class="av"><Icon name="monitor" /></span>
          <div style="flex:1;min-width:0">
            <b>Signed in as @{ui.user.username}</b>
            <small>Can send runs and read and edit your training, notes and profile. Your key is kept in Windows Credential Manager.</small>
          </div>
          <span class="chip good"><i class="dot good"></i>This PC</span>
        </div>
        <div class="state-row">
          <button class="btn sm danger" onclick={disconnect}>Sign out</button>
          <button class="btn sm" onclick={() => act(api.OpenSite('/settings'))}>Account settings on the website <Icon name="external" cls="sm" /></button>
          <button class="btn sm soft" onclick={() => act(api.OpenLogFolder())}><Icon name="log" cls="sm" /> Open log folder</button>
        </div>
        <p class="tiny dim" style="margin-top:7px">Signing out forgets this PC's copy of your data. To remove the device from your account too, use Settings › Connected devices on the website.</p>
        <hr class="divider">
        <div class="form-grid">
          <label class="field"><span>Server</span><input type="url" spellcheck="false" value={ui.server} onchange={(e) => act(api.SetServer(e.currentTarget.value))} /></label>
          <div class="field">
            <span>Version</span>
            <div class="state-row" style="min-height:36px">
              <b class="strong">{ui.version}</b>
              {#if ui.update.version}
                <span class="chip warn">Updating to {ui.update.version}…</span>
              {:else if ui.newVersion}
                <span class="chip warn">{ui.newVersion} is out</span>
                <button class="btn xs primary" onclick={() => act(ui.canUpdate ? api.UpdateNow() : api.Download())}>{ui.canUpdate ? 'Update now' : 'Get the update'}</button>
              {:else}
                <span class="chip good"><i class="dot good"></i>Up to date</span>
              {/if}
            </div>
            {#if ui.update.error}<p class="tiny" style="color:var(--bad);margin-top:4px">The last update stopped: {ui.update.error}</p>{/if}
          </div>
        </div>
        <p class="tiny dim" style="margin-top:7px">Only change the server to connect to another Cherry server, such as a local test copy. The app checks GitHub for a newer version at start and every six hours, and installs it when you press Update now.</p>
      </section>

      {#if catalog}<SensList {catalog} />{/if}
    </div>
  </div>
</div>
