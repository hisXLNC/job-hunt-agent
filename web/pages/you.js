import { html, api, post, put, del, when, toast, copy, app, rel, exact, ago, with_, applyTheme, listSize, endless, carryOn, changeItems, redraw } from '../app.js';
import { oldCard, oldActions } from '../old.js';

// Two pages share this file. You (#/you) is everything about the person: their
// details, CVs, what Job Hunt knows, answers for forms, and what they look for
// and want; Arriving opens from it (#/you/arriving). Settings (#/settings/…) is
// how Job Hunt works, in four groups with a menu down the side; Debugging opens
// from This computer. Old addresses are sent to the right place by app.js.
const SECTIONS = [['search', 'Searching', 'Keys for job sources, VPN, when it searches, ratings and budget'], ['itself', 'What it does by itself', 'Fit it needs, preparing documents, letters and follow-ups'], ['connections', 'Connections', 'Claude, inbox, calendar, phone, browser side panel'], ['computer', 'This computer', 'Start-up, look, updates, files, copies, problems']];
const PARENT = { debug: 'computer' };
const SUBS = { you: 'Who you are and what you want: used in every search, CV, letter and form', search: 'Where Job Hunt looks and when', itself: 'How far Job Hunt goes without asking. You always press Send and Submit.', connections: 'What Job Hunt is linked to', computer: 'How Job Hunt runs here, how it looks and where it keeps things', arriving: 'Closing the gap for a newcomer', debug: 'The record to send with a problem, and what Claude did' };
export const placeOf = tab => (!tab || tab === 'you' ? '#/you' : tab === 'arriving' ? '#/you/arriving' : `#/settings/${tab}`);
const lines = s => (s || '').split(/\n|,/).map(x => x.trim()).filter(Boolean);
// Titles are one per line and may hold a comma: "Director, Tax Technology".
const titleLines = s => (s || '').split('\n').map(x => x.trim()).filter(Boolean);
const WORK = { '': 'Not said yet', citizen: 'Yes, as a citizen', resident: 'Yes, as a permanent resident', permit: 'Yes, on a work permit', none: 'Not yet' };

// What the "Find a setting" box knows: where each setting lives and the words
// people use for it. set names the card (data-set); field, the input inside it.
const SETTINGS = [
  ['you', 'profile', 'name', 'Your name and how you describe yourself', 'name headline title describe'],
  ['you', 'profile', 'rare', 'The one thing few other applicants have', 'rare strength lead unique'],
  ['you', 'profile', 'city', 'City, country and where you live now', 'city country town location place toronto home live'],
  ['you', 'profile', 'places', 'Other places to search', 'nearby places area towns cities commute region several more'],
  ['you', 'profile', 'arrive_on', 'Arrival date', 'arrive arrival landing date move moving relocate'],
  ['you', 'profile', 'work_status', 'Allowed to work', 'work permit visa citizen resident status authorization authorisation sponsorship'],
  ['you', 'profile', 'pay_floor', 'Lowest yearly salary', 'salary pay floor minimum money wage compensation'],
  ['you', 'profile', 'level', 'Job titles to look for', 'titles search look for level step up sideways roles keywords'],
  ['you', 'profile', 'domain', 'Words that mark your field', 'field domain words keywords'],
  ['you', 'profile', 'avoid', 'Never show: titles or employers', 'never show avoid block hide exclude employers mute'],
  ['you', 'profile', 'wp_remote', 'Ways of working: remote, hybrid, on site', 'remote hybrid onsite on site office work from home'],
  ['you', 'profile', 'max_age_days', 'Hard limits: age of posting, pay, contract, part-time', 'hard limits old postings age contract part-time internship strict'],
  ['itself', 'profile', 'keep_fit', 'Fit score a role needs, and when documents are written', 'fit score needed threshold tailor automatically strong fits all limit per search most tailored scored'],
  ['you', 'profile', 'matters', 'What matters to you in a job', 'matters priorities preferences values what i want'],
  ['you', 'profile', 'seniority', 'What you want: level, permanent or contract, industries, deal-breakers, career path', 'level seniority permanent contract industry industries sector deal-breakers dealbreakers career path on path off path want'],
  ['itself', 'profile', 'may_prepare', 'When a strong role appears: write straight away or ask', 'prepare automatically ask before writing tailor auto'],
  ['you', 'cvs', '', 'Your CVs', 'cv resume résumé upload add file word pdf'],
  ['you', 'facts', '', 'What Job Hunt knows about you', 'facts know about me remember forget'],
  ['you', 'answers', '', 'Answers saved for forms', 'answers forms questions saved application'],
  ['arriving', '', '', 'Arriving: your CV in local form', 'arriving arrival pack newcomer local cv terms'],
  ['connections', 'claude', '', 'Claude: subscription, API key, model', 'claude api key model subscription sign in connect anthropic ai'],
  ['connections', 'claude', 'daily_calls', 'Most requests to Claude in a day', 'limit requests calls a day plan usage subscription cap'],
  ['connections', 'claude', 'daily_limit', 'Daily spending limit', 'limit budget spend cost dollars money cap'],
  ['connections', 'claude', 'score_model', 'A model for each kind of work, effort, four postings per request', 'model scoring reading tailoring writing effort grouped batch cheaper haiku sonnet opus'],
  ['connections', 'claudeapp', '', 'Job Hunt in the Claude app', 'claude app desktop connector mcp classic chat tools'],
  ['connections', 'otherai', '', 'Another AI: ChatGPT, Grok, Gemini, OpenRouter or a model on this computer', 'another other ai openai chatgpt gpt grok xai gemini groq openrouter ollama lm studio local model llm'],
  ['search', 'vpn', '', 'VPN for blocked sources', 'vpn proton wireguard blocked country geoblock geoblocked adzuna region'],
  ['connections', 'phone', '', 'Phone notices', 'phone ntfy notice notification push buzz mobile topic quiet hours'],
  ['connections', 'phoneaccess', '', 'Job Hunt on your phone', 'phone mobile access remote browser wifi tailscale away qr code pair'],
  ['connections', 'owncal', 'talkset', 'When you can do interviews', 'interview hours availability times to offer length slots time zone'],
  ['connections', 'owncal', '', 'Your Google Calendar', 'google calendar sync busy free times outlook icloud ical ics availability'],
  ['connections', 'google', '', 'Sign in with Google: your inbox and calendar', 'google gmail inbox mail email calendar sign in signin oauth client id secret cloud console two-way both ways sync push interviews prep block link to application'],
  ['computer', 'cloud', '', 'Copies in Google Drive or OneDrive', 'sync google drive onedrive dropbox cloud another computer second pc laptop move'],
  ['connections', 'mail', '', 'Your inbox', 'inbox mail email e-mail gmail imap app password replies google sign in outlook icloud yahoo'],
  ['computer', 'desk', 'notify', 'Windows notifications', 'notification windows toast alert desktop popup'],
  ['computer', 'desk', 'awake', 'Keep this computer awake', 'awake sleep power standby'],
  ['computer', 'desk', 'morning', 'Morning summary and reminders', 'morning summary reminder remind interview tomorrow closing weekly review thank you'],
  ['computer', 'desk', 'startup', 'Start with Windows', 'start startup sign in boot login autostart windows'],
  ['connections', 'phone', 'detail', 'What phone notices say', 'private privacy urgent only interviews offers names employer'],
  ['search', 'tidy', '', 'Employee ratings, setting aside old roles, budget mode', 'rating ratings stars glassdoor reviews employees skip below old roles clear tidy 30 60 90 days budget night cheap batch'],
  ['search', 'schedule', '', 'When Job Hunt searches', 'schedule search times when how often quick check full search hours frequency'],
  ['connections', 'panel', '', 'Browser side panel', 'side panel extension browser chrome edge fill forms pair connect'],
  ['computer', 'theme', 'theme', 'Light or dark', 'dark light theme colour color night mode appearance look match windows'],
  ['computer', 'theme', '', 'Menu: light or dark', 'menu sidebar side bar light dark colour look'],
  ['computer', 'theme', '', 'Lists: roomy or compact', 'compact dense density rows tight roomy spacing more rows list'],
  ['computer', 'theme', '', 'Blocks: boxes or an open page', 'boxes cards open page white flat lines look'],
  ['computer', 'theme', '', 'Colour: blue, green, plum or slate', 'colour color accent blue green plum purple slate grey buttons links look'],
  ['computer', 'copies', '', 'Saved copies: restore one', 'backup backups copy copies restore put back recover undo lost'],
  ['computer', 'copies', 'dir', 'Where copies are kept', 'backup folder where location drive path onedrive usb'],
  ['computer', 'copypass', '', 'A password on the saved copies', 'password passphrase encrypt encryption lock backup copies cloud secure'],
  ['computer', 'copies', 'keep', 'How many copies are kept', 'backup keep how many 7 14 30 days'],
  ['computer', 'desk', 'wake', 'Wake this computer for searches', 'wake sleep timer power standby night'],
  ['computer', 'desk', '', 'Other browsers that may open Job Hunt', 'browser let in shut out lock access security account chrome edge firefox'],
  ['computer', 'desk', 'browser', 'Browser that links open in', 'browser chrome edge firefox brave links open default'],
  ['connections', 'claude', '', 'Install Claude Code and sign in', 'claude code install sign in login subscription cli'],
  ['connections', 'bookmark', '', 'Bookmark button and copied job links', 'bookmarklet bookmark clipboard copy link firefox safari without extension'],
  ['computer', 'files', 'dir', 'Folder for your CVs and letters as files', 'files folder documents word pdf tailored show files cv letter'],
  ['computer', 'version', '', 'Version and updates', 'version update upgrade new install automatic auto-update check'],
  ['computer', 'forget', '', 'Delete all my data', 'delete erase remove wipe clear everything data privacy reset start over uninstall'],
  ['computer', 'data', '', 'Your data folder', 'data folder files where stored directory'],
  ['computer', 'stop', '', 'Stop Job Hunt', 'stop quit exit close shut down'],
  ['debug', 'debug', '', 'Debugging record', 'debug log report problem error bug support'],
  ['debug', 'calls', '', 'Claude, lately: calls and cost', 'usage calls cost spent tokens'],
  ['itself', 'profile', 'letter_style', 'Letters and follow-ups: style, how you sign, when to follow up, weekly goal', 'letter letters style sign signature signing follow up chase goal weekly notes a day handwritten'],
  ['search', 'sources', '', 'Keys for job sources: Adzuna, Jooble, SerpApi and others', 'sources source more boards adzuna jooble apify serpapi serp google jobs key keys indeed alerts'],
].map(([tab, set, field, label, words], i) => ({ id: 's' + i, tab, set, field, label, hay: (label + ' ' + words).toLowerCase() }));

function findSettings(text) {
  const want = text.toLowerCase().split(/\s+/).filter(Boolean);
  if (!want.length) return [];
  return SETTINGS.filter(x => want.every(w => x.hay.includes(w))).slice(0, 8);
}
const tabName = k => (k === 'you' || k === 'arriving' ? 'You' : 'Settings, ' + (SECTIONS.find(t => t[0] === (PARENT[k] || k)) || SECTIONS[0])[1]);
function drawFound(box, text) {
  const hits = findSettings(text);
  box.innerHTML = (hits.length ? html`${hits.map(x => html`<a href="${placeOf(x.tab)}?hl=${x.id}"><b>${x.label}</b> <span class="m">· ${tabName(x.tab)}</span></a>`)}` : html`<div class="s m" style="padding:10px">No setting matches “${text}”.</div>`).s;
  box.hidden = !text.trim();
}
document.addEventListener('input', ev => { if (ev.target.id === 'setfind') drawFound(document.getElementById('setfound'), ev.target.value); });
document.addEventListener('keydown', ev => {
  if (ev.target.id !== 'setfind') return;
  const box = document.getElementById('setfound');
  if (ev.key === 'Escape') { box.hidden = true; ev.target.value = ''; }
  if (ev.key === 'Enter') { const a = box.querySelector('a'); if (a) { ev.target.blur(); location.hash = a.getAttribute('href'); } }
});
document.addEventListener('click', ev => { if (!ev.target.closest('.setfind')) document.getElementById('setfound')?.setAttribute('hidden', ''); });

// Which row holds a profile field the settings search points at.
const GROUP_OF = { name: 'me', rare: 'me', city: 'me', places: 'where', arrive_on: 'me', work_status: 'me', pay_floor: 'limits', level: 'look', domain: 'look', avoid: 'limits', wp_remote: 'look', max_age_days: 'limits', matters: 'matters', seniority: 'wants', letter_style: 'letters', keep_fit: 'auto', may_prepare: 'auto' };
const plural = (n, one, many) => `${n} ${n === 1 ? one : many || one + 's'}`;
const longDay = s => new Date(s + 'T12:00:00').toLocaleDateString('en-GB', { day: 'numeric', month: 'short', year: 'numeric' });
const SEN = { mid: 'Mid-level', senior: 'Senior', lead: 'Team lead', manager: 'Manager', director: 'Director', executive: 'Executive' };
const LETTER = { brief: 'To the point', standard: 'Standard', formal: 'Formal', short: 'Short, with bullets', warm: 'Warm' };

// One CV's own controls: what it is for, its letter style, a new file in its
// place, whether a screening system reads it, and what Claude read from it.
const moreTitles = new Map();
function cvControls(k, count) {
  const set = k.set || {}, m = k.model || {}, more = moreTitles.get(k.cv.id) || [];
  const item = it => [it.heading, it.org, it.dates].filter(Boolean).join(' · ');
  return html`<div class="col g4" style="border-top:1px solid var(--line2);padding-top:10px">
    ${k.redoing ? html`<p class="s" style="background:var(--accent-soft);padding:8px 10px;border-radius:var(--r-m)"><span class="spin" style="width:10px;height:10px;display:inline-block"></span> Scoring and writing again the roles that use a changed CV. Your own edits are kept.</p>`
      : k.waiting ? html`<p class="xs m">${k.waiting} role${k.waiting === 1 ? '' : 's'} waiting to be sent use this CV. If you replace or remove it, they are scored and written again, with your own edits kept.</p>` : ''}
    <form data-act="savecv" data-id="${k.cv.id}" class="col g4">
      <label class="field">Name<input type="text" name="name" value="${k.cv.name}"></label>
      <label class="field">Job titles it is for <span class="h">One per line. Each is added to the titles Job Hunt looks for.</span><textarea name="titles" rows="3">${(set.titles || []).join('\n')}</textarea></label>
      ${more.length ? html`<div class="col g2"><span class="xs m">Titles this CV also suits. Tick the ones to add.</span><div class="row wrap g2">${more.map(t => html`<label class="chip g2" style="cursor:pointer"><input type="checkbox" name="more" value="${t}" style="margin:0">${t}</label>`)}</div>
        <div class="row g3"><button type="button" class="btn sm" data-act="addtitles" data-id="${k.cv.id}">Add the ticked titles</button><button type="button" class="btn sm ghost" data-act="droptitles" data-id="${k.cv.id}">None of these</button></div></div>` : ''}
      <label class="field">Words it is for <span class="h">Comma-separated. Claude picks this CV for postings that mention them.</span><input type="text" name="keywords" value="${(set.keywords || []).join(', ')}" placeholder="Vertex, SAP, e-invoicing"></label>
      <label class="field">Letter style with this CV<select name="letter_style"><option value="">The one under What it does by itself</option>${[['brief', 'To the point: a few plain lines'], ['standard', 'Standard: longer, with bullets'], ['formal', 'Formal: banks, government, law'], ['short', 'Short, with bullets'], ['warm', 'Warm and personal']].map(([v, x]) => html`<option value="${v}" ${set.letter_style === v ? 'selected' : ''}>${x}</option>`)}</select></label>
      <div class="row wrap g3"><button class="btn sm p">Save</button><button type="button" class="btn sm" data-act="moretitles" data-id="${k.cv.id}" data-busy="Looking…" title="Claude reads this CV and suggests job titles it suits that you don't look for yet. Nothing is added until you tick them.">Find more titles</button>
        <label class="btn sm" title="Reads a new file in place of this one. Its name and settings stay.">Replace file<input type="file" accept=".docx,.pdf,.txt,.md" hidden data-on="change" data-act="replacecv" data-id="${k.cv.id}"></label>
        <span class="grow"></span>${count > 1 ? html`<button type="button" class="btn sm ghost danger" data-act="delcv" data-id="${k.cv.id}" data-confirm="Remove this CV? Roles waiting to be sent that use it are scored and written again from your other CV, with your own edits kept.">Remove</button>` : ''}</div></form>
    ${k.from_answers?.length ? html`<div><h4>Put on from your answers</h4><div class="col s g2 mt2">${k.from_answers.map(x => html`<div class="row top-al g4"><span class="grow"><span class="ins">${x.change.after}</span><span class="xs m" style="display:block">From your answer to “${x.question}”</span></span><button class="btn sm ghost" data-act="undoidea" data-id="${x.id}" title="Puts this part of your CV back as it was.">Take back</button></div>`)}</div></div>` : ''}
    ${k.readable ? html`<div><div class="row g3"><h4 class="grow">Will a screening system read it?</h4>${(k.ats || []).some(x => x.bad) ? html`<span class="chip warn">${k.ats.filter(x => x.bad).length} to fix</span>` : html`<span class="chip good">Reads cleanly</span>`}</div>
      <ul class="s ink2" style="margin:6px 0 0 18px">${(k.ats || []).map(x => html`<li style="${x.bad ? 'color:var(--warn)' : ''}">${x.text}</li>`)}</ul>
      <p class="xs m mt1">About the file Job Hunt writes from this CV. A tailored CV is checked again on each role.</p></div>
    <details><summary class="s" style="cursor:pointer"><b>What Claude read from it</b></summary><div class="col s g3 mt3">
      <div><b>${m.name}</b>${m.headline ? html` · ${m.headline}` : ''}<div class="xs m">${[m.contact?.email, m.contact?.phone, m.contact?.location].filter(Boolean).join(' · ')}</div></div>
      ${m.summary ? html`<p class="ink2">${m.summary}</p>` : ''}
      ${(m.sections || []).map(sec => html`<div><div class="eb">${sec.title}</div>${sec.kind === 'skills' ? html`<div class="ink2">${(sec.items || []).map(it => [it.heading, it.text, ...(it.bullets || [])].filter(Boolean).join(', ')).join(' · ')}</div>`
        : html`<ul style="margin:2px 0 0 18px">${(sec.items || []).map(it => html`<li>${item(it) || it.text}${(it.bullets || []).length ? html` <span class="m">· ${it.bullets.length} line${it.bullets.length === 1 ? '' : 's'}</span>` : ''}</li>`)}</ul>`}</div>`)}
      <p class="xs m">If something is missing or wrong here, fix it in your file and use Replace file.</p></div></details>` : ''}
  </div>`;
}

