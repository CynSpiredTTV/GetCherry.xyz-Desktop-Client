// @ts-nocheck
// Copied unchanged from the Cherry site (public/js/h.js), multi-benchmark build, uncommitted. Do not edit here: copy it again.
// Tiny DOM helpers used by every page.
export function h(tag, props, ...kids) {
  const el = tag === 'svg' || props?.svg ? document.createElementNS('http://www.w3.org/2000/svg', tag) : document.createElement(tag);
  for (const [k, v] of Object.entries(props || {})) {
    if (v == null || v === false || k === 'svg') continue;
    if (k.startsWith('on') && typeof v === 'function') el.addEventListener(k.slice(2).toLowerCase(), v);
    else if (k === 'style' && typeof v === 'object') for (const [sk, sv] of Object.entries(v)) { if (sv != null) el.style.setProperty(sk, sv); }
    else if (k === 'html') el.innerHTML = v;
    else if (k === 'value' && 'value' in el) el.value = v;
    else el.setAttribute(k, v === true ? '' : v);
  }
  add(el, kids);
  return el;
}
function add(el, kids) {
  for (const k of kids) {
    if (k == null || k === false) continue;
    if (Array.isArray(k)) add(el, k);
    else el.append(k instanceof Node ? k : String(k));
  }
}
// SVG element shorthand
export const s = (tag, props, ...kids) => h(tag, { ...props, svg: true }, ...kids);

export const fmt = (n) => (n == null || Number.isNaN(n) ? '–' : Math.round(n).toLocaleString('en-GB'));
export const signed = (n) => (n > 0 ? `+${fmt(n)}` : n < 0 ? `−${fmt(-n)}` : '0');
export const pct = (x) => `${Math.round(x * 100)}%`;
export const plural = (n, one, many = `${one}s`) => `${fmt(n)} ${n === 1 ? one : many}`;

const DAYS = ['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat'];
const MONTHS = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];
const d0 = (s) => new Date(`${s}T12:00:00`);
export const dayName = (s) => DAYS[d0(s).getDay()];
export const shortDate = (s) => { const d = d0(s); return `${d.getDate()} ${MONTHS[d.getMonth()]}`; };
export const longDate = (s) => `${dayName(s)} ${shortDate(s)}`;
export const weekday = (s) => (d0(s).getDay() + 6) % 7; // Monday = 0

export function ago(ts, now = Date.now()) {
  const m = Math.max(0, Math.round((now - ts) / 6e4));
  if (m < 1) return 'just now';
  if (m < 60) return `${m} min ago`;
  const hr = Math.round(m / 60);
  if (hr < 24) return `${hr} h ago`;
  const d = Math.round(hr / 24);
  return d === 1 ? 'yesterday' : `${d} days ago`;
}

// A pill segmented control. options: [[value, label], ...]
export function seg(options, value, onChange, label) {
  return h('div', { class: 'seg', role: 'group', 'aria-label': label },
    options.map(([v, l]) => h('button', { type: 'button', class: v === value ? 'on' : null, 'aria-pressed': String(v === value), onclick: () => onChange(v) }, l)));
}

let toastTimer;
export function toast(msg, kind = '') {
  let t = document.getElementById('toast');
  if (!t) { t = h('div', { id: 'toast', role: 'status', 'aria-live': 'polite' }); document.body.append(t); }
  t.className = `show ${kind}`;
  t.replaceChildren(...(Array.isArray(msg) ? msg : [msg]));
  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => { t.className = ''; }, 3200);
}

export const initials = (name) => String(name || '').replace(/[^A-Za-z0-9]/g, '').slice(0, 2).toUpperCase() || '?';
// Initials on a tinted disc; with an image link the picture sits on top and the initials show if it fails to load.
export function avatar(name, hue, size = 32, src = null) {
  const el = h('span', { class: 'ava', 'aria-hidden': 'true', style: { '--hue': hue ?? 350, width: `${size}px`, height: `${size}px`, 'font-size': `${Math.round(size * 0.38)}px` } }, initials(name));
  if (src) {
    const img = h('img', { src, alt: '', loading: 'lazy', referrerpolicy: 'no-referrer', width: size, height: size });
    img.addEventListener('error', () => img.remove());
    el.append(img);
  }
  return el;
}

// A dialog over the page. Returns close(); Escape or a click outside closes it unless locked.
export function modal(content, { label = 'Dialog', locked = false, onClose } = {}) {
  const prev = document.activeElement;
  const card = h('div', { class: 'card', role: 'dialog', 'aria-modal': 'true', 'aria-label': label, tabindex: '-1' }, content);
  const wrap = h('div', { class: 'modal' }, card);
  const close = () => { wrap.remove(); document.removeEventListener('keydown', esc); prev?.focus?.(); onClose?.(); };
  const esc = (e) => { if (e.key === 'Escape' && !locked) close(); };
  wrap.addEventListener('click', (e) => { if (e.target === wrap && !locked) close(); });
  document.addEventListener('keydown', esc);
  document.body.append(wrap);
  (card.querySelector('input, select, textarea, button') || card).focus();
  return close;
}
