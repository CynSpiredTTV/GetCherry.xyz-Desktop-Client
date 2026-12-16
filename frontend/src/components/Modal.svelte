<script lang="ts">
  import type { Snippet } from 'svelte';
  import Icon from './Icon.svelte';
  let { title, close, wide = false, children }: { title: string; close: () => void; wide?: boolean; children: Snippet } = $props();

  // a native dialog keeps focus inside and closes on Escape
  const open = (node: HTMLDialogElement) => {
    node.showModal();
    return () => node.close();
  };
</script>

<dialog {@attach open} aria-label={title} class:wide class="modal" oncancel={(e) => { e.preventDefault(); close(); }}
  onmousedown={(e) => { if (e.target === e.currentTarget) close(); }}>
  <div class="modal-head">
    <h2>{title}</h2>
    <button class="icon-btn sm" aria-label="Close" onclick={close}><Icon name="x" cls="sm" /></button>
  </div>
  <div class="modal-body">
    {@render children()}
  </div>
</dialog>

<style>
  dialog { margin: auto; max-width: calc(100vw - 40px); max-height: calc(100vh - 40px); padding: 0; color: var(--ink); }
  dialog.wide { max-width: min(760px, calc(100vw - 40px)); }
  dialog::backdrop { background: #090709cc; }
  .modal-head { align-items: center; }
</style>