// The profile's rows, by key. Each opens its own form, which saves only its fields.
function profileRows(d, route) {
  const p = d.profile;
  d.cvs ||= []; d.facts ||= []; d.answers ||= []; p.titles ||= {};
  const t = p.titles, nt = (t.level || []).length + (t.step_up || []).length + (t.sideways || []).length;
  const wp = !p.workplaces?.length ? ['remote', 'hybrid', 'on site'] : p.workplaces.map(w => (w === 'onsite' ? 'on site' : w));
  const near = (d.area?.length || 0) + (p.places || []).length;
  const types = [['contract', 'contract'], ['part-time', 'part-time'], ['internship', 'internships']];
  const hidden = types.filter(([k]) => (p.no_types || []).includes(k)).map(x => x[1]);
  const limits = [p.max_age_days ? `Postings up to ${p.max_age_days === 1 ? '1 day' : p.max_age_days === 7 ? 'a week' : p.max_age_days === 14 ? '2 weeks' : p.max_age_days === 30 ? 'a month' : p.max_age_days + ' days'} old` : 'Any age of posting',
    hidden.length ? `no ${hidden.join(', ')}` : 'contract, part-time and internships all shown', p.pay_floor ? `pay floor ${p.pay_floor.toLocaleString()}${p.pay_strict ? ', strictly' : ''}` : 'no pay floor', p.avoid?.length ? `never: ${p.avoid.join(', ')}` : ''].filter(Boolean);
  const wants = [p.seniority ? SEN[p.seniority] : '', p.terms === 'permanent' ? 'permanent only' : p.terms === 'contract' ? 'contract' : '', p.industries?.length ? `in ${p.industries.join(', ')}` : '',
    p.no_industries?.length ? `not in ${p.no_industries.join(', ')}` : '', p.deal_breakers?.length ? plural(p.deal_breakers.length, 'deal-breaker') : '', p.career_path ? `path: ${p.career_path}` : ''].filter(Boolean);
  const sign = (p.signature || '').split('\n').map(x => x.trim()).filter(Boolean).join(' ');
  const save = html`<div class="row g3 mt1"><button class="btn sm p">Save</button><a class="btn sm ghost" href="${with_(route, { open: '' })}">Cancel</a></div>`;
  const form = (group, body) => html`<form data-act="saveprofile" data-group="${group}" class="col g4" data-set="profile">${body}${save}</form>`;
  const rows = [
    ['me', 'Name, place and right to work', ['', p.name || 'No name yet'], [p.headline, p.city ? [p.city, p.country].filter(Boolean).join(', ') : 'No city yet', p.arrive_on ? `arriving ${longDay(p.arrive_on)}` : '', `right to work ${p.work_status ? WORK[p.work_status].replace(/^Yes, /, '').toLowerCase() : 'not said yet'}`].filter(Boolean).join(' · '),
      form('me', html`<div class="grid2"><label class="field">Name<input type="text" name="name" value="${p.name}"></label><label class="field">How you describe yourself<input type="text" name="headline" value="${p.headline}"></label></div>
      <label class="field">The one thing few other applicants have <span class="h">Job Hunt leads with this.</span><input type="text" name="rare" value="${p.rare}"></label>
      <div class="grid3"><label class="field">City you want to work in<input type="text" name="city" value="${p.city}"></label><label class="field">Country<input type="text" name="country" value="${p.country}"></label><label class="field">Where you live now<input type="text" name="home" value="${p.home}"></label></div>
      <div class="grid2"><label class="field">You arrive on <span class="h">Leave empty if you have long been there. A date that has passed lets a letter say you moved.</span><input type="date" name="arrive_on" value="${p.arrive_on}"></label>
        <label class="field">Allowed to work there on arrival<select name="work_status">${Object.entries(WORK).map(([k, v]) => html`<option value="${k}" ${p.work_status === k ? 'selected' : ''}>${v}</option>`)}</select></label></div>
      <label class="row s w5"><input type="checkbox" name="start_early" ${p.start_early ? 'checked' : ''}> Open to starting remotely before you arrive</label>
      <label class="row s w5" title="A short letter may then say &quot;with my family&quot; when it says you moved. It never says more: no ages, no children, no reasons."><input type="checkbox" name="with_family" ${p.with_family ? 'checked' : ''}> You moved, or are moving, with your family</label>`)],
    ['look', 'Titles and field words', [nt ? 'good' : 'warn', nt ? plural(nt, 'title') : 'No titles'], [`${(t.level || []).length} at your level, ${(t.step_up || []).length} a step up, ${(t.sideways || []).length} sideways`, p.domain?.length ? `field words: ${p.domain.join(', ')}` : '', wp.join(', ')].filter(Boolean).join(' · '),
      form('look', html`<p class="xs m">One title per line. All three groups are searched equally often. <a href="#/career">Career path</a> can add more.</p>
      <div class="grid3"><label class="field">At your level<textarea name="level" rows="4">${(t.level || []).join('\n')}</textarea></label><label class="field">A step up<textarea name="step_up" rows="4">${(t.step_up || []).join('\n')}</textarea></label><label class="field">Sideways<textarea name="sideways" rows="4">${(t.sideways || []).join('\n')}</textarea></label></div>
      <label class="field">Words that mark your field <span class="h">A title with one of these is always read. Comma-separated.</span><input type="text" name="domain" value="${(p.domain || []).join(', ')}"></label>
      <div class="row wrap g5"><span class="s w6">Ways of working:</span>${['remote', 'hybrid', 'onsite'].map(w => html`<label class="row s g2"><input type="checkbox" name="wp_${w}" ${!p.workplaces?.length || p.workplaces.includes(w) ? 'checked' : ''}> ${w === 'onsite' ? 'On site' : w[0].toUpperCase() + w.slice(1)}</label>`)}</div>`)],
    ['where', 'Places', ['', plural(1 + near, 'place')], p.city ? `${[p.city, p.country].filter(Boolean).join(', ')}${near ? ` and ${plural(near, 'nearby place')}` : ''}` : 'Your city is set under Your details',
      form('where', html`<p class="xs m">Your own city is set under <a href="#/you?open=me">Your details</a>${p.city ? ` (${p.city})` : ''}.</p>
      <label class="field">Other places to search <span class="h">${d.area?.length ? html`<details style="display:inline"><summary style="display:inline;cursor:pointer;color:var(--accent)">${p.city} already includes ${d.area.length} places</summary> ${d.area.join(', ')}.</details> Add any others here, comma-separated. Each is searched for every title.` : 'Other towns you would work in, comma-separated. Each is searched for every title.'}</span><input type="text" name="places" value="${(p.places || []).join(', ')}" placeholder="${d.area?.length ? 'Hamilton, Guelph' : ''}"></label>
      `)],
    ['limits', 'Hard limits and pay', p.max_age_days || hidden.length || p.pay_strict || p.avoid?.length ? ['crit', 'Hard'] : ['', 'No limits'], limits.join(' · '),
      form('limits', html`<p class="xs m">A posting that breaks one of these is set aside without being read. You can still see them under Roles → Set aside.</p>
      <div class="grid2"><label class="field">Lowest yearly salary <span class="h">Also used to answer forms.</span><input type="number" name="pay_floor" value="${p.pay_floor || ''}" placeholder="No floor"></label>
        <label class="field">Never show <span class="h">Titles or employers. Comma-separated.</span><input type="text" name="avoid" value="${(p.avoid || []).join(', ')}"></label></div>
      <div class="grid3"><label class="field">Posted no longer ago than<select name="max_age_days">${[[0, 'Any age'], [1, '1 day'], [3, '3 days'], [7, '1 week'], [14, '2 weeks'], [30, '1 month']].map(([v, x]) => html`<option value="${v}" ${(p.max_age_days || 0) === v ? 'selected' : ''}>${x}</option>`)}</select></label>
        <label class="row s g2 w5" style="align-self:end;height:36px"><input type="checkbox" name="pay_strict" ${p.pay_strict ? 'checked' : ''}> Set aside roles that pay under the lowest salary</label></div>
      <div class="row wrap g5"><span class="s w6">Never show:</span>${[['contract', 'Contract'], ['part-time', 'Part-time'], ['internship', 'Internships']].map(([k, x]) => html`<label class="row s g2"><input type="checkbox" name="no_${k}" ${(p.no_types || []).includes(k) ? 'checked' : ''}> ${x}</label>`)}</div>`)],
    ['matters', 'What matters to you', p.matters ? ['good', 'Written'] : ['warn', 'Not yet'], p.matters ? `“${p.matters.length > 150 ? p.matters.slice(0, 150) + '…' : p.matters}”` : 'In your own words; Claude weighs every role by it',
      form('matters', html`<label class="field">What matters to you in a job <span class="h">In your own words. Claude weighs every role by it.</span><textarea name="matters" rows="3" maxlength="1500" placeholder="A team that ships; no on-call; within 40 minutes by train; a manager who was an accountant.">${p.matters || ''}</textarea></label>`)],
    ['wants', 'What you want', wants.length ? ['good', 'Said'] : ['warn', 'Not yet'], wants.length ? wants.join(' · ') : 'Level, permanent or contract, industries, deal-breakers and your career path; Claude weighs every role by them',
      form('wants', html`<p class="xs m">Claude weighs every role by these when it reads it. A role that clearly has a deal-breaker, or is in an industry you don't want, is set aside with the reason; you can still see it under Roles → Set aside.</p>
      <div class="grid2"><label class="field">Level you want<select name="seniority"><option value="">Not said</option>${Object.entries(SEN).map(([k, v]) => html`<option value="${k}" ${p.seniority === k ? 'selected' : ''}>${v}</option>`)}</select></label>
        <label class="field">Permanent or contract <span class="h">To never see contracts, use Hard limits.</span><select name="terms">${[['', 'Either'], ['permanent', 'Permanent'], ['contract', 'Contract']].map(([k, v]) => html`<option value="${k}" ${(p.terms || '') === k ? 'selected' : ''}>${v}</option>`)}</select></label></div>
      <div class="grid2"><label class="field">Industries you want <span class="h">Comma-separated.</span><input type="text" name="industries" value="${(p.industries || []).join(', ')}" placeholder="Banking, insurance"></label>
        <label class="field">Industries you don't want <span class="h">Comma-separated.</span><input type="text" name="no_industries" value="${(p.no_industries || []).join(', ')}" placeholder="Gambling, tobacco"></label></div>
      <label class="field">Deal-breakers <span class="h">One per line.</span><textarea name="deal_breakers" rows="3" placeholder="On-call rota&#10;More than two days a week away from home">${(p.deal_breakers || []).join('\n')}</textarea></label>
      <label class="field">The career path you want <span class="h">Roles are tagged On path or Off path. <a href="#/career">Career path</a> can set it from one of its routes.</span><input type="text" name="career_path" maxlength="300" value="${p.career_path || ''}" placeholder="Head of Tax Technology"></label>`)],
    ['letters', 'Letters and follow-ups', ['', LETTER[p.letter_style] || 'To the point'], [(p.chase_days ?? 8) ? `Follow up after ${p.chase_days ?? 8} days` : 'No follow-ups', sign ? `signed “${sign}”` : 'signed “Sincerely,” and your name', (p.weekly_goal ?? 10) ? `goal ${p.weekly_goal ?? 10} applications a week` : 'no weekly goal', ...(p.notes_goal ? [`${p.notes_goal} notes a day`] : [])].join(' · '),
      form('letters', html`<div class="grid3"><label class="field">Letter style <span class="h">You can change it for any one role.</span><select name="letter_style">${[['brief', 'To the point: a few plain lines'], ['standard', 'Standard: longer, with bullets'], ['formal', 'Formal: banks, government, law'], ['short', 'Short, with bullets'], ['warm', 'Warm and personal']].map(([k, x]) => html`<option value="${k}" ${p.letter_style === k ? 'selected' : ''}>${x}</option>`)}</select></label>
        <label class="field">Follow up on an application <span class="h">When there has been no reply.</span><select name="chase_days">${[...new Set([0, 5, 8, 10, 14, 21, p.chase_days ?? 8])].sort((a, b) => a - b).map(n => html`<option value="${n}" ${(p.chase_days ?? 8) === n ? 'selected' : ''}>${n ? `After ${n} days` : 'Never'}</option>`)}</select></label>
        <label class="field">Applications a week <span class="h">Your goal. 0 for none.</span><input type="number" name="weekly_goal" min="0" max="100" value="${p.weekly_goal ?? 10}"></label>
        <label class="field">Notes a day <span class="h">To people and leads. 0 for none.</span><input type="number" name="notes_goal" min="0" max="100" value="${p.notes_goal || 0}"></label></div>
      <label class="field" style="max-width:420px">How you sign a letter <span class="h">One line each. Leave empty for "Sincerely," and your name.</span><textarea name="signature" rows="2" placeholder="Kind regards,&#10;Sam Rivera, CPA">${p.signature || ''}</textarea></label>
      <div class="row wrap g4"><span class="s grow" style="min-width:220px"><b>Your handwritten signature</b> <span class="m">· a picture of it, placed under the closing in every letter (Word and PDF). PNG or JPEG.</span></span>
        ${d.signature_picture ? html`<img src="/api/profile/signature-picture?t=${Date.now()}" alt="Your signature" style="height:36px;max-width:180px;object-fit:contain;background:#fff;border-radius:var(--r-s);border:1px solid var(--line);padding:2px 6px"><button type="button" class="btn sm ghost" data-act="dropsig">Remove</button>` : ''}
        <label class="btn sm">${d.signature_picture ? 'Use another' : 'Add a picture'}<input type="file" accept=".png,.jpg,.jpeg,image/png,image/jpeg" hidden data-on="change" data-act="addsig"></label></div>`)],
    ['auto', 'Fit and preparing', ['', `Fit ${p.keep_fit ?? 55}+`], [`Keeps roles from fit ${p.keep_fit ?? 55}`, p.may_prepare === 'ask' ? 'asks before writing anything' : `writes the CV and letter straight away from fit ${p.prepare_fit ?? 70}`, p.prepare_max ? `at most ${p.prepare_max} per search` : 'no limit per search'].join(' · '),
      form('auto', html`<div class="grid3" data-set="fit"><label class="field">Fit a role needs <span class="h">Under this, it is set aside. 55 unless you say.</span><input type="number" name="keep_fit" min="30" max="95" value="${p.keep_fit ?? 55}"></label>
        <label class="field">Write documents from fit <span class="h">85 for strong fits only; the same as the first for all.</span><input type="number" name="prepare_fit" min="30" max="100" value="${p.prepare_fit ?? 70}"></label>
        <label class="field">Most to write in one search <span class="h">0 for no limit. The rest wait on Today.</span><input type="number" name="prepare_max" min="0" max="200" value="${p.prepare_max || 0}"></label></div>
      <label class="field" style="max-width:420px">When a strong role appears<select name="may_prepare"><option value="do" ${p.may_prepare !== 'ask' ? 'selected' : ''}>Write the CV and letter straight away</option><option value="ask" ${p.may_prepare === 'ask' ? 'selected' : ''}>Ask me before writing anything</option></select></label>
      <p class="xs m">Job Hunt never submits an application or sends a message. That is always you.</p>`)],
  ];
  return Object.fromEntries(rows.map(r => [r[0], r]));
}

// CVs, what Job Hunt knows, and answers saved for forms.
function aboutSide(d, route, more) {
  const FACTS_SHOWN = 8, facts = d.facts || [];
  const fact = f => html`<div class="row top-al"><span class="grow">${f.text}</span><button class="btn sm ghost" data-act="delfact" data-id="${f.id}" aria-label="Forget this">Forget</button></div>`;
  return html`<div class="grid2 g5" style="align-items:start"><div class="col g5">
    <div class="card" data-set="cvs"><div class="row"><h4 class="grow">Your CVs</h4><label class="btn sm">Add another<input type="file" accept=".docx,.pdf,.txt,.md" hidden data-on="change" data-act="addcv"></label></div><div class="col mt4 g4">${d.cvs.map(c => {
      const on = String(route.q.cv) === String(c.id);
      return html`<div class="col g3"><div class="row"><div class="grow"><b class="s">${c.name}</b><div class="xs m">${c.filename} · added ${rel(c.created_at)}${(c.titles || []).length ? html` · for ${c.titles.slice(0, 2).join(', ')}${c.titles.length > 2 ? '…' : ''}` : ''}</div></div>
        <a class="btn sm" href="${with_(route, { cv: on ? '' : c.id, open: '', hl: '' })}" title="Titles and words this CV is for, its letter style, a new file in its place, and what Claude read from it.">${on ? 'Close' : 'Change'}</a><a class="btn sm" href="#/you/reshape?cv=${c.id}" title="Goes through this CV job by job: what the job was, what you built or fixed, what came of it. You see every change before anything is made.">Rework</a><a class="btn sm" href="/api/cvs/${c.id}/file">Download</a></div>
        ${on && d.cvlook?.cv?.id === c.id ? cvControls(d.cvlook, d.cvs.length) : ''}</div>`; })}
      ${(d.earlier || []).map(c => html`<div class="row"><div class="grow"><span class="s m">${c.name}</span><div class="xs m">Kept for the roles you applied to with it · made ${rel(c.created_at)}</div></div>
        <button class="btn sm ghost" data-act="cvagain" data-id="${c.id}" data-confirm="Go back to this form of your CV? The form in use now is kept beside it, and roles waiting to be sent are scored and written again.">Use again</button><a class="btn sm ghost" href="/api/cvs/${c.id}/file">Download</a></div>`)}</div>
      <p class="xs m mt3">Word or PDF. Reading one takes about a minute.</p></div>
    ${more}</div><div class="col g5">
    <div class="card" data-set="facts"><h4>What Job Hunt knows about you</h4><p class="xs m mt1">Facts beyond your CV. Used wherever they help, never invented.</p>
      <div class="col s mt3 g2">${facts.slice(0, FACTS_SHOWN).map(fact)}${facts.length > FACTS_SHOWN ? html`<details><summary class="s" style="cursor:pointer">${plural(facts.length - FACTS_SHOWN, 'more fact')}</summary><div class="col g2 mt2">${facts.slice(FACTS_SHOWN).map(fact)}</div></details>` : ''}</div>
      <form data-act="addfact" class="row mt3 g2"><input type="text" name="text" placeholder="I am a CPA in good standing" aria-label="A fact about you"><button class="btn sm">Add</button></form></div>
    <div class="card" data-set="answers"><h4>Answers saved for forms</h4><p class="xs m mt1">Asked once, reused on every application.${d.answers.length ? '' : ' None yet.'}</p>
      ${d.answers.length ? html`<div class="col s mt3 g3">${d.answers.map(a => html`<div class="row top-al"><div class="grow"><b>${a.question}</b><div class="ink2">${a.answer}</div></div><button class="btn sm ghost" data-act="delanswer" data-id="${a.id}">Remove</button></div>`)}</div>` : ''}</div>
  </div></div>`;
}

function arriving(d) {
  if (!d.has) return html`<div class="card empty"><h3>${d.building ? 'Writing your arrival pack' : 'Arriving in ' + (d.profile.city || 'a new country')}</h3>
    <p style="max-width:560px;margin:0 auto">Employers discount what they don't recognise: foreign employers, titles, currencies, rules. This pack closes that gap honestly: your CV in the local form, your experience restated in their terms, and ready answers to the questions newcomers get.</p>
    <p class="mt5">${d.building ? html`<span class="spin" style="display:inline-block"></span>` : html`<button class="btn p" data-act="build">Write my arrival pack</button>`}</p></div>`;
  const doc = d.doc, on = doc.changes.filter(c => !c.off).length;
  return html`<div class="cols wide"><div class="col g5">
    <div class="card col g4"><div class="row"><div class="grow"><div class="eb">Your CV in ${d.profile.country || 'local'} form</div><h3 class="mt1">${on} of ${doc.changes.length} changes on. The facts stay the same.</h3></div>
      ${doc.applied ? html`<span class="chip good">Copy made</span>` : ''}<button class="btn ${doc.applied ? '' : 'p'}" data-act="apply">${doc.applied ? 'Make a fresh copy' : 'Make a copy of my CV with these'}</button></div>
      ${doc.changes.map((c, i) => html`<div class="row top-al" style="gap:12px;${c.off ? 'opacity:.55' : ''}"><button class="switch ${c.off ? '' : 'on'}" role="switch" aria-checked="${c.off ? 'false' : 'true'}" aria-label="Use this change" data-act="toggle" data-i="${i}" data-off="${c.off ? '' : '1'}"></button>
        <div class="grow s">${c.before ? html`<div><span class="del">${c.before}</span></div>` : ''}<div><span class="ins">${c.after}</span></div><div class="xs m">${c.why}</div></div></div>`)}
      <p class="xs m">Your original CV is kept. The copy is used for roles in ${d.profile.country || 'the new country'} from then on.</p></div>
    <div class="card p0"><div style="padding:14px 16px 8px"><div class="eb">Your experience, in their terms</div></div><table class="tbl"><thead><tr><th>On your CV</th><th>What a recruiter there recognises</th></tr></thead><tbody>
      ${(doc.terms || []).map(t => html`<tr><td class="s" style="width:40%"><b>${t.yours}</b></td><td class="s"><b class="c-accent">${t.theirs}</b><div class="xs m">${t.why}</div></td></tr>`)}</tbody></table></div>
  </div>
  <div class="col g5"><div class="card"><div class="row"><h4 class="grow">Questions newcomers get</h4><button class="btn sm ghost" data-act="build" data-confirm="Write the whole pack again? Your switches are reset.">Write again</button></div><p class="xs m mt1">Ready answers. Fill the [gaps] only you know.</p>
    <div class="col mt4 g4">${(doc.screening || []).map(q => html`<div class="s"><b>${q.q}</b><div class="ink2 quote mt1">${q.a}</div></div>`)}</div></div></div></div>`;
}

