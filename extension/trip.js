// Whether a page Job Hunt doesn't know is a later page of the application for the
// role this tab was showing. Nothing here touches a page or Job Hunt. When in doubt
// the answer is no: a CV or letter goes only into the form of the role it was
// written for, and "Not known" costs one press where the wrong role costs an application.

// Job sites list everybody's jobs: the next page there is another job.
const JOB_SITES = /(^|\.)(linkedin|indeed|glassdoor|ziprecruiter|monster|eluta|jobbank|talent|adzuna|jooble|simplyhired|careerjet|workopolis|jobillico|himalayas|weworkremotely|wellfound|builtin|google|bing)\.(com?|ca|org|net|app|io|gc\.ca|[a-z]{2}|com?\.[a-z]{2})$/i;
// Hiring systems, and the ones where every employer shares one address.
const HIRING = /(^|\.)(greenhouse\.io|lever\.co|ashbyhq\.com|workable\.com|smartrecruiters\.com|icims\.com|jobvite\.com|bamboohr\.com|myworkdayjobs\.com|myworkdaysite\.com|taleo\.net|successfactors\.(com|eu)|sapsf\.(com|eu)|zohorecruit\.[a-z.]+)$/i;
const SHARED = /(^|\.)(greenhouse\.io|lever\.co|ashbyhq\.com|workable\.com|smartrecruiters\.com|jobvite\.com|myworkdaysite\.com)$/i;
// Parts of the address of an application's own pages. The whole part: "/account" is
// one, "/account-manager" is a job.
const STEP = /(^|\/)(apply([-_]?(now|online|form))?|(job[-_]?)?applications?([-_]?form)?|candidate|log[-_]?in|sign[-_]?in|register|account|profile|form|confirm|confirmation|thanks|thank[-_]?you|success|submit|submitted|review|questions|step[-_]?\d*)(?=[/.]|$)/i;
// Where some hiring systems keep a job's number or code in the address.
const PLACES = [[/(^|\.)bamboohr\.com$/i, /\/(?:careers|jobs)\/(\d+)(?=\/|$)/i], [/(^|\.)workable\.com$/i, /\/j\/([0-9a-z]{6,})(?=\/|$)/i],
  [/(^|\.)smartrecruiters\.com$/i, /^\/[^/]+\/(\d{6,})(?=[-/]|$)/], [/(^|\.)jobvite\.com$/i, /\/job\/([0-9a-z]{6,})(?=\/|$)/i]];
const NO_NAME = /^(the|inc|ltd|llc|corp|corporation|gmbh|limited|plc|co|company|group|holdings|and|of)$/;

const parsed = u => { try { return new URL(u); } catch (e) { return null; } };

// The job number in an address: { kind, id }, or null when it has none.
function jobIn(url) {
  const u = parsed(url);
  if (!u) return null;
  let id = '';
  for (const [k, v] of u.searchParams) if (!id && /^(jk|vjk|jid|gh_jid|rid|token)$|job_?id|jobreq|req_?id|^job$|^req$|requisition|vacancy|posting_?id/i.test(k) && /\d/.test(v)) id = v;
  if (!id) id = (/[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}/i.exec(u.pathname) || [''])[0];
  for (const [host, place] of PLACES) if (!id && host.test(u.hostname)) id = (place.exec(u.pathname) || [])[1] || '';
  if (!id) id = (/_([A-Za-z]{0,5}-?\d{3,}(?:-\d+)?)(?=\/|$)/.exec(u.pathname) || [])[1] || '';
  if (!id) id = (/\/(?:jobs?|positions?|requisitions?|postings?|openings?|vacanc(?:y|ies)|careers)\/(?:[^/]*[-_])?(\d{3,})(?=[-/]|$)/i.exec(u.pathname) || [])[1] || '';
  if (!id) return null;
  id = id.toLowerCase();
  return { kind: /^\d+$/.test(id) ? 'number' : id.length === 36 ? 'uuid' : 'code', id };
}

// The employer's part of a hiring system's address.
function employerIn(u) {
  const host = u.hostname.toLowerCase();
  if (!SHARED.test(host)) return host;
  return `${host.split('.').slice(-2).join('.')}/${(u.searchParams.get('for') || u.pathname.split('/').filter(Boolean)[0] || '').toLowerCase()}`;
}

// Whether the address or the title holds the whole of the employer's name, or an
// address part that is its initials ("uhn.wd3…" for University Health Network).
function names(u, title, company) {
  const words = String(company || '').toLowerCase().replace(/[^a-z0-9]+/g, ' ').trim().split(' ').filter(w => w && !NO_NAME.test(w));
  const whole = words.join('');
  if (whole.length >= 4 && `${u.href} ${title || ''}`.toLowerCase().replace(/[^a-z0-9]+/g, '').includes(whole)) return true;
  const parts = [...u.hostname.toLowerCase().split('.'), ...u.pathname.toLowerCase().split('/')];
  if (whole.length >= 2 && whole.length < 4 && parts.includes(whole)) return true;
  const first = words.map(w => w[0]).join('');
  return first.length >= 3 && parts.includes(first);
}

// `trip`: { url, form }: the page the role was known on, and the first form of it since
// ("host|number"). Answers null, or { form } to remember with the trip.
function sameTrip(now, title, trip, company) {
  const u = parsed(now), was = parsed(trip && trip.url);
  if (!u || !was || JOB_SITES.test(u.hostname)) return null;
  const hiring = HIRING.test(u.hostname), job = jobIn(now), form = (trip && trip.form) || '';
  const same = hiring ? HIRING.test(was.hostname) && employerIn(u) === employerIn(was) : u.hostname === was.hostname;
  if (hiring ? !same && !names(u, title, company) : !same) return null;
  // Another number, on the same system, is another job.
  const mark = job ? `${u.hostname.split('.').slice(-2).join('.')}|${job.kind}|${job.id}` : '';
  if (mark && form && form.split('|')[0] === mark.split('|')[0] && form.split('|')[1] === job.kind && form !== mark) return null;
  const before = same ? jobIn(trip.url) : null;
  if (job && before && job.kind === before.kind && job.id !== before.id) return null;
  if (!hiring) {
    // An employer's own site: only what is plainly this job's own next page.
    const a = u.pathname.replace(/\/+$/, ''), b = was.pathname.replace(/\/+$/, '');
    const sameJob = job && before && job.kind === before.kind;
    if (!sameJob && !(b && a.startsWith(b + '/')) && !(STEP.test(u.pathname) && !job)) return null;
  }
  return { form: form || mark };
}

if (typeof module !== 'undefined') module.exports = { sameTrip, jobIn };
