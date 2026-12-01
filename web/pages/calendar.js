// The calendar: what is coming up day by day, the month at a glance, and the
// last two weeks. Everything dated that Job Hunt knows: interviews,
// conversations, follow-ups that fall due and the days postings close.
import { html, api, when, clock, copy, with_ } from '../app.js';
import { monthCard, monthOf, gridOf, ymd, WHAT } from './interviews.js';

const DAY = 86400;
const CHIP = { interview: 'blue', chat: 'good', follow: 'warn', closes: 'hot', own: '' };
const DO = { interview: 'Open prep', chat: 'Open prep', follow: 'Open', closes: 'Open the role' };

// The person's own entries come by a route of their own: Claude can read the calendar, not these.
function span(from, to) {
  const q = `from=${Math.floor(from)}&to=${Math.floor(to)}`;
  return Promise.all([api('calendar?' + q), api('owncal?' + q).catch(() => null)]).then(([c, o]) => {
    const own = (o?.events || []).map(x => ({ kind: 'own', day: ymd(new Date(x.start * 1000)), at: x.all_day ? 0 : x.start, title: x.title || 'Busy', sub: x.all_day ? 'All day' : `until ${clock(x.end)}` }));
    const items = [...(c.items || []), ...own].sort((a, b) => a.day < b.day ? -1 : a.day > b.day ? 1 : (a.at || 9e12) - (b.at || 9e12));
    return { items, own: !!(o?.known ?? o?.on) };
  });
}

function line(it, past) {
  const go = /^#\//.test(it.go || '') ? it.go : '';
  return html`<div class="row wrap" style="gap:10px;padding:7px 0;${past ? 'opacity:.7' : ''}"><span class="s m" style="width:64px">${it.at ? clock(it.at) : 'All day'}</span>
    <span class="chip ${CHIP[it.kind] || ''}" style="min-width:104px;justify-content:center">${it.kind === 'own' ? 'Your calendar' : WHAT[it.kind] || it.kind}</span>
    <div class="grow" style="min-width:200px">${go ? html`<a href="${go}"><b>${it.title}</b></a>` : html`<b>${it.title}</b>`}${it.sub ? html`<div class="s m">${it.sub}</div>` : ''}</div>
    ${it.id && !past && (it.kind === 'interview' || it.kind === 'chat') ? html`<a class="btn sm" href="/api/talks/${it.id}/invite.ics">Add to my calendar</a>` : ''}${go ? html`<a class="btn sm ${past ? '' : 'p'}" href="${go}">${past && it.id ? 'Notes' : DO[it.kind] || 'Open'}</a>` : ''}</div>`;
}

function days(items, today, past) {
  const by = new Map();
  for (const it of items) by.set(it.day, [...(by.get(it.day) || []), it]);
  return [...by].map(([day, list]) => html`<div style="padding:10px 0;border-top:1px solid var(--line2)"><div class="row" style="gap:8px"><h4>${new Date(day + 'T12:00').toLocaleDateString('en-GB', { weekday: 'long', day: 'numeric', month: 'long' })}</h4>${day === today ? html`<span class="chip good">Today</span>` : ''}</div>${list.map(it => line(it, past))}</div>`);
}

export default {
  title: () => 'Calendar',
  sub: () => 'Interviews, conversations, follow-ups that fall due and the days postings close',
  topics: ['talks', 'roles', 'people'],
  load(route) {
    const now = Date.now() / 1000, [start, end] = gridOf(monthOf(route.q));
    return Promise.all([span(now - 15 * DAY, now + 31 * DAY), span(start / 1000, end / 1000)]).then(([near, grid]) => ({ near: near.items, items: grid.items, own: near.own || grid.own }));
  },
  view(d, route) {
    const today = ymd(new Date()), last = ymd(new Date(Date.now() + 30 * DAY * 1000));
    const soon = d.near.filter(it => it.day >= today && it.day <= last), recent = d.near.filter(it => it.day < today).reverse();
    const feed = location.origin + '/api/calendar.ics';
    return html`<div class="body">
      <div class="row wrap" style="gap:8px"><span class="s m grow" style="min-width:240px">Job Hunt puts these here by itself. An interview or a coffee you arranged yourself is added under Interviews.</span>
        <a class="btn sm p" href="#/interviews">Add an interview</a><a class="btn sm" href="/api/calendar.ics" download>Download for Outlook or Apple</a><button type="button" class="btn sm" data-act="copyfeed" data-text="${feed}">Copy the calendar's address</button></div>
      <div class="card"><div class="row"><h3 class="grow">Coming up</h3><span class="s m">the next 30 days</span></div>
        ${soon.length ? html`<div style="margin-top:8px">${days(soon, today, false)}</div>` : html`<p class="s m" style="margin-top:8px">Nothing coming up. Interviews and conversations you add, follow-ups that fall due and postings that name a closing date show up here.</p>`}</div>
      ${monthCard(d, route)}
      <p class="xs m" style="padding:0 4px">“Download” gives one calendar file with everything dated in the next 90 days; open it and your calendar program adds the lot. A calendar program on this computer can also read the address, so it stays up to date; nothing outside this computer can.</p>
      ${recent.length ? html`<div class="card"><details><summary>The last two weeks <span class="s m">· ${recent.length}</span></summary><div style="margin-top:8px">${days(recent, today, true)}</div></details></div>` : ''}</div>`;
  },
  actions: {
    copyfeed: ({ d }) => copy(d.text).then(() => false),
  },
};
