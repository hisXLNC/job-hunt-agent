// The test bench for filling a form from an iPhone or iPad, where a Shortcut run from Safari's
// Share button does the job of the side panel (internal/api/shortcut.go). The Shortcut's four
// steps are played here on every practice page: fetch the reading script, run it on the page,
// take what it read to Job Hunt, run the script that comes back. Job Hunt's part (the answers,
// and which of the person's details a form is given) is stood in for here; the real one has its
// own tests in internal/api/shortcut_test.go. Each page must end up filled as run.js wants it.
//
// Every page is done twice: as it comes, and with no time to open lists while reading, which is
// what a slow phone gets. Then the choices are only seen while filling, and the shortcut is run
// a second time for them.
//
//   node extension/testpages/phone.js [page]     (needs Playwright; SHOW=1 lists what was asked)
const fs = require('fs');
const path = require('path');
const { chromium } = require('playwright');
const { PAGES, ME, ROLE, ANSWERS, FILE } = require('./run.js');

const EXT = path.join(__dirname, '..'), API = path.join(__dirname, '..', '..', 'internal', 'api');
const read = (dir, name) => fs.readFileSync(path.join(dir, name), 'utf8');
// One script of its parts, exactly as cutWrap in shortcut.go makes it.
const wrap = (...parts) => read(API, 'shortcut.wrap.js').split('//__BODY__').join(parts.join('\n'));
const filler = () => read(EXT, 'filler.js') + '\n' + read(EXT, 'plan.js');
const stepOne = slow => { const s = wrap(read(API, 'shortcut.box.js'), filler(), read(API, 'shortcut.read.js')); return slow ? s.split('Date.now() + 1200').join('Date.now() - 1') : s; };

// Job Hunt's side of step 3, as cutWrite in shortcut.go does it: the answers, and only the
// details this form asks for.
function stepTwo(form, asked) {
  const answers = form.ask.map(a => {
    asked.push(a);
    const hit = ANSWERS.find(x => a.q.toLowerCase().includes(x[0]));
    return { q: a.q, has: a.options.length > 0, answer: hit ? hit[1] : '', sure: hit ? hit[2] : false };
  });
  const me = { ...ME };
  if (!form.pay) { delete me.pay_floor; delete me.pay_unit; }
  if (!form.skills) delete me.skills;
  if (!form.history) { delete me.education; me.work = me.work.slice(0, 1).map(w => ({ title: w.title, org: w.org })); }
  const role = { id: ROLE.id, title: ROLE.title, company: ROLE.company, pay: ROLE.pay, source: ROLE.source, url: ROLE.url };
  if (form.letter) role.letter = ROLE.letter;
  const files = form.cv ? [FILE] : [];
  return wrap(read(API, 'shortcut.box.js'), filler(), 'const D = ' + JSON.stringify({ me, role, answers, files, round: form.round, notes: [] }) + ';', read(API, 'shortcut.fill.js'));
}

// "Run JavaScript on Web Page": the script, and what it hands to completion().
const runOnPage = (page, src) => page.evaluate(script => new Promise((done, fail) => {
  window.completion = x => done(x);
  try { (0, eval)(script); } catch (e) { fail(e); }
}), src);

(async () => {
  const only = process.argv[2];
  for (const [name, src] of [['the reading script', stepOne(false)], ['a filling script', stepTwo({ ask: [], round: 0 }, [])]]) {
    // Neither script calls anywhere. (filler.js names fetch nowhere either.)
    for (const word of ['fetch(', 'XMLHttpRequest', 'sendBeacon', 'WebSocket', 'importScripts', '127.0.0.1', 'localhost']) if (src.includes(word)) { console.log(`FAIL ${name} holds ${word}`); process.exit(1); }
  }
  for (const word of ['Rivera', 'sam.rivera', '555 0142', 'Northwind', 'Contoso']) if (stepOne(false).includes(word)) { console.log('FAIL the reading script holds something of the person: ' + word); process.exit(1); }
  const browser = await chromium.launch();
  let bad = 0;
  for (const slow of [false, true]) for (const t of PAGES.filter(p => !only || p.file.includes(only))) {
    const page = await browser.newPage();
    const errors = [], fails = [], asked = [];
    const fail = m => fails.push(m);
    page.on('pageerror', e => errors.push(String(e)));
    await page.goto('file://' + path.join(__dirname, t.file));
    let runs = 0, said = '', form = {};
    try {
      for (; runs < 3; runs++) {
        const t0 = Date.now();
        form = JSON.parse(await runOnPage(page, stepOne(slow)));
        if (Date.now() - t0 > 3500) fail(`reading took ${Date.now() - t0} ms: Safari would have stopped it`);
        if (form.error) { fail('reading said: ' + form.error); break; }
        if (form.site !== (t.site || '')) fail(`system read as "${form.site}", want "${t.site}"`);
        if (JSON.stringify(form).length > 200000) fail('what the reading hands over is very long');
        said = await runOnPage(page, stepTwo(form, asked));
        await page.waitForFunction(n => document.documentElement.getAttribute('data-jobhunt-ran') === String(n), runs + 1, { timeout: 60000 });
        if ((await page.evaluate(() => document.documentElement.getAttribute('data-jobhunt-more'))) === '[]') { runs++; break; }
      }
    } catch (e) { fail('the shortcut threw: ' + e.message.split('\n')[0]); }
    if (!/filling this page in/.test(said) && !fails.length) fail('the Shortcut was told: ' + JSON.stringify(said));
    if (t.attach && t.attach.ok && t.attach.at && (await page.evaluate(id => document.getElementById(id).files.length, t.attach.at)) !== 1) fail('the CV did not go into #' + t.attach.at);
    for (const [expr, want] of Object.entries(t.want)) {
      let got;
      try { got = await page.evaluate(expr); } catch (e) { got = 'error: ' + e.message.split('\n')[0]; }
      if (got !== want) fail(`${expr}\n      is ${JSON.stringify(got)}, want ${JSON.stringify(want)}`);
    }
    // The box is the last thing on the page, shut to the page's own scripts.
    const box = await page.evaluate(() => { const h = document.querySelector('[data-jobhunt-box]'); return h ? (h.shadowRoot === null && !h.textContent ? 'shut' : 'open') : 'none'; });
    if (box !== 'shut') fail('the box on the page is ' + box);
    for (const e of errors) fail('page error: ' + e);
    console.log(`${fails.length ? 'FAIL' : 'ok  '} ${(slow ? 'slow ' : '     ') + t.file.padEnd(26)} ${runs} run${runs === 1 ? ' ' : 's'}, asked ${asked.length}`);
    for (const f of fails) console.log('     - ' + f);
    if (process.env.SHOW) for (const q of asked) console.log('     asked: ' + q.q + (q.options.length ? ' [' + q.options.slice(0, 8).join(' | ') + ']' : ''));
    bad += fails.length ? 1 : 0;
    await page.close();
  }
  await browser.close();
  console.log(bad ? `\n${bad} page(s) failed` : '\nall pages pass, as they come and slow');
  process.exit(bad ? 1 : 0);
})();