// A CV said again, job by job (#/you/reshape?cv=…). Each part is shown as it
// is and as it would be, with a switch; nothing changes until the person
// makes the new form, and the earlier form is kept.
const saidLines = ls => (ls || []).map(l => html`<div class="col g2">${l.heading || l.text ? html`<p>${l.heading ? html`<b>${l.heading}${l.text ? ': ' : ''}</b>` : ''}${l.text}</p>` : ''}${(l.bullets || []).length ? html`<ul class="said">${l.bullets.map(b => html`<li>${b}</li>`)}</ul>` : ''}</div>`);
function reshape(d) {
  const name = d.cv.name, wait = d.waiting ? ` ${plural(d.waiting, 'role')} waiting to be sent ${d.waiting === 1 ? 'is' : 'are'} scored and written again from it. An edit of your own stays where its line was not reworded.` : '';
  if (d.cv.aside) return html`<div class="card empty"><h3>${name}</h3><p class="narrow">This is an earlier form of your CV, kept for the roles you applied to with it. A newer form is in use.</p>
    <p class="mt5"><button class="btn" data-act="cvagain" data-id="${d.cv.id}" data-confirm="Go back to this form of your CV? The form in use now is kept beside it.${wait}">Use this form again</button></p></div>`;
  if (!d.has) return html`<div class="card empty"><h3>${d.building ? `Going through your ${name}` : `Your ${name}, said again`}</h3>
    <p class="narrow">A CV that lists duties and competencies reads like a specification of you. This goes through yours job by job: what the job was, what you built or fixed there, and what came of it. The list of competencies goes into the jobs that show them, with a short block left for screening software, and jobs that ended more than ${d.years} years ago are left off.</p>
    <p class="narrow mt3">Every employer, date and number stays. You see each part as it is and as it would be, and nothing changes until you say so.</p>
    <p class="mt5">${d.building ? html`<span class="spin inl"></span>` : html`<button class="btn p" data-act="reshape" data-id="${d.cv.id}">Go through my CV</button>`}</p></div>`;
  const doc = d.doc, parts = doc.parts || [], on = parts.filter(p => !p.off).length;
  return html`<div class="cols wide"><div class="col g5">
    <div class="card col g4"><div class="row wrap"><div class="grow roomy"><div class="eb">${name}</div><h3 class="mt1">${parts.length ? `${on} of ${plural(parts.length, 'change')} on` : 'Nothing to change'}</h3></div>
      ${parts.length ? html`<button class="btn p" data-act="remake" data-id="${d.cv.id}" ${on ? '' : 'disabled'} data-confirm="Make a new form of your CV from the ${plural(on, 'change')} switched on? Your CV as it is now is kept, and the roles you already applied to keep it.${wait}">Make this my CV</button>` : ''}</div>
      ${parts.length ? html`<p class="s m">Your CV as it is now is kept as an earlier form, and you can go back to it under Your CVs.${wait}</p>` : html`<p class="s m">Your CV already says what each job was and what you did there, has no long list of competencies and no job that ended more than ${d.years} years ago.</p>`}</div>
    ${parts.map((p, i) => html`<div class="card col g4 part ${p.off ? 'off' : ''}"><div class="row top-al g4"><button class="switch ${p.off ? '' : 'on'}" role="switch" aria-checked="${p.off ? 'false' : 'true'}" aria-label="Use this change" data-act="repart" data-id="${d.cv.id}" data-i="${i}" data-off="${p.off ? '' : '1'}"></button>
        <div class="grow"><b>${p.title}</b>${p.kind === 'old' ? html` <span class="chip">${p.off ? 'Stays on' : 'Left off'}</span>` : ''}<div class="xs m">${p.why}</div></div></div>
      ${p.kind === 'old' ? html`<div class="s ink2 was">${saidLines(p.before)}</div>`
        : html`<div class="grid2 pair g5 s"><div class="col g2 was"><div class="eb">As it is</div>${saidLines(p.before)}</div><div class="col g2"><div class="eb">As it would be</div>${saidLines(p.after)}</div></div>`}</div>`)}
    ${d.text && parts.length ? html`<details class="card"><summary class="s w6">The whole CV as it would read</summary><div class="s ink2 pre mt4">${d.text}</div></details>` : ''}
  </div>
  <div class="col g5"><div class="card col g3"><h4>What stays as it is</h4><p class="s m">Your name and contact details, every employer, title and date, your education, and any job not listed here. A change is offered only when every number and every name in capitals in that job is still there afterwards.</p>
      <p class="s m">Anything a skills list held that no job says stays in the skills block.</p></div>
    ${(doc.asked || []).length ? html`<div class="card col g3"><h4>What only you can say</h4><p class="s m">Asked on Today. Your answer is shown to you as a line for your CV before it goes on.</p>${doc.asked.map(q => html`<p class="s quote">${q}</p>`)}<p><a class="btn sm" href="#/today">Answer on Today</a></p></div>` : ''}
    <div class="card col g3"><h4>Start over</h4><p class="s m">Goes through the CV again from the start. Your switches are reset.</p><p><button class="btn sm" data-act="reshape" data-id="${d.cv.id}" data-confirm="Go through the CV again? Your switches are reset.">Write again</button></p></div></div></div>`;
}

// Job Hunt on the phone: a second door, shut unless the person opens it.
function phoneAccess(p) {
  if (!p) return '';
  const home = p.addresses.find(a => a.kind === 'home'), away = p.addresses.find(a => a.kind === 'anywhere');
  return html`<div class="card col g4" data-set="phoneaccess"><div class="row"><h3 class="grow">Job Hunt on your phone</h3><span class="chip ${p.on ? (p.problem ? 'crit' : 'good') : ''}">${p.on ? (p.problem ? 'Problem' : p.devices.length ? 'On' : 'On, no phone yet') : 'Off'}</span></div>
    <p class="s m">See Today, open a role, read your letter, download the CV and letter, and mark a role applied, not for you or saved for later, from your phone's browser. Nothing is installed on the phone. Your data stays on this computer, so <b>this computer has to be on with Job Hunt running</b>.</p>
    ${p.problem ? html`<p class="s c-crit">${p.problem}</p>` : ''}
    <label class="row s w5"><input type="checkbox" data-on="change" data-act="phoneon" ${p.on ? 'checked' : ''}> Let my phone connect</label>
    ${p.on ? html`<ol class="numbered s">
        <li>Put your phone on <b>the same Wi-Fi</b> as this computer.</li>
        <li>Press <b>Add a phone</b> and point the phone's camera at the code. It opens Job Hunt in the phone's browser and stays paired.</li>
        <li>The first time, Windows may ask whether Job Hunt may be reached on your network. Choose <b>Allow</b> (private networks).</li>
      </ol>
      <div class="row wrap"><button class="btn p" data-act="phonecode" data-kind="home" ${home ? '' : 'disabled'} title="${home ? 'Shows a code for a phone on the same Wi-Fi.' : 'This computer is not on a network a phone could reach.'}">Add a phone</button>
        ${away ? html`<button class="btn" data-act="phonecode" data-kind="anywhere" title="Tailscale is running on this computer. A phone that also runs Tailscale, signed in to the same account, reaches Job Hunt from anywhere.">Add a phone through Tailscale</button>` : ''}</div>
      <div id="phonecode"></div>
      ${p.devices.length ? html`<div class="col g2">${p.devices.map(x => html`<div class="row s"><span class="grow"><b>${x.name}</b> <span class="m">· added ${rel(x.added)} · last used ${rel(x.seen)}</span></span><button class="btn sm danger" data-act="phoneforget" data-id="${x.id}" data-confirm="Remove this phone? It will have to scan a new code to connect again.">Remove</button></div>`)}</div>` : ''}
      <div class="row s wrap"><span class="grow">${p.secure ? html`<b>Encrypted on your Wi-Fi.</b> The first time, the phone warns that it doesn't know this computer. That is expected: on an iPhone press <b>Show Details</b>, then <b>visit this website</b>; on Android press <b>Advanced</b>, then <b>Proceed</b>. To be sure it is this computer, open the certificate there: its SHA-256 fingerprint starts with <b class="nums">${p.print}</b>` : html`<b>Not encrypted on your Wi-Fi.</b> <span class="m">Fine at home on your own network. Better encrypted where others use the same Wi-Fi.</span>`}</span>
        ${p.secure ? html`<button class="btn sm" data-act="phonesecure" data-to="0" data-confirm="Stop encrypting on your Wi-Fi? Phones added while it was on have to be added again.">Stop encrypting</button>` : html`<button class="btn sm" data-act="phonesecure" data-to="1" data-confirm="Encrypt the connection on your Wi-Fi? Phones added over your Wi-Fi are removed and have to be added again, and an iPhone shortcut made again. The phone shows a warning the first time, and this page says what to press.">Encrypt it</button>`}</div>
      <details class="xs m"><summary>Away from home, and how safe this is</summary>
        <p class="mt2"><b>Away from home.</b> The code above works on your own Wi-Fi only. To reach Job Hunt from anywhere, install the free program Tailscale on this computer and on your phone and sign in to both with the same account${away ? '' : '; an "Add a phone through Tailscale" button then appears here'}. Job Hunt is never put on the open internet.</p>
        <p class="mt2"><b>How safe.</b> Only a phone that scanned a code shown on this screen can connect; a code works once, for ten minutes. The phone can look and do the few things listed above. It cannot reach your keys, passwords, connections, saved copies or settings. Through Tailscale everything is encrypted. ${p.secure ? 'On your own Wi-Fi the pages are encrypted too. Only an iPhone shortcut or the Android test add-on still goes unencrypted there, because a phone won\'t let them use a certificate made at home.' : 'On your own Wi-Fi the pages are not encrypted, so somebody on the same network could read them. Turn encryption on above if you share your Wi-Fi with people you don\'t know well.'}</p></details>` : ''}</div>`;
}

// The person's own calendar, read-only, through its private address.
function ownCalendar(c) {
  if (!c) return '';
  const slot = t => `${new Date(t.start * 1000).toLocaleDateString('en-GB', { weekday: 'long', day: 'numeric', month: 'long' })}, ${clockOf(t.start)} to ${clockOf(t.end)}`;
  return html`<form data-act="savecal" data-busy="Reading…" class="card col g4" data-set="owncal"><div class="row"><h3 class="grow">Your Google Calendar</h3><span class="chip ${c.on ? (c.note ? 'crit' : 'good') : ''}">${c.on ? (c.note ? 'Problem' : 'Connected') : 'Off'}</span></div>
    <p class="s m">Job Hunt reads your calendar so it knows when you are busy: your own entries show on the month under Interviews, an interview that lands on one is flagged, and the times you are free are listed here, ready to copy into a reply. It reads only. What it reads stays on this computer and is never given to Claude.</p>
    ${c.note ? html`<p class="s c-crit">${c.note}</p>` : ''}
    ${c.on ? html`<p class="s">Read ${rel(c.at)} · ${c.count} ${c.count === 1 ? 'entry' : 'entries'} in the next four months. Read again every half hour.</p>` : html`<ol class="numbered s">
      <li>On a computer, open <b>calendar.google.com</b>. Press the cog at the top right, then <b>Settings</b>.</li>
      <li>On the left, under <b>Settings for my calendars</b>, press your calendar's name.</li>
      <li>Scroll down to <b>Integrate calendar</b>. Copy the address under <b>Secret address in iCal format</b> (press the eye or the copy sign beside it).</li>
      <li>Paste it below and press <b>Connect</b>.</li></ol>`}
    <label class="field">${c.has_url ? 'Secret address' : 'Secret address in iCal format'} <span class="h">Works like a password: anyone who has it can read your calendar. It is kept only in Job Hunt's data file on this computer.</span><input type="password" name="url" placeholder="${c.has_url ? 'Saved. Paste to replace.' : 'https://calendar.google.com/calendar/ical/…/basic.ics'}" autocomplete="off"></label>
    <div class="row wrap"><button class="btn p">${c.on ? 'Read it now' : 'Connect'}</button>${c.has_url ? html`<button type="button" class="btn danger" data-act="forgetcal" data-confirm="Stop reading your calendar? The address and everything read from it are removed from Job Hunt.">Disconnect</button>` : ''}</div>
    ${c.on && c.free?.length ? html`<div><div class="eb">When you are free</div><p class="xs m mt1">Working hours on the coming working days with nothing in your calendar or in Job Hunt.</p><ul class="s" style="margin:6px 0 0 18px">${c.free.map(t => html`<li>${slot(t)}</li>`)}</ul>
      <button type="button" class="btn sm mt3" data-act="copyfree" data-text="${c.free.map(slot).join('\n')}">Copy these times</button></div>` : ''}
    <div class="hr"></div>
    <div data-set="talkset"><div class="eb">When you can do interviews</div><p class="xs m mt1">When an employer asks for your availability, the drafted reply offers free times inside these hours${c.on ? '' : ' (once your calendar is connected; until then the draft leaves gaps for you to fill)'}. A message that fixes one time puts the interview into Interviews by itself.</p>
      <div class="grid4 mt3"><label class="field">From <span class="h">Hour, 0 to 22.</span><input type="number" name="t_from" min="0" max="22" value="${c.talkset?.from ?? 9}"></label><label class="field">Until <span class="h">Hour, up to 24.</span><input type="number" name="t_to" min="1" max="24" value="${c.talkset?.to ?? 17}"></label><label class="field">Minutes each<input type="number" name="t_minutes" min="15" max="240" step="15" value="${c.talkset?.minutes ?? 60}"></label><label class="field">Times to offer<input type="number" name="t_offer" min="1" max="6" value="${c.talkset?.offer ?? 3}"></label></div>
      <button type="button" class="btn sm mt3" data-act="savetalkset">Save these hours</button></div>
    <p class="xs m">Outlook and iCloud calendars have such an address too (Outlook: Settings → Calendar → Shared calendars → Publish a calendar → ICS). To have Job Hunt put interviews <b>into</b> Google Calendar and follow moves made there, press <b>Sign in with Google</b> above.</p></form>`;
}

// One Google sign-in for the inbox and Google Calendar. Job Hunt comes with
// a sign-in key; someone can make their own in Google Cloud Console instead.
// The secret and the sign-in are never sent back here.
const GCC = 'https://console.cloud.google.com';
const googleState = g => !g ? ['', 'Off'] : g.signed_in ? (g.note ? ['crit', 'Problem'] : ['good', 'Signed in']) : g.note ? ['crit', 'Signed out'] : g.has_client ? ['warn', 'Not signed in'] : ['', 'Off'];
function googleCard(g, m) {
  if (!g) return '';
  const a = (href, text) => html`<a href="${href}" target="_blank" rel="noopener noreferrer">${text}</a>`;
  const [tone, word] = googleState(g);
  const again = 'Not part of this sign-in. Sign in again and tick its box';
  const inbox = !g.mail ? `${again} to have replies noticed.`
    : m?.on && !m.google ? 'Still read with the app password you gave.'
    : m?.on ? html`Read through this sign-in${m.last_at ? html`, last ${rel(m.last_at)}` : ''}.` : 'Allowed. It is switched off under Your inbox.';
  const cal = !g.cal ? `${again} to have interviews put in your calendar.`
    : html`${g.syncing ? 'Syncing now' : g.at ? html`Synced ${rel(g.at)}` : 'Not synced yet'} · ${g.pushed} ${g.pushed === 1 ? 'conversation' : 'conversations'} kept in Google Calendar${g.lookalikes ? html` · <a href="#/interviews">${g.lookalikes} to link under Interviews</a>` : ''}. Synced every half hour, and within two minutes of a change here.`;
  const key = html`<details ${g.has_client ? '' : 'open'}><summary class="s"><b>${g.builtin ? 'Use a sign-in key of your own instead' : g.own_key ? 'Your own sign-in key' : 'Once: make a sign-in key in Google Cloud Console'}</b>${g.own_key ? '' : ' (about ten minutes, free)'}</summary>
      ${g.builtin ? html`<p class="s m mt2">Not needed: Job Hunt comes with a key. This is for anyone who would rather sign in through a Google project of their own.</p>` : ''}
      <ol class="numbered s mt2">
      <li>Open ${a(GCC + '/projectcreate', 'Google Cloud Console')} and sign in with the Google account whose mail and calendar you use. Make a new project named <b>Job Hunt</b> and press <b>Create</b>.</li>
      <li>Open the ${a(GCC + '/apis/library/calendar-json.googleapis.com', 'Google Calendar API')} page for that project and press <b>Enable</b>. Do the same on the ${a(GCC + '/apis/library/gmail.googleapis.com', 'Gmail API')} page.</li>
      <li>Open ${a(GCC + '/auth/overview', 'Google Auth Platform')} and press <b>Get started</b>. App name <b>Job Hunt</b>, your own address for support and contact, audience <b>External</b>. Agree and press <b>Create</b>.</li>
      <li>On the left, press <b>Audience</b>, then <b>Publish app</b>. Without this, Google ends the sign-in every seven days.</li>
      <li>On the left, press <b>Clients</b>, then <b>Create client</b>. Application type <b>Desktop app</b>, name <b>Job Hunt</b>, then <b>Create</b>.</li>
      <li>Copy the <b>Client ID</b> and the <b>Client secret</b> it shows into the boxes below and press <b>Save the key</b>.</li>
      <li>Press <b>Sign in with Google</b>.</li></ol>
      <div class="grid2 mt3"><label class="field">Client ID<input type="text" name="client_id" placeholder="${g.own_key ? 'Saved. Paste to replace.' : '…apps.googleusercontent.com'}" autocomplete="off" spellcheck="false"></label><label class="field">Client secret <span class="h">Kept only in Job Hunt's data file on this computer.</span><input type="password" name="client_secret" placeholder="${g.own_key ? 'Saved. Paste to replace.' : 'GOCSPX-…'}" autocomplete="off"></label></div>
      <div class="row wrap mt3"><button class="btn ${g.has_client ? '' : 'p'}">Save the key</button>${g.own_key ? html`<button type="button" class="btn danger" data-act="forgetgoogle" data-confirm="Remove your client ID and secret from Job Hunt?">Remove the key</button>` : ''}</div></details>`;
  return html`<form data-act="savegoogle" class="card col g4" data-set="google"><div class="row"><h3 class="grow">Sign in with Google</h3><span class="chip ${tone}">${word}</span></div>
    <p class="s m">One sign-in connects your Gmail inbox and your Google Calendar, with nothing to type. Replies are noticed the moment they arrive, and each interview goes into your calendar with a prep block and reminders; move or delete one there and Job Hunt follows. What it reads from your calendar stays on this computer and is never given to Claude.</p>
    ${g.note ? html`<p class="s c-crit">${g.note}</p>` : ''}
    ${g.signed_in ? html`<p class="s"><b>Inbox.</b> ${inbox}</p><p class="s"><b>Calendar.</b> ${cal}</p>`
      : g.has_client ? html`<div class="col g2"><b class="s">What Google's page shows</b><ol class="numbered s">
      <li>Choose your Google account. ${g.builtin ? 'Google may say it hasn\'t verified this app: Job Hunt has not been through Google\'s review.' : 'Google warns that it hasn\'t verified the app: it is your own.'} Press <b>Advanced</b>, then <b>Go to Job Hunt</b>.</li>
      <li>Tick both boxes: mail and calendar. Beside mail, Google says "Read, compose, send and permanently delete all your email from Gmail": it has no smaller permission for reading an inbox this way. Job Hunt opens your inbox read-only and deletes nothing. It saves a draft, adds a label or sends a message only if you switch that on under Your inbox, and sends only the one message you press Send on.</li>
      <li>Press <b>Continue</b>. The tab says Signed in, and this page follows by itself.</li></ol></div>`
      : html`<p class="s">This copy of Job Hunt has no Google sign-in of its own, so the key is made once by you. After that it is one press.</p>`}
    ${g.waiting ? html`<p class="s"><span class="spin"></span> Waiting for Google. Finish signing in in your browser; this page updates by itself.</p>` : ''}
    ${g.signed_in || g.has_client ? html`<div class="row wrap">${g.signed_in ? html`${g.cal ? html`<button type="button" class="btn p" data-act="syncgoogle" data-busy="Syncing…">Sync now</button><button type="button" class="btn" data-act="testgoogle" data-busy="Asking Google…">Test</button>` : ''}${g.mail && g.cal ? '' : html`<button type="button" class="btn ${g.cal ? '' : 'p'}" data-act="signingoogle">Sign in again</button>`}<button type="button" class="btn danger" data-act="signoutgoogle" data-confirm="Sign out of Google? Job Hunt stops reading your inbox through this sign-in and stops changing your Google Calendar. Entries already there stay. Signing in again is one press.">Sign out</button>`
      : html`<button type="button" class="btn p" data-act="signingoogle">Sign in with Google</button>`}</div>` : ''}
    ${g.signed_in ? '' : key}
    <p class="xs m">Job Hunt keeps no password. Signing out here ends it, and so does removing Job Hunt under Google Account → Security → Your connections to third-party apps. Another mail service, or an app password instead, is under Your inbox; without signing in, the read-only address under Your calendar keeps working.</p></form>`;
}
const clockOf = ts => new Date(ts * 1000).toLocaleTimeString('en-GB', { hour: '2-digit', minute: '2-digit' });

