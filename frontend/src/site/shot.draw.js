// @ts-nocheck
// Copied unchanged from the Cherry site (public/js/shot.js), multi-benchmark build, uncommitted. Do not edit here: copy it again.
// Share image of a ladder: the whole board drawn on a canvas, with the player, their rank and their profile link.
// Two kinds, matching what the profile is showing: high scores, or day by day for the chosen sessions.
// Drawn in the browser so it uses the site's own fonts and only what the profile already shows publicly.
import { h, fmt, signed, shortDate, modal, toast } from './h.js';
import * as store from './store.js';
import { pos, rangeInfo, short, num } from './board.js';

const C = {
  bg: '#151115', bg2: '#0f0c0f', surface: '#1c171c', raise: '#262026', line: '#342c33', line2: '#4a3f48',
  ink: '#f3ede9', ink2: '#c4b9ba', ink3: '#8d8186', cherry: '#e0314b', cherryInk: '#ff8d9e', good: '#79d391', base: '#5d5359',
  pillEmpty: '#1b171b', pillOn: '#28232a',
};
const UI = '"IBM Plex Sans", system-ui, sans-serif';
const DISPLAY = '"Bricolage Grotesque", "IBM Plex Sans", system-ui, sans-serif';
const W = 1680;
const PAD = 44;
const ROW = 34;
const PILL_H = 26;
const SK = 9;
const GAP = 4;
// columns, left to right
const CAT_W = 30; const SUB_W = 30; const NAME_W = 330;
const X_CAT = PAD; const X_SUB = X_CAT + CAT_W + 4; const X_NAME = X_SUB + SUB_W + 14; const X_SCORE = X_NAME + NAME_W;
// The score columns' right edges. High scores: Best, Next. Day by day: Before, After.
const colsFor = (day) => {
  const w = 210;
  const x = X_SCORE + w + 14;
  return { right: day ? [X_SCORE + 115, X_SCORE + w] : [X_SCORE + w - 56, X_SCORE + w], X_PILLS: x, PILLS_W: W - PAD - x };
};

const lum = (hex) => { const n = parseInt(hex.slice(1), 16); return (0.299 * (n >> 16) + 0.587 * ((n >> 8) & 255) + 0.114 * (n & 255)) / 255; };
const alpha = (hex, a) => `${hex}${Math.round(a * 255).toString(16).padStart(2, '0')}`;

// what the image is for: the file name, the alt text and the line under the name
export function shotTitle({ user, mode, hist, range }) {
  if (mode !== 'day') return { file: `cherry-${user.username}-high-scores.png`, what: 'High scores' };
  const [a, b] = range; const A = hist.days[a]; const Z = hist.days[b];
  return a === b
    ? { file: `cherry-${user.username}-${A.label}.png`, what: `Day by day, ${A.label} (${shortDate(A.date)})` }
    : { file: `cherry-${user.username}-${A.label}-${Z.label}.png`, what: `Day by day, ${A.label} to ${Z.label} (${shortDate(A.date)} to ${shortDate(Z.date)})` };
}

async function fontsReady() {
  if (!document.fonts) return;
  await Promise.all(['400 15px "IBM Plex Sans"', '500 15px "IBM Plex Sans"', '600 15px "IBM Plex Sans"', '700 30px "Bricolage Grotesque"', '800 30px "Bricolage Grotesque"']
    .map((f) => document.fonts.load(f).catch(() => null)));
}

// An image that fails or would taint the canvas comes back as null, and the caller draws something else.
function loadImage(src, cors) {
  return new Promise((done) => {
    if (!src) return done(null);
    const img = new Image();
    if (cors) { img.crossOrigin = 'anonymous'; img.referrerPolicy = 'no-referrer'; }
    const t = setTimeout(() => done(null), 4000);
    img.onload = () => { clearTimeout(t); done(img); };
    img.onerror = () => { clearTimeout(t); done(null); };
    img.src = src;
  });
}

function fit(ctx, text, maxW) {
  if (ctx.measureText(text).width <= maxW) return text;
  let s = text;
  while (s.length > 1 && ctx.measureText(`${s}…`).width > maxW) s = s.slice(0, -1);
  return `${s.trimEnd()}…`;
}

function para(ctx, x, y, w, h, sk) {
  ctx.beginPath();
  ctx.moveTo(x + sk, y); ctx.lineTo(x + w, y); ctx.lineTo(x + w - sk, y + h); ctx.lineTo(x, y + h); ctx.closePath();
}

