// @ts-nocheck
// Not from the site. The pieces of the website's parts.js that its ladder uses.
import { h } from './h.js';
import * as store from './store.js';

export const cx = (...a) => a.filter(Boolean).join(' ');
export const redraw = () => window.dispatchEvent(new Event('redraw'));
export const subnav = () => null; // the app has its own sidebar
export function rankChip(idx, B = store.S.B, cls = 'rk') {
  return h('span', { class: cls, style: { '--c': store.rcolor(idx, B) } }, store.rname(idx, B));
}