// The rows for connections, sources, search times and this computer, by key.
function connRows(d) {
  const cl = d.claude, ph = d.phone, m = d.mail, ext = d.ext;
  const usage = Object.entries(d.usage || {}).sort((a, b) => b[1].calls - a[1].calls);
  const gg = d.google;
  const claude = html`<form data-act="savellm" class="card col g4" data-set="claude"><div class="row"><h3 class="grow">Claude</h3><span class="chip ${cl.engine && cl.ok && !cl.done ? 'good' : 'warn'}">${cl.engine ? (!cl.ok ? 'Resting' : cl.done ? 'Limit reached' : 'Connected') : 'Not connected'}</span></div>
      <p class="s m">Claude does the reading and writing. ${cl.note && !cl.ok ? html`<b class="c-warn">${cl.note}</b>` : cl.done ? html`<b class="c-warn">Today's ${cl.daily_calls} requests are used up. Job Hunt reads new roles again after midnight.</b> What you press yourself still works.` : ''}</p>
      <label class="row top-al s g3"><input type="radio" name="engine" value="claude-code" ${cl.engine === 'claude-code' ? 'checked' : ''} ${d.cli_found ? '' : 'disabled'}> <span><b>Your Claude subscription</b> through Claude Code<br><span class="m">${d.cli_found ? 'Found on this computer. Uses the plan you already pay for.' : d.pc?.claude_install ? 'Not on this computer yet. Press Install Claude Code, then Sign in to Claude.' : 'Claude Code isn\'t installed on this computer. Install it from claude.com/claude-code and sign in.'}</span></span></label>
      ${d.pc?.claude_install ? html`<div class="col g2" style="padding-left:24px"><div class="row wrap g3">${d.cli_found ? '' : html`<button type="button" class="btn sm" data-act="installclaude" data-busy="Starting…" title="Runs Claude Code's own installer from claude.ai. About a minute; a notice says when it is done.">Install Claude Code</button>`}<button type="button" class="btn sm" data-act="signinclaude" ${d.cli_found ? '' : 'disabled'} title="Opens a window that runs Claude Code's sign-in; your browser opens on your Claude account. The window stays open and says whether it worked.">Sign in to Claude</button><button type="button" class="btn sm" data-act="checkclaude" data-busy="Asking Claude Code…" ${d.cli_found ? '' : 'disabled'} title="Asks Claude Code on this computer whether it is signed in. Nothing is sent to Claude.">Check sign-in</button></div>
        <p class="xs m">Sign in opens a black window. Pick a look, then your Claude account; your browser opens to sign in. When it says you are signed in, close that window, choose this option here, Save and press Test it. You need your own paid Claude plan (Pro or higher).</p></div>` : ''}
      <label class="row top-al s g3"><input type="radio" name="engine" value="api" ${cl.engine === 'api' ? 'checked' : ''}> <span><b>An API key</b><br><span class="m">Pay for what you use. A day of searching costs a few dollars.</span></span></label>
      <div class="grid2" style="padding-left:24px"><label class="field">API key<input type="password" name="key" placeholder="${cl.has_key ? 'Saved. Paste to replace.' : 'sk-ant-…'}" autocomplete="off"></label><label class="field">Stop at this much a day (USD)<input type="number" name="daily_limit" value="${cl.limit || ''}" placeholder="No limit" step="0.5" min="0"></label></div>
      <label class="row top-al s g3"><input type="radio" name="engine" value="demo" ${cl.engine === 'demo' ? 'checked' : ''}> <span><b>Sample answers</b><br><span class="m">No Claude. For looking around; the writing is crude.</span></span></label>
      <div class="grid2"><label class="field">Most requests in a day <span class="h">${cl.calls} so far today. Leave empty for no limit.</span><input type="number" name="daily_calls" value="${cl.daily_calls || ''}" placeholder="No limit" step="1" min="1" max="100000"></label><label class="field">Model <span class="h">5.6 needs the latest Claude Code.</span><select name="model">${d.models.map(x => html`<option value="${x.ID}" ${cl.model === x.ID ? 'selected' : ''}>${x.Name}: ${x.Note}</option>`)}</select></label></div>
      <p class="xs m">At the limit, Job Hunt stops reading new roles by itself until midnight. It still finds them, reads replies in your inbox and does what you press, up to twice as many requests.</p>
      <details ${cl.score_model || cl.write_model || cl.effort || cl.grouped ? 'open' : ''}><summary class="s">A model for each kind of work</summary>
        <div class="grid3 mt3">${[['score_model', 'Reading roles', 'Most of the calls. A cheaper model saves the most here.'], ['write_model', 'Tailoring and writing', 'What employers read.']].map(([k, label, h]) => html`<label class="field">${label} <span class="h">${h}</span><select name="${k}"><option value="">The model above</option>${d.models.map(x => html`<option value="${x.ID}" ${cl[k] === x.ID ? 'selected' : ''}>${x.Name}</option>`)}</select></label>`)}
          <label class="field">Effort <span class="h">How hard Claude thinks. Lower is faster and cheaper.</span><select name="effort">${[['', 'As each task needs'], ['low', 'Low'], ['medium', 'Medium'], ['high', 'High']].map(([v, t]) => html`<option value="${v}" ${(cl.effort || '') === v ? 'selected' : ''}>${t}</option>`)}</select></label></div>
        <label class="row top-al s g3 mt3"><input type="checkbox" name="grouped" ${cl.grouped ? 'checked' : ''}> <span><b>Read four postings in one request</b><br><span class="m">Cheaper, but a new role waits for three others before it is scored, so you hear about it later. Off keeps you among the first applicants.</span></span></label></details>
      <div class="row"><button class="btn p">Save</button><button type="button" class="btn" data-act="testllm" data-busy="Asking Claude…">Test it</button><span class="grow"></span><span class="xs m">${cl.calls} requests today${cl.daily_calls ? `, limit ${cl.daily_calls}` : ''}${cl.engine === 'api' ? html` · $${cl.today.toFixed(2)} today · $${cl.week.toFixed(2)} this week` : ''}</span></div>
      ${usage.length ? html`<details><summary class="s">What Claude was used for this week</summary><table class="tbl mt2"><tbody>${usage.map(([k, u]) => html`<tr><td class="s">${k.replace(/_/g, ' ')}</td><td class="s">${u.calls} calls</td><td class="s">${u.cost ? '$' + u.cost.toFixed(2) : ''}</td><td class="s m">${u.errors ? u.errors + ' failed' : ''}</td></tr>`)}</tbody></table></details>` : ''}</form>`;
  const phone = html`<form data-act="savephone" class="card col g4" data-set="phone"><div class="row"><h3 class="grow">Phone notices</h3><span class="chip ${ph.on ? 'good' : ''}">${ph.on ? 'On' : 'Off'}</span></div>
      <p class="s m">A buzz on your phone when a strong role is still fresh, so you can apply inside the first hour. It uses ntfy, a free app that only delivers notices: no account, nothing to pay.</p>
      <ol class="numbered s">
        <li><b>On your phone</b>, install the app called <b>ntfy</b> from the App Store or Google Play. Open it and allow notifications when it asks.</li>
        <li><b>Here</b>, press <b>Make a topic for me</b>, then <b>Save</b>. A topic is the name of your private channel. Anyone who knows the name could read your notices, which is why it is long and random.</li>
        <li><b>On your phone</b>, in ntfy press <b>+</b> (Subscribe to topic) and type the topic exactly as it is written below${ph.topic ? html`: <b class="mono">${ph.topic}</b>` : ''}. Leave everything else as it is and press <b>Subscribe</b>.</li>
        <li><b>Here</b>, tick <b>Send notices to my phone</b>, press <b>Save</b>, then <b>Send a test</b>. Your phone should buzz within a few seconds.</li>
      </ol>
      <label class="row s w5"><input type="checkbox" name="on" ${ph.on ? 'checked' : ''}> Send notices to my phone</label>
      <label class="field">Topic <span class="h">The same on your phone and here.</span><input type="text" name="topic" value="${ph.topic}" placeholder="Press Make a topic for me" autocomplete="off" spellcheck="false"></label>
      <div class="grid3"><label class="field">Only for fit at or above <span class="h">75 is a good start.</span><input type="number" name="min_fit" value="${ph.min_fit}" min="50" max="100"></label><label class="field">No notices from <span class="h">Hour, 0 to 23.</span><input type="number" name="quiet_from" value="${ph.quiet_from}" min="0" max="23"></label><label class="field">Until <span class="h">Hour, 0 to 23.</span><input type="number" name="quiet_to" value="${ph.quiet_to}" min="0" max="23"></label></div>
      <label class="field" style="max-width:420px">Which notices <span class="h">Interviews and offers are sent as urgent.</span><select name="only"><option value="" ${ph.only === 'urgent' ? '' : 'selected'}>Fresh roles, replies, reminders and the morning summary</option><option value="urgent" ${ph.only === 'urgent' ? 'selected' : ''}>Only interviews and offers</option></select></label>
      <label class="row s w5"><input type="checkbox" name="detail" ${ph.detail ? 'checked' : ''}> Name the role and the employer in the notice</label>
      <p class="xs m">Off, a notice says only what kind of thing happened ("A strong role, just posted", "An interview request"). The notice travels through the ntfy server, so leave this off unless your topic is long and yours alone.</p>
      <div class="row wrap"><button class="btn p">Save</button><button type="button" class="btn" data-act="newtopic">Make a topic for me</button><button type="button" class="btn" data-act="testphone">Send a test</button></div>
      <details class="xs m"><summary>No buzz after the test?</summary><p class="mt2">Check the topic is spelled the same in both places, and that it was saved here before the test. On an iPhone, open Settings → Notifications → ntfy and allow them. On Android, open the phone's Settings → Apps → ntfy → Battery and choose Unrestricted, or notices arrive late. Notices are held back between the two hours above${ph.quiet_from !== ph.quiet_to ? html` (now ${ph.quiet_from}:00 to ${ph.quiet_to}:00)` : ''}; the test is always sent.</p>
        <p class="mt2">A notice carries the job title, the employer, the fit and how old the posting is, and passes through ntfy's server on its way to your phone.</p>
        <label class="field mt3" style="max-width:300px">Server <span class="h">Leave as it is unless you run your own.</span><input type="url" name="server" value="${ph.server}"></label></details></form>`;
  const mail = html`<form data-act="savemail" data-busy="Checking…" class="card col g4" data-set="mail"><div class="row"><h3 class="grow">Your inbox</h3><span class="chip ${m.on ? (m.note ? 'crit' : 'good') : ''}">${m.on ? (m.note ? 'Problem' : 'Connected') : 'Off'}</span></div>
      <p class="s m">So replies are noticed the moment they arrive. Job Hunt opens the inbox read-only and reads only mail from employers you applied to, hiring systems, people you wrote to, and job alerts from job sites. Replies it reads are passed to Claude to be understood; job alerts are not. It writes a reply only when you ask for one. Anything more is a switch below, and each starts off.</p>
      ${m.note ? html`<p class="s c-crit">${m.note}</p>` : ''}
      ${m.google ? html`<p class="s">${gg?.signed_in && gg.mail ? html`Read through your Google sign-in${m.user ? html`, as <b>${m.user}</b>` : ''}. Nothing to type here.` : m.note ? '' : html`Read through your Google sign-in, which has ended. Press <b>Sign in with Google</b> in the row above and it carries on.`}</p>`
        : !m.on && gg?.has_client ? html`<p class="s"><b>Gmail:</b> nothing to type here. Press <b>${gg.signed_in ? 'Sign in again' : 'Sign in with Google'}</b> in the row above${gg.signed_in ? ', tick the box for mail,' : ''} and this switches on by itself.</p>` : ''}
      <label class="row s w5"><input type="checkbox" name="on" ${m.on ? 'checked' : ''}> Watch my inbox for replies</label>
      <div class="grid2"><label class="field">Check every <span class="h">Minutes, 5 to 240.</span><input type="number" name="every" value="${m.every || 10}" min="5" max="240"></label></div>
      <p class="xs m">A "we received your application" message marks that role as applied by itself, and adds the role if Job Hunt never found it. With Gmail, archived messages are read too.</p>
      <details ${!m.google && (m.on || d.mail_has_pass || !gg?.has_client) ? 'open' : ''}><summary class="s"><b>${m.google || gg?.has_client ? 'Another mail service, or an app password instead' : 'Address and app password'}</b></summary>
        <div class="grid2 mt3"><label class="field">Address<input type="email" name="user" value="${m.google ? '' : m.user}" autocomplete="off"></label><label class="field">App password <span class="h">Not your normal password.</span><input type="password" name="pass" placeholder="${d.mail_has_pass ? 'Saved. Paste to replace.' : '16 letters'}" autocomplete="off"></label>
          <label class="field">Mail server<input type="text" name="host" value="${m.google ? '' : m.host}" placeholder="imap.gmail.com:993"></label></div>
        <p class="xs m mt3">An app password is a separate password, 16 letters long, that your mail service makes for one program, so your real password is never typed here. Gmail: Google Account → Security → 2-Step Verification → App passwords. Outlook, iCloud, Yahoo and Fastmail have the same under their security settings. It is kept only in Job Hunt's data file on this computer.${m.google ? ' Saving one here takes over from the Google sign-in.' : ''}</p></details>
      <div class="eb mt1">More, if you want it</div>
      <label class="row top-al s g3"><input type="checkbox" name="drafts" ${m.drafts ? 'checked' : ''}><span><b class="w5">Save replies as drafts in my mail</b><span class="xs m" style="display:block">A "Save as a Gmail draft" button next to Copy puts a reply, follow-up, thank-you or note in your Drafts, in the thread of their message. It waits there for you.</span></span></label>
      <label class="row top-al s g3"><input type="checkbox" name="send" ${m.send ? 'checked' : ''}><span><b class="w5">Let me send mail from Job Hunt</b><span class="xs m" style="display:block">A "Send" button under each message Job Hunt wrote for you. It shows who it goes to and asks once more; one press sends that one message from your address. Nothing is ever sent by itself.</span></span></label>
      <label class="row top-al s g3"><input type="checkbox" name="labels" ${m.labels ? 'checked' : ''}><span><b class="w5">Label the mail Job Hunt reads</b><span class="xs m" style="display:block">Gmail only: messages about your applications get the label JobHunt/Applied, and recruiters' messages JobHunt/Recruiters. Nothing is moved or deleted.</span></span></label>
      <label class="row top-al s g3"><input type="checkbox" name="recruiters" ${m.recruiters ? 'checked' : ''}><span><b class="w5">Find recruiters in my mail</b><span class="xs m" style="display:block">Looks through the senders and subjects of two years of mail, leaving out automatic senders. Only the newest message from each likely recruiter is opened, and only its opening and signature go to Claude. They are added to People with their e-mail, phone and LinkedIn, and their employer's job board is watched when it can be found. Again once a week.</span></span></label>
      ${m.recruiters && m.on ? html`<div class="row xs m g3">${d.recruiter_scan?.at ? html`<span>Last looked ${rel(d.recruiter_scan.at)}: ${d.recruiter_scan.found} found so far.</span>` : html`<span>Not looked yet.</span>`}${d.recruiter_scan?.note ? html`<span class="c-crit">${d.recruiter_scan.note}</span>` : ''}<button type="button" class="link" data-act="scanrecruiters">Look now</button></div>` : ''}
      <div class="row"><button class="btn p">Save and check</button>${m.last_at ? html`<span class="xs m">Last read ${rel(m.last_at)}</span>` : ''}</div></form>`;
  const oa = d.other_ai || {}, ca = d.claude_app || {};
  const cal = d.owncal || {}, pa = d.phoneaccess, k = d.desk || {}, sc = d.schedule || { full: [] }, more = d.more || [];
  const keyed = more.filter(x => x.id !== 'alerts' && x.id !== 'indeed'), setUp = keyed.filter(x => x.has_key);
  const model = (d.models || []).find(x => x.ID === cl.model)?.Name || '';
  const ts = cal.talkset || {}, ss = d.searchset?.set || {};
  const rows = [
    ['claude', 'Sign-in, model and limit', cl.engine === 'demo' ? ['', 'Sample answers'] : cl.engine ? (!cl.ok ? ['warn', 'Resting'] : cl.done ? ['warn', 'Limit reached'] : ['good', 'Connected']) : ['warn', 'Not connected'],
      cl.engine ? `${{ 'claude-code': 'Your Claude subscription', api: 'An API key', demo: 'Sample answers (no Claude)' }[cl.engine] || cl.engine}${model ? ' · ' + model : ''} · ${cl.calls} requests today${cl.daily_calls ? `, limit ${cl.daily_calls}` : ''}${cl.note && !cl.ok ? ' · ' + cl.note : ''}` : 'Claude does the reading and writing', claude],
    ['claudeapp', 'Job Hunt in the Claude app', ca.on ? ['good', 'On'] : ca.other ? ['warn', 'Old one'] : ['', 'Off'],
      ca.on ? 'Ask the Claude app about your roles, or have it change them' : ca.other ? 'The Claude app still uses another Job Hunt, such as Job Hunt Classic' : 'Ask about your roles from the Claude app on this computer', claudeApp(ca)],
    ['otherai', 'Another AI', oa.on ? (oa.ok ? ['good', 'On'] : ['warn', 'Resting']) : ['', 'Off'],
      oa.on ? `${(d.other_services || []).find(x => x.Base === oa.base)?.Name || oa.base} · ${oa.model} · ${oa.use === 'all' ? 'everything it can do' : 'searching only'}${oa.note ? ' · ' + oa.note : ''}` : 'ChatGPT, Grok, Gemini or a model on this computer, for the searching or for more', otherAI(d)],
    ['mail', 'Watching for replies', m.on ? (m.note ? ['crit', 'Not working'] : ['good', 'Connected']) : ['', 'Off'],
      m.on ? (m.note || html`${m.google ? 'Through your Google sign-in' : m.host || 'Mail'} · ${m.last_at ? html`checked ${rel(m.last_at)}` : 'not checked yet'}${m.every ? `, every ${m.every} minutes` : ''}`) : m.google && !(gg?.signed_in && gg.mail) ? 'Sign in with Google again and it carries on' : 'Notices replies the moment they arrive; reads only unless you switch more on', mail],
    ['owncal', 'Your calendar', cal.on ? (cal.note ? ['crit', 'Not working'] : ['good', 'Connected']) : ['', 'Off'],
      `${cal.on ? (cal.note || 'Read only') : 'Not connected'} · interviews ${ts.from ?? 9} to ${ts.to ?? 17}, ${ts.minutes ?? 60} minutes each, ${ts.offer ?? 3} times offered`, ownCalendar(d.owncal)],
    ['google', 'Your inbox and calendar', googleState(gg),
      gg?.signed_in ? (gg.note || html`${gg.mail && gg.cal ? 'Inbox and calendar' : gg.mail ? 'Inbox only' : 'Calendar only'}${gg.cal ? html` · ${gg.pushed} kept in Google Calendar${gg.at ? html` · synced ${rel(gg.at)}` : ''}` : ''}`) : gg?.note || (gg?.has_client ? 'One press: replies noticed, and interviews kept in Google Calendar' : 'Needs a sign-in key made once in Google Cloud Console'), googleCard(gg, m), '', gg?.has_client && !gg.signed_in ? 'Sign in' : ''],
    ['phone', 'Phone notices', ph.on ? ['good', 'On'] : ['', 'Off'],
      ph.on ? `For fit ${ph.min_fit} and up${ph.quiet_from !== ph.quiet_to ? ` · quiet ${ph.quiet_from}:00 to ${ph.quiet_to}:00` : ''}${ph.only === 'urgent' ? ' · interviews and offers only' : ''}` : 'A buzz on your phone when a strong role is posted, through the free ntfy app', phone],
    ['phoneaccess', 'Job Hunt on your phone', pa?.on ? (pa.problem ? ['crit', 'Not working'] : ['good', 'On']) : ['', 'Off'],
      pa?.on ? `${pa.devices?.length || 0} phone${pa.devices?.length === 1 ? '' : 's'} paired` : 'See Today and act on roles from your phone\'s browser', phoneAccess(d.phoneaccess)],
    ['sources', 'Keys for job sources', setUp.length ? [setUp.length === keyed.length ? 'good' : 'warn', `${setUp.length} of ${keyed.length}`] : ['', 'None'],
      keyed.length ? (setUp.length ? `${setUp.map(x => x.name).join(', ')} set up` + (keyed.length > setUp.length ? ` · ${keyed.filter(x => !setUp.includes(x)).map(x => x.name).join(', ')} need${keyed.length - setUp.length === 1 ? 's' : ''} a key` : '') : `${keyed.map(x => x.name).join(', ')}: each needs a key`) : '', moreSources(d)],
    ['vpn', 'VPN for blocked sources', d.vpn?.server ? ['good', 'On'] : ['', 'Off'],
      d.vpn?.server ? `${d.vpn.server} · ${d.vpn.through.length ? vpnSum(d.vpn) : 'no source goes through it yet'}` : 'For job sources that turn away the country you are in, such as Adzuna', vpnCard(d)],
    ['schedule', 'Search times', app.state?.status?.paused ? ['warn', 'Paused'] : ['good', 'On'], `Full searches at ${sc.full.length ? sc.full.map(hhmm).join(', ') : 'no set times'} · quick checks every ${sc.fast_minutes || 20} minutes`, schedule(d)],
    ['tidy', 'Ratings, old roles and budget', !ss.ratings_off || ss.min_rating || ss.clear_days || ss.budget ? ['good', 'On'] : ['', 'Off'], tidySum(d), tidyCard(d)],
  ];
  if (ext) rows.push(['panel', 'Getting it and pairing', ext.paired_at ? ['good', 'Connected'] : ['', 'Off'], ext.paired_at ? html`Connected ${rel(ext.paired_at)}${d.ext_pending ? ' · another is asking to connect' : ''}` : d.ext_pending ? 'A side panel is asking to connect' : 'Fills application forms in Chrome or Edge; you press Submit', panel(d)]);
  return Object.fromEntries(rows.map(r => [r[0], r]));
}

const NOT_SET = ['Off', 'None', 'Not connected', 'Not set up'];
// A card of rows. Each row is [key, name, [tone, word], summary, form] and opens
// in place; a sixth element makes it a link to its own page instead, and a
// seventh names its button when there is nothing to change (Show).
function folds(title, note, rows, open, route) {
  rows = rows.filter(Boolean);
  if (!rows.length) return '';
  return html`<div class="card p0"><div class="foldtitle"><h4>${title}</h4>${note ? html`<p class="xs m">${note}</p>` : ''}</div>${rows.map(row => {
      // A yes-or-no or pick-one choice is changed where it stands: no form, no Save.
      if (row.plain) return html`<div class="fold setrow" data-set="${row.set}"><b class="foldname">${row.name}</b><span class="grow s m foldsum">${row.sum}</span>${row.control}</div>`;
      const [key, name, [tone, word], sum, body, to, verb] = row;
      const on = !to && open === key, unset = NOT_SET.includes(word);
      return html`<div class="fold ${on ? 'open' : ''}">
        <a class="foldhead" href="${to || with_(route, { open: on ? '' : key, hl: '' })}"><b class="foldname">${name}</b><span class="chip ${tone}">${word}</span><span class="grow s m foldsum">${sum}</span><span class="btn sm ${unset && !on ? 'p' : ''}">${to ? 'Open' : on ? 'Close' : unset ? 'Set up' : verb || 'Change'}</span></a>
        ${on ? html`<div class="foldbody">${body}</div>` : ''}</div>`; })}</div>`;
}
// The row a found setting lives in, opened when the page is reached through the find box.
function openOf(route) {
  if (route.q.open) return route.q.open;
  const hit = route.q.hl && SETTINGS.find(x => x.id === route.q.hl);
  if (!hit) return '';
  if (hit.set === 'profile') return GROUP_OF[hit.field] || '';
  return { talkset: 'owncal', bookmark: 'panel', cloud: 'copies', copypass: 'copies', forget: 'data' }[hit.set] || hit.set;
}
// The You page: one page, no menu.
function youPage(d, route) {
  const open = openOf(route), P = profileRows(d, route), country = d.profile.country;
  return html`<div class="col g5">
    ${folds('Your details', 'Used in every CV, letter and form. Claude never invents beyond it.', [P.me], open, route)}
    ${folds('What you are looking for', 'Every title is searched in every place.', [P.look, P.where], open, route)}
    ${folds('What you want from a job', 'Claude weighs every role by these when it reads it. Hard limits set a role aside without reading it.', [P.wants, P.matters, P.limits], open, route)}
    ${aboutSide(d, route, html`<div class="card row g4"><div class="grow"><h4>Arriving${country ? ` in ${country}` : ''}</h4><p class="xs m mt1">Your CV in local form, your experience in their terms, and ready answers to the questions newcomers get.</p></div><a class="btn sm" href="#/you/arriving">Open</a></div>`)}</div>`;
}
function group(tab, d, route) {
  const open = openOf(route);
  if (tab === 'search') {
    const C = connRows(d);
    return html`<div class="col g5">${folds('Keys and access', html`The list of every source, and how each is doing, is under <a href="#/radar?tab=sources">Roles → Sources</a>. Here are only the keys some of them need. What it looks for (titles, places, limits) is under <a href="#/you">You</a>.`, [C.sources, C.vpn], open, route)}
      ${folds('When it searches', '', [C.schedule, C.tidy], open, route)}</div>`;
  }
  if (tab === 'itself') {
    const P = profileRows(d, route);
    return folds('What it does by itself', 'Job Hunt never submits an application or sends a message. That is always you.', [P.auto, P.letters], open, route);
  }
  if (tab === 'connections') {
    const C = connRows(d);
    // A side panel asking to connect needs the Approve button in sight.
    const open = openOf(route) || (d.ext_pending ? 'panel' : '');
    return html`<div class="col g5">${folds('Claude', 'Does the reading and writing. Another AI can take the cheaper reading.', [C.claude, C.claudeapp, C.otherai], open, route)}
      ${folds('Google', 'One sign-in for your Gmail inbox and your Google Calendar. No password is kept.', [C.google], open, route)}
      ${folds('Your inbox', 'Read-only unless you switch more on. Nothing is sent until you press Send.', [C.mail], open, route)}
      ${folds('Calendar', 'Read through its private address, which is never shown back here or given to Claude. Putting interviews into Google Calendar is part of the Google sign-in above.', [C.owncal], open, route)}
      ${folds('Your phone', 'Two separate parts: notices through the free ntfy app, and Job Hunt in your phone\'s browser, which can only look and do a few things to roles.', [C.phone, C.phoneaccess], open, route)}
      ${folds('Browser side panel', 'Fills application forms in your browser. You press Submit; it never does.', [C.panel], open, route)}</div>`;
  }
  if (tab === 'computer') {
    const R = computerRows(d, route);
    return html`<div class="col g5">${folds('Running here', 'Each choice is saved as you change it.', [...deskRows(d), R.auto, R.version, R.data, R.stop], open, route)}
      ${folds('Look', 'Remembered on this computer.', [R.light, R.theme], open, route)}
      ${folds('Your files', 'Kept on this computer, unless you choose a cloud folder.', [R.files, R.copies, R.old], open, route)}
      ${folds('Help', '', [R.history, R.debug], open, route)}</div>`;
  }
  if (tab === 'debug') return html`<p class="s"><a href="#/settings/computer">← This computer</a></p>${debugging(d)}`;
  return '';
}

// Another AI in Claude's place, for the searching or for everything. The key
// is never sent back to this page: it only knows whether one is there.
function otherAI(d) {
  const o = d.other_ai || {}, sv = d.other_services || [];
  const known = sv.find(x => x.Base === o.base);
  return html`<form data-act="saveother" data-busy="Trying it…" class="card col g4" data-set="otherai"><div class="row"><h3 class="grow">Another AI</h3><span class="chip ${o.on ? (o.ok ? 'good' : 'warn') : ''}">${o.on ? (o.ok ? 'On' : 'Resting') : 'Off'}</span></div>
    <p class="s m">Another AI service can do part of Claude's work: ChatGPT, Grok, Gemini, Groq, OpenRouter, or a model on this computer through Ollama or LM Studio. Any service that works the OpenAI way will do. Claude stays connected: it looks things up on the web, runs the assistant, and takes over whenever the other AI fails.</p>
    ${o.note ? html`<p class="s c-warn">${o.note}</p>` : ''}
    <label class="row s w5"><input type="checkbox" name="on" ${o.on ? 'checked' : ''}> Use another AI</label>
    <label class="field" style="max-width:420px">Use it for<select name="use"><option value="search" ${o.use === 'all' ? '' : 'selected'}>Searching: reading and scoring postings</option><option value="all" ${o.use === 'all' ? 'selected' : ''}>Everything it can do: searching and writing</option></select></label>
    <div class="grid2"><label class="field">Address <span class="h">Pick one or paste the service's own.</span><input type="url" name="base" value="${o.base || ''}" list="otherbases" placeholder="https://api.openai.com/v1" autocomplete="off" spellcheck="false"><datalist id="otherbases">${sv.map(x => html`<option value="${x.Base}">${x.Name}</option>`)}</datalist></label>
      <label class="field">Model <span class="h">Its name as the service writes it.</span><input type="text" name="model" value="${o.model || ''}" placeholder="${known?.Model || 'gpt-5-mini'}" autocomplete="off" spellcheck="false"></label></div>
    <label class="field" style="max-width:340px">Key <span class="h">Not needed for a model on this computer.</span><input type="password" name="key" placeholder="${o.has_key ? 'Saved. Paste to replace.' : ''}" autocomplete="off"></label>
    <p class="xs m">It is sent your CV, your profile and the postings it reads (and, for everything, what it writes for you; never your mail), and only to the address above. The key is kept only in Job Hunt's data file on this computer. A new address, model or key is tried before it is saved, and kept only if the service answers.</p>
    <div class="row wrap"><button class="btn p">Save</button>${o.base && o.model ? html`<button type="button" class="btn" data-act="testother" data-busy="Asking…" title="Asks the saved service one small question, without Claude.">Test it</button>` : ''}${o.has_key ? html`<button type="button" class="btn ghost" data-act="delother" data-confirm="Remove the key for the other AI? Claude does all the work again.">Remove the key</button>` : ''}</div></form>`;
}

// The searches that take a key, and job-alert e-mails. A saved key is never
// sent back to this page: it only knows whether one is there.
const SRC_STATE = { working: ['good', 'Working'], problem: ['crit', 'Problem'], off: ['', 'Off'], none: ['', 'Not set up'], waiting: ['blue', 'Not tried yet'] };
let vpnTests = {};
// "7 sources: 4 working, 2 with a problem, 1 not run yet"
function vpnSum(v) {
  const n = { working: 0, problem: 0, other: 0 };
  for (const id of v.through) { const st = (v.states || {})[id]?.state; n[st === 'working' ? 'working' : st === 'problem' ? 'problem' : 'other']++; }
  return `${v.through.length} source${v.through.length === 1 ? '' : 's'}: ` + [n.working && `${n.working} working`, n.problem && `${n.problem} with a problem`, n.other && `${n.other} not run yet or off`].filter(Boolean).join(', ');
}
const VPN_STATE = { working: ['good', 'Working'], problem: ['warn', 'Problem'], off: ['', 'Off'], none: ['', 'Not set up'], waiting: ['blue', 'Not run yet'] };

// A VPN for the sources that turn away the person's country: one WireGuard
// file, and a switch for each source. The file's key never comes back here.
function vpnCard(d) {
  const v = d.vpn || { through: [], choices: [] };
  return html`<div class="card col g4" data-set="vpn">
    <p class="s m">Some job sources turn away the country you are in. Job Hunt can send just those through a VPN server in a country they serve. Only the sources switched on below go through it: Claude, your inbox, everything else in Job Hunt and the rest of your computer stay on your own connection, and the VPN app doesn't need to be open. Once a file is here, a source that turns your country away is switched on by itself.</p>
    <div class="row wrap g4"><b class="s grow">${v.server ? html`Server: ${v.server}` : 'No VPN file yet'}</b>
      <label class="btn sm ${v.server ? '' : 'p'}" title="A WireGuard configuration file from your VPN account">${v.server ? 'Choose another file' : 'Choose a WireGuard file'}<input type="file" accept=".conf,text/plain" hidden data-on="change" data-act="vpnfile"></label>
      ${v.server ? html`<button type="button" class="btn sm" data-act="vpncheck" data-busy="Connecting…">Check</button><button type="button" class="btn sm ghost" data-act="vpnoff" data-confirm="Remove the VPN file? Every source goes over your own connection again.">Remove</button>` : ''}</div>
    <p class="xs m">For Proton VPN: sign in at <a href="https://account.protonvpn.com/downloads" target="_blank" rel="noopener noreferrer">account.protonvpn.com, Downloads</a>. Under WireGuard configuration give it a name, choose Windows, pick a server in the country you search in, press Create, then Download, and choose that file here. The free plan gives these files too, but may not let you choose the country. Any other VPN's WireGuard file works the same way. The file's private key stays in Job Hunt's data file on this computer.</p>
    <div class="row g4"><b class="s grow">Through the VPN</b>${v.server && v.through.length ? html`<button type="button" class="btn sm" data-act="vpntest" data-busy="Trying each source, up to a minute…" title="One small search for your first title on each ticked source, through the VPN, all at once">Test each</button>` : ''}</div>
    <table class="tbl"><thead><tr><th style="width:36px"></th><th>Source</th><th style="width:120px">In the searches</th><th style="width:170px">Last looked</th></tr></thead><tbody>
      ${v.choices.map(c => {
        const st = (v.states || {})[c.id] || {}, [tone, word] = VPN_STATE[st.state] || ['', 'Not run yet'], t = vpnTests[c.id];
        const skipped = t && !t.ok && /^(Not tried|No key)/.test(t.note);
        return html`<tr><td><input type="checkbox" aria-label="Send ${c.name} through the VPN" data-on="change" data-act="vpnthrough" data-id="${c.id}" ${v.through.includes(c.id) ? 'checked' : ''}></td>
          <td><b class="s">${c.name}</b>
            ${st.state === 'problem' && st.note ? html`<div class="xs c-crit">${st.note}</div>` : ''}
            ${t ? html`<div class="xs mt1">Test just now: ${t.ok ? html`<b class="c-good">working</b>, ${t.note || `${t.found} found`}` : skipped ? html`<span class="m">skipped. ${t.note}</span>` : html`<b class="c-crit">not working</b>. ${t.note}`}</div>` : ''}</td>
          <td><span class="chip ${tone}">${word}</span></td>
          <td class="s m">${st.at ? html`${ago(st.at)} · <b style="color:var(--ink)">${st.seen}</b> found, ${st.new} new` : '–'}</td></tr>`;
      })}</tbody></table>
    <p class="xs m">LinkedIn answers some VPN servers more slowly or asks them to slow down sooner; switch it on only if LinkedIn doesn't work from where you are.</p></div>`;
}