function roundRect(ctx, x, y, w, h, r) {
  ctx.beginPath();
  if (ctx.roundRect) ctx.roundRect(x, y, w, h, r);
  else { ctx.moveTo(x + r, y); ctx.arcTo(x + w, y, x + w, y + h, r); ctx.arcTo(x + w, y + h, x, y + h, r); ctx.arcTo(x, y + h, x, y, r); ctx.arcTo(x, y, x + w, y, r); ctx.closePath(); }
}

// Text that runs bottom to top inside a band, shrunk or cut to fit its height.
function vertical(ctx, text, cx, cy, maxLen, size, weight, family, color) {
  let fs = size;
  ctx.font = `${weight} ${fs}px ${family}`;
  while (fs > 10 && ctx.measureText(text).width > maxLen) { fs -= 1; ctx.font = `${weight} ${fs}px ${family}`; }
  ctx.save();
  ctx.translate(cx, cy); ctx.rotate(-Math.PI / 2);
  ctx.fillStyle = color; ctx.textAlign = 'center'; ctx.textBaseline = 'middle';
  ctx.fillText(fit(ctx, text, maxLen), 0, 1);
  ctx.restore();
}

function avatarAt(ctx, img, name, hue, x, y, d) {
  ctx.save();
  ctx.beginPath(); ctx.arc(x + d / 2, y + d / 2, d / 2, 0, Math.PI * 2); ctx.closePath();
  ctx.fillStyle = `hsl(${hue ?? 350} 45% 34%)`; ctx.fill();
  if (img) {
    ctx.clip();
    const s = Math.min(img.naturalWidth, img.naturalHeight);
    ctx.drawImage(img, (img.naturalWidth - s) / 2, (img.naturalHeight - s) / 2, s, s, x, y, d, d);
  } else {
    const ini = String(name || '?').trim().split(/\s+/).map((p) => p[0]).join('').slice(0, 2).toUpperCase();
    ctx.fillStyle = '#fff'; ctx.font = `600 ${Math.round(d * 0.38)}px ${UI}`; ctx.textAlign = 'center'; ctx.textBaseline = 'middle';
    ctx.fillText(ini, x + d / 2, y + d / 2 + 1);
  }
  ctx.restore();
  ctx.beginPath(); ctx.arc(x + d / 2, y + d / 2, d / 2 - 1, 0, Math.PI * 2);
  ctx.strokeStyle = C.line2; ctx.lineWidth = 2; ctx.stroke();
}

// Lays out the board first so the canvas can be sized to fit it exactly.
function layout(B) {
  const cats = [...new Set(B.scenarios.map((s) => s.category))].map((c) => ({ name: c, subs: B.subList.filter((s) => s.cat === c) }));
  let y = 0;
  for (const cat of cats) {
    cat.y = y;
    for (const sub of cat.subs) { sub.y = y; sub.h = sub.scen.length * ROW; y += sub.h + 6; }
    y -= 6; cat.h = y - cat.y; y += 18;
  }
  return { cats, h: y - 18 };
}

/**
 * Draws the image and resolves to a canvas.
 * user: the public profile user; B: the benchmark; hist: { days, R0 } as the board uses it; mode 'high' or 'day';
 * range: [a, b] indexes into hist.days for day by day; link: the profile address printed on the image.
 */
