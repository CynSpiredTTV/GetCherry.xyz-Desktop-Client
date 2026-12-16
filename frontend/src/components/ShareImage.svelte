<script lang="ts">
  // The ladder's share image: drawn by the website's own code, then saved or copied. It is only made in this
  // window; nothing is uploaded.
  import { api } from '../lib/api';
  import { app, say } from '../lib/state.svelte';
  import { drawShot, shotTitle, toBlob } from '../site/shot.draw.js';
  import Modal from './Modal.svelte';

  // opts is what the website's ladder hands to its share dialog
  let { opts, close }: { opts: any; close: () => void } = $props();

  let image = $state(''); // a data: link, the one kind of generated image the window may show
  let blob: Blob | null = null;
  let note = $state('Drawing the image…');
  let done = $state('');
  let busy = $state(false);

  // the options are fixed for as long as the dialog is open
  // svelte-ignore state_referenced_locally
  const title = shotTitle(opts) as { file: string; what: string };

  async function draw() {
    try {
      const avatar = await api.Avatar();
      // the address printed on the image is your public profile on the server you are signed in to
      const link = `${new URL(app.ui!.server).host}/u/${opts.user.username}`;
      const canvas = await drawShot({ ...opts, user: { ...opts.user, avatar }, link });
      const missing = !!opts.user.avatar && (!avatar || (canvas as any).avatarMissing);
      blob = (await toBlob(canvas)) as Blob;
      image = canvas.toDataURL('image/png');
      canvas.width = canvas.height = 0;
      note = missing ? 'Your avatar could not be loaded, so the image shows initials instead.' : '';
    } catch (e) {
      console.error(e);
      note = 'The image could not be drawn. Close this and try again.';
    }
  }
  draw();

  async function save() {
    busy = true;
    done = '';
    try {
      const saved = await api.SaveImage(title.file, image);
      if (saved.problem) say(saved.problem);
      else if (saved.path) done = `Saved to ${saved.path}`;
    } catch (e) {
      say(String(e));
    }
    busy = false;
  }

  async function copy() {
    done = '';
    try {
      await navigator.clipboard.write([new ClipboardItem({ 'image/png': blob! })]);
      done = 'Copied. Paste it anywhere.';
    } catch (e) {
      console.error(e);
      say("Windows didn't let the app copy the image. Use Download PNG instead.");
    }
  }
</script>

<Modal title={opts.mode === 'day' ? 'Share these sessions' : 'Share high scores'} {close} wide>
  <p class="muted">{title.what}. The image has your name, rank and profile link on it.</p>
  <div class="preview">
    {#if image}<img src={image} alt="Your ladder, {title.what.toLowerCase()}" />{/if}
  </div>
  {#if note}<p class="label" role="status">{note}</p>{/if}
  <div class="modal-foot">
    <span class="row wrap">
      <button class="btn primary sm" disabled={!image || busy} onclick={save}>Download PNG</button>
      <button class="btn sm" disabled={!image} onclick={copy}>Copy image</button>
      <button class="btn sm" onclick={close}>Close</button>
    </span>
    <span class="right good" role="status">{done}</span>
  </div>
</Modal>

<style>
  .preview { min-height: 120px; max-height: calc(100vh - 270px); overflow-y: auto; border: 1px solid var(--line-2); border-radius: var(--r-sm); background: var(--bg-2); }
  img { display: block; width: 100%; height: auto; }
</style>