function moreSources(d) {
  const saved = s => s.has_key ? 'Saved. Paste to replace.' : '';
  const row = s => {
    const alerts = s.id === 'alerts', indeed = s.id === 'indeed', [tone, word] = alerts && s.state === 'waiting' ? ['blue', 'Watching'] : SRC_STATE[s.state] || SRC_STATE.none;
    return html`<form data-act="savesource" data-id="${s.id}" class="col g3" style="border-top:1px solid var(--line2);padding-top:12px">
      <div class="row"><b class="grow">${s.name}</b>${s.vpn ? html`<span class="chip blue" title="Its requests go through your VPN">Through ${s.vpn}</span>` : ''}<span class="chip ${tone}">${word}</span></div>
      <p class="s m">${s.about}</p>
      ${s.note ? html`<p class="s" style="color:var(--${s.state === 'problem' ? 'crit' : 'muted'})">${s.note}</p>` : ''}
      ${indeed ? html`<label class="row s w5"><input type="checkbox" name="on" ${s.on ? 'checked' : ''} ${s.state === 'none' && !s.on ? 'disabled' : ''}> Search Indeed through my Claude account</label>
        <p class="xs m">Needs Indeed connected in claude.ai: Settings, Connectors, Indeed. Only your titles and city are sent with each search. ${s.used} used today.</p>`
      : alerts ? html`<label class="row s w5"><input type="checkbox" name="on" ${s.on ? 'checked' : ''}> Take the postings out of job alerts in my inbox</label>` : html`
        <p class="xs m">${s.get} <a href="${s.link}" target="_blank" rel="noopener noreferrer">Open the page that gives the key</a></p>
        ${s.id === 'adzuna' ? html`<div class="grid3"><label class="field">Application ID<input type="text" name="app_id" placeholder="${saved(s)}" autocomplete="off"></label><label class="field">Application Key<input type="password" name="key" placeholder="${saved(s)}" autocomplete="off"></label>
            <label class="field">Plan<select name="from"><option value="test" ${s.from !== 'paid' ? 'selected' : ''}>Test key</option><option value="paid" ${s.from === 'paid' ? 'selected' : ''}>Paid licence</option></select></label></div>`
          : s.id === 'apify' ? html`<div class="grid2"><label class="field">API token<input type="password" name="key" placeholder="${saved(s)}" autocomplete="off"></label><label class="field">Scraper <span class="h">Leave empty for the usual one</span><input type="text" name="app_id" placeholder="${s.actor || 'curious_coder/linkedin-jobs-scraper'}" autocomplete="off"></label></div>`
          : s.id === 'apifyindeed' ? html`<div class="grid2"><label class="field">API token <span class="h">Leave empty to use the one saved for LinkedIn through Apify</span><input type="password" name="key" placeholder="${saved(s)}" autocomplete="off"></label><label class="field">Scraper <span class="h">Leave empty for the usual one</span><input type="text" name="app_id" placeholder="${s.actor || 'curious_coder/indeed-scraper'}" autocomplete="off"></label></div>`
          : s.id === 'careerfeed' ? html`<label class="field mid">API token <span class="h">Leave empty to use the one saved for LinkedIn through Apify</span><input type="password" name="key" placeholder="${saved(s)}" autocomplete="off"></label>`
          : s.id === 'jsearch' ? html`<div class="grid2"><label class="field">Key<input type="password" name="key" placeholder="${saved(s)}" autocomplete="off"></label><label class="field">Key from<select name="from"><option value="rapidapi" ${s.from === 'rapidapi' ? 'selected' : ''}>RapidAPI</option><option value="openwebninja" ${s.from === 'openwebninja' ? 'selected' : ''}>OpenWeb Ninja</option></select></label></div>`
          : html`<label class="field" style="max-width:340px">Key<input type="password" name="key" placeholder="${saved(s)}" autocomplete="off"></label>`}
        <div class="row wrap g5"><label class="row s w5"><input type="checkbox" name="on" ${s.on ? 'checked' : ''}> Search ${s.name}</label>
          <label class="row s g2">At most <input type="number" name="limit" value="${s.limit}" min="1" max="5000" class="shortnum" aria-label="Most requests a day to ${s.name}"> requests a day</label>
          ${s.month ? html`<label class="row s g2">Spend at most $<input type="number" name="month" value="${s.month}" min="1" max="1000" step="1" class="shortnum" aria-label="Most to spend on Apify a month, in US dollars"> a month on Apify</label>` : ''}</div>
        ${s.month && s.has_key ? html`<p class="xs m">${s.spent_said || 'What Apify has charged this month shows here after the next search.'} The limit covers everything searched through Apify. When spending runs ahead of the month, quick checks ask Apify less often; at the limit nothing more is asked until Apify's next month.</p>` : ''}
        <p class="xs m">${s.used} used today. ${s.id === 'careerfeed' ? 'Asked once a day, on a full search' : 'Asked on full searches'}${s.fast ? `, ${s.month ? 'and about once an hour on quick checks' : 'and now and then on quick checks'}` : ''}. Keep the number inside what your plan allows.</p>`}
      <div class="row"><button class="btn sm p" data-busy="${alerts || indeed ? 'Saving…' : 'Trying the key…'}">Save</button>
        ${indeed && s.state !== 'none' ? html`<button type="button" class="btn sm" data-act="testsource" data-id="indeed" data-busy="Asking Indeed through Claude, about a minute…" title="Runs one Indeed search now for your first title, through your Claude account, and says what came back. It counts as one of today's 8.">Test</button>` : ''}
        ${!alerts && !indeed && s.has_key ? html`<button type="button" class="btn sm" data-act="testsource" data-id="${s.id}" data-busy="${s.id === 'apify' ? 'Searching LinkedIn, about a minute…' : s.id === 'apifyindeed' ? 'Searching Indeed, about a minute…' : s.id === 'careerfeed' ? 'Searching career sites, about a minute…' : 'Asking…'}" title="${s.id === 'apify' ? 'Runs one real LinkedIn search for 10 postings through your scraper (about a cent) and says what came back.' : s.id === 'apifyindeed' ? 'Runs one real Indeed search for 10 postings through your scraper (a fraction of a cent) and says what came back.' : s.id === 'careerfeed' ? 'Runs one real search for 10 postings (about 12 cents) and says what came back.' : 'Runs one small search now and says what came back.'}">Test</button><button type="button" class="btn sm ghost" data-act="delsource" data-id="${s.id}" data-confirm="Remove the key for ${s.name}? Roles already found there stay.">Remove the key</button>` : ''}
        <span class="grow"></span>${s.at ? html`<span class="xs m">Last answered ${ago(s.at)}: ${s.seen} posting${s.seen === 1 ? '' : 's'}${alerts || s.new ? `, ${s.new} new` : ''}</span>` : ''}</div></form>`;
  };
  return html`<div class="card col g4" data-set="sources"><div><h3>Keys for job sources</h3>
    <p class="s m mt1">Other places Job Hunt can search with your titles and city. Each needs a key that you get yourself; what each plan allows is said under it. A new key is tried with one small search before it is saved. A key is kept only in Job Hunt's data file on this computer and is sent only to the service it is for.</p></div>
    ${(d.more || []).map(row)}</div>`;
}