export async function drawShot({ user, B, hist, mode, range, link, hue, scale = 2 }) {
  await fontsReady();
  const [logo, ava] = await Promise.all([loadImage('/img/cherry.svg', false), loadImage(user.avatar, true)]);
  const n = B.nRanks;
  const day = mode === 'day' && hist.days.length > 0;
  const info = day ? rangeInfo(B, hist, range) : null;
  const R = day ? info.after : hist.days.length ? hist.days[hist.days.length - 1].R : hist.R0;
  const name = user.display_name || user.username;
  const t = shotTitle({ user, mode: day ? 'day' : 'high', hist, range });
  const L = layout(B);

  // the session key for day by day: every session that moved something, and a count of the rest
  const keyItems = day ? info.steps.filter((s) => s.bests || s.firsts) : [];
  const quiet = day ? info.steps.length - keyItems.length : 0;

  const HEAD = 196;
  const KEY = day ? 54 : 0;
  const NAMES = 34;
  const FOOT = 70;
  const H = HEAD + KEY + NAMES + L.h + FOOT;

  const cv = document.createElement('canvas');
  cv.width = W * scale; cv.height = H * scale;
  const ctx = cv.getContext('2d');
  ctx.scale(scale, scale);
  ctx.textBaseline = 'alphabetic';

  // ground: the site background with a faint cherry glow from the top right
  ctx.fillStyle = C.bg; ctx.fillRect(0, 0, W, H);
  const glow = ctx.createRadialGradient(W * 0.86, -40, 0, W * 0.86, -40, 760);
  glow.addColorStop(0, '#e0314b2e'); glow.addColorStop(1, '#e0314b00');
  ctx.fillStyle = glow; ctx.fillRect(0, 0, W, H);

  // brand
  if (logo) ctx.drawImage(logo, PAD - 2, 26, 38, 38);
  ctx.fillStyle = C.ink; ctx.font = `800 26px ${DISPLAY}`; ctx.textAlign = 'left';
  ctx.fillText('Cherry', PAD + 44, 55);
  const bw = ctx.measureText('Cherry').width;
  ctx.fillStyle = C.ink3; ctx.font = `500 15px ${UI}`;
  ctx.fillText(B.family === 'viscose' ? `${B.label} benchmark, Viscose Benchmarks S2` : `${B.title} benchmark`, PAD + 44 + bw + 18, 54);

  // the profile link, top right, where it reads as the address of this board
  ctx.textAlign = 'right';
  ctx.font = `600 19px ${UI}`; ctx.fillStyle = C.cherryInk;
  ctx.fillText(link, W - PAD, 54);
  const lw = ctx.measureText(link).width;
  ctx.fillStyle = alpha(C.cherryInk, 0.45); ctx.fillRect(W - PAD - lw, 60, lw, 1.5);

  // identity
  const IY = 88;
  avatarAt(ctx, ava, name, hue, PAD, IY, 76);
  ctx.textAlign = 'left';
  ctx.fillStyle = C.ink; ctx.font = `700 40px ${DISPLAY}`;
  const nm = fit(ctx, name, 560);
  ctx.fillText(nm, PAD + 96, IY + 40);
  ctx.fillStyle = C.ink3; ctx.font = `400 16px ${UI}`;
  ctx.fillText([user.display_name ? `@${user.username}` : null, t.what].filter(Boolean).join(', '), PAD + 97, IY + 68);

  // the numbers on the right: overall rank as a pill, Cherry points, and what the range added
  const oc = store.rcolor(R.overall, B);
  const rn = store.rname(R.overall, B);
  ctx.font = `700 22px ${DISPLAY}`;
  const pw = ctx.measureText(rn).width + 40;
  const stats = [];
  stats.push({ k: 'Overall rank', draw: (x, y) => { roundRect(ctx, x, y - 26, pw, 38, 19); ctx.fillStyle = oc; ctx.fill(); ctx.fillStyle = lum(oc) > 0.6 ? '#1a0b10' : '#fff'; ctx.textAlign = 'center'; ctx.font = `700 22px ${DISPLAY}`; ctx.fillText(rn, x + pw / 2, y + 1); }, w: pw });
  const pts = store.pointsOf(R);
  ctx.font = `700 30px ${DISPLAY}`;
  stats.push({ k: 'Cherry points', draw: (x, y) => { ctx.fillStyle = C.ink; ctx.textAlign = 'left'; ctx.font = `700 30px ${DISPLAY}`; ctx.fillText(fmt(pts), x, y + 2); }, w: ctx.measureText(fmt(pts)).width });
  if (day) {
    const gain = pts - store.pointsOf(info.before);
    const g = gain > 0 ? signed(gain) : '0';
    stats.push({ k: 'Points gained', draw: (x, y) => { ctx.fillStyle = gain > 0 ? C.good : C.ink3; ctx.textAlign = 'left'; ctx.font = `700 30px ${DISPLAY}`; ctx.fillText(g, x, y + 2); }, w: ctx.measureText(g).width });
  } else {
    const nx = Math.min(n, R.overall + 1);
    const at = `${R.countAt[nx]} of ${R.total}`;
    stats.push({ k: `At ${store.rname(nx, B)} or higher`, draw: (x, y) => { ctx.fillStyle = C.ink; ctx.textAlign = 'left'; ctx.font = `700 30px ${DISPLAY}`; ctx.fillText(at, x, y + 2); }, w: ctx.measureText(at).width });
  }
  ctx.font = `500 13px ${UI}`;
  let sx = W - PAD;
  for (const s of stats.reverse()) {
    const w = Math.max(s.w, ctx.measureText(s.k).width);
    sx -= w;
    ctx.fillStyle = C.ink3; ctx.textAlign = 'left'; ctx.font = `500 13px ${UI}`;
    ctx.fillText(s.k, sx, IY + 22);
    s.draw(sx, IY + 58);
    sx -= 40;
  }

  let y = HEAD;
  ctx.fillStyle = C.line; ctx.fillRect(PAD, y - 16, W - PAD * 2, 1);

  // session key
  if (day) {
    ctx.font = `500 14px ${UI}`; ctx.textBaseline = 'middle';
    let kx = PAD;
    const sw = (color, label) => {
      para(ctx, kx, y + 4, 24, 12, 5); ctx.fillStyle = color; ctx.fill(); kx += 32;
      ctx.fillStyle = C.ink2; ctx.textAlign = 'left'; ctx.fillText(label, kx, y + 10); kx += ctx.measureText(label).width + 22;
    };
    sw(C.base, info.baseLabel);
    for (const s of keyItems) {
      const bits = [s.bests ? `${s.bests} best${s.bests === 1 ? '' : 's'}` : '', s.firsts ? `${s.firsts} first` : ''].filter(Boolean).join(', ');
      const label = `${s.day.label} ${shortDate(s.day.date)}, ${bits}`;
      ctx.font = `500 14px ${UI}`;
      if (kx + 32 + ctx.measureText(label).width > W - PAD) { ctx.fillStyle = C.ink3; ctx.fillText('and more', kx, y + 10); break; }
      sw(s.color, label);
    }
    if (quiet > 0 && kx < W - PAD - 200) { ctx.fillStyle = C.ink3; ctx.fillText(`${quiet} session${quiet === 1 ? '' : 's'} with no new bests`, kx, y + 10); }
    ctx.textBaseline = 'alphabetic';
    y += KEY;
  }

  // column heads: the rank names over their pills, in their own colours
  const G = colsFor(day);
  const cw = (G.PILLS_W - (n - 1) * GAP) / n;
  ctx.font = `600 12.5px ${UI}`; ctx.textAlign = 'center';
  B.ranks.forEach((rk, i) => { ctx.fillStyle = store.rcolor(i + 1, B); ctx.fillText(fit(ctx, rk.toUpperCase(), cw - 6), G.X_PILLS + i * (cw + GAP) + cw / 2, y + 16); });
  ctx.textAlign = 'left'; ctx.fillStyle = C.ink3; ctx.font = `500 12.5px ${UI}`;
  ctx.fillText('Scenario', X_NAME, y + 16);
  ctx.textAlign = 'right';
  (day ? ['Before', 'After'] : ['Best', 'Next']).forEach((t, i) => ctx.fillText(t, G.right[i], y + 16));
  y += NAMES;
  const top = y;

  for (const cat of L.cats) {
    const cy = top + cat.y;
    roundRect(ctx, X_CAT, cy, CAT_W, cat.h, 7); ctx.fillStyle = C.surface; ctx.fill();
    ctx.strokeStyle = C.line; ctx.lineWidth = 1; ctx.stroke();
    vertical(ctx, cat.name, X_CAT + CAT_W / 2, cy + cat.h / 2, cat.h - 16, 15, 700, DISPLAY, C.ink2);
    for (const sub of cat.subs) {
      const syy = top + sub.y;
      const rs = R.subByKey[sub.key];
      const sc = store.rcolor(rs.idx, B);
      roundRect(ctx, X_SUB, syy, SUB_W, sub.h, 6); ctx.fillStyle = alpha(sc, 0.16); ctx.fill();
      ctx.strokeStyle = alpha(sc, 0.5); ctx.stroke();
      vertical(ctx, sub.sub, X_SUB + SUB_W / 2, syy + sub.h / 2, sub.h - 10, 12.5, 600, UI, sc);
      sub.scen.forEach((id, k) => drawRow(ctx, B, B.scById[id], R, info, syy + k * ROW, cw, G, k === sub.scen.length - 1));
    }
  }

  // footer
  const fy = H - FOOT + 30;
  ctx.fillStyle = C.line; ctx.fillRect(PAD, fy - 22, W - PAD * 2, 1);
  ctx.textAlign = 'left'; ctx.font = `400 14px ${UI}`; ctx.fillStyle = C.ink3;
  ctx.fillText(day ? `Before is ${info.first ? `the first session, ${hist.days[0].label}` : `the best score before ${hist.days[range[0]].label}`}, after is the best by the end of ${hist.days[range[1]].label}. Grey is the before, each colour is what one session added.` : 'Each pill fills as the best score climbs through that rank. The number in a pill is the score that rank needs.', PAD, fy + 6);
  ctx.textAlign = 'right'; ctx.fillStyle = C.ink2; ctx.font = `500 14px ${UI}`;
  ctx.fillText(`Made with Cherry on ${shortDate(store.S.today)}`, W - PAD, fy + 6);
  cv.avatarMissing = !!user.avatar && !ava;
  return cv;
}

