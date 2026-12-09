// Step one of the Shortcut. It reads the form on this page and hands what the form asks back to
// the Shortcut, which takes it to Job Hunt. Nothing about the person is in this script, it types
// nothing, and it calls nowhere: a page's script could not reach Job Hunt anyway.
const F = window.__jobhuntFiller;
// A stand-in person with every detail present, so the questions left over are the ones only
// Job Hunt can answer.
const ANY = {
  name: 'A B', email: 'a@b.c', phone: '1', location: 'X, Y', home: 'X', city: 'X', country: 'X', pay_floor: 1,
  links: ['https://www.linkedin.com/in/x', 'https://github.com/x', 'https://x.example'],
  work: Array(6).fill({ title: 'x', org: 'x', dates: '2020 – Present', location: 'x', text: 'x' }),
  education: Array(4).fill({ title: 'Bachelor of x in x', org: 'x', dates: '2010 – 2014', location: 'x' }), skills: ['x'],
};
const attr = n => document.documentElement.getAttribute(n) || '';
const done = x => jhSay(JSON.stringify(x));
jhBox('wait', 'Job Hunt is reading this form', ['Its answers come next. Questions it has to think about can take a minute.', 'If this box is still here after two minutes, the shortcut did not get through to your computer: close it and see what the shortcut says.']);
// Safari gives a script a few seconds. Lists that only show their choices when opened are read
// while there is time; the rest are read while filling, and asked about on a second run.
Promise.resolve(F.scan({ lists: true, until: Date.now() + 1200 })).then(scan => {
  const fields = scan.fields || [], open = fields.filter(f => !f.filled);
  const plan = planFill(fields, ANY, { letter: 'x' }, {});
  const ask = plan.ask.map(a => ({ q: a.q, options: a.options }));
  // Questions the last run met while filling: ones a first answer brought onto the page, and
  // lists whose choices were only read then.
  let more = [];
  try { more = JSON.parse(attr('data-jobhunt-more') || '[]'); } catch (e) { more = []; }
  for (const m of Array.isArray(more) ? more : []) {
    if (!m || typeof m.q !== 'string' || !open.some(f => askText(f) === m.q)) continue;
    const options = (Array.isArray(m.options) ? m.options : []).map(String);
    const have = ask.find(a => a.q === m.q);
    if (!have) ask.push({ q: m.q, options });
    else if (!have.options.length) have.options = options;
  }
  const files = fields.filter(f => f.kind === 'file');
  done({
    v: 1, url: location.href.slice(0, 2000), title: document.title.slice(0, 300), site: scan.site || '', step: String(scan.step || '').slice(0, 80),
    n: fields.length, round: Number(attr('data-jobhunt-round')) || 0,
    ask: ask.slice(0, 40).map(a => ({ q: a.q.slice(0, 590), options: a.options.slice(0, 60).map(o => o.slice(0, 120)) })),
    pay: open.some(f => payValue(f, ANY, null) !== undefined), history: fields.some(f => f.entry) || (scan.adders || []).length > 0,
    skills: fields.some(f => f.kind === 'skills'), letter: open.some(f => f.kind === 'textarea' && /cover letter|motivation letter|letter of motivation/i.test(f.label)),
    cv: files.some(f => f.want !== 'letter'), letter_file: files.some(f => f.want === 'letter'),
    frames: fields.length ? [] : [...document.querySelectorAll('iframe[src]')].map(f => String(f.src)).filter(u => /^https:\/\//.test(u)).slice(0, 5).map(u => u.slice(0, 500)),
  });
}).catch(e => done({ v: 1, error: jhShort((e && e.message) || e, 200) }));
setTimeout(() => done({ v: 1, error: 'slow' }), 4000);
