// Job Hunt on the phone: Today, every role, a role, replies, interviews, people,
// adding a role from a link, and getting the form filler. A small
// page of its own, because the phone can only make a few calls (see
// internal/api/reach.go). Everything shown is put in as text, never as HTML.
import { tidyPlace, shortPay, applicantsText, KIND } from '/say.js';

const el = (tag, attrs, ...kids) => {
  const n = document.createElement(tag);
  for (const [k, v] of Object.entries(attrs || {})) {
    if (v == null || v === false) continue;
    if (k === 'on') for (const [ev, fn] of Object.entries(v)) n.addEventListener(ev, fn);
    else if (k === 'class') n.className = v;
    else n.setAttribute(k, v === true ? '' : v);
  }
  for (const kid of kids.flat()) if (kid != null && kid !== false && kid !== '') n.append(kid.nodeType ? kid : String(kid));
  return n;
};
// A small drawing, built piece by piece like everything else here.
const draw = (...shapes) => {
  const NS = 'http://www.w3.org/2000/svg', s = document.createElementNS(NS, 'svg');
  s.setAttribute('viewBox', '0 0 24 24'); s.setAttribute('aria-hidden', 'true');
  for (const [tag, attrs] of shapes) { const n = document.createElementNS(NS, tag); for (const [k, v] of Object.entries(attrs)) n.setAttribute(k, v); s.append(n); }
  return s;
};
const ICON = {
  roles: () => draw(['rect', { x: 3, y: 7, width: 18, height: 13, rx: 2 }], ['path', { d: 'M9 7V5a1 1 0 011-1h4a1 1 0 011 1v2M3 13h18' }]),
  today: () => draw(['circle', { cx: 12, cy: 12, r: 4 }], ['path', { d: 'M12 2v3M12 19v3M2 12h3M19 12h3M5 5l2 2M17 17l2 2M19 5l-2 2M7 17l-2 2' }]),
  replies: () => draw(['rect', { x: 3, y: 5, width: 18, height: 14, rx: 2 }], ['path', { d: 'M3 7l9 6 9-6' }]),
  interviews: () => draw(['path', { d: 'M4 5h16v11H9l-5 4z' }]),
  people: () => draw(['circle', { cx: 9, cy: 8, r: 3.5 }], ['path', { d: 'M2.5 20c.6-3.6 3.2-5.5 6.5-5.5s5.9 1.9 6.5 5.500M16 4.800a3.500 3.500 0 010 6.400M18.500 14.800c1.700.8 2.700 2.500 3 5.200' }]),
  add: () => draw(['circle', { cx: 12, cy: 12, r: 9 }], ['path', { d: 'M12 8v8M8 12h8' }]),
  back: () => draw(['path', { d: 'M15 5l-7 7 7 7' }]),
  again: () => draw(['path', { d: 'M20 12a8 8 0 1 1-2.340-5.660M20 4v5h-5' }]),
};
const page = document.getElementById('page'), tabs = document.getElementById('tabs'), title = document.getElementById('title');
const bar = document.getElementById('bar'), back = document.getElementById('back'), againButton = document.getElementById('again');
againButton.append(ICON.again());
let me = null;

async function call(method, path, body) {
  const r = await fetch('/api/' + path, { method, headers: method === 'GET' ? {} : { 'X-JobHunt': '1', 'Content-Type': 'application/json' }, body: body ? JSON.stringify(body) : undefined });
  if (r.status === 401) { me = null; throw Object.assign(new Error('pair'), { pair: true }); }
  if (r.status === 426) { location.href = 'https://' + location.host + '/'; throw new Error('The connection is encrypted now. Opening the new address…'); }
  const d = await r.json().catch(() => ({}));
  if (!r.ok) throw new Error(d.error || 'That didn\'t work. Try again.');
  return d;
}
const get = p => call('GET', p), put = (p, b) => call('PUT', p, b || {});
// Much of what a button asks for takes Job Hunt a while, so after each one the strip above the tabs looks again.
const post = async (p, b) => { const d = await call('POST', p, b || {}); setTimeout(watch, 400); return d; };

// The strip above the tabs: what Job Hunt is doing now and how far along. It asks every two seconds
// while something runs and not at all otherwise; opening a page or pressing a button makes it look again.
let workTimer = 0, working = new Map();
async function watch() {
  clearTimeout(workTimer);
  if (!me || document.hidden) return;
  let jobs;
  try { jobs = (await get('phone/doing')).jobs || []; } catch { return; }
  const strip = document.getElementById('work'), before = working;
  working = new Map(jobs.map(j => [j.name, j.doing]));
  const done = [...before].filter(([name]) => !working.has(name)).map(([, doing]) => doing);
  const j = jobs[0];
  if (j) {
    const pc = Math.min(Math.max(j.percent | 0, 0), 100), more = jobs.length - 1;
    strip.replaceChildren(el('div', { class: 'row' }, el('b', {}, j.doing), el('span', { class: 'step' }, dots(j.step, more ? `and ${more} more` : '')), el('span', { class: 'n' }, pc + '%')),
      el('progress', { max: 100, value: pc, 'aria-label': j.doing }));
  }
  strip.hidden = !j;
  document.body.classList.toggle('working', !!j);
  if (done.length) {
    toast('Finished: ' + done.join(', ').replace(/^./, c => c.toLowerCase()));
    // What it found or wrote is on the list now, unless the person is in the middle of typing.
    if (!/^(INPUT|TEXTAREA|SELECT)$/.test(document.activeElement?.tagName || '') && !typed()) show();
  }
  if (jobs.length) workTimer = setTimeout(watch, 2000);
}
document.addEventListener('visibilitychange', () => { if (!document.hidden) watch(); });
// A phone reaches Job Hunt by a plain address, where a browser gives a page no clipboard of the
// newer kind: the older way, through a box that is there only for the moment, still works.
function copyText(t) {
  const older = () => {
    const box = el('textarea', { readonly: true }, t), at = scrollY;
    document.body.append(box);
    box.focus({ preventScroll: true }); box.select(); box.setSelectionRange(0, t.length);
    let ok = false;
    try { ok = document.execCommand('copy'); } catch (e) { ok = false; }
    box.remove(); scrollTo(0, at);
    toast(ok ? 'Copied' : 'Couldn\'t copy. Select the text instead.');
  };
  if (navigator.clipboard) navigator.clipboard.writeText(t).then(() => toast('Copied'), older); else older();
}

