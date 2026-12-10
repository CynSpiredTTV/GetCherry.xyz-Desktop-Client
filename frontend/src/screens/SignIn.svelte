<script lang="ts">
  import { api } from '../lib/api';
  import { act, app } from '../lib/state.svelte';

  const ui = $derived(app.ui!);
  let busy = $state(false);
  async function connect() {
    busy = true;
    await act(api.StartLink());
    busy = false;
  }
</script>

<div style="height:100%;overflow-y:auto;display:flex;justify-content:center;padding:32px 20px">
  <main style="width:100%;max-width:480px;display:flex;flex-direction:column;align-items:center;gap:16px;text-align:center;margin:auto">
    <img src="/img/cherry.svg" alt="" width="72" height="72" />
    <h1>Connect Cherry Desktop</h1>
    {#if ui.devServer}<p class="bad">Development server: {ui.server}</p>{/if}

    {#if ui.link}
      <p class="muted">Approve this code in your browser. There is nothing to type or paste.</p>
      <div class="card big" aria-label="Your code" style="padding:16px 30px;letter-spacing:3px;font-size:36px">{ui.link.code}</div>
      <button class="btn primary" style="width:100%;min-height:46px" onclick={() => act(api.OpenApproval())}>Open the approval page</button>
      <div class="row accent" role="status"><span class="dot accent"></span>Waiting for you to approve. The code lasts 10 minutes.</div>
      <button class="btn small" onclick={() => act(api.CancelLink())}>Cancel</button>
    {:else}
      <p class="muted">Your browser opens, you approve a code on Cherry, and you're in.</p>
      <button class="btn primary" style="width:100%;min-height:46px" disabled={busy} onclick={connect}>Connect</button>
      {#if ui.linkError}<p class="bad" role="alert">{ui.linkError}</p>{/if}
    {/if}

    <section class="card" style="width:100%;text-align:left">
      <h2>Cherry Desktop will ask to</h2>
      <ul class="muted" style="padding-left:18px">
        <li>send the runs you play</li>
        <li>show your plan, history and progress</li>
        <li>edit your runs and plan</li>
        <li>read and write your private notes</li>
        <li>change your profile and difficulty</li>
      </ul>
    </section>
    <p class="label">No account yet? You can sign up on the same page.</p>

    <details style="width:100%;text-align:left">
      <summary class="label" style="cursor:pointer">Advanced</summary>
      <label class="field" style="margin-top:8px">Server
        <input type="url" spellcheck="false" value={ui.server} onchange={(e) => act(api.SetServer(e.currentTarget.value))} />
      </label>
    </details>
  </main>
</div>
