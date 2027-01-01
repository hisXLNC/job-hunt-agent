// What the side panel decides without a page: which role a page belongs to
// (trip.js) and what goes in a field (plan.js). Needs nothing but Node:
//
//   node extension/testpages/plain.js
//
// Everybody and every employer here is made up.
const path = require('path');
const { sameTrip } = require(path.join(__dirname, '..', 'trip.js'));
const P = require(path.join(__dirname, '..', 'plan.js'));
let bad = 0;
const is = (what, got, want) => { if (JSON.stringify(got) !== JSON.stringify(want)) { bad++; console.log(`WRONG ${what}: got ${JSON.stringify(got)}, want ${JSON.stringify(want)}`); } };

// ---- which role a page belongs to
const LI = 'https://www.linkedin.com/jobs/view/4012345678', GH = 'https://job-boards.greenhouse.io/northwind/jobs/5550001';
const trips = [
  // [page, title, where the role was known, employer, carried?]
  ['https://www.linkedin.com/jobs/view/4099999999', 'Cook | LinkedIn', LI, 'Northwind', false],
  ['https://www.linkedin.com/jobs/search/?currentJobId=4099999999', '', LI, 'Northwind', false],
  ['https://ca.indeed.com/viewjob?jk=bbbbbbbbbbbbbbbb', '', 'https://ca.indeed.com/viewjob?jk=aaaaaaaaaaaaaaaa', 'Northwind', false],
  [GH, 'Job Application for Tax Analyst at Northwind', LI, 'Northwind Inc.', true],
  ['https://job-boards.greenhouse.io/contoso/jobs/5550002', 'Cook at Contoso', LI, 'Northwind', false],
  ['https://job-boards.greenhouse.io/contoso/jobs/5550002', 'Cook at Contoso', GH, 'Northwind', false],
  ['https://job-boards.greenhouse.io/northwind/jobs/5550002', 'Cook at Northwind', GH, 'Northwind', false],
  [GH + '/confirmation', 'Thank you', GH, 'Northwind', true],
  ['https://boards.greenhouse.io/embed/job_app?for=northwind&token=5550001', '', GH, 'Northwind', true],
  ['https://boards.greenhouse.io/embed/job_app?for=northwind&token=5550002', '', GH, 'Northwind', false],
  ['https://northwind.wd3.myworkdayjobs.com/en-US/Careers/job/Toronto/Tax-Analyst_R-10234/apply/applyManually', 'Careers', LI, 'Northwind', true],
  ['https://northwind.wd3.myworkdayjobs.com/en-US/Careers/job/Toronto/Cook_R-10999', 'Careers', 'https://northwind.wd3.myworkdayjobs.com/en-US/Careers/job/Toronto/Tax-Analyst_R-10234', 'Northwind', false],
  ['https://northwind.wd3.myworkdayjobs.com/en-US/Careers/userHome', 'Careers', 'https://northwind.wd3.myworkdayjobs.com/en-US/Careers/job/Toronto/Tax-Analyst_R-10234', 'Northwind', true],
  ['https://contoso.wd3.myworkdayjobs.com/en-US/Careers/job/Toronto/Cook_R-1', 'Careers', LI, 'Northwind', false],
  ['https://mlf.wd3.myworkdayjobs.com/en-US/External/login', 'Careers', LI, 'Maple Ledger Foods', true],
  ['https://jobs.lever.co/northwind/0a0a0a0a-1111-2222-3333-444444444444/apply', 'Northwind - Tax Analyst', 'https://jobs.lever.co/northwind/0a0a0a0a-1111-2222-3333-444444444444', 'Northwind', true],
  ['https://jobs.lever.co/northwind/0b0b0b0b-1111-2222-3333-444444444444', 'Northwind - Cook', 'https://jobs.lever.co/northwind/0a0a0a0a-1111-2222-3333-444444444444', 'Northwind', false],
  ['https://careers.northwind.example/jobs/tax-analyst/apply', '', 'https://careers.northwind.example/jobs/tax-analyst', 'Northwind', true],
  ['https://careers.northwind.example/jobs/cook', '', 'https://careers.northwind.example/jobs/tax-analyst', 'Northwind', false],
  ['https://careers.northwind.example/candidate/login', '', 'https://careers.northwind.example/jobs/tax-analyst', 'Northwind', true],
  ['https://careers.northwind.example/jobs/222/apply', '', 'https://careers.northwind.example/jobs/111', 'Northwind', false],
  ['https://news.example.com/', '', LI, 'Northwind', false],
  // A word of an application's own pages inside a job's name, and the systems with a place of their own for the number.
  ...['account-manager', 'customer-success-manager', 'application-support-analyst', 'form-designer'].map(x => [`https://careers.northwind.example/jobs/${x}`, '', 'https://careers.northwind.example/jobs/tax-analyst', 'Northwind', false]),
  ['https://careers.northwind.example/o/account-manager', '', 'https://careers.northwind.example/o/tax-analyst', 'Northwind', false],
  ['https://careers.northwind.example/apply-now', '', 'https://careers.northwind.example/jobs/tax-analyst', 'Northwind', true],
  ['https://northwind.bamboohr.com/careers/46', '', 'https://northwind.bamboohr.com/careers/45', 'Northwind', false],
  ['https://northwind.bamboohr.com/careers/45/apply', '', 'https://northwind.bamboohr.com/careers/45', 'Northwind', true],
  ['https://apply.workable.com/northwind/j/0BBBBBBBBB/', '', 'https://apply.workable.com/northwind/j/0AAAAAAAAA/', 'Northwind', false],
  ['https://apply.workable.com/northwind/j/0AAAAAAAAA/apply/', '', 'https://apply.workable.com/northwind/j/0AAAAAAAAA/', 'Northwind', true],
  ['https://jobs.smartrecruiters.com/Northwind/743999222222222-cook', '', 'https://jobs.smartrecruiters.com/Northwind/743999111111111-tax-analyst', 'Northwind', false],
  ['https://jobs.jobvite.com/northwind/job/oBBBB222', '', 'https://jobs.jobvite.com/northwind/job/oAAAA111', 'Northwind', false],
  ['https://talent.northwind.example/jobs/tax-analyst/apply', '', 'https://talent.northwind.example/jobs/tax-analyst', 'Northwind', true],
];
for (const [now, title, url, company, want] of trips) is(`${now} after ${url}`, !!sameTrip(now, title, { url }, company), want);
// From LinkedIn to the employer's form, and then to another of its jobs.
const first = sameTrip(GH, '', { url: LI }, 'Northwind');
is('the form is remembered', first, { form: 'greenhouse.io|number|5550001' });
is('its own next page', !!sameTrip(GH + '/confirmation', '', { url: LI, form: first.form }, 'Northwind'), true);
is('another job of the same employer', sameTrip('https://job-boards.greenhouse.io/northwind/jobs/5550002', '', { url: LI, form: first.form }, 'Northwind'), null);