const hhmm = m => String(Math.floor(m / 60)).padStart(2, '0') + ':' + String(m % 60).padStart(2, '0');
// A switch in a row: one press changes it and saves it.
const flip = (act, key, on, label) => html`<button class="switch ${on ? 'on' : ''}" role="switch" aria-checked="${on ? 'true' : 'false'}" aria-label="${label}" name="${key}" data-act="${act}" data-key="${key}" data-to="${on ? '' : '1'}"></button>`;
const pick = (key, cur, opts, label) => html`<select class="mini" name="${key}" aria-label="${label}" data-on="change" data-act="deskset" data-key="${key}" style="width:auto;max-width:240px">${opts.map(([v, t]) => html`<option value="${v}" ${cur === v ? 'selected' : ''}>${t}</option>`)}</select>`;
// How Job Hunt runs on this computer: one choice to a row, each saved as it is changed.
function deskRows(d) {
  const k = d.desk || {}, pw = d.pc?.power, row = (name, sum, control) => ({ plain: true, set: 'desk', name, sum, control });
  return [
    d.startup?.can && row('Start with Windows', 'Job Hunt opens in the background when you sign in, by the clock, so searches are not missed.', flip('deskset', 'startup', !!d.startup.on, 'Start with Windows')),
    row('Windows notifications', html`For a fresh role that fits, and when someone writes to you. A click opens it in Job Hunt.${d.can_notify ? html` <a href="#" data-act="testdesk">Show a test</a>` : ' Shown only on Windows.'}`, flip('deskset', 'notify', !!k.notify, 'Windows notifications')),
    row('Keep this computer awake', 'A sleeping computer finds nothing. The screen can still turn off.', pick('awake', k.awake || 'working', [['working', 'During full searches and writing'], ['always', 'Always, while searching is on'], ['off', 'Never']], 'Keep this computer awake')),
    pw && row('Wake this computer for searches', html`From sleep, not when it is shut down.${k.wake && pw.wake_at ? ` Next wake: ${when(pw.wake_at)}, a minute before the search.` : ''}${k.wake && pw.known && pw.blocked ? html` <span class="c-warn">Windows' power settings don't allow wake timers, so this computer stays asleep.</span>${pw.can_allow ? html` <a href="#" data-act="allowwake">Allow wake timers</a>` : ''}` : ''}${k.wake && pw.modern ? ' This computer uses Modern Standby, where Windows may not wake it for a program: keep it plugged in, and set Keep this computer awake to Always if searches are missed.' : ''}`, flip('deskset', 'wake', !!k.wake, 'Wake this computer for searches')),
    (d.pc?.browsers || []).length && row('Open links in', "Postings, LinkedIn and other sites you open from Job Hunt's window. The side panel works in Chrome and Edge.", pick('browser', k.browser || '', [['', "Windows' own choice"], ...d.pc.browsers.map(b => [b.id, b.name])], 'Open links in')),
    row('Other browsers', html`Job Hunt's pages open only in its own window, so nobody else on this computer can read them. <a href="#" data-act="tobrowser">Use a browser too</a>`, html`<button class="btn sm" data-act="shutout" data-confirm="Shut out every browser you let in?" title="Every browser you let in has to ask again. This window and your phones stay as they are.">Shut them out</button>`),
    row('Morning summary', 'What needs you today, in one notice. Reminders also come the evening before an interview, after one, and two days before a posting closes.', pick('morning', k.morning ?? -1, [[-1, 'Never'], [6, '6:00'], [7, '7:00'], [8, '8:00'], [9, '9:00'], [10, '10:00']], 'Morning summary')),
  ].filter(Boolean);
}
// Employee ratings, roles set aside when nobody acted on them, and budget mode.
function tidySum(d) {
  const ss = d.searchset?.set || {}, b = d.searchset?.budget || {};
  return [ss.ratings_off ? 'ratings not looked up' : `ratings looked up by themselves${d.searchset?.rated ? ` (${d.searchset.rated} so far)` : ''}`, ss.min_rating ? `skips employers rated under ${ss.min_rating.toFixed(1)}★` : '',
    ss.clear_days ? `sets aside roles untouched for ${ss.clear_days} days` : '', ss.budget ? (b.run_at ? `${b.waiting} wait for the night` : 'budget mode on') : ''].filter(Boolean).join(' · ');
}
function tidyCard(d) {
  const ss = d.searchset?.set || {};
  return html`<form data-act="savesearchset" class="card col g4" data-set="tidy"><h3>Ratings, old roles and budget</h3>
    <label class="row s w5"><input type="checkbox" name="ratings" ${ss.ratings_off ? '' : 'checked'}> Look up what employees rate each employer, by itself</label>
    <p class="xs m">For employers of roles worth a look, a few a day, through Claude's web search. The ★ shows beside the employer in Roles. Needs your Claude subscription or an API key.</p>
    <div class="grid3"><label class="field">Skip employers rated under <span class="h">Their roles are set aside with the reason; never ones you saved, applied to or added.</span><select name="min_rating">${[[0, 'Don\'t skip any'], [2.5, '2.5★'], [3, '3.0★'], [3.3, '3.3★'], [3.5, '3.5★'], [3.8, '3.8★'], [4, '4.0★']].map(([v, t]) => html`<option value="${v}" ${(ss.min_rating || 0) === v ? 'selected' : ''}>${t}</option>`)}</select></label>
      <label class="field">Set aside roles nobody acted on <span class="h">Never ones you saved, prepared, applied to or added. Nothing is deleted.</span><select name="clear_days">${[[0, 'Never'], [30, 'After 30 days'], [60, 'After 60 days'], [90, 'After 90 days']].map(([v, t]) => html`<option value="${v}" ${(ss.clear_days || 0) === v ? 'selected' : ''}>${t}</option>`)}</select></label></div>
    <label class="row top-al s g3"><input type="checkbox" name="budget" ${ss.budget ? 'checked' : ''}> <span><b>Budget mode</b><br><span class="m">When a search brings in more than 12 new postings, they wait to be read at night (from 01:00), with Run now and Cancel under Roles, Fresh now. Off reads every posting at once, so you can be among the first ten applicants.</span></span></label>
    <div class="row"><button class="btn p">Save</button></div></form>`;
}

function schedule(d) {
  const sc = d.schedule || { full: [] };
  const hour = (name, v) => html`<select name="${name}" style="width:92px">${Array.from({ length: 24 }, (_, h) => html`<option value="${h}" ${v === h ? 'selected' : ''}>${String(h).padStart(2, '0')}:00</option>`)}</select>`;
  return html`<form data-act="saveschedule" class="card col g4" data-set="schedule"><h3>When Job Hunt searches</h3>
    <label class="field">Full searches at <span class="h">Every source, every title. Times of day, comma-separated; up to six.</span><input type="text" name="full" value="${sc.full.map(hhmm).join(', ')}" placeholder="07:00, 12:30, 17:30"></label>
    <label class="field" style="max-width:420px">Quick check for brand-new postings <span class="h">Only postings a couple of hours old with few applicants. This is what gets you in early.</span><select name="fast_minutes">${[[10, 'Every 10 minutes'], [15, 'Every 15 minutes'], [20, 'Every 20 minutes'], [30, 'Every 30 minutes'], [60, 'Every hour'], [120, 'Every 2 hours'], [0, 'Off']].map(([v, t]) => html`<option value="${v}" ${sc.fast_minutes === v ? 'selected' : ''}>${t}</option>`)}</select></label>
    <div class="row s g3"><span class="w6">Quick checks between</span>${hour('from', sc.from)}<span>and</span>${hour('to', sc.to)}<span class="m">Same time twice means all day.</span></div>
    <div class="row"><button class="btn p">Save</button></div>${suggested(d)}</form>`;
}
// Search times suggested from when the roles found for you were posted.
function suggested(d) {
  const sg = d.suggest, sc = d.schedule || {};
  if (!sg) return '';
  if (!sg.ready) return html`<p class="xs m" style="border-top:1px solid var(--line2);padding-top:10px">Once Job Hunt has seen ${sg.need} postings that say the time they went up (${sg.seen} so far), it suggests search times from them.</p>`;
  const top = Math.max(...sg.hours.map(h => h.n), 1), hh = h => String(h).padStart(2, '0') + ':00';
  const span = sg.from === sg.to ? 'all day' : `between ${hh(sg.from)} and ${hh(sg.to)}`;
  return html`<div class="col g3" style="border-top:1px solid var(--line2);padding-top:10px"><b class="s">Suggested from your own postings</b>
    <div class="row g0" style="align-items:end;height:44px" role="img" aria-label="How many of your postings went up in each hour of the day">${sg.hours.map(h => html`<span title="${hh(h.hour)}: ${h.n} posting${h.n === 1 ? '' : 's'}" style="flex:1;min-width:3px;height:${Math.max(2, Math.round(40 * h.n / top))}px;border-radius:2px;background:var(--${sg.peaks.includes(h.hour) ? 'accent' : 'line'})"></span>`)}</div>
    <div class="row xs m" style="justify-content:space-between"><span>00:00</span><span>06:00</span><span>12:00</span><span>18:00</span><span>23:00</span></div>
    <p class="s ink2">Of the ${sg.seen} roles found for you lately that say when they went up, most went up around ${sg.peaks.map(hh).join(', ')}. Full searches at <b>${sg.full.map(hhmm).join(', ')}</b> and quick checks <b>${span}</b> would find them while few have applied.</p>
    <div class="row">${sg.same ? html`<span class="chip good">Your times follow this</span>` : html`<button type="button" class="btn sm" data-act="usesuggest" data-busy="Saving…">Use these times</button>`}</div></div>`;
}

function claudeApp(ca) {
  return html`<div class="card col g4" data-set="claudeapp"><h3>Job Hunt in the Claude app</h3>
      <p class="s m">Lets the Claude app on this computer look things up in Job Hunt and make changes you ask for there, by the same rules as Ask Claude here. Removing something, closing a role or sending mail waits for your OK in Job Hunt. Job Hunt has to be running.</p>
      ${ca.other ? html`<p class="s">The Claude app is set up with another Job Hunt, such as Job Hunt Classic. Switching gives this one its place. Nothing in the other one changes.</p>` : ''}
      ${ca.can || ca.on ? html`<div class="row g3">${ca.on ? html`<button type="button" class="btn sm" data-act="claudeapp">Take it out of the Claude app</button>` : html`<button type="button" class="btn p" data-act="claudeapp" data-on="1">${ca.other ? 'Switch to this Job Hunt' : 'Add to the Claude app'}</button>`}</div>
      <p class="xs m">Close the Claude app fully and open it again afterwards: it reads this only when it starts.</p>` : html`<p class="s m">The Claude app wasn't found on this computer, or this copy of Job Hunt came without its connector.</p>`}</div>`;
}
function panel(d) {
  const ext = d.ext;
  const addr = (name, a) => html`<span class="row g2"><code class="s" style="background:var(--s2);padding:3px 7px;border-radius:var(--r-s)">${a}</code><button type="button" class="btn sm" data-act="copytext" data-text="${a}" title="Copies the address. Paste it into the address bar of ${name}; a page cannot open it for you.">Copy</button></span>`;
  return html`<div class="grid2" style="align-items:start"><div class="card col g4" data-set="panel"><div class="row"><h3 class="grow">Browser side panel</h3><span class="chip ${ext.paired_at ? 'good' : ''}">${ext.paired_at ? 'Connected' : 'Not connected'}</span></div>
      <p class="s m">Sits beside a posting or an application form in Chrome or Edge: shows your fit, attaches your documents and fills in answers. You read the form and press Submit yourself; the side panel never does.</p>
      ${d.ext_pending ? html`<div class="card" style="border-color:var(--accent);background:var(--accent-soft)"><p class="s"><b>A side panel is asking to connect.</b> It shows the code <b class="t-l" style="letter-spacing:.08em">${d.ext_pending}</b>. Approve only if the Job Hunt side panel in your browser shows the same code.</p><div class="row mt3"><button class="btn p sm" data-act="pair">Approve</button></div></div>` : ''}
      ${ext.paired_at ? html`<div class="row"><span class="xs m grow">Connected ${rel(ext.paired_at)} · code ${ext.code}</span><button class="btn sm" data-act="unpair">Disconnect</button></div>` : ''}</div>
    <div class="card col g4"><h3>${ext.paired_at ? 'Putting it in another browser' : 'Getting it'}</h3>
      <div class="s"><b>1. Have the folder.</b> ${d.ext_dir ? html`It came with Job Hunt and is already on this computer:<div class="row g2 mt2" style="flex-wrap:wrap"><code class="s" style="background:var(--s2);padding:3px 7px;border-radius:var(--r-s);word-break:break-all">${d.ext_dir}</code><button type="button" class="btn sm" data-act="copytext" data-text="${d.ext_dir}">Copy</button><button type="button" class="btn sm" data-act="openfolder" data-what="extension">Open the folder</button></div><div class="xs m mt2">Or <a href="/extension.zip" download>download it as a zip</a> for another computer.</div>` : html`<div class="row mt2"><a class="btn p" href="/extension.zip" download>Download the side panel</a></div><div class="xs m mt2">Unpack the zip somewhere it can stay, such as Documents. The browser reads it from there every time.</div>`}</div>
      <div class="s"><b>2. Open your browser's extensions page.</b><div class="row g5 mt2" style="flex-wrap:wrap">${addr('Chrome', 'chrome://extensions')}${addr('Edge', 'edge://extensions')}</div></div>
      <div class="s"><b>3. Switch on "Developer mode"</b>, press <b>Load unpacked</b> and pick the folder from step 1.</div>
      <div class="s"><b>4. Open the side panel</b> by pressing the Job Hunt icon in the browser's toolbar (pin it from the puzzle-piece menu). It shows a code.</div>
      <div class="s"><b>5. Come back to this page</b> and press Approve when the same code appears here.</div>
      <p class="xs m">${d.ext_dir ? 'Loaded from this folder, the side panel keeps itself up to date: after Job Hunt updates, it reloads itself and shows NEW on its icon.' : 'After a Job Hunt update, download the zip again, unpack it over the old folder and press the round-arrow Reload on the extensions page.'}</p></div>
    ${noPanel(d)}</div>`;
}

// "Send to Job Hunt" as a bookmark: on a posting's page it opens Job Hunt with
// the role filled in. Nothing is added until the person presses Add there.
const bookmarklet = port => `javascript:(()=>{const d=document,g=s=>d.querySelector(s)||{},m=n=>g('meta[property="'+n+'"]').content||'';let j={};d.querySelectorAll('script[type="application/ld+json"]').forEach(x=>{try{[].concat(JSON.parse(x.textContent)).forEach(y=>[].concat(y&&y['@graph']||y).forEach(z=>{if(z&&z['@type']==='JobPosting')j=z}))}catch(e){}});const q=new URLSearchParams({add:'link',url:location.href.split('#')[0],title:String(j.title||g('h1').innerText||m('og:title')||d.title||'').trim().slice(0,200),company:String((j.hiringOrganization||{}).name||m('og:site_name')||'').trim().slice(0,120),text:String(getSelection()).trim().slice(0,12000)});open('http://127.0.0.1:${port}/#/roles?'+q,'_blank')})()`;
function noPanel(d) {
  const code = bookmarklet(location.port || '47700');
  return html`<div class="card col g4" data-set="bookmark"><h3>No side panel in this browser?</h3>
    <p class="s m">For Firefox, Safari or a browser at work: a bookmark that sends the posting you are looking at to Job Hunt. Job Hunt opens with the role filled in; you press Add.</p>
    <div class="row wrap g3"><a class="btn p" href="${code}" data-act="bookmarkhelp" title="Drag this to your browser's bookmarks bar">Send to Job Hunt</a><span class="xs m grow">Drag the button to your browser's bookmarks bar.</span><button type="button" class="btn sm" data-act="copytext" data-text="${code}" title="For a browser you can't drag to: make a new bookmark and paste this as its address.">Copy its address</button></div>
    <p class="xs m">If the site needs you to sign in to see the posting, select the posting's text before you press it. It works while Job Hunt is running on this computer.</p>
    ${d.pc?.clip ? html`<div class="hr"></div><label class="row s w5"><input type="checkbox" data-on="change" data-act="saveclip" ${d.desk?.clip ? 'checked' : ''}> Notice job links I copy</label>
      <p class="xs m">Copy a link to a posting anywhere on this computer and Job Hunt offers to add it, under the bell and as a notification. Only a single job link is acted on; nothing else you copy is kept or sent anywhere. Off unless you turn it on.</p>` : ''}</div>`;
}

const THEMES = [['light', 'Light', 'Light pages, as Job Hunt has always looked.'], ['dark', 'Dark', 'Dark pages, easier on the eyes at night.'], ['system', 'Match Windows', 'Follows the light or dark setting of this computer, and changes with it.']];
// The three looks beside light or dark. Each is its own switch; they combine.
const LOOKS = [
  ['menu', 'Menu', 'The menu on the left: in the page\'s own colours, or dark as it used to be.', [['light', 'Light', 'The menu takes the page\'s colours, so the work in the middle stands out.'], ['dark', 'Dark', 'The dark menu Job Hunt had before.']]],
  ['rows', 'Lists', 'How much room each row takes. Compact shows more rows without scrolling.', [['roomy', 'Roomy', 'Rows as they have always been.'], ['compact', 'Compact', 'Tighter rows, smaller buttons and a narrower menu.']]],
  ['colour', 'Colour', 'The colour of buttons, links and the entry you are on. Green, amber and red keep their meaning in every colour.', [['blue', 'Blue', 'The blue Job Hunt has always had.'], ['green', 'Green', 'Deep green buttons and links.'], ['plum', 'Plum', 'Plum buttons and links.'], ['slate', 'Slate', 'Quiet slate blue buttons and links.']]],
  ['page', 'Blocks', 'Each block in its own box, or one open page with a thin line between blocks.', [['boxes', 'Boxes', 'Every block in its own rounded box.'], ['open', 'Open page', 'One open page; blocks are separated by a line.']]],
];
function looks() {
  return html`<div class="card row wrap g4" data-set="theme"><div class="grow" style="min-width:200px"><h4 class="cardname">How it looks</h4><p class="xs m mt1">Remembered on this computer.</p></div>
    ${LOOKS.map(([key, name, about, opts]) => html`<div class="row wrap g4" style="flex-basis:100%;border-top:1px solid var(--line2);padding-top:10px"><div class="grow" style="min-width:200px"><b class="s">${name}</b><p class="xs m mt0">${about}</p></div>
      <div class="seg" role="group" aria-label="${name}">${opts.map(([k, v, tip]) => { const on = (app.state.look?.[key] || opts[0][0]) === k; return html`<button type="button" class="${on ? 'on' : ''}" aria-pressed="${on ? 'true' : 'false'}" data-act="look" data-key="${key}" data-to="${k}" title="${tip}">${v}</button>`; })}</div></div>`)}</div>`;
}

