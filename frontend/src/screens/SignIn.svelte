<script lang="ts">
  import { api } from '../lib/api';
  import { act, app } from '../lib/state.svelte';
  import Icon from '../components/Icon.svelte';
  import UpdateNote from '../components/UpdateNote.svelte';

  const ui = $derived(app.ui!);
  let busy = $state(false);
  async function connect() {
    busy = true;
    await act(api.StartLink());
    busy = false;
  }
</script>

<div class="signin-page">
  <div class="signin-shell">
    <section class="signin-story">
      <div class="story-brand">
        <img src="/img/cherry.svg" alt="" />
        <span>Cherry</span><em>Desktop</em>
      </div>

      <div class="story-copy">
        <div class="story-kicker"><i></i>Your whole training day · one window</div>
        <h1>Open KovaaK's.<br />Cherry handles <span>the rest.</span></h1>
        <p>Play each task straight from your plan. Your scores land in Cherry as you finish, ranked against your best, with nothing to copy over.</p>
        <ul class="story-points">
          <li><span class="tick"><Icon name="check" /></span>Play any task, or let Play Auto move through the session</li>
          <li><span class="tick"><Icon name="check" /></span>Every benchmark keeps its own plan, runs and rank</li>
          <li><span class="tick"><Icon name="check" /></span>Stays in step with the website while it is open</li>
        </ul>
      </div>

      <div class="story-preview" aria-hidden="true">
        <div class="mini-window">
          <div class="mini-window-bar"><i></i><i></i><i></i><span>Cherry Desktop — Today</span></div>
          <div class="mini-window-body">
            <div class="mini-rail"><i></i><i class="on"></i><i></i><i></i><i></i></div>
            <div class="mini-content">
              <div class="mini-plan">
                <div class="mp-head"></div>
                <div class="mp-row record"><i></i><b></b><small></small></div>
                <div class="mp-row"><i></i><b></b><small></small></div>
                <div class="mp-row"><i></i><b style="width:62%"></b><small></small></div>
                <div class="mp-row"><i></i><b style="width:42%"></b><small></small></div>
              </div>
              <div class="mini-cockpit">
                <small>Up next</small>
                <b>Whisphere<br />Viscose</b>
                <div class="mc-stat"></div>
                <div class="mc-play">▶ &nbsp;Play</div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <div class="story-foot">
        <span>Version {ui.version} · Windows 10 and 11 · Portable app</span>
        {#if ui.devServer}<span class="quick-update"><i></i>{ui.server}</span>{:else}<span class="quick-update"><i></i>Open source on GitHub</span>{/if}
      </div>
    </section>

    <section class="signin-panel">
      <div class="signin-stack">
        <UpdateNote signin />

        <div class="connect-card">
          <div class="connect-steps">
            <span class:done={!!ui.link}><b>{#if ui.link}✓{:else}1{/if}</b> Connect</span><i class="ln"></i>
            <span class:on={!!ui.link}><b>2</b> Approve</span><i class="ln"></i>
            <span><b>3</b> Ready</span>
          </div>

          {#if ui.link}
            <h2>Approve this PC in your browser</h2>
            <p class="lead">Your browser is open on Cherry. Check that this code matches, then press <b class="strong">Approve this PC</b>. There is nothing to type or paste back here.</p>

            <div class="code-box">
              <div>
                <div class="code-value">{ui.link.code}</div>
                <small>One-time code for Cherry Desktop on this PC</small>
              </div>
              <div class="qr" aria-hidden="true"></div>
            </div>

            <button class="btn primary lg block" onclick={() => act(api.OpenApproval())}>Open the approval page <Icon name="external" cls="sm" /></button>
            <div class="waiting-line" role="status"><span class="pulse"></span>Waiting for you to approve. The code lasts 10 minutes.</div>

            <div class="state-row" style="justify-content:space-between">
              <span class="dim tiny">Opened the wrong page?</span>
              <button class="btn xs ghost" onclick={() => act(api.CancelLink())}>Cancel</button>
            </div>
          {:else}
            <h2>Approve this PC in your browser</h2>
            <p class="lead">Press Connect and your browser opens. Approve this PC on Cherry and you are in — no key to copy or paste.</p>

            {#if ui.linkError}<div class="note-box bad" role="alert" style="margin:13px 0 12px">{ui.linkError}</div>{/if}

            <button class="btn primary lg block" style="margin-top:15px" disabled={busy} onclick={connect}>Connect</button>
            <div class="waiting-line"><span class="pulse"></span>The code lasts 10 minutes. Nothing is sent until you approve.</div>
          {/if}

          <details class="signin-advanced">
            <summary>Advanced · server</summary>
            <div class="adv-body">
              <label class="field"><span>Server</span><input type="url" value={ui.server} spellcheck="false" onchange={(e) => act(api.SetServer(e.currentTarget.value))} /></label>
              <p class="tiny dim" style="margin-top:6px">Only change this to connect to another Cherry server, such as a local test copy.</p>
              {#if ui.devServer}<p class="tiny bad" style="margin-top:4px">Development server: {ui.server}</p>{/if}
            </div>
          </details>
        </div>

        <div class="perm-card">
          <h3>Cherry Desktop will be able to</h3>
          <div class="perm-grid">
            <div class="perm-item"><Icon name="check" />Send the runs you play</div>
            <div class="perm-item"><Icon name="check" />Show your plan, history and progress</div>
            <div class="perm-item"><Icon name="check" />Edit your runs and plan</div>
            <div class="perm-item"><Icon name="check" />Read and write your private notes</div>
            <div class="perm-item"><Icon name="check" />Change your profile and difficulty</div>
            <div class="perm-item"><Icon name="check" />See your benchmark list</div>
          </div>
          <div class="note-box" style="margin-top:11px;display:flex;gap:7px;align-items:flex-start">
            <Icon name="shield" cls="sm" />
            <span>Your sign-in key is kept in Windows Credential Manager. Cherry Desktop only reads your KovaaK's folder and never changes it. Remove this PC any time under <b class="strong">Settings › Connected devices</b> on the website.</span>
          </div>
        </div>

        <div class="signin-note">
          <span>No Cherry account yet? You can create one on the same page.</span>
          <a href="#signup" onclick={(e) => { e.preventDefault(); act(api.OpenSite('/signup')); }}>Sign up on Cherry →</a>
        </div>
      </div>
    </section>
  </div>
</div>

<style>
  /* the sign-in screen fills the window and scrolls on its own, since it has no rail */
  .signin-page { height: 100%; overflow-y: auto; }
  .signin-shell { min-height: 100%; }
  .story-preview { width: 100%; }
  .qr { position: relative; }
  .perm-item :global(.ic) { color: var(--good); stroke-width: 2.2; }
  .note-box b { font-weight: 500; }
  @media (max-width: 980px) { .signin-shell { grid-template-columns: 1fr; } }
</style>