function drawRow(ctx, B, sc, R, info, y, cw, G, last) {
  const n = B.nRanks;
  const thr = sc.thresholds;
  const r = R.scen[sc.id];
  const mid = y + ROW / 2;
  if (!last) { ctx.fillStyle = '#ffffff08'; ctx.fillRect(X_NAME, y + ROW - 0.5, W - PAD - X_NAME, 1); }

  ctx.textBaseline = 'middle';
  ctx.textAlign = 'left'; ctx.font = `500 15px ${UI}`; ctx.fillStyle = C.ink;
  ctx.fillText(fit(ctx, short(sc, B), NAME_W - 14), X_NAME, mid);

  // score columns
  let segs;
  const [c1, c2] = G.right;
  ctx.textAlign = 'right';
  const put = (text, x, font, color) => { ctx.font = font; ctx.fillStyle = color; ctx.fillText(text, x, mid); };
  if (info) {
    const base = info.before.scen[sc.id].score;
    segs = [{ from: 0, to: pos(thr, base), base: true }];
    for (const s of info.steps) {
      const x = s.prev.scen[sc.id].score; const v = s.R.scen[sc.id].score;
      if (v != null && (x == null || v > x)) segs.push({ from: pos(thr, x), to: pos(thr, v), color: s.color });
    }
    const end = r.score;
    put(num(base), c1, `400 14px ${UI}`, C.ink3);
    if (end == null) { put('–', c2, `400 14px ${UI}`, C.ink3); }
    else if (base == null || end > base) put(num(end), c2, `600 15px ${UI}`, C.good);
    else put(num(end), c2, `500 15px ${UI}`, C.ink2);
  } else {
    segs = [{ from: 0, to: pos(thr, r.score), rank: true }];
    if (r.score == null) put('No runs yet', c1, `400 14px ${UI}`, C.ink3);
    else {
      put(num(r.score), c1, `600 15px ${UI}`, C.ink);
      if (r.next != null) put(`${Math.floor(r.prog * 100)}%`, c2, `600 13px ${UI}`, r.prog >= 0.7 ? '#d9a441' : C.ink3);
      else put('top', c2, `600 13px ${UI}`, store.rcolor(n, B));
    }
  }

  // pills
  const py = mid - PILL_H / 2;
  const at = pos(thr, r.score);
  for (let i = 0; i < n; i++) {
    const px = G.X_PILLS + i * (cw + GAP);
    const full = Math.min(1, Math.max(0, at - i));
    const state = full >= 1 ? 'on' : full > 0 ? 'part' : null;
    const c = store.rcolor(i + 1, B);
    ctx.save();
    para(ctx, px, py, cw, PILL_H, SK); ctx.fillStyle = state ? C.pillOn : C.pillEmpty; ctx.fill();
    ctx.clip();
    let coloured = false;
    for (const s of segs) {
      const lo = Math.min(1, Math.max(0, s.from - i)); const hi = Math.min(1, Math.max(0, s.to - i));
      if (hi <= lo) continue;
      if (!s.base) coloured = true;
      ctx.fillStyle = s.base ? C.base : s.rank ? (state === 'part' ? mix70(c) : c) : s.color;
      const left = px + lo * cw - SK;
      para(ctx, left, py, (hi - lo) * cw + SK, PILL_H, SK); ctx.fill();
    }
    ctx.restore();
    // the threshold, dark on a full pill in high scores, light with a shadow over colour
    const label = num(thr[i]);
    ctx.textAlign = 'center';
    let color = C.ink3; let weight = 400; let shadow = false;
    if (state === 'part') { color = '#fff'; weight = 600; shadow = true; }
    if (state === 'on') {
      if (!info) { color = '#1a1014'; weight = 600; }
      else if (coloured) { color = '#fff'; weight = 600; shadow = true; }
      else { color = C.ink2; weight = 500; }
    }
    ctx.font = `${weight} 13px ${UI}`;
    if (shadow) { ctx.shadowColor = '#000c'; ctx.shadowBlur = 3; ctx.shadowOffsetY = 1; }
    ctx.fillStyle = color; ctx.fillText(fit(ctx, label, cw - SK * 2), px + cw / 2, mid + 1);
    ctx.shadowColor = 'transparent'; ctx.shadowBlur = 0; ctx.shadowOffsetY = 0;
  }
  ctx.textBaseline = 'alphabetic';
}

