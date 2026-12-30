// The page a browser finds before it was let in. It knows nothing about the person.
const $ = id => document.getElementById(id);
const page = location.hash;
// What the window can be opened on: a page of Job Hunt's, not a whole posting sent by the bookmark.
const simple = !page || /^#\/[A-Za-z0-9/_?=&.-]{0,200}$/.test(page);

async function call(path, body) {
  const init = body ? { method: 'POST', headers: { 'X-JobHunt': '1', 'Content-Type': 'application/json' }, body: JSON.stringify(body) } : {};
  let r;
  try { r = await fetch('/api/door' + path, init); } catch { throw new Error('Job Hunt is not running. Start it from the Start menu.'); }
  const d = await r.json().catch(() => ({}));
  if (!r.ok) throw new Error(d.error || 'Something went wrong. Open Job Hunt from the Start menu.');
  return d;
}
function wrong(e) { $('err').textContent = e.message; $('err').hidden = false; }
function say(head, text, code) {
  $('head').textContent = head;
  $('say').textContent = text;
  $('code').textContent = code || '';
  $('code').hidden = !code;
  $('err').hidden = true;
}

if (!simple) { $('ask').classList.add('p'); $('window').remove(); }
$('window')?.addEventListener('click', async () => {
  try { await call('/window', { page }); say('Job Hunt\'s window is open', 'You can close this tab.'); } catch (e) { wrong(e); }
});
$('ask').addEventListener('click', async () => {
  $('ask').disabled = true;
  try {
    const { id, code } = await call('', {});
    say('Say yes in Job Hunt\'s window', 'It asks whether to let this browser in, and shows this number:', code);
    $('acts').hidden = true;
    for (;;) {
      await new Promise(done => setTimeout(done, 1200));
      const { state } = await call('?id=' + id);
      if (state === 'waiting') continue;
      if (state === 'yes') { location.reload(); return; }
      say(state === 'no' ? 'Job Hunt said no' : 'Nobody answered', state === 'no' ? 'This browser was not let in.' : 'Open Job Hunt\'s window, then ask again.');
      break;
    }
  } catch (e) { wrong(e); }
  $('acts').hidden = false;
  $('ask').disabled = false;
});
