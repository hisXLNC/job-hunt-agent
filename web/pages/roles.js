import { html, Safe, nextStep, tidyPlace, api, post, rings, fitPair, ago, exact, tile, toast, listSize, endless, sortHead, with_, href, stageChip, freshness, BAND, STAGE, CLOSED, fitColor, employer, shortPay, picked, redraw, LATER, dayName, applicantsText, safeUrl, app, findTabs, OUT, fillName } from '../app.js';

// On a wide screen a role opened from the list shows beside it, and the list
// stays where it was. Narrower, a title opens the role's own page.
const WIDE = 1500;
let adding = false, addNote = ''; // the Add a role form is open, and what it says about the posting; kept so a redraw doesn't shut it
const wide = () => window.innerWidth >= WIDE;
let seeing = null; // { id, d }: the role shown beside the list
document.addEventListener('click', async ev => {
  const a = ev.target.closest('a.t[data-see]');
  if (!a || !wide() || app.route?.parts[0] !== 'roles' || app.route?.parts[1] || ev.ctrlKey || ev.metaKey || ev.shiftKey || ev.button) return;
  ev.preventDefault();
  try { seeing = { id: a.dataset.see, d: await api('roles/' + a.dataset.see) }; } catch (e) { toast(e.message, true); return; }
  if (app.data) app.data.seeing = seeing.d;
  redraw();
});

function beside(d) {
  const r = d.role, rd = d.reading || {}, url = safeUrl(r.url), ready = !!d.cv?.doc || !!d.letter;
  return html`<div class="card col g4" style="position:sticky;top:8px">
    <div class="row top-al g4">${tile(r.company, false, r.company_id)}<div class="grow"><b class="t-l" style="display:block">${r.title}</b><span class="s m">${employer(r.company, r.company_id)}${tidyPlace(r.location) ? html` · <span title="${r.location}">${tidyPlace(r.location)}</span>` : ''}</span></div><button class="btn sm ghost" data-act="unsee" aria-label="Close" title="Close">✕</button></div>
    <div class="row wrap g3">${rings(r.fit, r.fit_tailored, true, r.fit_reach)}<span>${stageChip(r)}${d.preparing ? html` <span class="chip blue"><span class="spin" style="width:10px;height:10px"></span>Preparing</span>` : ''}</span></div>
    ${rd.summary ? html`<p class="s">${rd.summary}</p>` : html`<p class="s m">${d.reading_now ? 'Claude is reading it.' : 'Not read yet.'}</p>`}
    ${(rd.concerns || []).length ? html`<ul class="s ink2" style="margin:0 0 0 18px">${rd.concerns.slice(0, 3).map(c => html`<li>${c}</li>`)}</ul>` : ''}
    ${ready ? html`<div class="row wrap g2"><span class="xs m">CV</span><a class="btn sm" href="/api/roles/${r.id}/cv.docx">Word</a><a class="btn sm" href="/api/roles/${r.id}/cv.pdf">PDF</a><span class="xs m">Letter</span><a class="btn sm" href="/api/roles/${r.id}/letter.docx">Word</a><a class="btn sm" href="/api/roles/${r.id}/letter.pdf">PDF</a></div>` : ''}
    <div class="row wrap g2">
      ${!r.closed && r.stage === 'found' && !d.preparing ? html`<button class="btn sm p" data-act="seedo" data-id="${r.id}" data-do="prepare" data-busy="Starting…" title="Tailors your CV and writes the letter. About a minute.">Prepare</button>` : ''}
      ${url ? html`<a class="btn sm ${r.stage === 'ready' ? 'p' : ''}" href="${url}" target="_blank" rel="noopener noreferrer">${fillName(r.stage)}${OUT}</a>` : ''}
      ${!r.closed && !r.applied_at ? html`<button class="btn sm" data-act="seedo" data-id="${r.id}" data-do="applied">I applied</button>` : ''}
      ${!r.closed && !r.applied_at ? html`<button class="btn sm ghost danger" data-act="seedo" data-id="${r.id}" data-do="no" data-confirm="Not interested in this role? It will never be shown again.">Not for me</button>` : ''}</div>
    <a class="s" href="#/roles/${r.id}">Open the whole page</a></div>`;
}

const STAGES = ['found', 'ready', 'applied', 'reply', 'interview', 'offer'];