// ---- the form just filled: the Submit card stays with it, and only with it
// readyHere is taken out of panel.js as it is, for the panel itself needs a browser.
const src = require('fs').readFileSync(path.join(__dirname, '..', 'panel.js'), 'utf8');
const ready = {}, tab = { id: 7 }, page = { kind: 'role', role: { id: 3 }, url: '' };
const readyHere = new Function('ready', 'tab', 'page', 'sameTrip', /function readyHere[\s\S]*?\n}/.exec(src)[0] + '; return readyHere;')(ready, tab, page, sameTrip);
for (const [filled, now, want] of [
  [GH, GH, true], [GH, GH + '/confirmation', true], [GH, 'https://job-boards.greenhouse.io/northwind/jobs/5550002', false],
  ['https://jobs.northwind.example/f?x=1', 'https://jobs.northwind.example/f?x=1', true], [GH, 'https://news.example.com/', false]]) {
  ready[7] = { at: Date.now(), role: 3, url: filled };
  page.url = now;
  is(`the Submit card on ${now} after filling ${filled}`, !!readyHere(7), want);
}

// ---- what goes in a field
const f = (label, x) => ({ label, name: '', auto: '', section: '', kind: 'text', type: 'text', ...x });
const me = { name: 'Sam Rivera', email: 'sam.rivera@example.com', phone: '+1 555 0142', pay_floor: 70000 };
const degree = title => (P.entryValue(f('Degree', { entry: { type: 'edu', n: 1 } }), { education: [{ org: 'Example University', title, dates: '' }] }).alts || [])[0];
for (const [title, want] of [['BSc Mathematics', 'Bachelor'], ['Bachelor of Science in Mathematics', 'Bachelor'], ['Bachelor of Business Management', 'Bachelor'], ['BBA, Marketing', 'Bachelor'], ['Bachelor of Commerce, Marketing', 'Bachelor'],
  ['B.A. (Hons) Management', 'Bachelor'], ['Diploma in Marketing', 'Diploma'], ['M.A. Economics', 'Master'], ['MSc Mathematics', 'Master'], ["Master's in Taxation", 'Master'], ['Master of Business Administration', 'MBA'], ['Executive MBA', 'MBA'],
  ['PhD Mathematics', 'Doctorate'], ['Certificate in Management', undefined]]) is(`degree ${title}`, degree(title), want);
for (const l of ['Emergency contact phone', 'Reference 1 email', 'Reference first name', 'Supervisor phone number', "Manager's email", 'Referrer last name']) is(l, P.contactValue(f(l), me), '');
is('a phone among the references', P.contactValue(f('Phone', { section: 'References' }), me), '');
is('a phone in a job with "Manager" in its name', P.contactValue(f('Phone', { section: 'Tax Manager' }), me), { value: '+1 555 0142' });
is('own e-mail', P.contactValue(f('Email'), me), { value: 'sam.rivera@example.com' });
is('own first name', P.contactValue(f('First name'), me), { value: 'Sam' });
const pay = (label, p) => { const x = P.payValue(f(label), me, { pay: p }); return x && x.value; };
for (const l of ['What is your current annual salary?', 'Present salary', 'Previous compensation', 'Salary history']) is(l, pay(l, '$90,000 - $110,000'), '');
is('expected salary', pay('Expected salary', '$90,000 - $110,000'), '100,000');
is('one K for two', pay('Expected salary', '$120-150K'), '135,000');
is('two Ks', pay('Expected salary', '$120K - $150K'), '135,000');
is('by the hour', pay('Expected rate', '$45 - $55 an hour'), '50');
if (bad) { console.log(`${bad} wrong`); process.exitCode = 1; } else console.log('all right');
