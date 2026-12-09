// Step two of the Shortcut. Job Hunt wrote this for the one form step one read: D holds the
// person's details, Job Hunt's answers to this form's questions and, where the form takes
// them, the CV and letter. It types them in and stops. It never presses Submit, Apply, Next or
// Save, it calls nowhere, and it holds no key and no address of Job Hunt's.
const F = window.__jobhuntFiller;
// Safari gives a script a few seconds, and filling takes longer: the Shortcut is answered now,
// and the box at the foot of the page says what was done.
jhSay('Job Hunt is filling this page in. Its box at the foot of the page says what it did.');
const same = (a, b) => String(a).trim().toLowerCase() === String(b).trim().toLowerCase();
const got = new Map((D.answers || []).map(a => [a.q + (a.has ? '|1' : '|0'), a]));
const missed = [];
// Job Hunt's answer to one question. A list whose choices were not known when Job Hunt was
// asked only takes its answer if that is one of the choices; otherwise it waits for a second run.
const find = a => {
  const has = (a.options || []).length > 0;
  const exact = got.get(a.q + (has ? '|1' : '|0'));
  if (exact) return exact;
  const other = got.get(a.q + (has ? '|0' : '|1'));
  if (other && (!has || (other.answer && a.options.some(o => same(o, other.answer))))) return other;
  return null;
};
const io = {
  scan: o => F.scan(o), addEntry: a => F.addEntry(a), fill: items => F.fill(items),
  ask: async list => list.map(a => {
    const hit = find(a);
    if (hit) return { answer: hit.answer, sure: !!hit.sure };
    missed.push({ q: a.q, options: (a.options || []).slice(0, 60) });
    return { answer: '', sure: false };
  }),
};
const count = (n, one, many) => `${n} ${n === 1 ? one : many}`;
jhBox('wait', 'Job Hunt is filling this in', ['Leave the page as it is for a moment.']);
(async () => {
  const role = D.role || null, notes = [...(D.notes || [])];
  const res = await fillForm(io, D.me || {}, role, {});
  if (!res) { jhBox('warn', 'No form found on this page', ['If the form opens after "Apply", open it first, then run the shortcut again.']); return; }
  const total = res.total, files = res.last.fields.filter(f => f.kind === 'file'), attached = [];
  for (const file of D.files || []) {
    const what = file.want === 'letter' ? 'Cover letter' : 'CV';
    if (!files.some(f => (file.want === 'letter' ? f.want === 'letter' : f.want !== 'letter'))) continue;
    const r = await Promise.resolve(F.attach({ name: file.name, b64: file.b64, type: file.type, want: file.want, replace: false })).catch(() => ({ ok: false, why: 'none' }));
    if (r.ok) attached.push(`${what}: ${file.name}`);
    else if (r.why === 'has') total.left.push({ label: `${what} upload`, why: `it already has a file (${jhShort(r.name, 40)}), which Job Hunt kept` });
    else if (r.why === 'unsure') total.left.push({ label: `${what} upload`, why: "Job Hunt couldn't tell which upload is for it" });
  }
  // Questions met only now are kept on the page for the next run, twice at most.
  const round = Number(D.round) || 0, more = [];
  if (round < 2) for (const m of missed) {
    const have = more.find(x => x.q === m.q);
    if (!have) more.push(m);
    else if (!have.options.length) have.options = m.options;
  }
  const waits = x => (x.why === WHY.asked || x.why === WHY.choice) && more.some(m => m.q === x.label || m.q.endsWith(': ' + x.label));
  const left = total.left.filter(x => !waits(x));
  while (more.length && JSON.stringify(more).length > 60000) more.pop();
  document.documentElement.setAttribute('data-jobhunt-more', JSON.stringify(more));
  document.documentElement.setAttribute('data-jobhunt-round', String(more.length ? round + 1 : 0));

  const line = x => `${jhShort(x.label, 70)}: ${x.why}`, lists = [];
  if (attached.length) lists.push(['Attached', attached]);
  if (total.check.length) lists.push(['Needs a check (outlined in amber)', total.check.map(line)]);
  if (left.length) lists.push(['Left for you', left.map(line)]);
  const n = total.filled;
  const lines = [role ? `For ${jhShort(role.title, 80)} at ${jhShort(role.company, 60)}.` : "Job Hunt couldn't tell which role this form is for, so only your own details are in. Open the role in Job Hunt on this phone, then run the shortcut again: it goes by the employer's name in this page's title or address."];
  if (more.length) lines.push(`Run the shortcut once more: ${count(more.length, 'question has', 'questions have')} choices Job Hunt only saw while filling.`);
  else if (res.last.site === 'workday') lines.push('On the next step of the form, run the shortcut again.');
  lines.push(...notes);
  jhBox(n || attached.length ? 'good' : 'warn',
    n ? `Filled ${count(n, 'field', 'fields')}, outlined in blue` : attached.length ? 'Attached your files' : 'Nothing to fill: the fields are already filled in or are yours to answer',
    lines, lists, 'Read every answer before you submit. Job Hunt never presses Submit: that is yours.');
})().catch(e => jhBox('warn', 'Job Hunt stopped part-way', [jhShort((e && e.message) || e, 200), 'What it had typed stays. Read the form before you submit.']))
  // How many times this page has been filled: the count is all it says.
  .then(() => document.documentElement.setAttribute('data-jobhunt-ran', String((Number(document.documentElement.getAttribute('data-jobhunt-ran')) || 0) + 1)));