function query(route) {
  const q = route.q, u = new URLSearchParams({ size: listSize('roles'), page: 1, sort: q.sort || 'age' });
  for (const k of ['stage', 'closed', 'band', 'minfit', 'minpay', 'q', 'company', 'saved', 'later']) if (q[k]) u.set(k, q[k]);
  return u.toString();
}

function filters(d, route) {
  const q = route.q, c = d.counts || {};
  const open = STAGES.reduce((n, s) => n + (c[s] || 0), 0);
  // A filter with nothing under it is left out, unless it is the one chosen.
  const chip = (label, n, patch, on) => n === 0 && !on ? '' : html`<a class="chip ${on ? 'on' : ''}" href="${with_(route, { stage: '', closed: '', later: '', ...patch })}">${label}${n !== undefined ? html` <span class="n">${n}</span>` : ''}</a>`;
  const closedOn = q.closed && q.closed !== 'all', ended = q.closed === 'rejected,expired,withdrawn', down = c.taken_down || 0;
  const gone = (c['closed:rejected'] || 0) + (c['closed:expired'] || 0) + (c['closed:withdrawn'] || 0);
  // "Ended" stays while there are taken-down roles to clear, because the button for that lives under it.
  const shut = html`${chip('Set aside', c['closed:screened'] || 0, { closed: 'screened' }, q.closed === 'screened')}${chip('Not interested', c['closed:no'] || 0, { closed: 'no' }, q.closed === 'no')}${chip('Ended', gone, { closed: 'rejected,expired,withdrawn' }, ended || down > 0)}`;
  return html`<div class="stick"><div class="card col g4 tight">
    <div class="row wrap g2">
      ${chip('All open', open, {}, !q.stage && !q.closed && !q.later)}
      ${STAGES.map(s => chip(STAGE[s], c[s] || 0, { stage: s }, q.stage === s))}
      ${c.later || q.later ? chip('Saved for later', c.later || 0, { later: 1 }, !!q.later) : ''}
      ${shut.s ? html`<span class="m">|</span>${shut}` : ''}
      ${q.closed === 'screened' && d.rescore ? again(d.rescore) : ''}
      ${ended ? html`<span class="grow"></span><button class="btn sm" data-act="tidy" ${down ? '' : 'disabled'} data-confirm="Close ${down} role${down === 1 ? '' : 's'} whose posting is gone? Only roles you never prepared or applied to. Nothing is deleted: they are kept here, under Ended."
        title="Closes open roles whose posting was taken down, or that no search has seen for a month, and that you never prepared or applied to. Roles you applied to or prepared keep everything. ${down ? '' : 'There is nothing to clear right now.'}">Clear taken-down roles${down ? html` <span class="n">${down}</span>` : ''}</button>` : ''}
    </div>
    <form data-act="filter" class="row wrap g3">
      <input type="text" name="q" value="${q.q || ''}" placeholder="Filter by title, employer or place" aria-label="Filter by title, employer or place" title="Type, then press Enter" data-on="change" data-act="filterchange" style="max-width:300px;min-width:200px;flex:1 1 200px">
      <select name="band" aria-label="Level" style="width:150px" data-on="change" data-act="filterchange"><option value="">Any level</option>${Object.entries(BAND).map(([k, v]) => html`<option value="${k}" ${q.band === k ? 'selected' : ''}>${v}</option>`)}</select>
      <select name="minfit" aria-label="Fit" style="width:130px" data-on="change" data-act="filterchange"><option value="">Any fit</option>${[60, 70, 80, 90].map(n => html`<option value="${n}" ${q.minfit == n ? 'selected' : ''}>Fit ${n} and up</option>`)}</select>
      <select name="minpay" aria-label="Pay" style="width:160px" data-on="change" data-act="filterchange"><option value="">Any pay</option><option value="1" ${q.minpay == 1 ? 'selected' : ''}>Pay named</option>${[80, 100, 120, 150].map(n => html`<option value="${n * 1000}" ${q.minpay == n * 1000 ? 'selected' : ''}>${'$' + n}k a year and up</option>`)}</select>
      ${q.q || q.band || q.minfit || q.minpay || q.company || closedOn || q.stage || q.later ? html`<a class="btn sm ghost" href="#/roles">Clear</a>` : ''}
      <span class="grow"></span>
      <span class="row g2"><button type="button" class="btn sm" data-act="showadd" title="A role you found yourself: its employer, title and link, or the posting's text.">Add a role</button>
      <details class="menu named"><summary title="Your roles or your recruiters as a file a spreadsheet opens.">Save as a file</summary><div><a href="/api/roles.csv" download title="Every role Job Hunt knows.">Every role</a><a href="/api/recruiters.csv" download title="Recruiters and hiring managers with their e-mail, phone and LinkedIn.">Recruiters</a></div></details></span>
    </form></div>${bulk(d)}</div>
    <form data-act="add" id="addrole" ${adding ? '' : new Safe('hidden')} class="card col g3 tight">
      <p class="xs m" id="addnote" ${addNote ? '' : new Safe('hidden')}>${addNote}</p>
      <div class="grid3"><label class="field">Employer<input type="text" name="company" required></label><label class="field">Job title<input type="text" name="title" required></label><label class="field">Place<input type="text" name="location"></label></div>
      <label class="field">Link to the posting<input type="url" name="url" placeholder="https://"></label>
      <label class="field">The posting's text <span class="h">Paste it so Job Hunt can read it against your CV.</span><textarea name="description" rows="4"></textarea></label>
      <div class="row"><button class="btn p sm">Add and read it</button></div>
    </form>`;
}

