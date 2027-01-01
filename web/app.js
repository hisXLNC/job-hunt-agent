// The frame around every page: navigation, the find box, the status pill,
// and the small helpers pages share. No build step; plain modules.

import { assistantButton, assistantFrame, mountAssistant, assistantRoute, refreshAssistant, openAssistant } from './assistant.js';
export { openAssistant };
// Words said the same way on the computer and on the phone live in say.js.
import { applicantsText, tidyPlace, shortPay, KIND } from './say.js';
export { applicantsText, tidyPlace, shortPay, KIND };

// ---- safe HTML -----------------------------------------------------------------
// Everything interpolated into html`` is escaped unless it is itself the
// result of html``. Postings, mail and names are outside text: they only
// ever reach the page through this.
export class Safe {
  constructor(s) { this.s = s; }
  toString() { return this.s; }
}
const ESC = { '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' };
export const esc = v => String(v).replace(/[&<>"']/g, c => ESC[c]);
function piece(v) {
  if (v === null || v === undefined || v === false || v === true) return '';
  if (v instanceof Safe) return v.s;
  if (Array.isArray(v)) return v.map(piece).join('');
  return esc(v);
}
export function html(strings, ...vals) {
  let out = strings[0];
  for (let i = 0; i < vals.length; i++) out += piece(vals[i]) + strings[i + 1];
  return new Safe(out);
}
// Only http(s) links from outside are ever made clickable.
export const safeUrl = u => (/^https?:\/\//i.test(u || '') ? u : '');

// ---- talking to the program ------------------------------------------------------
export async function api(path, opts = {}) {
  const init = { method: opts.method || 'GET', headers: {} };
  if (init.method !== 'GET') init.headers['X-JobHunt'] = '1';
  if (opts.raw !== undefined) init.body = opts.raw;
  else if (opts.body !== undefined) { init.body = JSON.stringify(opts.body); init.headers['Content-Type'] = 'application/json'; }
  let r;
  try { r = await fetch('/api/' + path, init); } catch { throw new Error('Job Hunt is not running. Start it again from the Start menu.'); }
  const data = await r.json().catch(() => ({}));
  if (data.locked) { location.reload(); throw new Error(data.error); } // this browser is no longer let in: the page says how to be
  if (!r.ok) { if (r.status >= 500) note(`${init.method} ${path} answered ${r.status}: ${data.error || ''}`); throw new Error(data.error || 'Something went wrong.'); }
  return data;
}
// Anything that goes wrong in a page is written to the debugging record.
let notes = 0;
export function note(text) {
  if (++notes > 40) return;
  try { fetch('/api/debug/note', { method: 'POST', headers: { 'X-JobHunt': '1', 'Content-Type': 'application/json' }, body: JSON.stringify({ text: String(text).slice(0, 1800), page: location.hash }) }).catch(() => {}); } catch { /* nothing to do */ }
}
window.addEventListener('error', ev => note(`page error: ${ev.message} at ${(ev.filename || '').replace(location.origin, '')}:${ev.lineno}:${ev.colno} ${ev.error?.stack || ''}`));
window.addEventListener('unhandledrejection', ev => note(`unhandled: ${ev.reason?.stack || ev.reason?.message || ev.reason}`));
export const post = (p, body = {}) => api(p, { method: 'POST', body });
export const put = (p, body = {}) => api(p, { method: 'PUT', body });
export const del = p => api(p, { method: 'DELETE' });

// ---- small pieces pages share ----------------------------------------------------
export function ago(ts) {
  if (!ts) return '';
  const s = Date.now() / 1000 - ts;
  if (s < 0) return until(ts);
  if (s < 90) return 'just now';
  if (s < 90 * 60) return Math.round(s / 60) + ' min ago';
  if (s < 36 * 3600) return Math.round(s / 3600) + ' h ago';
  if (s < 14 * 86400) return Math.round(s / 86400) + ' days ago';
  return new Date(ts * 1000).toLocaleDateString('en-GB', { day: 'numeric', month: 'short' });
}
export function until(ts) {
  const s = ts - Date.now() / 1000;
  if (s < 60) return 'now';
  if (s < 90 * 60) return 'in ' + Math.round(s / 60) + ' min';
  if (s < 36 * 3600) return 'in ' + Math.round(s / 3600) + ' h';
  return 'in ' + Math.round(s / 86400) + ' days';
}
export const when = ts => new Date(ts * 1000).toLocaleString('en-GB', { weekday: 'short', day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit' });
export const day = ts => new Date(ts * 1000).toLocaleDateString('en-GB', { day: 'numeric', month: 'short' });
export const clock = ts => new Date(ts * 1000).toLocaleTimeString('en-GB', { hour: '2-digit', minute: '2-digit' });
// "3 days ago" on the page, the exact day and time when the pointer rests on it.
export const exact = ts => new Date(ts * 1000).toLocaleString('en-GB', { weekday: 'long', day: 'numeric', month: 'long', year: 'numeric', hour: '2-digit', minute: '2-digit' });
export const rel = ts => (ts ? html`<span class="rel" title="${exact(ts)}">${ago(ts)}</span>` : '');
export const soon = ts => (ts ? html`<span class="rel" title="${exact(ts)}">${until(ts)}</span>` : '');

// A fit score's colour, as the old Job Hunt had it: green from 80, amber from 60, red below.
// The shades themselves are in tokens.css, one set for light and one for dark.
export const fitColor = v => (v >= 80 ? 'var(--fit-good)' : v >= 60 ? 'var(--fit-ok)' : 'var(--fit-low)');
const ringColor = v => (v >= 80 ? 'var(--fit-good)' : v >= 60 ? 'var(--fit-ok-ring)' : 'var(--fit-low)');
export function ring(v, label) {
  const c = 2 * Math.PI * 22, has = v >= 0;
  const col = fitColor(v);
  return html`<div class="ring" title="${label}"><svg viewBox="0 0 54 54"><circle class="track" cx="27" cy="27" r="22" fill="none" stroke-width="5"/>${has ? html`<circle cx="27" cy="27" r="22" fill="none" style="stroke:${ringColor(v)}" stroke-width="5" stroke-linecap="round" stroke-dasharray="${c * v / 100} ${c}" transform="rotate(-90 27 27)"/>` : ''}</svg><b style="${has ? `color:${col}` : ''}">${has ? v : '–'}</b><span>${label}</span></div>`;
}
// Two rings, always: how the CV fits as it is, and after tailoring. Until it
// is tailored, the second is the fit it is expected to reach, drawn faint.
export const rings = (fit, tailored, small, reach) => {
  const guess = !(tailored >= 0) && reach > fit;
  return html`<div class="rings ${small ? 'small' : ''}">${ring(fit, 'Fit now')}${guess ? html`<div class="guess" title="About ${reach} once your CV is tailored to this posting from what is already true">${ring(reach, '≈ tailored')}</div>` : ring(tailored, 'Tailored')}</div>`;
};
// The same as two numbers: "64 → 78", the second "≈78" while it is expected
// rather than written.
export const fitPair = (fit, tailored, reach) => {
  if (!(fit >= 0)) return html`<span class="m" title="Not read against your CV yet">–</span>`;
  const second = tailored >= 0 ? html`<b style="color:${fitColor(tailored)}" title="With your tailored CV">${tailored}</b>`
    : reach > fit ? html`<b class="guess" style="color:${fitColor(reach)}" title="About ${reach} once your CV is tailored to this posting from what is already true">≈${reach}</b>`
    : html`<span class="m" title="${reach >= 0 ? 'Tailoring is unlikely to raise this: the gap is experience, not wording' : 'Not tailored yet'}">–</span>`;
  return html`<span class="fitpair"><b style="color:${fitColor(fit)}" title="Your CV as it is">${fit}</b><span class="m">→</span>${second}</span>`;
};

const TILE = ['#2F4FC4', '#0B7A3B', '#C2410C', '#7A3FB8', '#0E7490', '#8F5B00', '#B42D2D', '#374151'];
// An employer's picture comes from its own site, through the program; where
// there is none, the letters stay. Pictures that failed are not asked for again.
// A picture that didn't come may still be on its way (the program is looking
// the employer up), so it is asked for again a few times before giving up.
const noLogo = new Set(), logoTries = new Map();
document.addEventListener('error', ev => {
  const t = ev.target;
  if (t?.tagName !== 'IMG' || !t.classList.contains('lgi')) return;
  const id = t.dataset.co, n = (logoTries.get(id) || 0) + 1;
  t.remove();
  if (noLogo.has(id)) return;   // another tile of the same employer already asked
  logoTries.set(id, n);
  noLogo.add(id);
  if (n > 5) return;
  // Ask again later, for every tile of this employer on the page by then
  // (the page may have been redrawn meanwhile).
  setTimeout(() => {
    noLogo.delete(id);
    for (const box of document.querySelectorAll(`.lg[data-lco="${CSS.escape(id)}"]`)) {
      if (box.querySelector('.lgi')) continue;
      const img = document.createElement('img');
      img.className = 'lgi'; img.dataset.co = id; img.alt = ''; img.src = `/api/companies/${id}/logo?v=6&try=${n}`;
      box.append(img);
    }
  }, [5, 12, 25, 60, 120][n - 1] * 1000);
}, true);
// A row's "⋯" menu opens upward when the window has no room below it.
document.addEventListener('toggle', ev => {
  const m = ev.target;
  if (!(m instanceof HTMLDetailsElement) || !m.classList.contains('menu')) return;
  m.classList.remove('up');
  if (!m.open) return;
  document.querySelectorAll('details.menu[open]').forEach(o => { if (o !== m) o.open = false; });
  const box = m.querySelector(':scope>div');
  if (box && box.getBoundingClientRect().bottom > window.innerHeight - 8 && m.getBoundingClientRect().top > box.offsetHeight + 40) m.classList.add('up');
}, true);
document.addEventListener('click', ev => {
  document.querySelectorAll('details.menu[open]').forEach(m => { if (!m.contains(ev.target)) m.open = false; });
});
document.addEventListener('load', ev => {
  const t = ev.target;
  if (t?.tagName === 'IMG' && t.classList.contains('lgi')) t.parentElement.classList.add('has');
}, true);
export function tile(name, small, id) {
  const n = (name || '?').trim();
  let h = 0;
  for (const ch of n) h = (h * 31 + ch.codePointAt(0)) >>> 0;
  const init = n.split(/\s+/).filter(w => /[\p{L}\p{N}]/u.test(w)).slice(0, 2).map(w => [...w][0].toUpperCase()).join('') || '?';
  const pic = id && !noLogo.has(String(id)) ? html`<img class="lgi" data-co="${id}" src="/api/companies/${id}/logo?v=6" alt="" loading="lazy">` : '';
  return html`<div class="lg ${small === 'big' ? 'big' : small ? 'sm' : ''}" data-lco="${id || ''}" style="background:${TILE[h % TILE.length]}">${init}${pic}</div>`;
}
// An employer's name, always a way to its page.
export const employer = (name, id, cls) => (id && name ? html`<a class="emp ${cls || ''}" href="#/employer/${id}" title="Opens ${name}: its postings, your history there, people, and what working there is like.">${name}</a>` : name || '');
// How wide a pay column must be for the longest pay in a list to show whole.
export function payWidth(list, floor = 70) {
  const n = Math.max(0, ...list.map(p => shortPay(p).length));
  return Math.max(floor, Math.min(260, Math.round(n * 7.4) + 20));
}
// Rows ticked in a list, kept while the page redraws.
export const picked = new Set();

export const BAND = { level: 'At your level', step_up: 'A step up', sideways: 'Sideways' };
export const STAGE = { new: 'Unread', found: 'Worth a look', ready: 'Ready to send', applied: 'Applied', reply: 'In conversation', interview: 'Interview', offer: 'Offer' };
export const CLOSED = { screened: 'Set aside', no: 'Not interested', rejected: 'They said no', expired: 'Taken down', withdrawn: 'Withdrawn' };

export function stageChip(r) {
  if (r.closed) return html`<span class="chip ${r.closed === 'rejected' ? 'crit' : ''}">${CLOSED[r.closed] || r.closed}</span>`;
  const cls = { ready: 'hot', applied: 'blue', reply: 'good', interview: 'good', offer: 'good' }[r.stage] || '';
  return html`<span class="chip ${cls}">${STAGE[r.stage] || r.stage}</span>`;
}
// "18 min ago · 4 applicants", coloured while it is still early.
export function freshness(r, timeOnly) {
  const at = r.posted_at || r.first_seen_at, age = Date.now() / 1000 - at;
  const hot = age < 86400, few = r.applicants >= 0 && r.applicants < 10;
  const more = !timeOnly && r.applicants >= 0;   // each half stays whole when the line has to break
  return html`<span class="s m"><span class="nw">${r.posted_at ? 'Posted' : 'Seen'} <b class="${hot ? 'c-hot' : ''}">${rel(at)}</b>${more ? ' ·' : ''}</span>${more ? html` <b class="nw ${few ? 'c-hot' : ''}">${applicantsText(r.applicants)} applicant${r.applicants === 1 ? '' : 's'}</b>` : ''}</span>`;
}

// ---- routing ----------------------------------------------------------------------
export function parseHash() {
  const h = location.hash.replace(/^#\/?/, '');
  const [p, qs] = h.split('?');
  return { parts: p.split('/').filter(Boolean), q: Object.fromEntries(new URLSearchParams(qs || '')) };
}
export function href(path, q = {}) {
  const u = new URLSearchParams();
  for (const [k, v] of Object.entries(q)) if (v !== '' && v !== undefined && v !== null) u.set(k, v);
  const s = u.toString();
  return '#/' + path + (s ? '?' + s : '');
}
// A link to the current page with some of its settings changed.
export function with_(route, patch) {
  return href(route.parts.join('/'), { ...route.q, ...patch });
}
// Long lists are one list: the whole page scrolls, the filters and the
// header row stay in view, and more rows come in as the end comes near.
// Nothing to click to see the next lot.
const STEP = 60;
const grown = new Map();
const places = new Map();
export const listSize = key => grown.get(key) || STEP;
const MOST = 1000; // what the program hands over at once
export function endless(key, shown, total, local) {
  if (!total) return '';
  // More only while the last lot came in full: a list that gave less has nothing more to give.
  const capped = !local && shown >= MOST, more = shown < total && !capped && shown >= listSize(key);
  return html`<div class="endless xs m" data-key="${key}" ${more ? 'data-more' : ''} data-local="${local ? 1 : ''}">${capped && shown < total ? html`The first ${MOST.toLocaleString()} of ${total.toLocaleString()} are shown · use the filters to find the rest` : more ? html`${shown} of ${total.toLocaleString()} shown · more appear as you scroll` : total > 1 ? html`All ${total.toLocaleString()} shown` : ''}</div>`;
}
let endWatch;
function watchEnd(root) {
  endWatch?.disconnect();
  const end = root.querySelector('.endless[data-more]');
  if (!end || !window.IntersectionObserver) return;
  endWatch = new IntersectionObserver(seen => {
    if (!seen.some(s => s.isIntersecting)) return;
    endWatch.disconnect();
    grown.set(end.dataset.key, Math.min(MOST, listSize(end.dataset.key) + STEP));
    end.dataset.local ? redraw() : reload(true);
  }, { root, rootMargin: '0px 0px 900px 0px' });
  endWatch.observe(end);
}
// Password managers (1Password, LastPass, Bitwarden, the browser's own) take
// the key and mail fields for a login form and keep offering to fill or save.
// Nothing here is a sign-in, so every field says so.
export function noFill(root) {
  root?.querySelectorAll('input:not([data-1p-ignore]),textarea:not([data-1p-ignore])').forEach(i => {
    i.setAttribute('data-1p-ignore', '');
    i.setAttribute('data-lpignore', 'true');
    i.setAttribute('data-bwignore', '');
    i.setAttribute('data-form-type', 'other');
    if (!i.hasAttribute('autocomplete')) i.setAttribute('autocomplete', 'off');
    // A key is hidden as it is typed without being a password field, which is what draws them in.
    if (i.type === 'password') { i.type = 'text'; i.classList.add('secret'); i.spellcheck = false; }
  });
}
// The filters that stay in view are as tall as they are: the header row sits under them.
function stickHeight(root) {
  const st = root.querySelector('.stick');
  root.style.setProperty('--stick', st ? st.offsetHeight + 'px' : '0px');
}
// A column heading that sorts; clicking again reverses.
export function sortHead(label, key, route, def) {
  const cur = route.q.sort || def, on = cur === key || cur === '-' + key;
  const next = cur === key ? '-' + key : key;
  return html`<a class="${on ? 'on' : ''}" href="${with_(route, { sort: next, page: '' })}">${label}${on ? (cur.startsWith('-') ? ' ▲' : ' ▼') : ''}</a>`;
}

let toastTimer;
// undo, when given, is how to take back what was just done: the message then
// stays ten seconds with an Undo button.
export function toast(msg, bad, undo) {
  document.querySelector('.toast')?.remove();
  const t = document.createElement('div');
  t.className = 'toast' + (bad ? ' bad' : '');
  t.textContent = msg;
  t.setAttribute('role', 'status');
  if (undo) {
    const b = document.createElement('button');
    b.type = 'button';
    b.textContent = 'Undo';
    b.onclick = async () => {
      b.disabled = true;
      try { await undo(); toast('Undone'); await refreshState(); await reload(true); } catch (e) { toast(e.message, true); }
    };
    t.append(b);
  }
  document.body.append(t);
  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => t.remove(), undo ? 10000 : bad ? 7000 : 3500);
}
// The three ways to save a role for later, and how the day it comes back reads.
export const LATER = [[1, 'Tomorrow'], [3, 'In 3 days'], [7, 'Next week']];
export const dayName = t => new Date(t * 1000).toLocaleDateString('en-GB', { weekday: 'short', day: 'numeric', month: 'short' });
export async function copy(text) {
  try { await navigator.clipboard.writeText(text); toast('Copied'); } catch { toast('Couldn\'t copy. Select the text and press Ctrl+C.', true); }
}

// ---- the frame ----------------------------------------------------------------------
const IC = {
  today: '<svg viewBox="0 0 24 24"><circle cx="12" cy="12" r="4"/><path d="M12 2v3M12 19v3M2 12h3M19 12h3M5 5l2 2M17 17l2 2M19 5l-2 2M7 17l-2 2"/></svg>',
  radar: '<svg viewBox="0 0 24 24"><circle cx="12" cy="12" r="9"/><circle cx="12" cy="12" r="4.5"/><path d="M12 12l6-6"/></svg>',
  roles: '<svg viewBox="0 0 24 24"><rect x="3" y="7" width="18" height="13" rx="2"/><path d="M9 7V5a2 2 0 012-2h2a2 2 0 012 2v2"/></svg>',
  leads: '<svg viewBox="0 0 24 24"><path d="M3 11l15-6v14L3 13z"/><path d="M7 13v5a2 2 0 004 0v-4"/></svg>',
  people: '<svg viewBox="0 0 24 24"><circle cx="9" cy="8" r="3.5"/><path d="M2.5 20c.6-3.600 3.200-5.500 6.500-5.500s5.900 1.900 6.500 5.500M16 4.800a3.500 3.500 0 010 6.400M18.500 14.800c1.700.8 2.700 2.500 3 5.200"/></svg>',
  replies: '<svg viewBox="0 0 24 24"><rect x="3" y="5" width="18" height="14" rx="2"/><path d="M3 7l9 6 9-6"/></svg>',
  interviews: '<svg viewBox="0 0 24 24"><path d="M4 5h16v11H9l-5 4z"/></svg>',
  calendar: '<svg viewBox="0 0 24 24"><rect x="3" y="5" width="18" height="16" rx="2"/><path d="M3 10h18M8 3v4M16 3v4"/></svg>',
  progress: '<svg viewBox="0 0 24 24"><path d="M4 20V10M10 20V4M16 20v-7M22 20H2"/></svg>',
  career: '<svg viewBox="0 0 24 24"><path d="M4 20c2-6 6-9 12-10M13 6l4 4-4 4"/><circle cx="4" cy="20" r="1.2"/></svg>',
  you: '<svg viewBox="0 0 24 24"><circle cx="12" cy="8" r="4"/><path d="M4 21c1-4.200 4-6 8-6s7 1.800 8 6"/></svg>',
  settings: '<svg viewBox="0 0 24 24"><circle cx="12" cy="12" r="3"/><path d="M19.4 15a1.700 1.700 0 0 0 .3 1.800l.1.1a2 2 0 1 1-2.800 2.800l-.1-.1a1.700 1.700 0 0 0-1.800-.3 1.700 1.700 0 0 0-1 1.500V21a2 2 0 1 1-4 0v-.1a1.700 1.700 0 0 0-1.100-1.500 1.700 1.700 0 0 0-1.800.3l-.1.1a2 2 0 1 1-2.800-2.800l.1-.1a1.700 1.700 0 0 0 .3-1.800 1.700 1.700 0 0 0-1.500-1H3a2 2 0 1 1 0-4h.1a1.700 1.700 0 0 0 1.500-1.100 1.700 1.700 0 0 0-.3-1.800l-.1-.1a2 2 0 1 1 2.800-2.800l.1.1a1.700 1.700 0 0 0 1.800.3H9a1.700 1.700 0 0 0 1-1.500V3a2 2 0 1 1 4 0v.1a1.700 1.700 0 0 0 1 1.500 1.700 1.700 0 0 0 1.800-.3l.1-.1a2 2 0 1 1 2.800 2.800l-.1.1a1.700 1.700 0 0 0-.3 1.800V9a1.700 1.700 0 0 0 1.500 1H21a2 2 0 1 1 0 4h-.1a1.700 1.700 0 0 0-1.500 1z"/></svg>',
};
// The menu, in the groups it is shown in. You is the person; Settings is how Job Hunt works;
// what used to be Radar (fresh roles, sources, employers, titles) is tabs of Roles.
const MENU = [['', [['today', 'Today']]], ['Find', [['roles', 'Roles']]], ['Reach out', [['people', 'People'], ['leads', 'Leads'], ['replies', 'Replies']]],
  ['Dates', [['interviews', 'Interviews'], ['calendar', 'Calendar']]], ['How it is going', [['progress', 'Progress'], ['career', 'Career path']]]];
// You and Settings sit at the foot of the menu, under a line: neither is part of the day's work above.
const FOOT = [['you', 'You'], ['settings', 'Settings']];
// One name for each action, everywhere: going to the employer's site is "Open and fill" once the
// CV and letter are ready and "Open the posting" before that, and the small arrow marks every
// button that leaves Job Hunt. Opening a role inside Job Hunt is "Review".
export const OUT = new Safe('<svg class="out" viewBox="0 0 24 24" aria-hidden="true"><path d="M8 16L18 6M10 6h8v8"/></svg>');
export const fillName = stage => (stage === 'ready' ? 'Open and fill' : 'Open the posting');
// The one button a role's row carries on a list: its next step, under the same name wherever the role is
// listed. A role with nothing to do next has no button; its title opens it.
export const nextStep = (r, writing) => {
  if (r.closed) return '';
  const url = safeUrl(r.url);
  if (r.stage === 'ready') return url ? html`<a class="btn p sm" href="${url}" target="_blank" rel="noopener noreferrer" title="${FILL_TIP}">Open and fill${OUT}</a>` : html`<a class="btn p sm" href="#/roles/${r.id}">Review</a>`;
  if (r.stage !== 'found') return '';
  return writing ? html`<span class="btn sm" disabled><span class="spin"></span>Writing</span>` : html`<button class="btn q sm" data-act="prepare" data-id="${r.id}" data-busy="Starting…" title="Tailors your CV and writes the letter for this role. About a minute.">Prepare</button>`;
};
export const FILL_TIP = 'Opens the posting in your browser. Your CV and letter are ready; the side panel fills the form. You press Submit.';
const navItem = (n, active) => html`<a class="nav ${n[0] === active ? 'on' : ''}" href="#/${n[0]}" title="${n[1]}" ${n[0] === active ? new Safe('aria-current="page"') : ''}>${new Safe(IC[n[0]])}${n[1]}<span id="b-${n[0]}" style="margin-left:auto;display:contents">${badge(n[0])}</span></a>`;
const NAV = [...MENU.flatMap(g => g[1]), ...FOOT];
const PAGES = {
  today: () => import('./pages/today.js'), radar: () => import('./pages/radar.js'), roles: () => import('./pages/roles.js'),
  role: () => import('./pages/role.js'), people: () => import('./pages/people.js'), leads: () => import('./pages/leads.js'), replies: () => import('./pages/replies.js'),
  employer: () => import('./pages/employer.js'),
  interviews: () => import('./pages/interviews.js'), calendar: () => import('./pages/calendar.js'), progress: () => import('./pages/progress.js'), career: () => import('./pages/career.js'), you: () => import('./pages/you.js'), settings: () => import('./pages/you.js'),
  setup: () => import('./pages/setup.js'),
};

export const app = { state: null, route: null, page: null, data: null };
const $app = document.getElementById('app');

// One strip of tabs for everything about finding roles: what is fresh, every
// role, the board, and what Job Hunt watches. The first and the last three are
// drawn by pages/radar.js, the two in the middle by pages/roles.js.
const FIND = [['fresh', 'Fresh now', '#/radar'], ['all', 'All roles', '#/roles'], ['board', 'Board', '#/roles/board'], ['sources', 'Sources', '#/radar?tab=sources'], ['employers', 'Employers', '#/radar?tab=employers'], ['titles', 'Titles', '#/radar?tab=titles']];
export function findTabs(on, n = {}) {
  const c = app.state?.counts || {}, count = { fresh: n.fresh ?? c.fresh, all: c.roles };
  return html`<div class="tabs">${FIND.map(([k, v, to]) => html`<a class="${k === on ? 'on' : ''}" href="${to}">${v}${count[k] ? html` <span class="m">${count[k]}</span>` : ''}${k === 'sources' && n.problems ? html` <span class="chip crit" style="margin-left:4px;padding:1px 7px">${n.problems}</span>` : ''}</a>`)}${app.state?.status?.paused && (on === 'all' || on === 'board') ? html`<span class="grow"></span><a class="tabnote" href="#/radar" title="Turn searching back on under Fresh now">Searching is paused</a>` : ''}</div>`;
}

function badge(key) {
  const c = app.state?.counts || {};
  const n = { today: c.ready + c.questions, radar: c.fresh, roles: c.roles, people: c.people, replies: c.mail, interviews: c.talks }[key];
  // Roles shows how many are fresh, in red, while any wait under its first tab; otherwise how many there are.
  if (key === 'roles' && c.fresh > 0) return html`<b class="hot" title="${c.fresh} fresh now, ${c.roles || 0} in all">${c.fresh}</b>`;
  if (!n) return '';
  return html`<b class="${key === 'replies' ? 'hot' : ''}">${n}</b>`;
}

function frame() {
  const st = app.state, on = app.route.parts[0] || 'today';
  const active = on === 'roles' || on === 'role' || on === 'employer' || on === 'radar' ? 'roles' : on;
  const cl = st.claude;
  return html`<div class="app"><aside class="side"><a class="logo" href="#/today" style="text-decoration:none"><img src="/logo.svg" alt="" width="28" height="28">Job Hunt</a>
    <nav class="col g0" aria-label="Main">${MENU.map(([group, items]) => html`${group ? html`<div class="navh">${group}</div>` : ''}${items.map(n => navItem(n, active))}`)}</nav>
    <div class="sp"></div>
    <nav class="col navfoot g0" aria-label="You and settings">${FOOT.map(n => navItem(n, active))}</nav>
    <div class="pilot" id="pilot">${pilot()}</div></aside>
    <div class="main"><div class="top"><div class="what"><a class="back" id="back" hidden></a><h1 id="title"></h1><span class="sub" id="sub"></span><div class="head" id="head"></div></div>
      <div class="find"><svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="11" cy="11" r="7"/><path d="M20 20l-3.500-3.500"/></svg><input id="find" type="text" placeholder="Find a role, employer or person" aria-label="Find a role, employer or person" autocomplete="off" style="height:32px;padding:0;border:0;box-shadow:none"><kbd>Ctrl K</kbd><div class="found" id="found" hidden></div></div>
      ${lookFrame()}${bellFrame()}${assistantButton()}</div>
      <div class="page" id="page" tabindex="-1"></div></div>${assistantFrame()}</div>`;
  void cl;
}
// The one place that says what Job Hunt is doing: bottom left, on every page.
function pilot() {
  const st = app.state, cl = st.claude, s = st.status;
  const how = { 'claude-code': 'your Claude sign-in', api: 'your API key', demo: 'sample answers (no Claude)' }[cl.engine] || '';
  const installing = (st.status.jobs || []).some(j => j.name === 'update');
  const up = !st.update || installing ? '' : st.can_install
    ? html`<button class="upd" data-update title="Downloads version ${st.update.version}, checks it and installs it. Job Hunt comes back by itself in about a minute; your data stays.">Version ${st.update.version} is ready · Install now</button>`
    : html`<a class="upd" href="${st.update.url}" title="Downloads the installer. Run it and Job Hunt restarts on the new version; your data stays.">Version ${st.update.version} is ready · Download</a>`;
  const ver = html`<a class="ver" href="#/settings/computer?open=version" data-ver title="The version you are running. Looks for a newer one now and shows what changed.">Job Hunt ${st.version}</a>`;
  if (!cl.engine) return html`${up}<h6><span class="dot off"></span>Not connected</h6><a href="#/settings/connections" class="pl">Connect Claude</a> and Job Hunt starts searching.${ver}`;
  const jobs = s.jobs || [];
  const foot = html`<div class="foot">Watching ${s.sources} sources · ${cl.calls} requests to Claude today via ${how}${cl.engine === 'api' ? html` · $${cl.today.toFixed(2)}` : ''}</div>${ver}`;
  if (cl.sign_in) return html`${up}<h6><span class="dot off"></span>Sign in to Claude again</h6><a href="#/settings/connections?open=claude" class="pl" title="${cl.note}">Open the sign-in</a>. New roles and messages wait unread until then.${foot}`;
  if (!cl.ok) return html`${up}<h6><span class="dot off"></span>Claude is resting</h6><a href="#/settings/connections" class="pl" title="${cl.note}">${cl.until ? html`Until ${clock(cl.until)}. ` : ''}See why</a>${foot}`;
  if (cl.done && !jobs.length) return html`${up}<h6><span class="dot off"></span>Today's Claude limit is reached</h6>New roles are still found, and read after midnight. <a href="#/settings/connections?open=claude" class="pl">Change the limit</a>${foot}`;
  if (jobs.length) {
    const many = jobs.length > 1;
    return html`${up}<h6><span class="dot busy"></span><span class="grow">Working now</span>${many ? html`<button class="stop" data-stop="" title="Stops everything Job Hunt is doing right now. It will not start again by itself for half an hour.">Stop all</button>` : ''}</h6>
      ${jobs.slice(0, 3).map(j => html`<div class="job" title="${j.doing}${j.step ? ': ' + j.step : ''}"><div class="row g2"><b class="grow">${j.doing}</b><span>${j.percent}%</span><button class="stop" data-stop="${j.name}" title="Stops this now. What is already done stays. Job Hunt will not start it again by itself for half an hour.">Stop</button></div>
        ${j.step ? html`<div class="step">${j.step}</div>` : ''}<div class="bar" role="progressbar" aria-label="${j.doing}" aria-valuemin="0" aria-valuemax="100" aria-valuenow="${j.percent}"><i style="width:${j.percent}%"></i></div></div>`)}
      ${jobs.length > 3 ? html`<div class="step">and ${jobs.length - 3} more</div>` : ''}${foot}`;
  }
  if (s.paused) return html`${up}<h6><span class="dot off"></span>Searching is paused${s.paused_until ? html` until ${dayName(s.paused_until)}` : ''}</h6><a href="#/radar" class="pl">Turn it back on under Roles</a>${foot}`;
  if (s.held) return html`${up}<h6><span class="dot off"></span>Stopped by you</h6>Job Hunt starts by itself again at ${clock(s.held)}. <button class="stop go" data-resume title="Lets Job Hunt carry on now instead of waiting.">Carry on now</button>${foot}`;
  const next = Math.min(s.next_fast || Infinity, s.next_full || Infinity);
  return html`${up}<h6><span class="dot"></span>Watching for you</h6>${s.doing || html`Next check ${isFinite(next) ? soon(next) : 'soon'}.`}${foot}`;
}

// ---- the bell ------------------------------------------------------------------------
// Everything Job Hunt told the person is kept (the last fifty) and listed
// here, ten to a page. A click opens the page the notice is about.
const BELL = '<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M6 9a6 6 0 0112 0c0 6 2.500 7.500 2.500 7.500h-17S6 15 6 9z"/><path d="M10 20a2.200 2.200 0 004 0"/></svg>';
const bell = { open: false, page: 1, list: [] };
// Ten to a page, fewer when the window is too short to show ten without scrolling inside the list.
const bellSize = () => Math.max(3, Math.min(10, Math.floor((window.innerHeight - 160) / 54)));
// Light or dark, one press away on every page. The other looks (menu, lists, blocks) are a link further.
const LOOK_IC = {
  light: '<svg viewBox="0 0 24 24"><circle cx="12" cy="12" r="4"/><path d="M12 2v2M12 20v2M4.900 4.900l1.400 1.400M17.700 17.700l1.400 1.400M2 12h2M20 12h2M4.900 19.100l1.400-1.400M17.700 6.300l1.400-1.400"/></svg>',
  dark: '<svg viewBox="0 0 24 24"><path d="M20 14.500A8 8 0 0 1 9.500 4a8 8 0 1 0 10.500 10.500z"/></svg>',
  system: '<svg viewBox="0 0 24 24"><rect x="3" y="4" width="18" height="12" rx="2"/><path d="M8 20h8M12 16v4"/></svg>',
};
const LOOK_NAME = [['light', 'Light'], ['dark', 'Dark'], ['system', 'Match Windows']];
const lookInner = t => html`<summary aria-label="Light or dark" title="Light or dark. Now: ${(LOOK_NAME.find(x => x[0] === t) || LOOK_NAME[0])[1]}.">${new Safe(LOOK_IC[t] || LOOK_IC.light)}</summary><div>
  ${LOOK_NAME.map(([k, v]) => html`<button type="button" data-theme-to="${k}" aria-pressed="${k === t ? 'true' : 'false'}">${new Safe(LOOK_IC[k])}${v}${k === t ? html`<span class="tick">✓</span>` : ''}</button>`)}
  <span class="mh">More looks</span><a href="#/settings/computer?open=theme" data-close-menu title="Settings, This computer, Look: the menu's colour, compact lists and an open page.">Menu, lists and blocks</a></div>`;
const lookFrame = () => html`<details class="menu look" id="lookmenu">${lookInner(app.state?.theme || 'light')}</details>`;
const bellFrame = () => html`<div class="bell" id="bell"><button type="button" id="bell-btn" aria-label="Notices" aria-expanded="false" aria-controls="bell-list" title="What Job Hunt told you: fresh roles that fit, replies, new versions and problems. Kept here so nothing is missed.">${new Safe(BELL)}<b id="bell-n" hidden></b></button><div class="bell-list" id="bell-list" role="dialog" aria-label="Notices" hidden></div></div>`;
function bellCount() {
  const b = document.getElementById('bell-n'), n = app.state?.notices || 0;
  if (!b) return;
  b.textContent = n > 99 ? '99+' : n;
  b.hidden = !n;
  document.getElementById('bell-btn').setAttribute('aria-label', n ? `Notices, ${n} unread` : 'Notices');
}
function bellDraw() {
  const box = document.getElementById('bell-list');
  if (!box) return;
  const BELL_SIZE = bellSize(), all = bell.list, pages = Math.max(1, Math.ceil(all.length / BELL_SIZE));
  bell.page = Math.max(1, Math.min(bell.page, pages));
  const from = (bell.page - 1) * BELL_SIZE, shown = all.slice(from, from + BELL_SIZE), unread = all.filter(n => !n.read).length;
  box.innerHTML = html`<header><b class="grow">Notices</b>${unread ? html`<button type="button" class="btn sm ghost" data-bell="all" title="Marks every notice as read. They stay in the list.">Mark all read</button>` : html`<span class="xs m">All read</span>`}</header>
    ${shown.length ? shown.map(n => html`<a class="n ${n.read ? '' : 'new'} ${n.kind === 'problem' ? 'problem' : ''}" href="${/^#\//.test(n.page || '') ? n.page : '#/today'}" data-bell="go" data-id="${n.id}"><b title="${n.title}">${n.title}</b><span class="xs m">${rel(n.at)}</span><span class="tx" title="${n.text}">${n.text}</span></a>`)
      : html`<p class="s m" style="padding:14px 12px">Nothing yet. Fresh roles that fit, replies and problems are kept here.</p>`}
    ${all.length > BELL_SIZE ? html`<footer><span class="xs m grow">${from + 1} to ${from + shown.length} of ${all.length}</span><button type="button" class="btn sm" data-bell="prev" ${bell.page > 1 ? '' : 'disabled'}>Previous</button><button type="button" class="btn sm" data-bell="next" ${bell.page < pages ? '' : 'disabled'}>Next</button></footer>` : ''}`.s;
}
async function bellLoad() {
  try { const r = await api('notices'); bell.list = r.notices || []; if (app.state) app.state.notices = r.unread; } catch { return; }
  bellCount();
  bellDraw();
}
function bellShow(open) {
  const box = document.getElementById('bell-list');
  if (!box) return;
  bell.open = open;
  box.hidden = !open;
  if (open) document.getElementById('found')?.setAttribute('hidden', '');   // not on top of what the find box found
  document.getElementById('bell-btn').setAttribute('aria-expanded', open ? 'true' : 'false');
  if (open) { bell.page = 1; bellDraw(); bellLoad(); }
}
document.addEventListener('click', async ev => {
  if (ev.target.closest('#bell-btn')) { bellShow(!bell.open); return; }
  const el = ev.target.closest('[data-bell]');
  if (!el) { if (bell.open && !ev.target.closest('#bell')) bellShow(false); return; }
  switch (el.dataset.bell) {
    case 'prev': bell.page--; bellDraw(); break;
    case 'next': bell.page++; bellDraw(); break;
    case 'all': await post('notices/read').catch(() => {}); await bellLoad(); break;
    case 'go': bellShow(false); post('notices/read', { id: +el.dataset.id }).then(r => { if (app.state) app.state.notices = r.unread; bellCount(); }).catch(() => {}); break;
  }
});

// Light, dark, or whatever Windows is set to. The choice is kept by the
// program; theme.js applies it before the first paint, this keeps it right.
export function applyTheme(t, look) {
  const ds = document.documentElement.dataset;
  if (t && ds.theme !== t) ds.theme = t;
  for (const k of ['menu', 'rows', 'page']) if (look?.[k] && ds[k] !== look[k]) ds[k] = look[k];
  if (look?.colour && ds.accent !== look.colour) ds.accent = look.colour;
  const m = document.getElementById('lookmenu');
  if (m && t && m.dataset.shows !== t) { m.dataset.shows = t; m.innerHTML = piece(lookInner(t)); }
}

// The version these pages were loaded from. When the program comes back as another one, the pages load again.
let loadedVersion = '';
// What changed, shown once after an update. Only the plain marks the change list uses are understood.
// A change list's items: one starts at a line beginning "- "; the lines after it, wrapped, belong to it.
export function changeItems(text) {
  const items = [];
  for (const raw of String(text || '').split('\n')) {
    const l = raw.trim();
    if (!l || /^#/.test(l)) continue;
    if (/^[-*]\s+/.test(l) || !items.length) items.push(l.replace(/^[-*]\s+/, ''));
    else items[items.length - 1] += ' ' + l;
  }
  return items;
}
function mark(text) {
  const line = t => new Safe(esc(t).replace(/\*\*(.+?)\*\*/g, '<b>$1</b>').replace(/`(.+?)`/g, '$1'));
  return html`<ul>${changeItems(text).map(l => html`<li>${line(l)}</li>`)}</ul>`;
}
function whatsNew() {
  const w = app.state?.whats_new;
  if (!w || document.getElementById('whatsnew')) return;
  const box = document.createElement('div');
  box.id = 'whatsnew';
  box.className = 'modal';
  box.innerHTML = html`<div class="card" role="dialog" aria-label="What's new"><div class="row"><h3 class="grow">Job Hunt updated itself to ${app.state.version}</h3><button class="btn sm p" data-seen>Got it</button></div>
    <p class="s m">You were on ${w.from}. This is what changed.</p>
    <div class="news">${w.changes.map(c => html`${w.changes.length > 1 ? html`<h4>${c.version}</h4>` : ''}${mark(c.text)}`)}</div></div>`.s;
  document.body.append(box);
}
// Another computer left a newer copy in the copies folder: offer to carry on
// from it. Only one computer works at a time, and when both were used that
// is said plainly. Used here and on Settings, This computer.
export function carryOn(o) {
  if (!o) return '';
  const since = o.since ? exact(o.since) : 'the last time the two were in step';
  return html`<div class="col g3"><b class="s">Your work on ${o.computer} is newer: ${o.handed ? 'handed over' : 'saved'} ${ago(o.at)}.</b>
    ${o.both ? html`<p class="s" style="background:var(--warn-soft);padding:9px 11px;border-radius:var(--r-m)"><b>Job Hunt was used on this computer too</b> since ${since}. Only one computer works at a time: nothing is merged. Carrying on puts ${o.computer}'s copy in place of what is here, and what is here is saved first as a copy of its own, so you can come back to it.</p>`
      : html`<p class="s m">Job Hunt puts that copy in place of what is here and starts again. What is here is saved first, as a copy of its own.</p>`}
    ${o.needs ? html`<label class="field passfield">Password of ${o.computer}'s copies<input type="password" data-carrypass autocomplete="off"></label>` : ''}
    <div class="row wrap g3"><button class="btn sm p" data-carry="go" data-copy="${o.copy}">Continue where you left off on ${o.computer}</button><button class="btn sm" data-carry="stay" title="Keeps working with what is on this computer. A newer copy from ${o.computer} is offered again.">Keep working here</button></div></div>`;
}
let carryShown = '';
function carryBox() {
  const o = app.state?.other_computer, key = o ? o.copy + ':' + o.at : '';
  if (key === carryShown) return;
  if (o && document.getElementById('whatsnew')) return; // offered once "what's new" is closed
  carryShown = key;
  document.getElementById('carryon')?.remove();
  if (!o) return;
  const box = document.createElement('div');
  box.id = 'carryon';
  box.className = 'modal';
  box.innerHTML = html`<div class="card" role="dialog" aria-label="Carry on from another computer"><h3>Carry on from ${o.computer}?</h3>${carryOn(o)}</div>`.s;
  noFill(box);
  document.body.append(box);
}
// Another browser on this computer asks to be let in. The question comes up on
// whatever page is open and goes away by itself when that browser gives up.
let doorShown = '';
function doorBox() {
  const code = app.state?.door_ask || '';
  if (code === doorShown) return;
  doorShown = code;
  document.getElementById('doorask')?.remove();
  if (!code) return;
  const box = document.createElement('div');
  box.id = 'doorask';
  box.className = 'modal';
  box.innerHTML = html`<div class="card col g4" role="alertdialog" aria-label="Let a browser in"><h3>Let another browser open Job Hunt?</h3>
    <p class="s">A browser on this computer asks to open your pages. It shows this number:</p><p class="t-xl"><b>${code}</b></p>
    <p class="s m">Say yes only if you asked for this yourself, just now, and the number is the same. It can then see everything here and change it, until you shut browsers out again under Settings, This computer.</p>
    <div class="row g3"><button class="btn p" data-door="yes">Let it in</button><button class="btn" data-door="no">No</button></div></div>`.s;
  document.body.append(box);
}
async function carryGo(el) {
  el.disabled = true;
  try {
    const b = await post('backups/continue', { copy: el.dataset.copy, password: el.closest('.col')?.querySelector('[data-carrypass]')?.value || '' });
    document.getElementById('carryon')?.remove();
    if (!b.can_restart) { toast('Ready. Stop Job Hunt and start it again to carry on.'); return refreshState(); }
    await post('restart');
    document.body.innerHTML = '<div class="setup"><div class="card empty"><span class="spin" style="display:inline-block"></span><h3 class="mt4">Job Hunt is starting again with your other computer\'s work</h3><p>A few seconds. This page comes back by itself.</p></div></div>';
    const began = Date.now();
    let gone = false;
    const look = async () => {
      let up = false;
      try { up = (await fetch('/api/state', { cache: 'no-store' })).ok; } catch { up = false; }
      if (!up) gone = true;
      if (up && (gone || Date.now() - began > 8000)) { location.href = '/#/today'; location.reload(); return; }
      setTimeout(look, 700);
    };
    setTimeout(look, 900);
  } catch (e) { el.disabled = false; toast(e.message, true); }
}
document.addEventListener('click', async ev => {
  const el = ev.target.closest('[data-carry]');
  if (!el) return;
  ev.preventDefault();
  if (el.dataset.carry === 'go') return carryGo(el);
  el.disabled = true;
  try { await post('backups/stay'); document.getElementById('carryon')?.remove(); toast('Working here. A newer copy from the other computer is offered again.'); } catch (e) { toast(e.message, true); }
  await refreshState(); reload(true);
});

// Updates are looked for when the window comes back into view, at most every ten minutes.
let lookedAt = 0;
async function lookForUpdate() {
  if (document.hidden || Date.now() - lookedAt < 600000 || !app.state?.setup_done) return;
  lookedAt = Date.now();
  try { const r = await post('update/check'); if (r.update) refreshState(); } catch { /* it tries again by itself */ }
}
window.addEventListener('focus', lookForUpdate);
document.addEventListener('visibilitychange', lookForUpdate);

async function refreshState() {
  try { app.state = await api('state'); } catch { return; }
  if (loadedVersion && app.state.version !== loadedVersion) { location.reload(); return; }
  loadedVersion = app.state.version;
  applyTheme(app.state.theme, app.state.look);
  bellCount();
  whatsNew();
  carryBox();
  doorBox();
  const pl = document.getElementById('pilot');
  if (pl) pl.innerHTML = pilot().s;
  for (const n of NAV) { const b = document.getElementById('b-' + n[0]); if (b) b.innerHTML = piece(badge(n[0])); }
}

// Stop and Carry on, in the bottom left, work on every page.
document.addEventListener('click', async ev => {
  const th = ev.target.closest('[data-theme-to]');
  if (th) {
    ev.preventDefault();
    try { await put('theme', { theme: th.dataset.themeTo }); app.state.theme = th.dataset.themeTo; applyTheme(app.state.theme, app.state.look); if (app.route?.parts[0] === 'settings') redraw(); } catch (e) { toast(e.message, true); }
    const m = document.getElementById('lookmenu'); if (m) m.open = false;
    return;
  }
  if (ev.target.closest('[data-close-menu]')) { const m = ev.target.closest('details'); if (m) m.open = false; }
  const go = ev.target.closest('[data-resume]');
  if (go) { ev.preventDefault(); try { await post('jobs/resume'); } catch (e) { toast(e.message, true); } refreshState(); return; }
  const dr = ev.target.closest('[data-door]');
  if (dr) {
    const yes = dr.dataset.door === 'yes';
    try { await post('door/answer', { code: doorShown, yes }); toast(yes ? 'That browser is let in' : 'Not let in'); } catch (e) { toast(e.message, true); }
    refreshState();
    return;
  }
  if (ev.target.closest('[data-seen]')) { document.getElementById('whatsnew')?.remove(); post('update/seen').catch(() => {}); carryBox(); return; }
  // The version number: open Updates, look for a newer version, and show it.
  const ver = ev.target.closest('[data-ver]');
  if (ver) {
    ev.preventDefault();
    const to = ver.getAttribute('href');
    if (location.hash !== to) location.hash = to;
    try { const r = await post('update/check'); toast(r.update ? `Version ${r.update.version} is ready` : `Job Hunt ${app.state.version} is the newest version`); } catch (e) { toast(e.message, true); }
    await refreshState();
    if (location.hash === to) navigate();
    return;
  }
  const upd = ev.target.closest('[data-update]');
  if (upd) { ev.preventDefault(); upd.disabled = true; try { const r = await post('update/install'); toast(r?.waiting ? 'It installs as soon as what Job Hunt is doing now has finished. Nothing is cut short.' : 'Installing. Job Hunt comes back by itself in about a minute.'); } catch (e) { toast(e.message, true); } refreshState(); return; }
  const b = ev.target.closest('[data-stop]');
  if (!b) return;
  ev.preventDefault();
  b.disabled = true;
  try { await post('jobs/stop', { name: b.dataset.stop }); toast('Stopped'); } catch (e) { toast(e.message, true); }
  refreshState();
});
// While something is running, the bar is kept moving.
setInterval(() => { if (app.state?.status?.jobs?.length && !document.hidden) refreshState(); }, 1500);
// While an update installs the program is away for a moment; keep asking until it is back.
setInterval(() => { if ((app.state?.status?.jobs || []).some(j => j.name === 'update')) refreshState(); }, 2500);

function typing() {
  const a = document.activeElement;
  return a && a.closest('#page') && /^(INPUT|TEXTAREA|SELECT)$/.test(a.tagName) && a.type !== 'checkbox';
}

// A page about one thing (a role, a person, an employer) says where "back" goes instead of saying its
// title a second time: the heading on the page already says it. Back is the page the person came from,
// by name; opened directly, the list the thing belongs to. Once that heading has scrolled out of view
// the title shows in the bar after all, so the screen always says what is open, once.
const trail = [];
const pathOf = h => h.split('?')[0];
function step(here) {
  const last = trail[trail.length - 1];
  if (trail.length > 1 && pathOf(trail[trail.length - 2].hash) === pathOf(here)) { trail.pop(); trail[trail.length - 1].hash = here; }
  else if (last && pathOf(last.hash) === pathOf(here)) last.hash = here;   // the same page with another filter or step
  else trail.push({ hash: here, name: '' });
  if (trail.length > 24) trail.shift();
}
let heroWatch;
function wayBack(page, route, root) {
  const top = document.querySelector('.top'), b = document.getElementById('back'), h1 = document.getElementById('title');
  if (!top || !b) return;
  if (trail.length) trail[trail.length - 1].name = h1.textContent;
  heroWatch?.disconnect(); heroWatch = null;
  const home = page.back?.(route);
  b.hidden = !home; top.classList.toggle('one', !!home); top.classList.remove('past'); h1.classList.remove('said');
  if (!home) return;
  const from = trail.length > 1 && trail[trail.length - 2].name ? trail[trail.length - 2] : { hash: home[0], name: home[1] };
  b.href = from.hash; b.textContent = '‹ ' + from.name; b.title = 'Back to ' + from.name;
  const hero = root.querySelector('[data-title]');
  if (!hero) return;
  h1.classList.add('said');
  heroWatch = new IntersectionObserver(es => top.classList.toggle('past', !es[es.length - 1].isIntersecting), { root });
  heroWatch.observe(hero);
}

let loadSeq = 0;
export async function reload(quiet) {
  const page = app.page, route = app.route, seq = ++loadSeq;
  if (!page) return;
  const root = document.getElementById('page');
  if (!root) return; // the frame is gone while Job Hunt restarts
  try {
    const data = await page.load(route);
    if (seq !== loadSeq || !root.isConnected) return;
    app.data = data; app.drawn = route;
    const keep = root.scrollTop, was = quiet ? held(root) : null;
    root.innerHTML = page.view(data, route).s;
    if (quiet) root.scrollTop = keep;
    giveBack(root, was || {});
    document.getElementById('title').textContent = typeof page.title === 'function' ? page.title(data, route) : page.title;
    const sub = document.getElementById('sub');
    sub.title = sub.textContent = page.sub ? page.sub(data, route) : ''; // the whole line, where a narrow window cuts it
    wayBack(page, route, root);
    const head = document.getElementById('head');   // the welcome screen has none
    if (head) head.innerHTML = page.head ? page.head(data, route).s : '';
    page.after?.(root, data, route);
    stickHeight(root); watchEnd(root); noFill(document.getElementById('app') || document);
    if (cursor >= 0) { if (quiet) moveCursor(cursor); else cursor = -1; }
  } catch (e) {
    if (seq !== loadSeq || !root.isConnected) return;
    document.getElementById('title').textContent = typeof page.title === 'string' ? page.title : 'Job Hunt';
    document.getElementById('sub').textContent = document.getElementById('sub').title = '';
    if (document.getElementById('head')) document.getElementById('head').innerHTML = '';
    root.innerHTML = html`<div class="body"><div class="card empty"><h3>This page couldn't load</h3><p>${e.message}</p><p class="mt4"><button class="btn" data-act="_retry">Try again</button></p></div></div>`.s;
  }
}

// What the person typed and has not saved, and the folds they opened or shut, stay as they are when the page is
// drawn again under them: the window changed size, the Claude panel opened, something arrived, another button was
// pressed. Left out: what was just sent (data-sent, set by act) and what a page keeps itself (data-own).
// What the page drew in a field is part of its name: in a list that shifted, the words follow their own item.
const eachHeld = (root, fn) => {
  const seen = {};
  const name = (x, kind) => { const k = [kind, x.name || x.id || x.getAttribute('aria-label') || '', x.closest('form')?.dataset.act || '', x.closest('[data-id]')?.dataset.id || '', (x.defaultValue || '').slice(0, 80)].join('|'); seen[k] = (seen[k] || 0) + 1; return k + '|' + seen[k]; };
  for (const x of root.querySelectorAll('textarea,select,input:not([type=file]):not([type=hidden])')) fn(name(x, x.tagName), x);
  for (const d of root.querySelectorAll('details:not(.menu)')) fn(name(d, 'fold ' + (d.querySelector('summary')?.textContent || '').trim().slice(0, 60)), d);
};
function held(root) {
  const was = {};
  eachHeld(root, (k, x) => {
    if (x.closest('[data-sent],[data-own]')) return;
    if (x.tagName === 'DETAILS') { if (x.open !== x.hasAttribute('data-open0')) was[k] = x.open; }
    else if (x.type === 'checkbox' || x.type === 'radio') { if (x.checked !== x.defaultChecked) was[k] = x.checked; }
    else if (x.tagName === 'SELECT') { if ([...x.options].some(o => o.selected !== o.defaultSelected)) was[k] = x.value; }
    else if (x.value !== x.defaultValue) was[k] = x.value;
  });
  return was;
}
function giveBack(root, was) {
  eachHeld(root, (k, x) => {
    if (x.tagName === 'DETAILS') { x.toggleAttribute('data-open0', x.open); if (k in was) x.open = was[k]; }   // data-open0: how the page drew it
    else if (!(k in was)) return;
    else if (x.type === 'checkbox' || x.type === 'radio') x.checked = was[k];
    else x.value = was[k];
  });
}

// Draws the page again from what is already loaded: after ticking rows, or when the window changes size.
export function redraw() {
  const root = document.getElementById('page');
  if (!root || !app.page || !app.data) return;
  if (app.drawn !== app.route) return; // the next page is on its way: what is loaded is the last one's
  const keep = root.scrollTop, was = held(root);
  root.innerHTML = app.page.view(app.data, app.route).s;
  root.scrollTop = keep;
  giveBack(root, was);
  wayBack(app.page, app.route, root);   // the heading it watched was drawn again
  app.page.after?.(root, app.data, app.route);
  stickHeight(root); watchEnd(root); noFill(document.getElementById('app') || document);
  if (cursor >= 0) moveCursor(cursor);
}
let sizeTimer, lastSize = '';
// The page's own room changes with the window and when the Claude panel opens beside it.
function sized() {
  clearTimeout(sizeTimer);
  sizeTimer = setTimeout(() => {
    const pg = document.getElementById('page');
    const now = Math.round((pg?.clientWidth || innerWidth) / 40) + 'x' + Math.round(innerHeight / 30);
    if (now === lastSize || typing()) return;
    const first = !lastSize;
    lastSize = now;
    if (first) return;
    app.page?.sized ? reload(true) : redraw();
  }, 160);
}
window.addEventListener('resize', sized);

// What a control does is in its title. A mouse sees it on hover; here the same
// words show when the control is reached with the keyboard.
{
  let tip;
  const hide = () => { tip?.remove(); tip = null; };
  document.addEventListener('focusin', ev => {
    hide();
    const el = ev.target.closest?.('[title]');
    if (!el || !el.title.trim() || el !== ev.target || !el.matches('button,select,summary,a.btn,a.chip') || !el.matches(':focus-visible') || el.closest('.menu>div') || el.title.trim() === el.textContent.trim()) return;
    tip = document.createElement('div');
    tip.id = 'hint'; tip.setAttribute('role', 'tooltip'); tip.textContent = el.title;
    document.body.append(tip);
    const r = el.getBoundingClientRect(), t = tip.getBoundingClientRect();
    tip.style.left = Math.max(8, Math.min(r.left, innerWidth - t.width - 8)) + 'px';
    tip.style.top = (r.bottom + 6 + t.height > innerHeight ? Math.max(8, r.top - t.height - 6) : r.bottom + 6) + 'px';
  });
  document.addEventListener('focusout', hide);
  document.addEventListener('keydown', ev => { if (ev.key === 'Escape') hide(); });
  window.addEventListener('scroll', hide, true);
  document.addEventListener('click', hide, true);
  window.addEventListener('hashchange', hide);
}
let sizeWatch;
function watchSize() {
  const pg = document.getElementById('page');
  if (!pg || !window.ResizeObserver) return;
  sizeWatch?.disconnect();
  sizeWatch = new ResizeObserver(sized);
  sizeWatch.observe(pg);
}

// Where each row of You and Settings lives, so a link that names one (?open=letters) lands there.
const ROW_HOME = { me: 'you', look: 'you', where: 'you', wants: 'you', matters: 'you', limits: 'you',
  sources: 'settings/search', vpn: 'settings/search', schedule: 'settings/search', tidy: 'settings/search', auto: 'settings/itself', letters: 'settings/itself',
  claude: 'settings/connections', otherai: 'settings/connections', mail: 'settings/connections', owncal: 'settings/connections', google: 'settings/connections', phone: 'settings/connections', phoneaccess: 'settings/connections', panel: 'settings/connections',
  desk: 'settings/computer', version: 'settings/computer', data: 'settings/computer', stop: 'settings/computer', theme: 'settings/computer', files: 'settings/computer', copies: 'settings/computer', old: 'settings/computer', history: 'settings/computer' };
const SET_GROUPS = ['search', 'itself', 'connections', 'computer', 'debug'];
// The address You or Settings should be at. Addresses from earlier versions
// (#/settings/you, #/settings/arriving, #/you/app, #/settings/panel, …) still land in the right place.
function homeOf(route) {
  const [key, sub = ''] = route.parts;
  let to = '';
  if (key === 'you') to = sub === 'arriving' ? 'you/arriving' : sub === 'reshape' ? 'you/reshape' : { connections: 'settings/connections', panel: 'settings/connections', app: 'settings/computer', debug: 'settings/debug' }[sub] || 'you';
  else to = sub === 'you' ? 'you' : sub === 'arriving' ? 'you/arriving' : sub === 'panel' ? 'settings/connections' : sub === 'app' ? 'settings/computer' : 'settings/' + (SET_GROUPS.includes(sub) ? sub : 'search');
  const row = ROW_HOME[route.q.open];
  return row || to;
}
async function navigate() {
  const route = parseHash();
  if (!app.state) { try { app.state = await api('state'); loadedVersion = app.state.version; applyTheme(app.state.theme, app.state.look); whatsNew(); carryBox(); lookedAt = Date.now(); } catch (e) { $app.innerHTML = html`<div class="setup"><div class="card empty"><h3>Job Hunt is not running</h3><p>${e.message}</p></div></div>`.s; return; } }
  let key = route.parts[0] || 'today';
  if (key === 'you' || key === 'settings') {
    const home = homeOf(route);
    if (home !== route.parts.join('/')) { const q = location.hash.split('?')[1] || (route.parts[1] === 'panel' ? 'open=panel' : ''); location.replace(`#/${home}${q ? '?' + q : ''}`); return; }
  }
  if (!app.state.setup_done && key !== 'setup') { location.hash = '#/setup'; return; }
  if (key === 'roles' && route.parts[1] && route.parts[1] !== 'board') key = 'role';
  if (!PAGES[key]) { location.hash = '#/today'; return; }
  if (app.route?.parts.join('/') !== route.parts.join('/')) picked.clear();
  // Each list remembers how far it had grown and where it was scrolled, so
  // opening a role and coming back lands on the same rows.
  const pg = document.getElementById('page');
  if (app.hash !== undefined && pg) places.set(app.hash, { grown: new Map(grown), top: pg.scrollTop });
  if (places.size > 30) places.delete(places.keys().next().value);
  app.hash = location.hash;
  step(location.hash || '#/today');
  const back = places.get(location.hash);
  grown.clear();
  back?.grown.forEach((v, k) => grown.set(k, v));
  app.route = route;
  const mod = (await PAGES[key]()).default;
  app.page = mod;
  if (key === 'setup') { $app.innerHTML = '<div class="page" id="page" style="height:100vh"></div><h1 id="title" hidden></h1><span id="sub" hidden></span>'; }
  else if (!$app.querySelector('.app')) { $app.innerHTML = frame().s; mountAssistant(); bellCount(); watchSize(); }
  else {
    const active = key === 'role' || key === 'employer' ? 'roles' : key;
    $app.querySelectorAll('.nav').forEach(a => { const on = a.getAttribute('href') === '#/' + active; a.classList.toggle('on', on); on ? a.setAttribute('aria-current', 'page') : a.removeAttribute('aria-current'); });
  }
  document.title = 'Job Hunt';
  await reload();
  document.getElementById('page').scrollTop = back?.top || 0;
  assistantRoute();
}

// A choice that was not taken shows what is saved again.
function unchoose(el) {
  if (el.dataset.on !== 'change') return;
  if (el.type === 'checkbox') el.checked = el.defaultChecked;
  else if (el.type === 'file') el.value = '';
  else if (el.tagName === 'SELECT') for (const o of el.options) o.selected = o.defaultSelected;
}

// Clicks, form submits and changes are routed to the page's actions by name.
async function act(el, ev, name, extra = {}) {
  if (name === '_retry') return reload();
  const fn = app.page?.actions?.[name];
  if (!fn) return;
  ev.preventDefault();
  // The next page is still loading, so this was pressed on the last one: it must not count for the next.
  if (app.drawn !== app.route && (ev.type === 'click' || ev.type === 'submit') && el.closest('#page')) return;
  if (el.dataset.confirm && !confirm(el.dataset.confirm)) { unchoose(el); return; }
  const btn = el.tagName === 'FORM' ? el.querySelector('button[type=submit],button:not([type])') : el;
  const was = btn?.textContent;
  if (btn && btn.tagName === 'BUTTON') { btn.disabled = true; if (el.dataset.busy || btn.dataset.busy) btn.textContent = el.dataset.busy || btn.dataset.busy; }
  // A choice is being saved: drawn again meanwhile, it shows what is saved, not what may still be refused.
  const choice = el.dataset.on === 'change' && !el.closest('form');
  if (choice) el.setAttribute('data-sent', '');
  try {
    const res = await fn({ el, d: el.dataset, ev, route: app.route, data: app.data, ...extra });
    // What was just sent is drawn fresh; anything else typed on the page stays.
    if (res !== false) { (el.closest('form') || el).setAttribute('data-sent', ''); await refreshState(); await reload(true); }
  } catch (e) {
    unchoose(el);
    toast(e.message, true);
  } finally {
    if (choice) el.removeAttribute('data-sent');
    if (btn && btn.isConnected && btn.tagName === 'BUTTON') { btn.disabled = false; if (was && btn.textContent !== was) btn.textContent = was; }
  }
}
document.addEventListener('click', ev => {
  const el = ev.target.closest('[data-act]');
  if (el && el.tagName !== 'FORM' && !el.dataset.on) act(el, ev, el.dataset.act);
  if (!ev.target.closest('.find')) document.getElementById('found')?.setAttribute('hidden', '');
});
document.addEventListener('submit', ev => {
  const el = ev.target.closest('form[data-act]');
  if (!el) return;
  const f = Object.fromEntries(new FormData(el));
  act(el, ev, el.dataset.act, { f });
});
document.addEventListener('change', ev => {
  const el = ev.target.closest('[data-on=change]');
  if (el) act(el, ev, el.dataset.act, { value: el.type === 'checkbox' ? el.checked : el.value });
});

// The find box.
let findTimer;
document.addEventListener('focusin', ev => { if (ev.target.id === 'find' && bell.open) bellShow(false); });
document.addEventListener('input', ev => {
  if (ev.target.id !== 'find') return;
  clearTimeout(findTimer);
  const q = ev.target.value.trim(), box = document.getElementById('found');
  if (q.length < 2) { box.hidden = true; return; }
  findTimer = setTimeout(async () => {
    const r = await api('find?q=' + encodeURIComponent(q)).catch(() => null);
    if (!r) return;
    const any = r.roles.length + r.people.length + r.companies.length;
    box.innerHTML = (any ? html`${r.roles.length ? html`<div class="eb">Roles</div>${r.roles.map(x => html`<a href="#/roles/${x.id}"><b>${x.title}</b> <span class="m">· ${x.company}</span></a>`)}` : ''}
      ${r.companies.length ? html`<div class="eb">Employers</div>${r.companies.map(x => html`<a href="#/employer/${x.id}"><b>${x.name}</b> <span class="m">· ${x.open_roles} open</span></a>`)}` : ''}
      ${r.people.length ? html`<div class="eb">People</div>${r.people.map(x => html`<a href="#/people/${x.id}"><b>${x.name}</b> <span class="m">· ${x.company}</span></a>`)}` : ''}` : html`<div class="s m" style="padding:10px">Nothing matches “${q}”.</div>`).s;
    box.hidden = false;
  }, 180);
});
document.addEventListener('keydown', ev => {
  if ((ev.ctrlKey || ev.metaKey) && ev.key.toLowerCase() === 'k') { ev.preventDefault(); document.getElementById('find')?.focus(); }
  if (ev.key === 'Escape') { document.getElementById('found')?.setAttribute('hidden', ''); if (bell.open) { bellShow(false); document.getElementById('bell-btn')?.focus(); } }
  if (ev.key === 'Enter' && ev.target.id === 'find') { const a = document.querySelector('#found a'); if (a) { location.hash = a.getAttribute('href'); ev.target.value = ''; document.getElementById('found').hidden = true; } }
});
// Keyboard flow in lists: j and k move, Enter opens, x ticks, p prepares, a marks applied, n is "not for me", ? shows the keys.
let cursor = -1;
function listRows() { return [...document.querySelectorAll('#page table.tbl tbody tr')].filter(r => r.querySelector('a.t')); }
function moveCursor(to) {
  const rows = listRows();
  if (!rows.length) return;
  cursor = Math.max(0, Math.min(rows.length - 1, to));
  rows.forEach((r, i) => r.classList.toggle('cur', i === cursor));
  rows[cursor].scrollIntoView({ block: 'nearest' });
}
document.addEventListener('keydown', ev => {
  const t = ev.target;
  if (ev.ctrlKey || ev.metaKey || ev.altKey || /^(INPUT|TEXTAREA|SELECT)$/.test(t.tagName) || t.isContentEditable || document.getElementById('whatsnew')) return;
  const rows = listRows(), row = rows[cursor];
  const press = sel => { const b = row?.querySelector(sel); if (b) { b.click(); return true; } return false; };
  switch (ev.key) {
    case 'j': case 'ArrowDown': if (rows.length) { ev.preventDefault(); moveCursor(cursor + 1); } break;
    case 'k': case 'ArrowUp': if (rows.length) { ev.preventDefault(); moveCursor(cursor - 1); } break;
    case 'Enter': if (row && t === document.body) { const a = row.querySelector('a.t'); if (a) location.hash = a.getAttribute('href'); } break;
    case 'x': if (press('td.pick input')) ev.preventDefault(); break;
    case 'p': if (Date.now() - goKey < 1200) location.hash = '#/people'; else press('[data-act=prepare]'); break;
    case 'a': press('[data-act=applied]'); break;
    case 'n': press('[data-act=no]'); break;
    case 'o': { const a = row?.querySelector('a[target=_blank]'); if (a) window.open(a.href, '_blank', 'noopener'); break; }
    case 'c': ev.preventDefault(); openAssistant(); break;
    case '/': ev.preventDefault(); document.getElementById('find')?.focus(); break;
    case '?': toast('Keys: j/k move · Enter open · c ask Claude · x tick · p prepare · a I applied · n not for me · o open the posting · / find · g then t/r/p for Today/Roles/People'); break;
    case 'g': goKey = Date.now(); break;
    case 't': if (Date.now() - goKey < 1200) location.hash = '#/today'; break;
    case 'r': if (Date.now() - goKey < 1200) location.hash = '#/roles'; break;
  }
});
let goKey = 0;
window.addEventListener('hashchange', () => { if (bell.open) bellShow(false); const f = document.getElementById('find'); if (f) f.value = ''; document.getElementById('found')?.setAttribute('hidden', ''); navigate(); });

// The program says when something changed; open pages bring themselves up to date.
let pendingTopics = new Set(), flushTimer;
function flush() {
  if (typing()) { flushTimer = setTimeout(flush, 1500); return; }
  const topics = pendingTopics;
  pendingTopics = new Set();
  refreshState();
  if (bell.open && topics.has('notices')) bellLoad();
  const mine = app.page?.topics || [];
  if (mine.some(t => topics.has(t))) reload(true);
}
function listen() {
  const es = new EventSource('/api/events');
  es.onmessage = m => {
    let topics;
    try { topics = JSON.parse(m.data); } catch { return; }
    topics.forEach(t => pendingTopics.add(t));
    // The conversation with Claude keeps up even while the person is typing.
    if (topics.includes('assistant')) refreshAssistant();
    clearTimeout(flushTimer);
    flushTimer = setTimeout(flush, 250);
  };
}
setInterval(refreshState, 60000);
listen();
navigate();

// In Job Hunt's own window, a link to somewhere else (a posting, LinkedIn)
// opens in the person's browser, where the side panel is.
if (window.jhNative) {
  const outside = href => { try { const u = new URL(href, location.href); return (u.protocol === 'http:' || u.protocol === 'https:') && u.origin !== location.origin ? u.href : ''; } catch { return ''; } };
  document.addEventListener('click', ev => {
    const a = ev.target.closest?.('a[href]');
    const to = a && outside(a.getAttribute('href'));
    if (to) { ev.preventDefault(); window.jhOpen(to); }
  }, true);
  const open = window.open.bind(window);
  window.open = (href, ...rest) => { const to = outside(href); if (to) { window.jhOpen(to); return null; } return open(href, ...rest); };
}
