<script lang="ts">
  import type { Snippet } from 'svelte';
  let { title, close, wide = false, children }: { title: string; close: () => void; wide?: boolean; children: Snippet } = $props();

  // a native dialog keeps focus inside and closes on Escape
  const open = (node: HTMLDialogElement) => {
    node.showModal();
    return () => node.close();
  };
</script>

<dialog {@attach open} aria-label={title} style="width:{wide ? 720 : 420}px" oncancel={(e) => { e.preventDefault(); close(); }}
  onmousedown={(e) => { if (e.target === e.currentTarget) close(); }}>
  <div class="box">
    <h2>{title}</h2>
    {@render children()}
  </div>
</dialog>

<style>
  dialog { margin: auto; max-width: calc(100vw - 40px); max-height: calc(100vh - 40px); padding: 0; background: var(--surface); color: var(--ink); border: 1px solid var(--line-2); border-radius: var(--r); }
  dialog::backdrop { background: #000a; }
  .box { padding: 18px; display: flex; flex-direction: column; gap: 12px; }
</style>
