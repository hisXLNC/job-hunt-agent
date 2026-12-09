// What both steps of the Shortcut share: a box at the foot of the page that tells the person
// what happened. The page is never trusted: everything shown is put in as text, inside a closed
// box the page's own styles and scripts don't reach. (jhSay, which answers the Shortcut once,
// is in the wrapper every script gets: shortcut.go.)
const jhShort = (s, n) => { s = String(s == null ? '' : s).replace(/\s+/g, ' ').trim(); return s.length > n ? s.slice(0, n) + '…' : s; };
// `link`: one place to go, { text, href }, only ever an https address Job Hunt itself checked.
function jhBox(tone, title, lines, lists, foot, link) {
  document.querySelectorAll('[data-jobhunt-box]').forEach(n => n.remove());
  const dark = typeof matchMedia === 'function' && matchMedia('(prefers-color-scheme: dark)').matches;
  const look = (n, s) => { for (const k of Object.keys(s)) n.style.setProperty(k, s[k], 'important'); return n; };
  const make = (tag, text, s) => { const n = document.createElement(tag); if (text) n.textContent = text; return look(n, s || {}); };
  const holder = make('div', '', { all: 'initial', position: 'fixed', left: '0', right: '0', bottom: '0', 'z-index': '2147483647' });
  holder.setAttribute('data-jobhunt-box', '');
  const root = holder.attachShadow ? holder.attachShadow({ mode: 'closed' }) : holder;
  const edge = dark ? '#2B3345' : '#D9DEE8';
  const card = make('div', '', {
    margin: '12px', padding: '14px 16px', 'border-radius': '14px', font: '15px/1.45 -apple-system, system-ui, sans-serif',
    background: dark ? '#171C28' : '#ffffff', color: dark ? '#E8ECF4' : '#131722', border: '1px solid ' + edge,
    'box-shadow': '0 8px 28px rgba(0,0,0,.28)', 'max-height': '55vh', 'overflow-y': 'auto', '-webkit-overflow-scrolling': 'touch',
  });
  const ink = tone === 'good' ? (dark ? '#6FD39A' : '#18794E') : tone === 'warn' ? (dark ? '#F2B45C' : '#8A5A00') : 'inherit';
  card.append(make('div', title, { 'font-weight': '600', 'margin-bottom': '6px', color: ink }));
  for (const l of lines || []) card.append(make('div', l, { 'margin-top': '4px', 'overflow-wrap': 'anywhere' }));
  for (const [head, items] of lists || []) {
    card.append(make('div', head, { 'margin-top': '10px', 'font-weight': '600' }));
    for (const it of items) card.append(make('div', '• ' + it, { 'margin-top': '3px', 'padding-left': '4px', 'overflow-wrap': 'anywhere' }));
  }
  if (link && /^https:\/\//.test(link.href)) {
    const a = make('a', link.text, { display: 'block', 'margin-top': '8px', 'font-weight': '600', color: dark ? '#8FB4FF' : '#1D4ED8', 'text-decoration': 'underline', 'overflow-wrap': 'anywhere' });
    a.href = link.href;
    a.rel = 'noopener noreferrer';
    card.append(a);
  }
  if (foot) card.append(make('div', foot, { 'margin-top': '10px', opacity: '.75' }));
  // Every box can be closed, the waiting ones too: if the next step never comes, it must not stay.
  const shut = make('button', 'Close', {
    'margin-top': '10px', 'min-height': '44px', padding: '0 18px', 'border-radius': '10px', font: 'inherit', 'font-weight': '600',
    border: '1px solid ' + edge, background: 'transparent', color: 'inherit',
  });
  shut.type = 'button';
  shut.addEventListener('click', () => holder.remove());
  card.append(shut);
  root.append(card);
  (document.body || document.documentElement).append(holder);
}
