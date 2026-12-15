<script lang="ts">
  import { api, type Catalog, type Profile } from '../lib/api';
  import { act, app } from '../lib/state.svelte';
  import { benchTitle, orderedBenches } from '../lib/format';
  import SensList from '../components/SensList.svelte';

  const ui = $derived(app.ui!);
  let profile = $state<Profile>({});
  let catalog = $state<Catalog | null>(null);
  let recording = $state(false);

  $effect(() => {
    ui.dataRev;
    Promise.all([api.Profile(), api.Benchmarks()]).then(([p, c]) => { profile = p; catalog = c; });
  });

  const privacy: [string, string][] = [['daily', 'Daily progress'], ['runs', 'Every run'], ['plan', "Today's plan"], ['targets', 'Targets'], ['focus', 'Focus']];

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
</script>

<svelte:window onkeydowncapture={keydown} />

<div class="col" style="padding:24px 28px;gap:18px">
  <h1>Settings</h1>
  <div class="row wrap" style="align-items:flex-start;gap:18px">
    <div class="col" style="flex:1 1 340px">
      <section class="card col" style="gap:10px">
        <h2>Profile</h2>
        <label class="field">Display name<input maxlength="40" value={profile.profile?.display_name ?? ''} onchange={(e) => save({ display_name: e.currentTarget.value })} /></label>
        <label class="field">Country (two letters)<input maxlength="2" style="width:90px" value={profile.profile?.country ?? ''} onchange={(e) => save({ country: e.currentTarget.value.toUpperCase() })} /></label>
        <label class="field">Sensitivity (cm/360)<input type="number" step="any" min="0" value={profile.profile?.sens_cm ?? ''} onchange={(e) => save({ sens_cm: e.currentTarget.value === '' ? null : Number(e.currentTarget.value) })} /></label>
        <label class="field">Benchmark you train on
          <select value={ui.bench.key} onchange={(e) => save({ bench: e.currentTarget.value })}>
            {#if catalog}{#each orderedBenches(catalog) as [key, b]}<option value={key}>{benchTitle(b, key)}</option>{/each}{/if}
          </select>
        </label>
      </section>
      <section class="card">
        <h2>What others see on your profile</h2>
        {#each privacy as [key, name]}
          <label class="check"><input type="checkbox" checked={profile.profile?.privacy?.[key] ?? false}
            onchange={(e) => save({ privacy: { ...profile.profile?.privacy, [key]: e.currentTarget.checked } })} />{name}</label>
        {/each}
      </section>
    </div>

    <div class="col" style="flex:1 1 340px">
      <section class="card col" style="gap:8px">
        <h2>KovaaK's and sending</h2>
        <div class="label">Stats folder · {ui.folder.manual ? 'chosen by you' : 'found automatically'}{ui.folder.found ? '' : ' · not found'}</div>
        <div class="muted" style="overflow-wrap:anywhere">{ui.folder.path.replaceAll('\\', '\\​')}</div>
        <div class="row">
          <button class="btn small" onclick={() => act(api.BrowseFolder())}>Browse</button>
          <button class="btn small" onclick={() => act(api.FindFolder())}>Find automatically</button>
        </div>
        <label class="check"><input type="radio" name="mode" checked={ui.settings.mode === 'auto'} onchange={() => act(api.SetMode('auto'))} />Send runs automatically</label>
        <label class="check"><input type="radio" name="mode" checked={ui.settings.mode === 'hotkey'} onchange={() => act(api.SetMode('hotkey'))} />Only when I press a shortcut</label>
        {#if ui.settings.mode === 'hotkey'}
          <div class="row"><span class="mono">{recording ? 'Press the new shortcut (Esc cancels)' : ui.settings.hotkey}</span>
            <button class="btn small" onclick={() => (recording = !recording)}>{recording ? 'Cancel' : 'Record'}</button></div>
          {#if ui.settings.hotkeyError}<p class="bad">{ui.settings.hotkeyError}</p>{/if}
        {/if}
        <label class="check"><input type="checkbox" checked={ui.settings.sendStats} onchange={(e) => toggle(api.SetSendStats(e.currentTarget.checked), e.currentTarget)} />Send accuracy and other run stats</label>
        <p class="label">Shots, hits, accuracy, damage, time to kill, target size, in-game sensitivity, FOV and resolution. Only you can see them.</p>
        <label class="check"><input type="checkbox" checked={ui.settings.autoRotate} onchange={(e) => toggle(api.SetAutoRotate(e.currentTarget.checked), e.currentTarget)} />Rotate between scenarios, as the website does</label>
        <p class="label">Off: Play Auto and Up next finish every run of a scenario before the next one, top to bottom. On: they take a group of scenarios one run each in turn.</p>
        <label class="check"><input type="checkbox" checked={ui.settings.sound} onchange={(e) => toggle(api.SetSound(e.currentTarget.checked), e.currentTarget)} />Sounds</label>
        <label class="check"><input type="checkbox" checked={ui.settings.toasts} onchange={(e) => toggle(api.SetToasts(e.currentTarget.checked), e.currentTarget)} />Notifications</label>
        <label class="check"><input type="checkbox" checked={ui.settings.autostart} onchange={(e) => toggle(api.SetAutostart(e.currentTarget.checked), e.currentTarget)} />Start with Windows</label>
      </section>
      <section class="card col" style="gap:8px">
        <h2>This device</h2>
        <div class="muted">Signed in as @{ui.user.username}. It can send runs and read and edit your training, notes and profile.</div>
        <div class="row">
          <button class="btn danger" onclick={disconnect}>Sign out</button>
          <button class="btn small" onclick={() => act(api.OpenSite('/settings'))}>Account settings on the website</button>
          <button class="btn small" onclick={() => act(api.OpenLogFolder())}>Open log folder</button>
        </div>
        <label class="field">Server<input type="url" spellcheck="false" value={ui.server} onchange={(e) => act(api.SetServer(e.currentTarget.value))} /></label>
        <div class="label">Version {ui.version}</div>
      </section>
    </div>
  </div>
  {#if catalog}<SensList {catalog} />{/if}
</div>