// Score again: the roles set aside lately, against the rules, CVs and settings
// as they are now, with what it costs said first. Roles said no to are never among them.
function again(rs) {
  const fetch = rs.fetch ? `, and ${rs.fetch} posting${rs.fetch === 1 ? '' : 's'} fetched again from ${rs.fetch === 1 ? 'its site' : 'their sites'}` : '';
  const reqs = n => `about ${n} request${n === 1 ? '' : 's'} to Claude`;
  return html`<span class="grow"></span>
    <button class="btn sm" data-act="rescore" ${rs.pass ? '' : 'disabled'} data-busy="Starting…" data-confirm="${rs.pass} of the ${rs.by_rules} roles the rules set aside in the last ${rs.days} days pass the rules as they are now. Reading them takes ${reqs(rs.requests)}${fetch}. Roles that fit come back; the rest stay set aside."
      title="Checks the roles the rules set aside in the last ${rs.days} days against your rules as they are now, which costs nothing, and reads the ones that now pass: ${reqs(rs.requests)}.">Score again${rs.pass ? html` <span class="n">${rs.pass}</span>` : ''}</button>
    <button class="btn sm" data-act="rescore" data-all="1" ${rs.pass + rs.by_claude ? '' : 'disabled'} data-busy="Starting…" data-confirm="Read again the ${rs.pass + rs.by_claude} roles set aside in the last ${rs.days} days that pass the rules, including the ${rs.by_claude} Claude set aside? It takes ${reqs(rs.requests_all)}${fetch}."
      title="Also reads again the roles Claude set aside after reading them: ${reqs(rs.requests_all)}.">Score all again</button>
    <button class="btn sm ghost" data-act="force" data-busy="Starting…" data-confirm="Search every source now, whatever the schedule says, looking back a week instead of to the last search? Then the roles the rules set aside are checked again (${reqs(rs.requests)}, as well as reading what the search finds)."
      title="Searches now, looking back a week, then scores the set-aside roles again with today's rules.">Look back a week</button>`;
}

// What can be done to every ticked role in one go; it stays in view with the filters.
function bulk(d) {
  const mine = (d.roles || []).filter(r => !r.closed && picked.has(String(r.id)));
  if (!mine.length) return '';
  const toPrepare = mine.filter(r => r.stage === 'found' && !r.preparing).length;
  return html`<div class="bulk mt3"><b>${mine.length} ticked</b>
      ${toPrepare ? html`<button class="btn sm p" data-act="bulk" data-do="prepare" data-busy="Starting…" title="Tailors your CV and writes the letter for each ticked role that isn't prepared yet.">Prepare ${toPrepare}</button>` : ''}
      <button class="btn sm" data-act="bulk" data-do="applied" title="Marks every ticked role as applied.">I applied</button>
      <button class="btn sm danger" data-act="bulk" data-do="no" data-confirm="Not interested in these ${mine.length} roles? They will never be shown again.">Not for me</button>
      <span class="grow"></span><button class="btn sm ghost" data-act="unpick">Clear ticks</button></div>`;
}