// A button that does one thing, says so, and draws the page again.
const doing = (label, fn, cls = 'btn') => el('button', { class: cls, type: 'button', on: { click: async ev => {
  const b = ev.currentTarget, was = b.textContent; b.disabled = true;
  try { await fn(b); } catch (e) { fail(e); } finally { if (b.isConnected) { b.disabled = false; b.textContent = was; } }
} } }, label);

// A link shared to Job Hunt from another app arrives as ?url=…&text=…; it
// waits on the Add tab.
let shared = '';
{
  const q = new URLSearchParams(location.search);
  const found = [q.get('url'), q.get('text'), q.get('title')].filter(Boolean).join(' ');
  if (found) { shared = found.slice(0, 2000); history.replaceState(null, '', '/#add'); }
}

let toastTimer;
function toast(text) {
  const t = document.getElementById('toast');
  t.textContent = text; t.hidden = false;
  clearTimeout(toastTimer); toastTimer = setTimeout(() => { t.hidden = true; }, 3200);
}
const safeUrl = u => (/^https?:\/\//i.test(u || '') ? u : '');
function ago(ts, now) {
  const s = Math.max(0, now - ts);
  if (s < 90) return 'just now';
  if (s < 5400) return Math.round(s / 60) + ' min ago';
  if (s < 129600) return Math.round(s / 3600) + ' h ago';
  return Math.round(s / 86400) + ' days ago';
}
const when = ts => new Date(ts * 1000).toLocaleString('en-GB', { weekday: 'short', day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit' });
const fitTone = n => (n >= 80 ? 'good' : n >= 60 ? 'ok' : 'low');
const applicants = n => `${applicantsText(n)} applicant${n === 1 ? '' : 's'}`;
const dots = (...parts) => parts.filter(Boolean).join(' · ');
const sec = text => el('h3', { class: 'sec' }, text);

const TODO = { apply: ['Send', 'hot'], decide: ['Prepare', 'blue'], mail: ['Reply', 'blue'], talk: ['Interview', 'blue'], chase: ['Follow up', 'warn'], send: ['Send note', 'good'], meet: ['Write to', 'good'] };
// Today's groups, in the computer's words.
const SECTION = { talk: 'They are waiting', mail: 'They are waiting', apply: 'Ready to send', decide: 'Worth preparing' };
const sectionOf = c => SECTION[c.kind] || 'People and follow-ups';

// What stands along the top: the page's name, or on a page about one thing the way back and whose it is.
const LISTS = { today: 'Today', roles: 'Roles', replies: 'Replies', interviews: 'Interviews', people: 'People', add: 'Add' };
// A list's name without what it is filtered by: "roles?stage=ready" is Roles.
const listOf = h => String(h).split('?')[0];
let lastList = 'today', heading = null;
function top(text, backTo) {
  heading?.disconnect(); heading = null;
  title.textContent = text; title.hidden = false;
  bar.className = backTo ? 'one' : '';
  back.hidden = !backTo;
  if (backTo) { back.href = '#' + backTo; back.replaceChildren(ICON.back(), LISTS[listOf(backTo)] || 'Back'); }
}
// A page about one thing says its name once: in the page while that is in view, along the top once it has scrolled away.
function nameOnce(node) {
  title.hidden = true;
  heading = new IntersectionObserver(([e]) => { title.hidden = e.isIntersecting; }, { rootMargin: `-${bar.offsetHeight}px 0px 0px 0px` });
  heading.observe(node);
}

function unpaired(old) {
  top('Job Hunt');
  tabs.replaceChildren();
  page.replaceChildren(el('div', { class: 'card col' }, el('h2', {}, old ? 'That code has been used or has run out' : 'This phone isn\'t paired yet'),
    el('p', { class: 's' }, 'On your computer open Job Hunt, go to Settings, then Connections, then "Job Hunt on your phone", and press "Add a phone". Point this phone\'s camera at the code it shows.')));
}

let waiting = 0;
function nav(on) {
  const tab = (key, label, n) => el('a', { href: '#' + key, class: on === key ? 'on' : '', 'aria-current': on === key ? 'page' : null }, ICON[key](), label, n ? el('b', {}, n) : '');
  tabs.replaceChildren(tab('today', 'Today'), tab('roles', 'Roles'), tab('replies', 'Replies', waiting), tab('interviews', 'Interviews'), tab('people', 'People'), tab('add', 'Add'));
}

// One thing on Today. What it asks of you is said by the group it is under, and by a tag only where a group holds more than one kind.
function todayItem(c, mixed, now) {
  const [word, tone] = TODO[c.kind] || ['', ''];
  const href = c.kind === 'mail' ? '#replies' : c.kind === 'talk' ? '#interviews' : c.role_id ? '#role/' + c.role_id : c.person_id ? '#person/' + c.person_id : null;
  const role = c.kind === 'apply' || c.kind === 'decide' || c.kind === 'chase';
  const time = c.kind === 'talk' ? when(c.at) : c.at ? ago(c.at, now) : '';
  const small = dots(time, role && c.fit > 0 && c.seen != null && c.seen >= 0 ? applicants(c.seen) : '');
  const body = el('div', { class: 'row top' }, el('div', { class: 'grow' },
    el('div', { class: 't' }, c.title), el('div', { class: 's cut' }, c.sub),
    !role && c.why ? el('div', { class: 's two-lines' }, c.why) : '',
    (mixed && word) || c.fresh || small ? el('div', { class: 'line' }, mixed && word ? el('span', { class: 'tag ' + tone }, word) : '', c.fresh ? el('span', { class: 'tag hot' }, 'Fresh') : '', small ? el('span', { class: 'm' }, small) : '') : '',
    href ? '' : el('div', { class: 'm gap' }, 'Done on your computer.')),
    c.fit > 0 ? el('div', { class: 'fit ' + fitTone(c.fit) }, c.fit, el('small', {}, 'fit')) : '');
  return href ? el('a', { href }, body) : el('div', {}, body);
}

async function today() {
  const d = await get('today'), now = Date.now() / 1000;
  top('Today');
  waiting = d.cards.filter(c => c.kind === 'mail').length;
  nav('today');
  const groups = new Map();
  for (const c of d.cards) { const g = sectionOf(c); if (!groups.has(g)) groups.set(g, []); groups.get(g).push(c); }
  const lists = [...groups].flatMap(([name, cards]) => {
    const mixed = new Set(cards.map(c => (TODO[c.kind] || [])[0])).size > 1;
    return [sec(name), el('div', { class: 'card list' }, cards.map(c => todayItem(c, mixed, now)))];
  });
  const unwritten = d.cards.filter(c => c.kind === 'chase' && !c.body).length;
  const numbers = el('div', { class: 'card stats' }, d.numbers.map(n => el('div', {},
    el('b', { class: n.tone === 'hot' ? 'hot' : n.tone === 'good' ? 'good' : '' }, n.of ? [String(n.done || 0), el('small', {}, ' of ' + n.of)] : n.value),
    el('span', {}, n.value === '1' && n.label === 'People who know you' ? 'person who knows you' : n.label.toLowerCase()))));
  page.replaceChildren(numbers,
    ...(lists.length ? lists : [el('div', { class: 'empty' }, 'Your list is clear.')]),
    el('div', { class: 'col gap' }, doing('Search for new roles now', async b => { b.textContent = 'Starting…'; await post('search'); toast('Searching. How far along it is shows above the tabs.'); }),
      unwritten > 1 ? doing(`Write all ${unwritten} follow-ups`, async b => { b.textContent = 'Starting…'; const r = await post('roles/chaseall'); toast(r.writing ? `Writing ${r.writing}. Load again in a minute.` : 'Every follow-up is written already.'); }) : ''));
}

// Every role, as on the computer: one list, filtered by where each stands, with more rows as the end comes near.
const STAGE = { found: 'Worth a look', ready: 'Ready to send', applied: 'Applied', reply: 'In conversation', interview: 'Interview', offer: 'Offer' };
const CLOSED = { screened: 'Set aside', no: 'Not interested', rejected: 'They said no', expired: 'Taken down', withdrawn: 'Withdrawn' };
const STAGE_TONE = { ready: 'hot', applied: 'blue', reply: 'good', interview: 'good', offer: 'good' };
const SORTS = [['age', 'Newest first'], ['fit', 'Best fit first'], ['applicants', 'Fewest applicants first'], ['company', 'By employer']];
const ROLES_AT_ONCE = 30;
const rolesShown = {};   // how many rows each filtered list had, so the way back shows as many
let rolesEnd = null;
function roleRow(r, now) {
  const fit = r.fit_tailored > r.fit ? r.fit_tailored : r.fit;
  const word = r.closed ? CLOSED[r.closed] || r.closed : STAGE[r.stage] || '';
  const later = !r.closed && r.later_until > now;
  return el('a', { href: '#role/' + r.id }, el('div', { class: 'row top' }, el('div', { class: 'grow' },
    el('div', { class: 't' }, r.title), el('div', { class: 's cut' }, dots(r.company, tidyPlace(r.location), shortPay(r.pay))),
    el('div', { class: 'line' }, word ? el('span', { class: 'tag ' + (r.closed ? '' : STAGE_TONE[r.stage] || '') }, word) : '', later ? el('span', { class: 'tag' }, 'Saved for later') : '', r.preparing ? el('span', { class: 'tag blue' }, 'Preparing') : '',
      el('span', { class: 'm' }, dots(r.applied_at ? 'applied ' + ago(r.applied_at, now) : r.posted_at ? 'posted ' + ago(r.posted_at, now) : '', !r.closed && r.applicants >= 0 ? applicants(r.applicants) : '')))),
    fit > 0 ? el('div', { class: 'fit ' + fitTone(fit) }, fit, el('small', {}, 'fit')) : ''));
}
async function roles(h) {
  const q = new URLSearchParams(h.split('?')[1] || '');
  const where = q.get('where') || '', sort = SORTS.some(s => s[0] === q.get('sort')) ? q.get('sort') : 'age', find = (q.get('q') || '').slice(0, 100);
  const ask = (size, pageNo) => {
    const u = new URLSearchParams({ size, page: pageNo, sort });
    if (STAGE[where]) u.set('stage', where);
    else if (where === 'later') u.set('later', '1');
    else if (where === 'ended') u.set('closed', 'rejected,expired,withdrawn');
    else if (CLOSED[where]) u.set('closed', where);
    if (find) u.set('q', find);
    return get('roles?' + u);
  };
  // Coming back from a role, as many rows as were there; otherwise the first lot.
  const first = Math.min(Math.max(Math.ceil((rolesShown[h] || 0) / ROLES_AT_ONCE) * ROLES_AT_ONCE, ROLES_AT_ONCE), 990);
  const d = await ask(first, 1), c = d.counts || {};
  top('Roles');
  nav('roles');
  const go = patch => { for (const [k, v] of Object.entries(patch)) { if (v) q.set(k, v); else q.delete(k); } const s = q.toString(); location.hash = s ? 'roles?' + s : 'roles'; };
  const open = Object.keys(STAGE).reduce((n, s) => n + (c[s] || 0), 0), ended = (c['closed:rejected'] || 0) + (c['closed:expired'] || 0) + (c['closed:withdrawn'] || 0);
  // A place with nothing in it is left out, unless it is the one chosen.
  const opt = (value, label, n) => (n || value === where ? el('option', { value, selected: value === where }, `${label} (${n || 0})`) : '');
  const pick = el('select', { 'aria-label': 'Which roles', on: { change: ev => go({ where: ev.currentTarget.value }) } },
    el('option', { value: '', selected: !where }, `All open (${open})`), Object.keys(STAGE).map(s => opt(s, STAGE[s], c[s])), opt('later', 'Saved for later', c.later),
    opt('screened', 'Set aside', c['closed:screened']), opt('no', 'Not interested', c['closed:no']), opt('ended', 'Ended', ended));
  const order = el('select', { 'aria-label': 'In what order', on: { change: ev => go({ sort: ev.currentTarget.value === 'age' ? '' : ev.currentTarget.value }) } }, SORTS.map(([v, label]) => el('option', { value: v, selected: v === sort }, label)));
  const box = el('input', { type: 'text', inputmode: 'search', enterkeyhint: 'search', 'aria-label': 'Find a role', placeholder: 'Find by title or employer', value: find });
  const form = el('form', { class: 'filters', on: { submit: ev => { ev.preventDefault(); box.blur(); go({ q: box.value.trim() }); } } }, box, el('div', { class: 'two' }, pick, order));
  const list = el('div', { class: 'card list' }), foot = el('p', { class: 'm mid' });
  let have = 0, busy = false;
  const put = rows => { list.append(...rows.map(r => roleRow(r, d.now))); have += rows.length; rolesShown[h] = have; };
  const say = () => { foot.textContent = have >= d.total ? (d.total > 1 ? `All ${d.total} shown` : '') : `${have} of ${d.total} shown. More appear as you scroll.`; };
  put(d.roles); say();
  rolesEnd?.disconnect();
  rolesEnd = new IntersectionObserver(async ([e]) => {
    if (!e.isIntersecting || busy || have >= d.total || have % ROLES_AT_ONCE) return;
    busy = true;
    try { const more = await ask(ROLES_AT_ONCE, have / ROLES_AT_ONCE + 1); if (!foot.isConnected) return; put(more.roles); if (!more.roles.length) d.total = have; say(); } catch (err) { fail(err); } finally { busy = false; }
  }, { rootMargin: '600px' });
  page.replaceChildren(form, d.roles.length ? list : el('div', { class: 'empty' }, find ? `No role here matches "${find}".` : where ? 'None here.' : 'No roles yet. Job Hunt finds them as it searches; you can add one under Add.'), foot);
  rolesEnd.observe(foot);
}

// The letter as it prints: words between two asterisks in bold, a line that starts with a dash as a bullet.
function letterView(text) {
  const box = el('div', { class: 'letter' });
  String(text || '').split('\n').forEach((line, i) => {
    if (i) box.append('\n');
    const parts = line.replace(/^(\s*)- /, '$1• ').split('**');
    if (parts.length % 2 === 0) box.append(parts.join(''));
    else parts.forEach((x, j) => { if (x) box.append(j % 2 ? el('b', {}, x) : x); });
  });
  return box;
}

async function role(id, stay) {
  const d = await get('roles/' + id), r = d.role, now = d.now;
  if (!location.hash.endsWith('/' + id)) return stay; // another page was opened meanwhile
  top(r.title, lastList === 'people' || lastList === 'add' ? 'today' : lastList);
  nav(lastList === 'replies' ? 'replies' : listOf(lastList) === 'roles' ? 'roles' : 'today');
  const url = safeUrl(r.apply_url || r.url), ready = !!d.letter, later = !r.closed && r.later_until > now;
  const act = (name, body, done) => async ev => {
    const b = ev.currentTarget; b.disabled = true;
    try { await keepNotes(); await post(`roles/${id}/${name}`, body); toast(done); await role(id, true); } catch (e) { fail(e); b.disabled = false; }
  };
  const workplace = r.workplace ? r.workplace[0].toUpperCase() + r.workplace.slice(1) : '';
  const facts = dots(tidyPlace(r.location), workplace, shortPay(r.pay));
  const state = dots(r.posted_at ? 'Posted ' + ago(r.posted_at, now) : '', r.applicants >= 0 ? applicants(r.applicants) : '', r.applied_at ? 'You applied ' + ago(r.applied_at, now) : '', r.closed ? 'Closed: ' + (r.closed_why || r.closed) : '', later ? 'Saved for later' : '');
  const tailored = r.fit_tailored > r.fit;
  const kids = [
    el('div', { class: 'card col' }, el('div', { class: 'row top' }, el('div', { class: 'grow' }, el('h2', {}, r.title), el('div', { class: 's' }, r.company), facts ? el('div', { class: 's' }, facts) : ''),
      r.fit >= 0 ? el('div', { class: 'fit ' + fitTone(tailored ? r.fit_tailored : r.fit) }, tailored ? r.fit_tailored : r.fit, el('small', {}, tailored ? `fit, from ${r.fit}` : 'fit')) : ''),
      state ? el('div', { class: 'm' }, state) : '',
      d.reading?.summary ? el('p', { class: 's' }, d.reading.summary) : ''),
  ];
  if (!r.closed) {
    if (url) kids.push(el('a', { class: 'btn p', href: url, target: '_blank', rel: 'noopener noreferrer' }, 'Open the posting'));
    if (ready) kids.push(sec('Your CV and letter, ready to attach'), el('div', { class: 'three' }, el('a', { class: 'btn', href: `/api/roles/${id}/cv.pdf` }, 'CV'), el('a', { class: 'btn', href: `/api/roles/${id}/letter.pdf` }, 'Letter'), el('a', { class: 'btn', href: `/api/roles/${id}/both.pdf` }, 'Both')));
    else if (d.preparing) kids.push(el('div', { class: 'card s' }, 'Writing your CV and letter. About a minute, then load again.'));
    else if (r.fit >= 0 && r.stage !== 'applied') kids.push(el('button', { class: 'btn', type: 'button', on: { click: act('prepare', {}, 'Writing your CV and letter') } }, 'Prepare my CV and letter'));
    if (r.stage === 'applied') kids.push(el('button', { class: 'btn', type: 'button', on: { click: act('unapply', {}, 'Put back') } }, 'I didn\'t send it'));
    else if (!r.applied_at) kids.push(sec('Once you have decided'), el('div', { class: 'two' }, el('button', { class: 'btn', type: 'button', on: { click: act('applied', {}, 'Marked as applied') } }, 'I applied'),
      el('button', { class: 'btn q', type: 'button', on: { click: ev => { if (confirm('Not for you? Job Hunt will never bring this role back.')) act('no', {}, 'Set aside')(ev); } } }, 'Not for me')));
    if (!r.applied_at) kids.push(...(later ? [el('button', { class: 'btn', type: 'button', on: { click: act('later', { days: 0 }, 'Back on Today') } }, 'Bring back to Today')]
      : [sec('Save for later'), el('div', { class: 'three' }, [[1, 'Tomorrow'], [3, '3 days'], [7, 'Next week']].map(([n, label]) => el('button', { class: 'btn', type: 'button', on: { click: act('later', { days: n }, 'Saved for later') } }, label)))]));
  }
  kids.push(...chasePart(id, d));
  if (d.letter) {
    // Read first, edit when asked: the words themselves stay in the page, so nothing typed is lost.
    const text = el('textarea', { rows: 12, 'aria-label': 'Your letter' }, d.letter);
    const view = letterView(d.letter);
    const reading = el('div', { class: 'col' }, view, el('div', { class: 'two' },
      el('button', { class: 'btn', type: 'button', on: { click: () => { reading.hidden = true; editing.hidden = false; text.focus(); } } }, 'Edit the letter'), doing('Copy', () => copyText(view.textContent))));
    const editing = el('div', { class: 'col', hidden: true }, text, el('p', { class: 'm' }, 'Words between two asterisks print in bold; a line that starts with a dash is a bullet.'),
      el('div', { class: 'two' }, doing('Save', async () => { await post(`roles/${id}/letter`, { text: text.value }); text.value = text.defaultValue; toast('Letter saved'); await role(id, true); }, 'btn p'),
        el('button', { class: 'btn', type: 'button', on: { click: () => { text.value = text.defaultValue; editing.hidden = true; reading.hidden = false; } } }, 'Cancel')));
    kids.push(sec('Your letter'), el('div', { class: 'card col' }, reading, editing,
      ask(id, 'askletter', 'undoletter', d.letter_prev, 'What to change in the letter', 'Shorter, and lead with my project', 'Letter written again', 'The letter is as it was')));
  }
  if (d.cv?.doc) kids.push(sec('Your CV for this role'), el('div', { class: 'card col' },
    el('p', { class: 's' }, `${(d.cv.doc.changes || []).filter(c => !c.off).length} changes to your CV for this role. Read them on your computer, or ask for something different here.`),
    ask(id, 'askcv', 'undocv', d.cv.doc.prev, 'What to change in the CV', 'Make more of the team I managed', 'CV tailored again', 'The CV changes are as they were')));
  const notes = el('textarea', { rows: 3, 'aria-label': 'Your notes on this role', placeholder: 'Who referred you, what the recruiter said…' }, d.my_notes || '');
  // Notes not saved yet are saved by any button that draws the page again.
  const keepNotes = async () => { if (notes.value === notes.defaultValue) return; await post(`roles/${id}/notes`, { text: notes.value }); notes.defaultValue = notes.value; };
  kids.push(sec('Your notes'), el('div', { class: 'card col' }, notes, doing('Save notes', async () => { await keepNotes(); toast('Saved'); })));
  kids.push(el('p', { class: 'm mid' }, 'Filling the form for you happens in the side panel on your computer.'));
  const was = stay ? unsaved() : new Map();
  page.replaceChildren(...kids);
  putBack(was);
  nameOnce(page.querySelector('h2'));
  return stay;
}

// What is typed and not saved stays when the page is drawn again under it; the box it is in is opened again.
const boxes = () => [...page.querySelectorAll('textarea, input')];
const unsaved = () => new Map(boxes().filter(x => x.value !== x.defaultValue).map(x => [x.getAttribute('aria-label') + '|' + x.defaultValue, x.value]));
function putBack(was) {
  for (const x of boxes()) {
    const v = was.get(x.getAttribute('aria-label') + '|' + x.defaultValue);
    if (v === undefined) continue;
    x.value = v;
    const shut = x.closest('[hidden]');
    if (shut) { shut.hidden = false; shut.previousElementSibling.hidden = true; }
  }
}

// Asking Claude to change the letter or the CV, with a way back.
function ask(id, what, undo, prev, label, example, done, undone) {
  const box = el('input', { type: 'text', 'aria-label': label, placeholder: example });
  return el('div', { class: 'col' }, el('div', { class: 's' }, label),
    box, doing('Ask for this change', async b => {
      if (!box.value.trim()) { toast('Say what to change.'); return; }
      b.textContent = 'Writing…';
      await post(`roles/${id}/${what}`, { ask: box.value.trim() }); toast(done); box.value = ''; await role(id, true);
    }),
    prev ? doing('Undo the last change' + (prev.ask ? `: "${prev.ask.slice(0, 40)}"` : ''), async () => { await post(`roles/${id}/${undo}`); toast(undone); await role(id, true); }, 'btn q') : '');
}

// The follow-up on an application that has gone quiet.
function chasePart(id, d) {
  const r = d.role, c = d.chase;
  if (r.closed || r.stage !== 'applied' || !r.applied_at) return [];
  if (c?.sent_at) return [el('div', { class: 'card s' }, 'You followed up ' + ago(c.sent_at, d.now) + '. One is enough.')];
  if (c?.body && !c.dropped_at) {
    const subj = el('input', { type: 'text', 'aria-label': 'Subject', value: c.subject || '' }), text = el('textarea', { rows: 8, 'aria-label': 'Your follow-up' }, c.body);
    return [sec('Your follow-up'), el('div', { class: 'card col' }, c.to ? el('div', { class: 's' }, 'To ' + dots(c.to, c.email)) : '', subj, text,
      el('div', { class: 'two' }, doing('Save', async () => { await post(`roles/${id}/chasesave`, { subject: subj.value, text: text.value }); subj.defaultValue = subj.value; text.defaultValue = text.value; toast('Saved'); }), doing('Copy', () => copyText(text.value))),
      el('div', { class: 'two' }, doing('I sent it', async () => { await post(`roles/${id}/chasesave`, { subject: subj.value, text: text.value }); await post(`roles/${id}/chasesent`); subj.defaultValue = subj.value; text.defaultValue = text.value; toast('Noted'); await role(id, true); }, 'btn p'),
        doing('Let it go', async () => { await post(`roles/${id}/chasedrop`); toast('No follow-up for this one'); await role(id, true); }, 'btn q')),
      el('p', { class: 'm' }, 'Job Hunt wrote it; you send it, from your own mail.'))];
  }
  if (!d.chase_due) return [];
  return [el('div', { class: 'card col' }, el('div', {}, el('div', { class: 't' }, 'No reply yet'), el('p', { class: 's' }, 'One short follow-up is normal. Job Hunt writes it; you send it.')),
    el('div', { class: 'two' }, doing('Write follow-up', async b => { b.textContent = 'Writing…'; await post(`roles/${id}/chase`); await role(id, true); }, 'btn p'),
      doing('Let it go', async () => { await post(`roles/${id}/chasedrop`); await role(id, true); }, 'btn q')))];
}

function noteState(n) {
  if (!n) return ['Not written to', ''];
  return { draft: ['Note drafted', 'warn'], sent: ['Written to', 'blue'], quiet: ['No answer', ''], replied: ['Answered', 'good'] }[n.state] || ['', ''];
}

async function people() {
  const d = await get('people?size=60&page=1'), now = Date.now() / 1000;
  top('People');
  nav('people');
  page.replaceChildren(el('div', { class: 's' }, `${d.know} ${d.know === 1 ? 'person knows' : 'people know'} who you are`),
    d.people.length ? el('div', { class: 'card list' }, d.people.map(p => {
      const [word, tone] = p.knows_you_at ? ['Knows you', 'good'] : noteState(p.note);
      return el('a', { href: '#person/' + p.id }, el('div', { class: 't' }, p.name), el('div', { class: 's cut' }, dots(p.title, p.company)),
        el('div', { class: 'line' }, word ? el('span', { class: 'tag ' + tone }, word) : '', el('span', { class: 'm' }, dots(KIND[p.kind], p.note?.sent_at ? ago(p.note.sent_at, now) : ''))));
    })) : el('div', { class: 'empty' }, 'Nobody here yet. Job Hunt finds people to write to from your computer.'),
    d.total > d.people.length ? el('p', { class: 'm mid' }, `The first ${d.people.length} of ${d.total}. The rest are on your computer.`) : '');
}

async function person(id, stay) {
  const d = await get('people/' + id), p = d.person, n = d.notes?.[0], url = safeUrl(p.url), now = Date.now() / 1000;
  top(p.name, lastList === 'today' ? 'today' : 'people');
  nav(lastList === 'today' ? 'today' : 'people');
  const again = purpose => async b => { b.textContent = 'Writing…'; await post(`people/${id}/note`, purpose ? { purpose } : {}); await person(id, true); };
  const kids = [el('div', { class: 'card col' }, el('div', {}, el('h2', {}, p.name), el('div', { class: 's' }, dots(p.title, p.company))), p.why ? el('p', { class: 's' }, p.why) : '')];
  if (url) kids.push(el('a', { class: 'btn', href: url, target: '_blank', rel: 'noopener noreferrer' }, 'Open their profile'));
  if (n) {
    const subj = n.channel === 'email' ? el('input', { type: 'text', 'aria-label': 'Subject', value: n.subject || '' }) : null;
    const body = el('textarea', { rows: n.channel === 'email' ? 9 : 6, 'aria-label': 'Your note' }, n.body);
    const save = async () => { await put(`notes/${n.id}`, { subject: subj?.value || '', body: body.value }); body.defaultValue = body.value; if (subj) subj.defaultValue = subj.value; };
    const mark = (what, said) => async () => { await save(); await post(`notes/${n.id}/${what}`); toast(said); await person(id, true); };
    kids.push(sec(n.state === 'draft' ? 'Your note, a draft' : n.sent_at ? 'Your note, sent ' + ago(n.sent_at, now) : 'Your note'),
      el('div', { class: 'card col' }, el('p', { class: 'm' }, (n.channel === 'linkedin' ? 'For the LinkedIn connect box. ' : 'An email. ') + 'Nothing is sent until you send it yourself.'), subj || '', body,
        el('div', { class: 'two' }, doing('Save', async () => { await save(); toast('Saved'); }), doing('Copy', async () => { await save(); copyText(body.value); })),
        n.state === 'draft' ? doing('I sent it', mark('sent', 'Noted. A reminder comes in a week if they are quiet.'), 'btn p') : '',
        n.state === 'sent' ? el('div', { class: 'two' }, doing('They answered', mark('replied', 'One more person who knows you'), 'btn p'), doing('Let it go', mark('quiet', 'Let go'), 'btn q')) : '',
        n.state === 'sent' || n.state === 'quiet' ? doing('Write a follow-up', again('nudge')) : '', n.state === 'replied' ? doing('Write a thank-you', again('thanks')) : '',
        n.state === 'draft' ? doing('Write it again', again('')) : ''));
  } else kids.push(doing('Write a note', again(''), 'btn p'));
  page.replaceChildren(...kids);
  nameOnce(page.querySelector('h2'));
  return stay;
}

// Adding a role from a link: pasted, or shared to Job Hunt from another app.
function add() {
  top('Add a role');
  nav('add');
  const box = el('textarea', { rows: 3, 'aria-label': 'The link to the posting', placeholder: 'https://…' }, shared);
  shared = '';
  page.replaceChildren(el('div', { class: 'card col' },
    el('p', { class: 's' }, 'Paste the link to a job posting, or share it to Job Hunt from your browser. Job Hunt reads it and scores it against your CV.'),
    box, doing('Add it', async b => {
      if (!/https?:\/\//i.test(box.value)) { toast('Paste a link that starts with https://'); return; }
      b.textContent = 'Reading…';
      const r = await post('roles/link', { text: box.value });
      toast('Added. Claude is reading it.');
      box.defaultValue = box.value;
      location.hash = 'role/' + r.id;
    }, 'btn p'),
    el('p', { class: 'm' }, 'A role you said no to stays closed. Some sites can only be read on your computer, with the side panel.')),
    el('a', { class: 'card col', href: '#fill' }, el('h2', {}, 'Fill in forms on this phone'),
      el('p', { class: 's' }, 'On an iPhone or iPad a shortcut fills in application forms in Safari, the way the side panel does on your computer. You make it once.')));
}

// Filling in forms on a phone. On an iPhone or iPad a Shortcut does it, run from Safari's Share
// button: this page makes its two links and gives the steps to build it (internal/api/shortcut.go).
// On Android a userscript add-on is being tried; so far its script only tests the way to the computer.
function fill() {
  top('Fill in forms', 'add');
  nav('add');
  const ua = navigator.userAgent;
  const apple = /iPhone|iPad|iPod/.test(ua) || (/Macintosh/.test(ua) && navigator.maxTouchPoints > 1), android = /Android/.test(ua);
  const steps = (...list) => el('ol', { class: 'steps s' }, list.map(x => el('li', {}, x)));
  const b = t => el('b', {}, t);
  const said = (...kids) => el('span', {}, ...kids);

  // The Shortcut.
  const links = el('div', { class: 'col' });
  const link = (label, url) => el('div', { class: 'col' }, el('div', { class: 't' }, label),
    el('textarea', { rows: 3, readonly: true, 'aria-label': label }, url),
    el('div', { class: 'row' }, el('button', { class: 'btn p', type: 'button', on: { click: () => copyText(url) } }, 'Copy it')));
  const makeTwo = doing('Make my two links', async () => {
    const r = await post('phone/shortcut');
    links.replaceChildren(link('First link: reads the form', (r.base || location.origin) + r.read), link('Second link: brings the answers', (r.base || location.origin) + r.fill),
      el('p', { class: 'm' }, 'These two links are this phone\'s key to your details and answers: keep them in the shortcut and don\'t pass them on. They are shown this once. Making them again ends these, and the shortcut then needs the new ones.'),
      el('p', { class: 'm' }, `They work wherever this page does at ${location.host}. If that is your home Wi-Fi's address and you also apply away from home, open Job Hunt at its Tailscale address and make them there instead: that address works at home too, with Tailscale on.`),
      r.base ? el('p', { class: 'm' }, 'Over your home Wi-Fi the shortcut goes unencrypted, because an iPhone won\'t let a shortcut use a certificate made at home. Made at the Tailscale address it is encrypted.') : '');
  }, 'btn p');
  const cut = [
    el('div', { class: 'card col' },
      el('p', { class: 's' }, 'On your computer the side panel fills in application forms. On an iPhone or iPad a shortcut does it: with the form open in Safari you tap Share, then Fill with Job Hunt.'),
      el('p', { class: 's' }, 'It types in your details and Job Hunt\'s answers, attaches your CV and letter where the form takes them, and stops. You read it and press Submit yourself.'),
      el('p', { class: 's' }, 'It works in Safari only: Apple lets a shortcut touch a page in no other browser. Your usual browser stays as it is for everything else.')),
    el('div', { class: 'card col' }, el('h2', {}, 'Make the shortcut, once'),
      steps(
        said('In the Settings app find ', b('Shortcuts'), ' (under ', b('Apps'), ' on a newer iPhone or iPad), then ', b('Advanced'), ', and turn on ', b('Allow Running Scripts'), '.'),
        said('Press ', b('Make my two links'), ' below.'),
        said('In the ', b('Shortcuts'), ' app press ', b('+'), ' and name the shortcut ', b('Fill with Job Hunt'), '. Press the ', b('ⓘ'), ', turn on ', b('Show in Share Sheet'), ', and under what it receives leave only ', b('Safari web pages'), ' ticked.'),
        said('Add the action ', b('Get Contents of URL'), ' and paste the first link as its address.'),
        said('Add the action ', b('Run JavaScript on Web Page'), '. Its page is the ', b('Shortcut Input'), '. Delete the sample script in its box, then tap the box and choose the variable ', b('Contents of URL'), ', so that is the whole script.'),
        said('Add ', b('Get Contents of URL'), ' again and paste the second link. Tap the arrow beside the address to show more, and set ', b('Method'), ' to ', b('POST'), '. Under ', b('Request Body'), ' (leave it on JSON) tap ', b('Add new field'), ', choose ', b('Text'), ', type ', b('form'), ' as the key, and for the value choose the variable ', b('JavaScript Result'), '.'),
        said('Add ', b('Run JavaScript on Web Page'), ' again. Its page is the ', b('Shortcut Input'), ' once more. Delete the sample script and choose the variable ', b('Contents of URL'), ': the one from the step just above it.')),
      makeTwo, links),
    el('div', { class: 'card col' }, el('h2', {}, 'Each time you apply'),
      steps(
        said('Open the role here in Job Hunt first, so Job Hunt knows which role the form is for. Then open its posting in Safari and go on to the application form.'),
        said('On the form tap Safari\'s ', b('Share'), ' button, then ', b('Fill with Job Hunt'), '. The first time on a site, Safari asks whether the shortcut may run there: allow it.'),
        said('A box at the foot of the page says what was filled in, what needs a check and what is left for you. Long questions can take a minute.'),
        said('Read every answer, then press the form\'s own Submit. On a form with several steps, run the shortcut again on each step.'))),
    el('div', { class: 'card col' }, el('h2', {}, 'If it doesn\'t work'),
      el('p', { class: 's' }, b('Invalid JavaScript: the script must call completion. '), 'A Run JavaScript box has lost its variable, which then shows in red (it happens when the action above it is replaced). Delete it and choose Contents of URL again.'),
      el('p', { class: 's' }, b('Nothing happens, or there is no page to work on. '), 'Run it from Safari\'s Share button on the form itself, not with the play button in Shortcuts, and not from another browser.'),
      el('p', { class: 's' }, b('It can\'t connect. '), 'The phone reaches Job Hunt the same way this page does: on the same Wi-Fi as your computer, or with Tailscale switched on. Job Hunt has to be running on the computer.'),
      el('p', { class: 's' }, b('Anything else. '), 'The box on the page says what went wrong in words. If the form is long and the shortcut gives up waiting, run it again: Job Hunt carries on writing the answers and hands them over. On your computer, Settings, Debugging shows how far each run got.')),
  ];

  // The add-on, on Android.
  const out = el('div', { class: 'col' });
  const make = doing('Make my link', async () => {
    const r = await post('phone/fill');
    const url = (r.base || location.origin) + r.path;
    const box = el('textarea', { rows: 3, readonly: true, 'aria-label': 'The link to the form filler' }, url);
    out.replaceChildren(box,
      el('div', { class: 'row' }, el('button', { class: 'btn p', type: 'button', on: { click: () => copyText(url) } }, 'Copy the link'), el('a', { class: 'btn', href: r.path }, 'Open it here')),
      el('p', { class: 'm' }, `The link works for ${r.minutes} minutes and is for this phone only: don't pass it on. Making another ends the one before.`));
  }, 'btn p');
  const droid = [
    el('div', { class: 'card col' }, el('h2', {}, 'On an Android phone'),
      el('p', { class: 's' }, 'Android has no shortcuts of this kind, so an add-on for Firefox is being tried there instead. This first version is a test: it only shows whether the add-on can reach Job Hunt on your computer from a job site\'s page, and it fills nothing in.'),
      steps(
        'Install Firefox from the Play Store.',
        'In Firefox, open the menu, then Extensions, find Tampermonkey and add it.',
        'Press Make my link below, copy the link, and open it in Firefox. In Firefox already? Press Open it here. Tampermonkey shows the script: press Install.',
        'In Firefox, open https://example.com. A box at the foot of that page says whether the form filler reached your computer. If Tampermonkey asks whether the script may reach your computer\'s address, allow it.'),
      make, out),
  ];
  page.replaceChildren(...(apple ? cut : android ? droid : [...cut, ...droid]));
}

async function replies() {
  const d = await get('mail'), now = Date.now() / 1000;
  top('Replies');
  nav('replies');
  const WHAT = { interview: ['They want to talk', 'good'], rejection: ['No', ''], offer: ['Offer', 'good'], question: ['A question', 'blue'], receipt: ['Received', ''] };
  page.replaceChildren(d.mail.length ? el('div', { class: 'card list' }, d.mail.map(m => {
    const [word, tone] = WHAT[m.kind] || [m.kind || 'Mail', ''];
    return el(m.role_id ? 'a' : 'div', { href: m.role_id ? '#role/' + m.role_id : null }, el('div', { class: 't' }, m.subject), el('div', { class: 's cut' }, m.from_name || m.from_addr),
      m.summary ? el('p', { class: 's gap' }, m.summary) : '', el('div', { class: 'line' }, el('span', { class: 'tag ' + tone }, word), el('span', { class: 'm' }, ago(m.at, now))));
  })) : el('div', { class: 'empty' }, d.on ? 'No replies yet.' : 'Job Hunt isn\'t watching your inbox. Turn it on under Settings, Connections on your computer.'));
}

async function interviews() {
  const d = await get('talks'), now = Date.now() / 1000;
  top('Interviews');
  nav('interviews');
  // "Join" stands out only on the day: a conversation next week is not something to press now.
  const one = coming => t => { const link = coming && safeUrl(t.link), soon = t.at - now < 86400; return el('div', { class: 'col' }, el('div', {}, el('div', { class: 't' }, t.title), el('div', { class: 's' }, dots(t.person, t.company)), el('div', { class: 'm' }, dots(when(t.at), `${t.minutes} min`, coming && !safeUrl(t.link) ? t.link : ''))),
    link ? el('a', { class: soon ? 'btn p' : 'btn', href: link, target: '_blank', rel: 'noopener noreferrer' }, soon ? 'Join' : 'Open the meeting link') : ''); };
  const up = d.upcoming || [], past = (d.past || []).slice(0, 5);
  page.replaceChildren(up.length ? el('div', { class: 'card list' }, up.map(one(true))) : el('div', { class: 'empty' }, 'Nothing booked.'), ...(past.length ? [sec('Behind you'), el('div', { class: 'card list' }, past.map(one(false)))] : []));
}

function fail(e) {
  if (e.pair) return unpaired(false);
  toast(e.message || 'That didn\'t work.');
}

// Where each page was scrolled to, so the way back lands where you were.
const places = {};
let shown = null;
async function show() {
  const h = location.hash.slice(1) || 'today';   // no name in the address is Today
  if (shown != null && shown !== h) places[shown] = scrollY;
  againButton.classList.add('busy');
  try {
    if (!me) me = await get('phone/me').catch(e => { if (e.pair && h === 'old') return null; throw e; });
    if (!me) return unpaired(true);
    if (h === 'old') { history.replaceState(null, '', '/'); }
    const m = /^role\/(\d+)$/.exec(h), who = /^person\/(\d+)$/.exec(h);
    const one = m || who, fresh = shown !== h;
    if (one && fresh) places[h] = 0;
    if (!one) lastList = LISTS[listOf(h)] ? h : 'today';
    if (m) await role(m[1], !fresh);
    else if (who) await person(who[1], !fresh);
    else if (h === 'people') await people();
    else if (listOf(h) === 'roles') await roles(h);
    else if (h === 'add') add();
    else if (h === 'fill') fill();
    else if (h === 'replies') await replies();
    else if (h === 'interviews') await interviews();
    else await today();
    if (fresh) scrollTo(0, places[h] || 0);
    shown = h;
  } catch (e) {
    if (e.pair) return unpaired(false);
    if (!page.children.length) { top('Job Hunt'); page.replaceChildren(el('div', { class: 'empty' }, 'Can\'t reach Job Hunt. Your computer has to be on, with Job Hunt running, and this phone on the same Wi-Fi (or Tailscale on both).')); }
    else fail(e);
  } finally { againButton.classList.remove('busy'); watch(); }
}
addEventListener('hashchange', show);
// Coming back to the page draws it again, unless something typed isn't saved.
const typed = () => [...document.querySelectorAll('textarea, input')].some(x => x.value !== x.defaultValue);
// A page left open while the computer took a newer Job Hunt is that older Job Hunt's page. Asked to load
// again, or come back to, it fetches itself afresh, so the phone shows what the computer now has.
async function again() {
  const now = me && await get('phone/me').catch(() => null);
  if (now && now.version !== me.version && !typed()) return location.reload();
  show();
}
againButton.addEventListener('click', () => { if (!typed() || confirm('What you typed isn\'t saved. Load the page again without it?')) again(); });
document.addEventListener('visibilitychange', () => { if (!document.hidden && !typed()) again(); });
show();