// Job Hunt has gone and is on its way back: wait for that, then open a page.
function comeBack(head, to) {
  document.body.innerHTML = html`<div class="setup"><div class="card empty"><span class="spin" style="display:inline-block"></span><h3 class="mt4">${head}</h3><p>A few seconds. This page comes back by itself.</p></div></div>`.s;
  const began = Date.now();
  let gone = false;
  const look = async () => {
    let up = false;
    // Refused is an answer too: with new data there is a new key, and the page then says how to come in.
    try { const r = await fetch('/api/state', { cache: 'no-store' }); up = r.ok || r.status === 403; } catch { up = false; }
    if (!up) gone = true;
    if (up && (gone || Date.now() - began > 6000)) { location.hash = to; location.reload(); return; }
    if (Date.now() - began > 60000) { document.body.innerHTML = '<div class="setup"><div class="card empty"><h3>Job Hunt did not come back</h3><p>Start it again from the Start menu. What it was asked to do is done then.</p></div></div>'; return; }
    setTimeout(look, 700);
  };
  setTimeout(look, 900);
  return false;
}
let asking = ''; // the copy whose password is being typed
let handed = null; // the hand-over just made, said until the page is left
const bytes = n => (n >= 1048576 ? (n / 1048576).toFixed(1) + ' MB' : Math.max(1, Math.round(n / 1024)) + ' KB');
// The saved copies of the data, and putting one back.
function copies(b, route, pick) {
  if (!b) return '';
  const all = b.copies || [], shown = all, st = b.staged;
  return html`<div class="card col g4" style="padding-bottom:14px" data-set="copies"><div class="row"><div class="grow"><h4 class="cardname">Saved copies</h4><p class="xs m mt1">A copy of all your data is saved every day and the newest ${b.keep} are kept. Keys and passwords are left out, so a copy opens nobody's mail or accounts.</p></div>
      <button class="btn sm" data-act="backup" title="Saves a copy of all your data now, as today's copy.">Save a copy now</button></div>
    ${st ? html`<div class="s inset warn"><b>The copy from ${st.at ? exact(st.at) : 'earlier'} is ready to be put back.</b> It takes the place of your data the next time Job Hunt starts. What you have now is saved first, as a copy of its own.
        <div class="row wrap mt3 g3">${b.can_restart ? html`<button class="btn sm p" data-act="restart" data-confirm="Restart Job Hunt now? It stops for a few seconds, puts the copy back and comes back by itself.">Restart Job Hunt now</button>` : html`<span class="xs"><b>Stop Job Hunt</b> with the button above, then start it again from the Start menu.</span>`}<button class="btn sm" data-act="cancelrestore" title="Forgets the copy that was waiting. Your data stays as it is.">Don't put it back</button></div></div>` : ''}
    ${all.length ? html`<table class="tbl" style="margin:0 -6px;width:calc(100% + 12px)"><thead><tr><th>Saved</th><th>What</th><th>Size</th><th></th></tr></thead><tbody>
      ${shown.map(c => html`<tr><td class="s nw" title="${exact(c.at)}"><b>${new Date(c.at * 1000).toLocaleDateString('en-GB', { weekday: 'short', day: 'numeric', month: 'short', year: 'numeric' })}</b> <span class="m">${new Date(c.at * 1000).toLocaleTimeString('en-GB', { hour: '2-digit', minute: '2-digit' })}</span></td><td class="s m" title="${c.name}">${c.what || (c.before ? 'Before a restore' : 'Daily copy')}${c.locked ? html` <span class="chip" title="${c.needs ? 'It was saved with a password this computer doesn\'t know.' : 'Only somebody with the password can open it.'}">Password</span>` : ''}</td><td class="s m nw">${bytes(c.size)}</td>
        <td class="ta-r">${st && st.name === c.name ? html`<span class="chip warn">Waiting</span>` : asking === c.name ? html`<form class="row g2 passrow" data-act="restore" data-busy="Opening…"><input type="hidden" name="name" value="${c.name}"><input type="password" name="password" placeholder="Its password" aria-label="The password of this copy" autocomplete="off" required><button class="btn sm p">Open it</button></form>` : html`<button class="btn sm" data-act="${c.needs ? 'askpass' : 'restore'}" data-name="${c.name}" data-busy="Checking…" data-confirm="Put back the copy from ${exact(c.at)}?\n\nEverything added or changed since then is replaced. What you have now is saved first, as a copy of its own, so you can come back to it.\n\nNothing changes until Job Hunt next starts." title="Checks this copy and gets it ready. It takes the place of your data when Job Hunt next starts; what you have now is saved first.">Restore this copy</button>`}</td></tr>`)}</tbody></table>
`
      : html`<p class="s m">No copies yet. The first is saved within a day, or press Save a copy now.</p>`}
    <div class="hr"></div>
    <div class="col g2" data-set="cloud"><h4>On another computer, or safe if this one breaks</h4>
      <p class="xs m">Keep the copies inside a cloud drive's folder and the drive's own program carries them off this computer. On the other computer, install Job Hunt and keep its copies in the same folder: when it starts, it offers to carry on where you left off.${b.password ? '' : ' A spreadsheet of your applications is kept there too, up to date.'} Use Job Hunt on one computer at a time: nothing is merged.</p>
      ${b.other ? html`<div style="background:var(--accent-soft);padding:10px 12px;border-radius:var(--r-m)">${carryOn(b.other)}</div>` : ''}
      ${handed ? html`<div class="s inset good"><b>Handed over at ${when(handed.at)}.</b> A fresh copy is in ${handed.dir}. Stop Job Hunt here, then open it on the other computer and choose Continue. Give the drive a minute to carry the copy across.
        <div class="row mt3"><button class="btn sm" data-act="quit" data-confirm="Stop Job Hunt on this computer?">Stop Job Hunt here</button></div></div>`
        : b.custom ? html`<div class="row wrap g3"><button class="btn sm" data-act="handover" data-busy="Saving…" title="Saves a fresh copy in the copies folder now, for the other computer to carry on from.">Hand over to the other computer</button><span class="xs m grow">This computer is ${b.computer}.</span></div>` : ''}
      ${(b.cloud || []).length ? html`<div class="row wrap">${b.cloud.map(c => c.used ? html`<span class="chip good" title="${c.dir}">Copies are kept in ${c.name}</span>` : html`<button class="btn sm" data-act="cloudcopies" data-dir="${c.dir}" title="Makes the folder ${c.dir} and keeps the copies there, refreshed every three hours.">Keep copies in ${c.name}</button>`)}</div>`
        : html`<p class="xs m">No Google Drive, OneDrive or Dropbox folder was found on this computer. Install Google Drive for desktop (or OneDrive) and come back, or paste any folder below.</p>`}</div>
    <div class="hr"></div>
    <form data-act="copypass" class="col g3" data-busy="Working on the copies…" data-set="copypass"><div class="row g3"><h4>A password on the copies</h4><span class="chip ${b.password_again ? 'crit' : b.password ? 'good' : ''}">${b.password_again ? 'Type it again' : b.password ? 'On' : 'Off'}</span></div>
      ${b.password_again ? html`<p class="s"><b>No copy is saved until you type the password again.</b> This computer doesn't have it: the data came from another computer or another Windows account.</p>` : ''}
      <p class="xs m">${b.password ? 'Every copy needs it to be opened anywhere else. This computer remembers it for itself.' : 'Anyone who can open the folder can read a copy: your CVs, the roles, your messages. With a password they can\'t, and neither can the cloud drive\'s company.'} <b>Nobody can get it back for you.</b> Write it down somewhere safe: without it the copies are lost.${b.custom && !b.password ? ' The spreadsheet of your applications can\'t have a password, so it is taken out of the folder.' : ''}</p>
      <div class="grid2"><label class="field">${b.password ? 'New password' : 'Password'} <span class="h">At least 8 letters. A few plain words are best.</span><input type="password" name="password" autocomplete="off"></label><label class="field">Once more <span class="h">So a slip doesn't lock you out.</span><input type="password" name="again" autocomplete="off"></label></div>
      <div class="row wrap g3"><button class="btn sm p">${b.password_again ? 'Use this password' : b.password ? 'Change the password' : 'Put a password on'}</button>${b.password ? html`<button type="button" class="btn sm" data-act="copypassoff" data-busy="Working on the copies…" data-confirm="Take the password off? The copies on this computer are saved again without it, and anyone who can open the folder can read them.">Take it off</button>` : ''}</div></form>
    <div class="hr"></div>
    <form data-act="savebackups" class="col g3"><div class="grid2" style="grid-template-columns:minmax(0,1fr) 150px"><label class="field">Where copies are kept <span class="h">The whole path of a folder that is already there, such as one on another drive. Leave empty for the data folder.</span><input type="text" name="dir" value="${b.custom ? b.dir : ''}" placeholder="${b.default_dir}" autocomplete="off" spellcheck="false"></label>
      <label class="field">Keep the newest<select name="keep">${[7, 14, 30].map(n => html`<option value="${n}" ${b.keep === n ? 'selected' : ''}>${n} copies</option>`)}</select></label></div>
      <div class="row wrap"><button class="btn sm p">Save</button>${pick ? html`<button type="button" class="btn sm" data-act="pickfolder" data-for="dir" data-title="Where should Job Hunt keep the copies of your data?">Choose a folder…</button>` : ''}<button type="button" class="btn sm" data-act="openfolder" data-what="backups" title="Opens the folder the copies are in.">Open the folder</button><span class="xs m grow" style="word-break:break-all">Now in ${b.dir}</span></div></form></div>`;
}

// Every tailored CV and letter, also kept as files in a folder of the person's choosing.
function filesCard(fl) {
  if (!fl) return '';
  const shown = fl.folders.slice(0, listSize('files'));
  return html`<div class="card col g4" data-set="files"><div class="row"><div class="grow"><h4 class="cardname">Your CVs and letters as files</h4><p class="xs m mt1">Each CV and letter Job Hunt writes is also saved as Word and PDF, in a folder of its own for each role.</p></div>${fl.dir ? html`<button class="btn sm" data-act="showfiles" data-folder="">Show files</button>` : ''}</div>
    <form data-act="savefiles" class="col g3">
      <label class="row s w5"><input type="checkbox" name="on" ${fl.off ? '' : 'checked'}> Keep every CV and letter in a folder</label>
      <label class="field">Folder <span class="h">The whole path. Leave empty for ${fl.default || 'Documents'}.</span><input type="text" name="dir" value="${fl.custom ? fl.dir : ''}" placeholder="${fl.default}" autocomplete="off" spellcheck="false"></label>
      <div class="row wrap"><button class="btn sm p">Save</button>${fl.pick ? html`<button type="button" class="btn sm" data-act="pickfolder" data-for="dir" data-title="Where should Job Hunt keep your CVs and letters?">Choose a folder…</button>` : ''}</div></form>
    ${fl.folders.length ? html`<div class="eb">Tailored files</div><div class="col g3">${shown.map(f => html`<div class="row g3"><div class="grow" style="min-width:0"><div class="s">${f.name}</div><div class="xs m">${rel(f.at)} · ${f.files.map(x => x.name).join(' · ')}</div></div><button class="btn sm ghost" data-act="showfiles" data-folder="${f.name}">Show</button></div>`)}</div>${endless('files', shown.length, fl.folders.length, true)}`
      : html`<p class="xs m">${fl.off ? 'Off.' : 'No files yet. They appear as roles are prepared.'}</p>`}</div>`;
}

// This computer's rows, by key: updates, the data folder, the look, files,
// saved copies, Job Hunt Classic, what changed and the debugging page.
function computerRows(d, route) {
  const st = app.state, lk = st.look || {}, b = d.backups, fl = d.files, o = d.old?.old;
  const word = (key, i) => { const L = LOOKS[i]; return (L[3].find(x => x[0] === (lk[key] || L[3][0][0])) || L[3][0])[1]; };
  const theme = (THEMES.find(x => x[0] === (st.theme || 'light')) || THEMES[0])[1];
  const notes = h => changeItems(h.text).map(l => html`<li>${l.replace(/\*\*/g, '')}</li>`);
  const mine = d.history?.find(h => h.version === d.version);
  const version = html`<div class="col g4" data-set="version">
      ${d.update ? html`<div class="s" style="background:var(--accent-soft);padding:9px 11px;border-radius:var(--r-m)"><div class="row"><b class="grow">Version ${d.update.version} is ready.</b>${st.can_install ? html`<button class="btn sm p" data-update title="Downloads it, checks it is the file that was published, installs it and starts Job Hunt again. About a minute. Your data stays.">Install now</button>` : html`<a class="btn sm p" href="${d.update.url}">Download the installer</a>`}</div>
        ${st.can_install ? '' : html`<p class="xs m mt1">This copy wasn't put here by the installer, so it can't replace itself. Run the installer; your data stays.</p>`}
        ${d.update.notes ? html`<details class="mt2"><summary class="xs">What changes</summary><div class="news xs mt1"><ul class="g2" style="margin:0 0 0 18px;display:grid">${changeItems(d.update.notes).slice(0, 10).map(l => html`<li>${l.replace(/\*\*/g, '')}</li>`)}</ul></div></details>` : ''}</div>`
        : html`<p class="s m">Job Hunt ${d.version} is the newest version${st.update_checked ? html` · looked ${rel(st.update_checked)}` : ''}.</p>`}
      <div class="row"><button class="btn sm" data-act="checkupdate" data-busy="Looking…" title="Asks now whether a newer version has been published.">Check for a newer version</button></div>
      ${mine ? html`<details open><summary class="s">What changed in ${d.version}, the one you have</summary><div class="news mt2"><ul>${notes(mine)}</ul></div></details>` : ''}
      ${d.history?.length > 1 ? html`<a class="s" href="${with_(route, { open: 'history', hl: '' })}">What changed in earlier versions</a>` : ''}</div>`;
  const data = html`<div class="col g4" data-set="data"><p class="s m">Everything Job Hunt knows is kept in one folder on this computer. Claude, job sites and the services you connect are sent only what their part needs: <a href="https://github.com/hisXLNC/job-hunt-agent/blob/redesign/PRIVACY.md" target="_blank" rel="noopener noreferrer">what is sent where</a>.</p><code class="s" style="background:var(--s2);padding:6px 9px;border-radius:var(--r-s);word-break:break-all">${d.dir}</code>
      <div class="row"><button class="btn sm" data-act="openfolder" data-what="data">Open the folder</button></div>
      <details data-set="forget"><summary class="s">Delete all my data</summary><form data-act="forget" data-busy="Deleting…" class="col g3 mt3">
        <p class="s">This removes everything Job Hunt knows from this computer for good: your CVs, the roles, the messages, what you connected and the copies in the data folder. Nothing can be put back. Job Hunt then starts again as new.</p>
        <label class="row s w5"><input type="checkbox" name="copies" ${b?.custom ? 'checked' : 'disabled checked'}> <span>${b?.custom ? html`The saved copies in ${b.dir} too, from every computer that keeps them there` : 'The saved copies too'}</span></label>
        <label class="row s w5"><input type="checkbox" name="files"> <span>The CVs and letters in ${fl?.dir || fl?.default || 'Documents'} too. Files of your own beside them stay.</span></label>
        <p class="xs m">What was already sent stays where it went: with the employers, with Claude and in a cloud drive's older versions. To remove the program as well, uninstall Job Hunt in Windows' settings.</p>
        <div class="row wrap g3 passrow left"><input type="text" name="word" placeholder="Type DELETE" aria-label="Type DELETE to go on" autocomplete="off" required><button class="btn sm danger">Delete everything</button></div></form></details></div>`;
  const stop = html`<div class="col g4" data-set="stop"><p class="s m">Job Hunt keeps searching while its window is closed. Stopping it stops the searching too, until you start it again from the Start menu.</p>
      <div class="row"><button class="btn sm danger" data-act="quit" data-confirm="Stop Job Hunt? Searching stops until you start it again.">Stop Job Hunt</button></div></div>`;
  const history = d.history?.length ? html`<div class="col g2">${d.history.slice(0, 3).map(h => html`<details ${h.version === d.version ? 'open' : ''}><summary class="s">${h.version}${h.version === d.version ? ' · this one' : ''}</summary><div class="news mt2"><ul>${notes(h)}</ul></div></details>`)}
      ${d.history.length > 3 ? html`<details><summary class="s">Earlier versions (${d.history.length - 3})</summary>${d.history.slice(3).map(h => html`<div class="news mt3"><h4>${h.version}</h4><ul>${notes(h)}</ul></div>`)}</details>` : ''}</div>` : '';
  const n = b?.copies?.length || 0;
  const rows = [
    ['version', 'Updates', d.update ? ['warn', 'New version'] : ['good', 'Up to date'], [`Job Hunt ${d.version}`, d.update ? `${d.update.version} is ready` : '', st.auto_update ? 'installs new versions by itself' : 'you install new versions'].filter(Boolean).join(' · '), version],
    ['data', 'Data folder', ['', 'This computer'], `Everything is kept in ${d.dir}`, data, '', 'Show'],
    ['stop', 'Stop Job Hunt', ['good', 'Running'], app.state?.status?.paused ? 'It keeps running while its window is closed; searching is paused' : 'It keeps searching while its window is closed', stop, '', 'Show'],
    ['theme', 'Colour, lists and menu', ['', word('colour', 2)], [`${word('colour', 2)} buttons`, `${word('rows', 1).toLowerCase()} lists`, `${word('menu', 0).toLowerCase()} menu`, word('page', 3) === 'Boxes' ? 'blocks in boxes' : 'one open page'].join(' · '), looks()],
    fl && ['files', 'CVs and letters as files', fl.off ? ['', 'Off'] : ['good', 'On'], fl.off ? 'Each CV and letter can also be saved as Word and PDF, in a folder for each role' : `Word and PDF, a folder for each role, in ${fl.dir || fl.default || 'Documents'}`, filesCard(fl)],
    b && ['copies', 'Saved copies of your data', b.staged ? ['warn', 'Waiting'] : n ? ['good', plural(n, 'copy', 'copies')] : ['', 'None yet'], [b.staged ? 'A copy is waiting to be put back' : 'A copy every day', `the newest ${b.keep} kept`, `in ${b.dir}`].join(' · '), copies(b, route, fl?.pick)],
    d.old && ['old', 'Job Hunt Classic', o?.last ? ['good', 'Brought over'] : ['', o?.found ? 'Found' : 'Not found'], 'Bring over what the old app knew: roles you applied to or prepared, CVs, people and what to look for', oldCard(d.old, false)],
    history && ['history', 'What changed in each version', ['', d.version], 'The newest changes first', history, '', 'Show'],
    ['debug', 'Problems and the debugging record', ['', 'Record'], 'The record to send with a problem, recent problems, what Claude was used for, and changes Job Hunt made to your settings', '', '#/settings/debug'],
  ].filter(Boolean);
  const out = Object.fromEntries(rows.map(r => [r[0], r]));
  out.auto = { plain: true, set: 'version', name: 'Install new versions by itself', sum: 'Job Hunt looks every few hours, installs when it isn\'t in the middle of something, and tells you what changed.', control: flip('autoupdate', 'auto_update', !!st.auto_update, 'Install new versions by itself') };
  out.light = { plain: true, set: 'theme', name: 'Light or dark', sum: 'Fit colours mean the same in both: green from 80, amber from 60, red below.', control: html`<div class="seg" role="group" aria-label="Light or dark" name="theme">${THEMES.map(([k, v, tip]) => html`<button type="button" class="${(st.theme || 'light') === k ? 'on' : ''}" aria-pressed="${(st.theme || 'light') === k ? 'true' : 'false'}" data-act="theme" data-theme="${k}" title="${tip}">${v}</button>`)}</div>` };
  return out;
}

// Debugging: the record to copy when reporting a problem, recent problems,
// what Claude was used for, and changes Job Hunt made to settings by itself.
function debugging(d) {
  return html`<div class="grid2" style="align-items:start"><div class="col g5">
    ${d.debug ? html`<div class="card col g3" data-set="debug"><div class="row wrap"><h4 class="grow">Debugging</h4><button class="btn sm p" data-act="copydebug" title="Copies the report below so you can paste it when reporting a problem. It leaves out your name, e-mail addresses and keys.">Copy debug details</button><a class="btn sm" href="/api/debug/report" download title="Saves a longer report (the newest 4,000 lines) as a text file.">Save as a file</a><button class="btn sm" data-act="openfolder" data-what="data" title="Opens the folder that holds your data and debug.log.">Open the folder</button></div>
      <p class="xs m">Job Hunt writes down everything it does: each search and page it fetches, each call to Claude, each background job, each error in the program or in a page. Your name, e-mail addresses and keys are left out. The file is debug.log in your data folder.</p>
      <pre class="xs" style="margin:0;background:var(--s2);border-radius:var(--r-m);padding:9px 10px;white-space:pre-wrap;word-break:break-word;font-family:ui-monospace,Consolas,monospace;line-height:1.45">${d.debug.report.split('\n').slice(-45).join('\n')}</pre>
      <p class="xs m">The newest 45 lines. Copy or save for the rest.</p></div>` : ''}
    ${d.problems?.length ? html`<div class="card"><h4>Recent problems</h4><div class="col s mt4 g3">${d.problems.map(a => html`<div class="row top-al g4"><span class="xs m fn" style="width:70px">${rel(a.at)}</span><span>${a.text}</span></div>`)}</div></div>` : ''}
  </div><div class="col g5">
    <div class="card" data-set="calls"><h4>Claude, lately</h4><p class="xs m mt1">${d.today.calls} calls in the last day, ${d.week.calls} this week${d.week.cost ? html` · $${d.week.cost.toFixed(2)}` : ''}${d.week.errors ? html` · ${d.week.errors} failed` : ''}</p>
      <table class="tbl mt3"><tbody>${(d.calls || []).map(c => html`<tr><td class="xs m nw">${when(c.at)}</td><td class="s">${c.task.replace(/_/g, ' ')}</td><td class="xs m">${(c.ms / 1000).toFixed(1)} s</td><td class="xs c-crit">${c.error ? c.error.slice(0, 80) : ''}</td></tr>`)}</tbody></table></div>
    ${d.changes?.length ? html`<div class="card"><h4>Changes Job Hunt made to your settings</h4><div class="col s mt4 g3">${d.changes.map(c => html`<div class="row top-al g4"><span class="xs m fn" style="width:70px">${rel(c.at)}</span><span class="grow">${c.what} <span class="m">· ${c.why}</span></span></div>`)}</div></div>` : ''}
  </div></div>`;
}

export default {
  title: (d, route) => (route.parts[0] === 'you' ? 'You' : 'Settings'),
  sub: (d, route) => (route.parts[0] === 'you' ? SUBS[route.parts[1] === 'arriving' ? 'arriving' : 'you'] : SUBS[route.parts[1]] || SUBS.search),
  topics: ['you', 'profile', 'connections', 'app'],
  load(route) {
    const tab = route.parts[0] === 'you' ? (route.parts[1] === 'arriving' ? 'arriving' : route.parts[1] === 'reshape' ? 'reshape' : 'you') : route.parts[1] || 'search';
    const conn = () => Promise.all([api('connections'), api('phoneaccess').catch(() => null), api('owncal').catch(() => null), api('google').catch(() => null), api('searchset').catch(() => null)]).then(([c, pa, oc, g, ss]) => ({ ...c, phoneaccess: pa, owncal: oc, google: g, searchset: ss }));
    const you = () => route.q.cv ? Promise.all([api('you'), api(`cvs/${route.q.cv}/look`).catch(() => null)]).then(([y, k]) => ({ ...y, cvlook: k })) : api('you');
    const theapp = () => Promise.all([api('app'), api('import/old').catch(() => null), api('changes').catch(() => []), api('backups').catch(() => null), api('files').catch(() => null)]).then(([a, o, h, b, fl]) => ({ ...a, old: o, history: h, backups: b, files: fl }));
    switch (tab) {
      case 'you': case 'itself': return you();
      case 'arriving': return api('arriving');
      case 'reshape': return api(`cvs/${+route.q.cv || 0}/reshape`);
      case 'debug': return Promise.all([api('app'), api('debug').catch(() => null)]).then(([a, g]) => ({ ...a, debug: g }));
      case 'computer': return Promise.all([conn(), theapp()]).then(([c, a]) => ({ ...c, ...a }));
    }
    return conn();
  },
  view(d, route) {
    if (route.parts[0] === 'you') {
      const body = route.parts[1] === 'arriving' ? html`<p class="s"><a href="#/you">← You</a></p>${arriving(d)}` : route.parts[1] === 'reshape' ? html`<p class="s"><a href="#/you">← You</a></p>${reshape(d)}` : youPage(d, route);
      return html`<div class="body"><div class="youpage">${body}</div></div>`;
    }
    const find = html`<div class="setfind"><input type="text" id="setfind" placeholder="Find a setting" aria-label="Find a setting" autocomplete="off" title="Type what you are looking for, such as dark, salary, backup or phone. Enter opens the first match."><div class="found" id="setfound" hidden></div></div>`;
    const tab = route.parts[1] || 'search', mark = PARENT[tab] || tab;
    return html`<div class="body"><div class="setwrap"><nav class="setmenu" aria-label="Settings">${find}
      ${SECTIONS.map(([k, v, w]) => html`<a class="${k === mark ? 'on' : ''}" href="#/settings/${k}" ${k === mark ? 'aria-current="page"' : ''}><b>${v}</b><span class="xs m">${w}</span></a>`)}
      <p class="xs m setyou">Your details, CVs and what you look for are not settings: they are under <a href="#/you">You</a>.</p></nav>
      <div class="setbody">${group(tab, d, route)}</div></div></div>`;
  },
  // A setting found through the search box is brought into view and marked, once.
  after(root, d, route) {
    if (!route.q.hl || route.hlDone) return;
    route.hlDone = true;
    const hit = SETTINGS.find(x => x.id === route.q.hl);
    const cards = hit ? [...root.querySelectorAll(`[data-set="${hit.set}"]`)] : [];
    if (!cards.length) return;
    const named = hit.field ? cards.map(c => c.querySelector(`[name="${hit.field}"]`)).find(Boolean) : null;
    const el = named?.closest('label, .setrow') || cards.find(c => !c.classList.contains('setrow')) || cards[0];
    root.querySelectorAll('.hl').forEach(x => x.classList.remove('hl'));
    el.classList.add('hl');
    el.scrollIntoView({ block: 'center' });
    history.replaceState(null, '', location.hash.replace(/[?&]hl=[^&]*/, ''));
    setTimeout(() => el.classList.remove('hl'), 6000);
  },
  actions: {
    ...oldActions,
    async theme({ d }) { await put('theme', { theme: d.theme }); app.state.theme = d.theme; applyTheme(d.theme, app.state.look); redraw(); },
    async look({ d }) { const r = await put('theme', { [d.key]: d.to }); app.state.look = r.look; applyTheme(app.state.theme, r.look); redraw(); },
    savebackups: ({ f }) => put('backups', { dir: f.dir.trim(), keep: +f.keep }).then(b => toast(`Saved. Copies go to ${b.dir}; the newest ${b.keep} are kept.`)),
    askpass({ d }) { asking = d.name; setTimeout(() => document.querySelector('.passrow input[name=password]')?.focus(), 50); },
    async copypass({ f }) {
      if (!f.password) throw new Error('Type the password first.');
      if (f.password !== f.again) throw new Error('The two are not the same. Type it again.');
      await put('backups/password', { password: f.password });
      toast('Done. Your copies have a password now.');
    },
    copypassoff: () => put('backups/password', { password: '' }).then(() => toast('The copies have no password any more')),
    restore: ({ d, f }) => post('backups/restore', { name: f?.name || d.name, password: f?.password || '' }).then(b => (asking = '', b)).then(b => toast(b.can_restart ? 'Ready. It is put back when Job Hunt restarts: press Restart Job Hunt now.' : 'Ready. Stop Job Hunt and start it again to put it back.')),
    cancelrestore: () => del('backups/restore').then(() => toast('Nothing will be put back. Your data stays as it is.')),
    async forget({ f, el }) {
      const copies = (el.closest('form') || el).querySelector('[name=copies]');
      await post('forget', { word: f.word, copies: copies.checked, files: !!f.files });
      return comeBack('Deleting your data', '#/setup');
    },
    async restart() { await post('restart'); return comeBack('Job Hunt is restarting', '#/settings/computer'); },
    async checkupdate() { const r = await post('update/check'); toast(r.update ? `Version ${r.update.version} is ready` : 'This is the newest version'); },
    autoupdate: ({ d }) => { const on = d.to === '1'; return put('update', { auto: on }).then(() => toast(on ? 'New versions install by themselves' : 'Job Hunt will only tell you about new versions')); },
    // One choice on This computer, saved the moment it is changed.
    async deskset({ d, value }) {
      const k = d.key, v = value === undefined ? d.to === '1' : k === 'morning' ? +value : value;
      if (k === 'startup') await put('startup', { on: v }); else await put('desk', { [k]: v });
      toast('Saved');
    },
    testdesk: () => post('desk/test').then(() => { toast('Sent. It shows by the clock.'); return false; }),
    savesearchset: ({ f }) => put('searchset', { ratings_off: !f.ratings, min_rating: +f.min_rating || 0, clear_days: +f.clear_days || 0, budget: !!f.budget }).then(() => toast('Saved')),
    usesuggest: ({ data }) => put('schedule', { full: data.suggest.full, fast_minutes: data.schedule?.fast_minutes ?? 20, from: data.suggest.from, to: data.suggest.to }).then(() => toast('Saved. The next searches follow these times.')),
    async saveschedule({ f }) {
      const full = f.full.split(/[,;\n]+/).map(t => t.trim()).filter(Boolean).map(t => { const m = /^(\d{1,2})(?::(\d{2}))?\s*(am|pm)?$/i.exec(t); if (!m) throw new Error(`"${t}" isn't a time. Write times like 07:00 or 17:30.`); let h = +m[1]; if (/pm/i.test(m[3] || '') && h < 12) h += 12; if (/am/i.test(m[3] || '') && h === 12) h = 0; return h * 60 + +(m[2] || 0); });
      await put('schedule', { full, fast_minutes: +f.fast_minutes, from: +f.from, to: +f.to });
      toast('Saved. The next searches follow this.');
    },
    async saveprofile({ f, d, route }) {
      // Each group sends only its own fields; the rest of the profile stays as it is.
      const wp = ['remote', 'hybrid', 'onsite'].filter(w => f['wp_' + w]);
      const body = {
        me: () => ({ name: f.name, headline: f.headline, rare: f.rare, city: f.city, country: f.country, home: f.home, arrive_on: f.arrive_on, work_status: f.work_status, start_early: !!f.start_early, with_family: !!f.with_family }),
        where: () => ({ places: lines(f.places) }),
        look: () => ({ titles: { level: titleLines(f.level), step_up: titleLines(f.step_up), sideways: titleLines(f.sideways) }, domain: lines(f.domain), workplaces: wp.length === 3 ? [] : wp }),
        limits: () => ({ pay_floor: +f.pay_floor || 0, avoid: lines(f.avoid), pay_strict: !!f.pay_strict, max_age_days: +f.max_age_days || 0, no_types: ['contract', 'part-time', 'internship'].filter(k => f['no_' + k]) }),
        matters: () => ({ matters: f.matters }),
        wants: () => ({ seniority: f.seniority, terms: f.terms, industries: lines(f.industries), no_industries: lines(f.no_industries), deal_breakers: titleLines(f.deal_breakers), career_path: f.career_path.trim() }),
        letters: () => ({ letter_style: f.letter_style, signature: f.signature, chase_days: Math.max(0, +f.chase_days || 0), weekly_goal: Math.max(0, Math.round(+f.weekly_goal) || 0), notes_goal: Math.max(0, Math.round(+f.notes_goal) || 0) }),
        auto: () => ({ keep_fit: Math.min(95, Math.max(30, Math.round(+f.keep_fit) || 55)), prepare_fit: Math.min(100, Math.max(30, Math.round(+f.prepare_fit) || 70)), prepare_max: Math.max(0, Math.round(+f.prepare_max) || 0), may_prepare: f.may_prepare }),
      }[d.group];
      if (!body) return false;
      await put('profile', body());
      toast('Saved. The next search uses this.');
      location.hash = with_(route, { open: '' });
    },
    async addsig({ el }) { const file = el.files[0]; if (!file) return false; await api('profile/signature-picture', { method: 'POST', raw: file }); toast('Your signature goes into every letter from now on'); },
    undoidea: ({ d }) => post(`cvideas/${d.id}/undo`).then(() => toast('Taken back off your CV. It is offered again on Today.')),
    dropsig: () => del('profile/signature-picture').then(() => toast('Letters are signed with your name only')),
    async addcv({ el }) { const file = el.files[0]; if (!file) return false; toast('Reading your CV. About a minute.'); await api('cvs?name=' + encodeURIComponent(file.name), { method: 'POST', raw: file }); toast('CV added'); },
    async delcv({ d, route }) {
      const r = await del(`cvs/${d.id}`);
      toast(r.redoing ? `Removed. ${r.redoing} waiting role${r.redoing === 1 ? ' is' : 's are'} being scored and written again, with your own edits kept.` : 'Removed');
      location.hash = with_(route, { cv: '' });
      return false;
    },
    savecv: ({ d, f }) => put(`cvs/${d.id}`, { name: f.name, titles: titleLines(f.titles), keywords: lines(f.keywords), letter_style: f.letter_style }).then(() => toast('Saved. Its titles are searched from the next search.')),
    async moretitles({ d }) {
      const r = await post(`cvs/${d.id}/titles`);
      moreTitles.set(+d.id, r.titles || []);
      if (!(r.titles || []).length) toast('No more titles to suggest. You already look for the ones this CV suits.');
    },
    async addtitles({ el, d, data }) {
      const ticked = [...el.form.querySelectorAll('input[name=more]:checked')].map(i => i.value);
      if (!ticked.length) { toast('Tick the titles to add first.', true); return false; }
      await put(`cvs/${d.id}`, { titles: [...(data.cvlook?.set?.titles || []), ...ticked] });
      moreTitles.delete(+d.id);
      toast(`Added ${ticked.length} title${ticked.length === 1 ? '' : 's'}. They are searched from the next search.`);
    },
    droptitles({ d }) { moreTitles.delete(+d.id); },
    async replacecv({ el, d }) {
      const file = el.files[0];
      if (!file) return false;
      toast('Reading the new file. About a minute.');
      const r = await api(`cvs/${d.id}/file?name=` + encodeURIComponent(file.name), { method: 'POST', raw: file });
      toast(r.redoing ? `New file read. ${r.redoing} waiting role${r.redoing === 1 ? ' is' : 's are'} being scored and written again, with your own edits kept.` : 'New file read.');
    },
    addfact: ({ f, el }) => post('facts', { text: f.text }).then(() => el.reset()),
    delfact: ({ d }) => del(`facts/${d.id}`),
    delanswer: ({ d }) => del(`answers/${d.id}`),
    build: () => post('arriving').then(() => toast('Writing your arrival pack. About a minute.')),
    toggle: ({ d }) => post('arriving/change', { index: +d.i, off: !!d.off }),
    reshape: ({ d }) => post(`cvs/${d.id}/reshape`).then(() => toast('Going through your CV. A minute or two.')),
    repart: ({ d }) => post(`cvs/${d.id}/reshape/part`, { index: +d.i, off: !!d.off }),
    async remake({ d }) {
      const r = await post(`cvs/${d.id}/reshape/apply`);
      toast(r.redoing ? `This is your CV now. ${plural(r.redoing, 'waiting role')} ${r.redoing === 1 ? 'is' : 'are'} being scored and written again.` : 'This is your CV now. The earlier form is kept under Your CVs.');
      location.hash = '#/you';
    },
    async cvagain({ d }) {
      const r = await post(`cvs/${d.id}/again`);
      toast(r.redoing ? `Back to the earlier form. ${plural(r.redoing, 'waiting role')} ${r.redoing === 1 ? 'is' : 'are'} being scored and written again.` : 'Back to the earlier form.');
      location.hash = '#/you';
    },
    apply: () => post('arriving/apply').then(() => toast('A copy of your CV in local form was added under You, Your CVs')),
    async savellm({ f }) {
      if (!f.engine) throw new Error('Choose how to reach Claude.');
      await put('llm', { engine: f.engine, key: f.key || '', model: f.model, daily_limit: +f.daily_limit || 0, daily_calls: +f.daily_calls || -1, score_model: f.score_model || '', write_model: f.write_model || '', effort: f.effort || '', grouped: !!f.grouped });
      toast('Saved');
    },
    async testllm() { const r = await post('llm/test'); toast(r.message); return false; },
    async saveother({ f }) {
      const r = await put('otherai', { on: !!f.on, use: f.use, base: (f.base || '').trim(), model: (f.model || '').trim(), key: (f.key || '').trim() });
      toast(r?.message || 'Saved');
    },
    async testother() { const r = await post('otherai/test'); toast(r.message); return false; },
    delother: () => del('otherai').then(() => toast('Key removed. Claude does all the work again.')),
    async phoneon({ el }) { await put('phoneaccess', { on: el.checked }); toast(el.checked ? 'On. Now add a phone.' : 'Off. No phone can connect.'); },
    async phonesecure({ d }) { const on = d.to === '1'; await put('phoneaccess', { secure: on }); toast(on ? 'Encrypted. Add your phone again.' : 'Not encrypted on your Wi-Fi any more.'); },
    async phonecode({ d }) {
      const r = await post('phoneaccess/code', { kind: d.kind });
      const box = document.getElementById('phonecode');
      box.innerHTML = '';
      const img = new Image(220, 220); img.alt = 'A code for your phone\'s camera'; img.src = 'data:image/svg+xml;base64,' + btoa(r.qr); img.style.cssText = 'border-radius:var(--r-m);border:1px solid var(--line);background:#fff';
      const p = document.createElement('p'); p.className = 'xs m'; p.style.marginTop = '6px';
      p.textContent = `Point your phone's camera at this and open the link it shows. It works once, for the next ${r.minutes} minutes. Afterwards the phone opens Job Hunt at ${r.address}`;
      const b = document.createElement('button'); b.type = 'button'; b.className = 'btn sm'; b.style.marginTop = '6px'; b.textContent = 'Copy the link instead';
      b.title = 'For when the camera won\'t read the code: send the link to your phone yourself and open it there.';
      b.addEventListener('click', () => copy(r.link));
      box.append(img, p, b);
      return false;
    },
    phoneforget: ({ d }) => del('phoneaccess/devices/' + d.id).then(() => toast('Removed')),
    savetalkset({ el }) { const f = el.closest('form'); return put('talkset', { from: +f.t_from.value, to: +f.t_to.value, minutes: +f.t_minutes.value, offer: +f.t_offer.value }).then(() => toast('Saved')); },
    async savecal({ f }) { await put('owncal', { url: f.url }); toast('Connected. Your entries are on the month under Interviews.'); },
    forgetcal: () => del('owncal').then(() => toast('Disconnected')),
    savegoogle: ({ f }) => put('google', { client_id: (f.client_id || '').trim(), client_secret: (f.client_secret || '').trim() }).then(() => toast('Saved. Now press Sign in with Google.')),
    async signingoogle() {
      const r = await post('google/signin');
      // Google's page opens in the browser; it sends the browser back to Job Hunt by itself.
      const w = window.open(r.url, '_blank');
      if (w) w.opener = null;
      else if (!window.jhNative) location.href = r.url;
      toast('Google\'s sign-in page is open in your browser.');
      return false;
    },
    async syncgoogle() { await post('google/sync'); toast('Synced with Google Calendar'); },
    async testgoogle() { const r = await post('google/test'); toast(r.message); return false; },
    signoutgoogle: () => post('google/signout').then(() => toast('Signed out of Google')),
    forgetgoogle: () => del('google').then(() => toast('Removed')),
    copyfree: ({ d }) => copy(d.text).then(() => false),
    async handover() { const r = await post('backups/handover'); handed = r.handed; toast('Handed over. Stop Job Hunt here, then carry on on the other computer.'); },
    cloudcopies: ({ d }) => post('backups/cloud', { dir: d.dir }).then(() => toast('Copies are kept there from now on. One was saved just now.')),
    savephone: ({ f }) => put('phone', { on: !!f.on, topic: f.topic, server: f.server, min_fit: +f.min_fit || 75, quiet_from: +f.quiet_from || 0, quiet_to: +f.quiet_to || 0, detail: !!f.detail, only: f.only || '' }).then(() => toast('Saved')),
    newtopic({ el }) { const a = new Uint8Array(12); crypto.getRandomValues(a); el.closest('form').querySelector('[name=topic]').value = 'jobhunt-' + [...a].map(b => 'abcdefghijkmnpqrstuvwxyz23456789'[b % 32]).join(''); return false; },
    async testphone() { await post('phone/test'); toast('Sent. It should arrive on your phone in a few seconds.'); return false; },
    // A new key is tried with one small search first; one the service refuses is not saved.
    savesource: ({ f, d }) => put(`sources/${d.id}`, d.id === 'alerts' || d.id === 'indeed' ? { on: !!f.on } : { app_id: (f.app_id || '').trim(), key: (f.key || '').trim(), from: f.from || '', on: !!f.on, limit: +f.limit || 0, ...(+f.month ? { month: +f.month } : {}) }).then(r => toast(r?.warning || ((f.key || '').trim() ? 'Tried and saved. The key works.' : 'Saved'))),
    async vpnfile({ el }) {
      const file = el.files[0]; if (!file) return false;
      if (file.size > 16384) { toast('That file is too large to be a WireGuard configuration'); return false; }
      toast('Connecting to the VPN server…');
      const r = await put('vpn', { file: await file.text() });
      toast(r.message);
    },
    async vpncheck() { const r = await post('vpn/check'); toast(r.message); return false; },
    vpnoff: () => del('vpn').then(() => toast('Every source goes over your own connection again')),
    vpnthrough: ({ d, value }) => put(`vpn/${d.id}`, { on: value }),
    async vpntest() {
      const r = await post('vpn/test');
      vpnTests = Object.fromEntries((r.results || []).map(x => [x.id, x]));
      const ok = r.results.filter(x => x.ok).length, bad = r.results.filter(x => !x.ok && !/^(Not tried|No key)/.test(x.note)).length;
      toast(`${ok} working${bad ? `, ${bad} not working` : ''}`);
    },
    async testsource({ d }) { const r = await post(`sources/${d.id}/test`); toast(r.message); },
    delsource: ({ d }) => del(`sources/${d.id}`).then(() => toast('Key removed')),
    scanrecruiters: () => post('mail/recruiters').then(() => toast('Looking through your mail for recruiters. This takes a few minutes.')),
    savemail: ({ f }) => put('mailset', { on: !!f.on, user: f.user, pass: f.pass || '', host: f.host, every: Math.min(240, Math.max(5, +f.every || 10)), drafts: !!f.drafts, send: !!f.send, labels: !!f.labels, recruiters: !!f.recruiters }).then(() => toast(f.on ? 'Connected. Job Hunt is reading recent replies.' : 'Saved')),
    copytext: ({ d }) => copy(d.text).then(() => false),
    copydebug: () => api('debug').then(g => copy(g.report)).then(() => false),
    openfolder: ({ d }) => post('open-folder', { what: d.what }).then(() => false),
    async pickfolder({ el, d }) {
      const f = el.closest('form'), box = f.elements[d.for];
      const r = await post('pick-folder', { title: d.title, start: box.value || box.placeholder });
      if (r.dir) box.value = r.dir;
      return false;
    },
    savefiles: ({ f }) => put('files', { off: !f.on, dir: (f.dir || '').trim() }).then(() => toast(f.on ? 'Saved. New CVs and letters are kept there.' : 'Saved. No more files are written.')),
    showfiles: ({ d }) => post('files/show', { folder: d.folder }).then(() => false),
    saveclip: ({ value }) => put('desk', { clip: value }).then(() => toast(value ? 'On. Copy a link to a posting and Job Hunt offers to add it.' : 'Off. Copied links are left alone.')),
    allowwake: () => post('desk/allow-wake').then(() => toast('Wake timers are allowed while this computer is plugged in')),
    installclaude: () => post('claude-code/install').then(() => toast('Installing Claude Code. A notice says when it is done, in about a minute.')),
    // The browser finds the page that lets it ask; the question then comes up here.
    tobrowser: () => { const at = location.origin + '/'; window.jhOpen ? window.jhOpen(at) : window.open(at, '_blank', 'noopener'); return false; },
    shutout: () => post('door/renew').then(() => { toast('Every other browser has to ask again'); return false; }),
    signinclaude: () => post('claude-code/signin').then(() => { toast('A sign-in window opened and your browser follows. Sign in there, then come back and press Check sign-in.'); return false; }),
    checkclaude: () => post('claude-code/status').then(r => { toast(r.message); return false; }),
    bookmarkhelp: () => { toast('Drag this button to your bookmarks bar, then press it there on a posting.'); return false; },
    claudeapp: ({ d }) => put('claudeapp', { on: !!d.on }).then(() => toast((d.on ? 'Added.' : 'Taken out.') + ' Close the Claude app fully and open it again.')),
    pair: () => post('ext/pair').then(() => toast('The side panel is connected')),
    unpair: () => post('ext/unpair'),
    async backup() { const r = await post('backup'); toast('Saved to ' + r.path); return false; },
    async quit() { await post('quit'); document.body.innerHTML = '<div class="setup"><div class="card empty"><h3>Job Hunt has stopped</h3><p>Start it again from the Start menu.</p></div></div>'; return false; },
  },
};