// How long ago, as Today says it: "3 h", hot inside the first day. A role never given a posting date says when it was first seen.
function age(r) {
  const at = r.posted_at || r.first_seen_at, hot = Date.now() / 1000 - at < 86400;
  return html`${r.posted_at ? '' : html`<span class="m">seen </span>`}<b style="${hot ? 'color:var(--hot)' : 'font-weight:500'}">${ago(at).replace(/ ago$/, '')}</b>`;
}

function table(d, route) {
  if (!d.roles.length) return html`<div class="card empty"><h3>No roles here</h3><p>${route.q.later ? 'Nothing is saved for later.' : route.q.q || route.q.band || route.q.minfit || route.q.minpay ? 'Nothing matches these filters.' : route.q.stage ? html`None at this stage yet. <a href="#/roles">Show every open role</a>` : route.q.closed ? html`None of these. <a href="#/roles">Show every open role</a>` : 'Roles appear as Job Hunt finds them. The freshest come first.'}</p></div>`;
  const open = d.roles.filter(r => !r.closed);
  return html`    <div class="card p0"><table class="tbl long roles">
    <thead><tr><th class="pick" style="width:34px"><input type="checkbox" data-on="change" data-act="pickall" ${open.length && open.every(r => picked.has(String(r.id))) ? 'checked' : ''} ${open.length ? '' : 'disabled'} aria-label="Tick every open role in this list" title="Tick every open role in this list"></th><th>${sortHead('Role', 'title', route, 'age')} · ${sortHead('Employer', 'company', route, 'age')}</th><th style="width:94px" title="Your CV as it is, then with your tailored CV. ≈ is an estimate before tailoring.">${sortHead('Fit', 'fit', route, 'age')}</th><th title="Highest first; roles that name no pay come last. Hourly pay is counted over a year.">${sortHead('Pay', 'pay', route, 'age')}</th><th>${sortHead('Posted', 'age', route, 'age')}</th><th>${sortHead('Applicants', 'applicants', route, 'age')}</th><th>${sortHead('Stage', 'stage', route, 'age')}</th><th></th></tr></thead>
    <tbody>${d.roles.map(r => html`<tr class="${picked.has(String(r.id)) || String(r.id) === String(d.seeing?.role?.id) ? 'sel' : ''}"><td class="pick">${r.closed ? '' : html`<input type="checkbox" data-on="change" data-act="pick" data-id="${r.id}" ${picked.has(String(r.id)) ? 'checked' : ''} aria-label="Tick ${r.title}">`}</td>
      <td><div class="row">${tile(r.company, true, r.company_id)}<div class="grow"><a class="t" href="#/roles/${r.id}" data-see="${r.id}">${r.title}</a><span class="s m">${employer(r.company, r.company_id)}${r.rating ? html` <span class="xs" title="What employees rate ${r.company}, out of 5">★ ${r.rating.toFixed(1)}</span>` : ''}${tidyPlace(r.location) ? html` · <span title="${r.location}">${tidyPlace(r.location)}</span>` : ''}${r.workplace ? html` · ${r.workplace}` : ''}${BAND[r.band] && r.band !== 'level' ? html` · <b>${BAND[r.band]}</b>` : ''}${r.path ? html` <span class="chip ${r.path === 'on' ? 'good' : ''}" style="padding:0 7px" title="${r.path === 'on' ? 'Moves you along the career path you want' : 'Leads away from the career path you want'}">${r.path === 'on' ? 'On path' : 'Off path'}</span>` : ''}</span></div></div></td>
      <td>${fitPair(r.fit, r.fit_tailored, r.fit_reach)}</td>
      <td class="s payc" title="${r.pay || ''}">${shortPay(r.pay) || html`<span class="m" title="The posting names no pay.">—</span>`}</td>
      <td class="s" title="${r.posted_at ? 'Posted' : 'First seen'} ${exact(r.posted_at || r.first_seen_at)}">${age(r)}</td>
      <td class="s" title="${r.applicants >= 0 && r.applicants < 10 ? 'Few have applied so far: be early.' : ''}">${r.applicants >= 0 ? html`<b style="${r.applicants < 10 ? 'color:var(--hot)' : 'font-weight:500'}">${applicantsText(r.applicants)}</b>` : html`<span class="m">–</span>`}</td>
      <td>${stageChip(r)}${r.preparing ? html` <span class="chip blue"><span class="spin" style="width:10px;height:10px"></span>Preparing</span>` : ''}${r.closed === 'screened' ? html`<div class="xs m mt1">${r.closed_why}</div>` : ''}${!r.closed && r.later_until > d.now ? html`<div class="xs m mt1" title="Saved for later. It comes back to Today by itself.">Later · back ${dayName(r.later_until)}</div>` : ''}</td>
      <td class="ta-r nw">${r.closed ? (r.closed !== 'no' ? html`<button class="btn sm" data-act="reopen" data-id="${r.id}">Bring back</button>` : html`<button class="btn sm ghost" data-act="reopen" data-id="${r.id}" data-confirm="Bring this role back? You said you weren't interested.">Bring back</button>`) : r.preparing ? '' : nextStep(r)}${r.closed ? '' : rowMenu(r, d.now)}</td>
    </tr>`)}</tbody></table>${endless('roles', d.roles.length, d.total)}</div>`;
}

