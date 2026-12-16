<script lang="ts">
  // The mockup's line-icon set, kept in one sprite so every screen draws the same shapes.
  let { name, cls = '', size }: { name: string; cls?: string; size?: number } = $props();
  const style = $derived(size ? `width:${size}px;height:${size}px` : '');
</script>

<svg class="ic {cls}" style={style} aria-hidden="true"><use href="#i-{name}" /></svg>

<svg xmlns="http://www.w3.org/2000/svg" style="display:none" aria-hidden="true">
  <symbol id="i-monitor" viewBox="0 0 24 24"><rect x="3.5" y="4.5" width="17" height="11.5" rx="2" /><path d="M8.5 20h7M12 16v4" /></symbol>
  <symbol id="i-progress" viewBox="0 0 24 24"><path d="M4 19V5M4 19h16M7 15l4-4 3 2 5-6" /><circle cx="19" cy="7" r="1.3" fill="currentColor" stroke="none" /></symbol>
  <symbol id="i-import" viewBox="0 0 24 24"><path d="M12 4v11m0 0-4-4m4 4 4-4M4 17v2.5h16V17" /></symbol>
  <symbol id="i-stop" viewBox="0 0 24 24"><rect x="6.5" y="6.5" width="11" height="11" rx="1.5" fill="currentColor" stroke="none" /></symbol>
  <symbol id="i-windows" viewBox="0 0 24 24"><path d="M4.5 5.5 11 4.6v6.8H4.5zM12.5 4.4 19.5 3.4v8H12.5zM4.5 12.8H11v6.8l-6.5-.9zM12.5 12.8h7v8l-7-1z" /></symbol>
  <symbol id="i-download" viewBox="0 0 24 24"><path d="M12 4v11m0 0-4-4m4 4 4-4M5 20h14" /></symbol>
  <symbol id="i-arrow" viewBox="0 0 24 24"><path d="M5 12h14m0 0-5-5m5 5-5 5" /></symbol>
  <symbol id="i-log" viewBox="0 0 24 24"><path d="M6 3.5h8l4 4v13H6zM14 3.5v4h4M9 12h6M9 15.5h6" /></symbol>
  <symbol id="i-wifi-off" viewBox="0 0 24 24"><path d="M4 9.5a12 12 0 0 1 5.2-2.9M14.8 7.2A12 12 0 0 1 20 9.5M7 13a7.5 7.5 0 0 1 2.3-1.6M14.7 11.8A7.5 7.5 0 0 1 17 13M10 16.3a3 3 0 0 1 4 0M12 19.5h.01M4 4l16 16" /></symbol>
  <symbol id="i-search" viewBox="0 0 24 24"><circle cx="10.5" cy="10.5" r="6.5" /><path d="m16 16 4.5 4.5" /></symbol>
  <symbol id="i-trash" viewBox="0 0 24 24"><path d="M4.5 7h15M9 7V4.8h6V7m-8 0 .8 12.2h8.4L17 7M10 10.5v5.5m4-5.5v5.5" /></symbol>
  <symbol id="i-shield" viewBox="0 0 24 24"><path d="M12 3.5 19 6v5.5c0 4.2-2.8 7.3-7 9-4.2-1.7-7-4.8-7-9V6z" /><path d="m9 12 2.2 2.2L15.2 10" /></symbol>
  <symbol id="i-plus" viewBox="0 0 24 24"><path d="M12 5v14M5 12h14" /></symbol>
  <symbol id="i-chev" viewBox="0 0 24 24"><path d="m7 10 5 5 5-5" /></symbol>
  <symbol id="i-clock" viewBox="0 0 24 24"><circle cx="12" cy="12" r="8.5" /><path d="M12 7.5V12l3 1.8" /></symbol>
  <symbol id="i-share" viewBox="0 0 24 24"><path d="M12 15V4m0 0L8 8m4-4 4 4M5 13v6h14v-6" /></symbol>
  <symbol id="i-update" viewBox="0 0 24 24"><path d="M12 4v10m0-10L8 8m4-4 4 4M5 15v4h14v-4" /></symbol>
  <symbol id="i-left" viewBox="0 0 24 24"><path d="m14 7-5 5 5 5" /></symbol>
  <symbol id="i-play" viewBox="0 0 24 24"><path d="M8 5.5v13l10-6.5z" fill="currentColor" stroke="none" /></symbol>
  <symbol id="i-x" viewBox="0 0 24 24"><path d="m6 6 12 12M18 6 6 18" /></symbol>
  <symbol id="i-settings" viewBox="0 0 24 24"><circle cx="12" cy="12" r="3" /><path d="M12 2.8v2.3m0 13.8v2.3M4.5 12H2.2m19.6 0h-2.3M6.7 6.7 5.1 5.1m13.8 13.8-1.6-1.6m0-10.6 1.6-1.6M5.1 18.9l1.6-1.6" /></symbol>
  <symbol id="i-check" viewBox="0 0 24 24"><path d="m5 12.5 4.5 4.5L19 7" /></symbol>
  <symbol id="i-star" viewBox="0 0 24 24"><path d="m12 4 2.4 5 5.4.7-3.9 3.8.9 5.4-4.8-2.6-4.8 2.6.9-5.4L4.2 9.7 9.6 9z" /></symbol>
  <symbol id="i-info" viewBox="0 0 24 24"><circle cx="12" cy="12" r="9" /><path d="M12 11v5m0-8.2v.2" /></symbol>
  <symbol id="i-today" viewBox="0 0 24 24"><circle cx="12" cy="12" r="8.5" /><circle cx="12" cy="12" r="4" /><path d="M12 2v2.5M12 19.5V22M2 12h2.5M19.5 12H22" /></symbol>
  <symbol id="i-user" viewBox="0 0 24 24"><circle cx="12" cy="8" r="4" /><path d="M4.5 20c.8-3.8 3.7-5.8 7.5-5.8s6.7 2 7.5 5.8" /></symbol>
  <symbol id="i-external" viewBox="0 0 24 24"><path d="M13 5h6v6m0-6-9 9M11 5H6a2 2 0 0 0-2 2v11a2 2 0 0 0 2 2h11a2 2 0 0 0 2-2v-5" /></symbol>
  <symbol id="i-refresh" viewBox="0 0 24 24"><path d="M20 7v5h-5M4 17v-5h5M6.1 8.2A7 7 0 0 1 19 9.5M17.9 15.8A7 7 0 0 1 5 14.5" /></symbol>
  <symbol id="i-history" viewBox="0 0 24 24"><path d="M4.5 12a7.5 7.5 0 1 0 2.2-5.3L4 9.4M4 4.5v5h5M12 8v4.5l3 1.8" /></symbol>
  <symbol id="i-folder" viewBox="0 0 24 24"><path d="M3.5 7.5a2 2 0 0 1 2-2h4l2 2h7a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2h-13a2 2 0 0 1-2-2z" /></symbol>
  <symbol id="i-copy" viewBox="0 0 24 24"><rect x="8" y="8" width="11" height="11" rx="2" /><path d="M16 8V6a2 2 0 0 0-2-2H6a2 2 0 0 0-2 2v8a2 2 0 0 0 2 2h2" /></symbol>
  <symbol id="i-ladder" viewBox="0 0 24 24"><path d="M4 19V5m5.3 14V5m5.4 14V5m5.3 14V5M4 8h16M4 12h16M4 16h16" /></symbol>
  <symbol id="i-scenarios" viewBox="0 0 24 24"><circle cx="12" cy="12" r="7.5" /><circle cx="12" cy="12" r="2" /><path d="M12 2v2M12 20v2M2 12h2M20 12h2" /></symbol>
  <symbol id="i-wifi" viewBox="0 0 24 24"><path d="M4 9.5a12 12 0 0 1 16 0M7 13a7.5 7.5 0 0 1 10 0M10 16.3a3 3 0 0 1 4 0M12 19.5h.01" /></symbol>
  <symbol id="i-sync" viewBox="0 0 24 24"><path d="M20 7v5h-5M4 17v-5h5M6.1 8.2A7 7 0 0 1 19 9.5M17.9 15.8A7 7 0 0 1 5 14.5" /></symbol>
  <symbol id="i-target" viewBox="0 0 24 24"><circle cx="12" cy="12" r="8.5" /><circle cx="12" cy="12" r="4.5" /><circle cx="12" cy="12" r="1" /></symbol>
  <symbol id="i-pause" viewBox="0 0 24 24"><path d="M9 6v12M15 6v12" stroke-width="2.2" /></symbol>
  <symbol id="i-right" viewBox="0 0 24 24"><path d="m10 7 5 5-5 5" /></symbol>
</svg>

<style>
  :global(.ic) { width: 18px; height: 18px; fill: none; stroke: currentColor; stroke-width: 1.7; stroke-linecap: round; stroke-linejoin: round; flex: none; }
  :global(.ic.sm) { width: 15px; height: 15px; }
  :global(.ic.lg) { width: 22px; height: 22px; }
  :global(.ic.fill) { fill: currentColor; stroke: none; }
</style>