// a partly filled pill uses its colour at 70% over the dark ground, like the board does
const mix70 = (hex) => {
  const a = parseInt(hex.slice(1), 16); const b = parseInt(C.bg2.slice(1), 16);
  const ch = (s) => Math.round(((a >> s) & 255) * 0.7 + ((b >> s) & 255) * 0.3);
  return `#${[16, 8, 0].map((s) => ch(s).toString(16).padStart(2, '0')).join('')}`;
};

export const toBlob = (cv) => new Promise((done, fail) => cv.toBlob((b) => (b ? done(b) : fail(new Error('The image could not be made.'))), 'image/png'));

/**
 * The share dialog: draws the image, previews it, then saves or copies it. It shows the full ladder whatever the row filter.
 * user: { username, display_name, avatar }; whose: "your" or "Name's", for the hint line.
 */
export async function openShare({ user, B, hist, mode, range, hue, whose }) {
  const t = shotTitle({ user, mode, hist, range });
  const status = h('p', { class: 'mute small', role: 'status' }, 'Drawing the image…');
  const frame = h('div', { class: 'shotprev' });
  const save = h('button', { class: 'btn primary', type: 'button', disabled: true }, 'Download PNG');
  const copy = h('button', { class: 'btn', type: 'button', disabled: true }, 'Copy image');
  // The image only ever exists in this tab. Closing the dialog drops every copy of it: the object URL,
  // the PNG blob and the canvas pixels, even if it is still being drawn at that moment.
  let url = null; let blob = null; let cv = null; let closed = false;
  const release = () => {
    closed = true;
    if (url) URL.revokeObjectURL(url);
    url = null; blob = null;
    if (cv) { cv.width = 0; cv.height = 0; cv = null; }
    frame.replaceChildren();
    save.onclick = null; copy.onclick = null;
  };
  const close = modal(h('div', { class: 'shotdlg' },
    h('h2', null, mode === 'day' ? 'Share these sessions' : 'Share high scores'),
    h('p', { class: 'mute small' }, `${t.what}. The image has ${whose} name, rank and profile link on it.`),
    frame, status,
    h('div', { class: 'row' }, save, copy, h('button', { class: 'btn quiet', type: 'button', onclick: () => close() }, 'Close'))),
  { label: 'Share image', onClose: release });
  try {
    cv = await drawShot({ user, B, hist, mode, range, link: `${location.host}/u/${user.username}`, hue });
    if (closed) { cv.width = 0; cv.height = 0; cv = null; return; }
    blob = await toBlob(cv);
  } catch (e) { if (closed) return; console.error(e); status.textContent = 'The image could not be drawn. Reload the page and try again.'; return; }
  if (closed) { blob = null; if (cv) { cv.width = 0; cv.height = 0; cv = null; } return; }
  const avatarMissing = cv.avatarMissing;
  cv.width = 0; cv.height = 0; cv = null; // the PNG blob is all that is needed from here
  url = URL.createObjectURL(blob);
  frame.append(h('img', { src: url, alt: `${user.display_name || user.username}'s ${B.title} ladder, ${t.what.toLowerCase()}` }));
  status.textContent = avatarMissing ? 'The avatar could not be loaded into the image, so it shows initials instead.' : '';
  save.disabled = false;
  save.onclick = () => { if (!url) return; const a = h('a', { href: url, download: t.file }); document.body.append(a); a.click(); a.remove(); toast('Image saved.', 'good'); };
  if (window.ClipboardItem && navigator.clipboard?.write) {
    copy.disabled = false;
    copy.onclick = async () => {
      if (!blob) return;
      try { await navigator.clipboard.write([new ClipboardItem({ 'image/png': blob })]); toast('Image copied. Paste it anywhere.', 'good'); } catch { toast('This browser would not copy the image. Use Download PNG instead.', 'bad'); }
    };
  } else copy.remove();
}