// Putting a row away for a few days, behind the three dots.
function rowMenu(r, now) {
  return html`<details class="menu" style="display:inline-block;vertical-align:middle;text-align:left"><summary aria-label="More for ${r.title}" title="More: save this role for later.">⋯</summary><div>
    ${r.later_until > now ? html`<button data-act="later" data-id="${r.id}" data-days="0">Bring back to Today</button>` : ''}
    <span class="mh" style="${r.later_until > now ? '' : 'border-top:0;margin-top:0'}">Save for later <span style="font-weight:400">· comes back by itself</span></span>${LATER.map(([days, label]) => html`<button data-act="later" data-id="${r.id}" data-days="${days}">${label}</button>`)}</div></details>`;
}

function board(d) {
  return html`<div class="kan">${STAGES.map(s => html`<div><div class="colh"><h4>${STAGE[s]}</h4><span class="chip">${d.counts[s] || 0}</span></div>
    ${(d[s] || []).map(r => html`<a class="kc" href="#/roles/${r.id}"><b class="s" style="display:block">${r.title}</b><span class="xs m">${r.company}</span><div class="row mt2" style="justify-content:space-between">${freshness(r)}<b class="s" style="color:${fitColor(Math.max(r.fit, r.fit_tailored))}">${Math.max(r.fit, r.fit_tailored) >= 0 ? Math.max(r.fit, r.fit_tailored) : ''}</b></div></a>`)}
    ${(d.counts[s] || 0) > (d[s] || []).length ? html`<a class="s" href="${href('roles', { stage: s })}" style="padding-left:4px">${(d.counts[s] || 0) - d[s].length} more</a>` : ''}
    ${!(d[s] || []).length ? html`<p class="xs m" style="padding:0 4px">Nothing here yet.</p>` : ''}</div>`)}</div>`;
}

