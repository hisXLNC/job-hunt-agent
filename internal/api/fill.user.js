// ==UserScript==
// @name         Job Hunt
// @namespace    jobhunt
// @version      __VERSION__
// @description  Job Hunt's form filler for a phone. This first version only checks the way to Job Hunt on your computer; it fills nothing in.
//__MATCH__
//__CONNECT__
// @grant        GM.xmlHttpRequest
// @grant        GM_xmlhttpRequest
// @inject-into  content
// @run-at       document-end
// @noframes
// ==/UserScript==

// Made by Job Hunt on your computer for one phone. It holds that phone's key
// for the form filler, so it is not for passing on. The page it runs beside
// is never trusted: nothing from the page is run, and what is shown is put
// in as text. It calls only Job Hunt on your computer, at the addresses below.
(() => {
  'use strict';
  if (window.top !== window) return;
  const KEY = '__KEY__', BASES = __BASES__, BUILT = '__VERSION__';

  const gm = typeof GM !== 'undefined' && GM ? GM : null;
  const send = gm && typeof gm.xmlHttpRequest === 'function' ? d => gm.xmlHttpRequest(d)
    : typeof GM_xmlhttpRequest === 'function' ? d => GM_xmlhttpRequest(d) : null;
  const addOn = () => {
    try {
      const i = (gm && gm.info) || (typeof GM_info !== 'undefined' ? GM_info : null);
      return i && i.scriptHandler ? `${i.scriptHandler} ${i.version || ''}`.trim() : 'not said';
    } catch (e) { return 'not said'; }
  };

  // One call to Job Hunt. Never a page's own fetch: that could not carry the key past the page.
  const ask = (base, path, o) => new Promise((done, fail) => {
    o = o || {};
    if (!send) { fail(new Error('this add-on gives a script no way to call out')); return; }
    let over = false;
    const end = (how, what) => { if (!over) { over = true; clearTimeout(timer); how(what); } };
    const timer = setTimeout(() => end(fail, new Error('no answer in 9 seconds')), 9000);
    const why = r => new Error((r && (r.error || r.statusText)) || 'the browser refused the call');
    try {
      const going = send({
        method: o.data ? 'POST' : 'GET', url: base + path, timeout: 8000,
        headers: o.data ? { 'X-JobHunt-Fill': KEY, 'Content-Type': 'application/json' } : { 'X-JobHunt-Fill': KEY },
        data: o.data, responseType: o.binary ? 'arraybuffer' : 'text',
        onload: r => end(done, r), onerror: r => end(fail, why(r)), onabort: () => end(fail, new Error('the call was stopped')),
        ontimeout: () => end(fail, new Error('no answer in 8 seconds')),
      });
      if (going && typeof going.then === 'function') going.then(r => { if (r && r.status) end(done, r); }, e => end(fail, e instanceof Error ? e : why(e)));
    } catch (e) { end(fail, e); }
  });

  // What came back as a file: its bytes, however this add-on hands them over.
  const bytesOf = async v => {
    try {
      if (v && typeof v.arrayBuffer === 'function') v = await v.arrayBuffer();
      if (v && typeof v.byteLength === 'number') return new Uint8Array(v.buffer || v);
    } catch (e) { /* said below */ }
    return null;
  };

  async function check() {
    const lines = [], tried = [];
    let at = '', version = '';
    for (const base of BASES) {
      const host = base.replace(/^https?:\/\//, '');
      try {
        const r = await ask(base, '/api/fill/hello');
        if (r.status === 200) {
          try { version = String(JSON.parse(r.responseText || r.response).version || ''); } catch (e) { version = ''; }
          at = base;
          lines.push(`Reached Job Hunt${version ? ' ' + version : ''} on your computer, at ${host}.`);
          break;
        }
        tried.push(`${host}: ${r.status === 401 ? 'Job Hunt does not know this copy of the form filler any more (answer 401)' : r.status === 403 ? 'phone access is switched off in Job Hunt (answer 403)' : 'answer ' + r.status}`);
      } catch (e) { tried.push(`${host}: ${String((e && e.message) || e).slice(0, 160)}`); }
    }
    const said = e => String((e && e.message) || e).slice(0, 160);
    let file = null;
    if (!at) {
      lines.push('Could not reach Job Hunt on your computer.');
      for (const t of tried) lines.push(t);
    } else {
      // Fetching a file, as a CV would be.
      try {
        const r = await ask(at, '/api/fill/sample', { binary: true });
        const b = await bytesOf(r.response);
        if (b && b.length === 1024 && b[255] === 255 && b[1023] === 255) { file = b; lines.push('Test file: all 1024 bytes arrived whole.'); }
        else if (b) lines.push(`Test file: ${b.length} bytes arrived, not the 1024 sent.`);
        else lines.push(`Test file: arrived as ${typeof r.response === 'string' ? 'text, ' + r.response.length + ' letters long' : typeof r.response}, not as a file (answer ${r.status}).`);
      } catch (e) { lines.push(`Test file: did not arrive (${said(e)}).`); }
      // Sending something, as a form's questions would be: two thousand letters that say nothing.
      try {
        const body = JSON.stringify({ test: 'x'.repeat(2000) });
        const r = await ask(at, '/api/fill/echo', { data: body });
        let n = -1;
        try { n = JSON.parse(r.responseText || r.response).bytes; } catch (e) { n = -1; }
        lines.push(n === body.length ? `Sending: all ${n} bytes arrived.` : `Sending: ${n < 0 ? 'no count came back' : n + ' of ' + body.length + ' bytes arrived'} (answer ${r.status}).`);
      } catch (e) { lines.push(`Sending: did not arrive (${said(e)}).`); }
    }
    // Attaching a file to a form, tried on a file box that is never put on the page.
    try {
      const f = new File([file || new Uint8Array(1024)], 'test.pdf', { type: 'application/pdf' });
      const carry = new DataTransfer();
      carry.items.add(f);
      const input = document.createElement('input');
      input.type = 'file';
      input.files = carry.files;
      lines.push(input.files.length === 1 && input.files[0].size === 1024 ? 'Attaching a file to a form: this browser allows it.' : `Attaching a file to a form: not taken (${input.files.length} files).`);
    } catch (e) { lines.push(`Attaching a file to a form: this browser refused (${said(e)}).`); }
    lines.push(location.protocol === 'https:' ? 'This page is a secure one (https), as job sites are.' : 'This page is not a secure one (http), so this is half the test. Open https://example.com instead.');
    lines.push(`Add-on: ${addOn()}. Script: ${BUILT}.`);
    return { ok: !!at, lines };
  }

  // The box at the foot of the page. Its looks are set one by one, so a page's own rules about styles cannot hide it.
  function box(ok, lines) {
    const dark = typeof matchMedia === 'function' && matchMedia('(prefers-color-scheme: dark)').matches;
    const look = (n, s) => { for (const k of Object.keys(s)) n.style.setProperty(k, s[k], 'important'); return n; };
    const make = (tag, text, s) => { const n = document.createElement(tag); if (text) n.textContent = text; return look(n, s || {}); };
    const holder = make('div', '', { all: 'initial', position: 'fixed', left: '0', right: '0', bottom: '0', 'z-index': '2147483647' });
    const root = holder.attachShadow ? holder.attachShadow({ mode: 'closed' }) : holder;
    const card = make('div', '', {
      margin: '12px', padding: '14px 16px', 'border-radius': '14px', font: '15px/1.45 -apple-system, system-ui, sans-serif',
      background: dark ? '#171C28' : '#ffffff', color: dark ? '#E8ECF4' : '#131722',
      border: '1px solid ' + (dark ? '#2B3345' : '#D9DEE8'), 'box-shadow': '0 8px 28px rgba(0,0,0,.28)', 'max-height': '60vh', 'overflow-y': 'auto',
    });
    card.append(make('div', ok ? 'Job Hunt: the form filler can reach your computer' : 'Job Hunt: the form filler cannot reach your computer', { 'font-weight': '600', 'margin-bottom': '6px', color: ok ? (dark ? '#6FD39A' : '#18794E') : (dark ? '#FF9B8E' : '#B42318') }));
    for (const l of lines) card.append(make('div', l, { 'margin-top': '3px', 'overflow-wrap': 'anywhere' }));
    card.append(make('div', 'This is only a test. Nothing on this page was read or filled in.', { 'margin-top': '8px', opacity: '.75' }));
    const shut = make('button', 'Close', {
      'margin-top': '10px', 'min-height': '44px', padding: '0 18px', 'border-radius': '10px', font: 'inherit', 'font-weight': '600',
      border: '1px solid ' + (dark ? '#2B3345' : '#D9DEE8'), background: 'transparent', color: 'inherit',
    });
    shut.type = 'button';
    shut.addEventListener('click', () => holder.remove());
    card.append(shut);
    root.append(card);
    (document.body || document.documentElement).append(holder);
  }

  check().then(r => box(r.ok, r.lines), e => box(false, [String((e && e.message) || e).slice(0, 200)]));
})();