export default {
  title: 'Roles',
  sub: (d, route) => route.parts[1] === 'board' ? 'Where every role stands' : 'Everything Job Hunt found, freshest first',
  topics: ['roles'],
  sized: true,
  async load(route) {
    if (route.parts[1] === 'board') return api('board');
    const [d, rescore, s] = await Promise.all([api('roles?' + query(route)), route.q.closed === 'screened' ? api('rescore').catch(() => null) : null,
      seeing && wide() ? api('roles/' + seeing.id).catch(() => null) : null]);
    if (seeing && wide()) seeing = s ? { id: seeing.id, d: s } : null;
    return { ...d, rescore, seeing: s };
  },
  view(d, route) {
    const isBoard = route.parts[1] === 'board';
    return html`<div class="body">
      ${findTabs(isBoard ? 'board' : 'all')}
      ${isBoard ? board(d) : d.seeing && wide() ? html`<div class="cols"><div style="min-width:0">${filters(d, route)}${table(d, route)}</div><div style="align-self:stretch">${beside(d.seeing)}</div></div>` : html`${filters(d, route)}${table(d, route)}`}</div>`;
  },
  // Sent here by the "Send to Job Hunt" bookmark (add=link) or by a job link the
  // person copied (add=copied): the add form opens filled in. What came from the
  // other page only fills the boxes; nothing is added until the person presses Add.
  after(root, d, route) {
    const how = route.q.add;
    if ((how !== 'link' && how !== 'copied') || route.addDone) return;
    route.addDone = true;
    // The page can be drawn again while the posting is read: the form is looked up each time.
    const form = () => document.getElementById('addrole');
    if (!form()) return;
    adding = true; addNote = '';
    form().hidden = false;
    const q = route.q;
    const set = (n, v) => { const x = form()?.elements[n]; if (x && v && !x.value) x.value = String(v).slice(0, n === 'description' ? 60000 : 300); };
    const say = words => { addNote = words; const p = document.getElementById('addnote'); if (p) { p.textContent = words; p.hidden = !words; } };
    const fill = async url => {
      set('url', url); set('title', q.title); set('company', q.company); set('description', q.text);
      history.replaceState(null, '', '#/roles');
      form()?.scrollIntoView({ block: 'start' });
      if (!url || q.text) return;
      say('Reading the posting…');
      try {
        const p = await post('peek', { url });
        set('title', p.title); set('company', p.company); set('location', p.location); set('description', p.description);
        say(p.known ? 'Job Hunt already has this role; adding it again opens it.' : 'Read from the posting. Check the boxes and press Add.');
      } catch (e) { say(e.message); }
    };
    if (how === 'copied') api('copied').then(r => fill(r.url)).catch(() => {}); else fill(q.url);
  },
  actions: {
    pick({ d, value }) { value ? picked.add(d.id) : picked.delete(d.id); redraw(); return false; },
    pickall({ value }) { document.querySelectorAll('.tbl td.pick input').forEach(i => (value ? picked.add(i.dataset.id) : picked.delete(i.dataset.id))); redraw(); return false; },
    unpick() { picked.clear(); redraw(); return false; },
    async bulk({ d, data }) {
      const mine = data.roles.filter(r => !r.closed && picked.has(String(r.id)) && (d.do !== 'prepare' || (r.stage === 'found' && !r.preparing)) && (d.do !== 'applied' || !r.applied_at));
      for (const r of mine) await post(`roles/${r.id}/${d.do}`);
      picked.clear();
      const back = { applied: 'unapply', no: 'reopen' }[d.do];
      toast({ prepare: `Preparing ${mine.length}. Each takes about a minute.`, applied: `${mine.length} marked as applied`, no: `${mine.length} won't be shown again` }[d.do], false,
        back && mine.length ? async () => { for (const r of mine) await post(`roles/${r.id}/${back}`); } : undefined);
    },
    later: ({ d }) => post(`roles/${d.id}/later`, { days: +d.days }).then(() => toast({ 0: 'Back on Today', 1: 'Saved for later. Back tomorrow.', 3: 'Saved for later. Back in 3 days.', 7: 'Saved for later. Back next week.' }[d.days], false, +d.days ? () => post(`roles/${d.id}/later`, { days: 0 }) : undefined)),
    async tidy() { const r = await post('roles/tidy'); toast(r.closed ? `${r.closed} closed. They are kept here, under Ended.` : 'Nothing to clear'); },
    filter({ f, route }) { location.hash = with_(route, { q: f.q.trim(), band: f.band, minfit: f.minfit, minpay: f.minpay }); return false; },
    filterchange({ el, route }) { const f = Object.fromEntries(new FormData(el.form)); location.hash = with_(route, { q: f.q.trim(), band: f.band, minfit: f.minfit, minpay: f.minpay }); return false; },
    showadd() { adding = !adding; addNote = ''; const f = document.getElementById('addrole'); if (f) { f.hidden = !adding; document.getElementById('addnote').hidden = true; if (adding) f.querySelector('input').focus(); } return false; },
    async add({ f }) { const r = await post('roles', f); adding = false; addNote = ''; toast('Added. Job Hunt is reading it.'); location.hash = `#/roles/${r.id}`; return false; },
    reopen: ({ d }) => post(`roles/${d.id}/reopen`).then(() => toast('Brought back')),
    rescore: ({ d }) => post('rescore', { all: !!d.all }).then(() => toast('Scoring them again. Those that fit come back as they are read.')),
    force: () => post('search/force').then(() => toast('Searching every source, a week back. Then the set-aside roles are checked again.')),
    unsee({ data }) { seeing = null; if (data) data.seeing = null; redraw(); return false; },
    prepare: ({ d }) => post(`roles/${d.id}/prepare`).then(() => toast('Preparing. About a minute.')),
    async seedo({ d }) {
      await post(`roles/${d.id}/${d.do}`);
      const back = { applied: 'unapply', no: 'reopen' }[d.do];
      if (d.do === 'no') seeing = null;
      toast({ prepare: 'Preparing. About a minute.', applied: 'Marked as applied', no: "It won't be shown again" }[d.do], false, back ? () => post(`roles/${d.id}/${back}`) : undefined);
    },
  },
};
