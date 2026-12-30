// Getting Claude Code onto this computer and signed in to the person's own Claude plan: the same
// buttons in the first steps and under Settings, Connections.
import { html, post, toast } from './app.js';

// next: what to press on this page once signed in.
export const claudeCode = (d, next) => d.pc?.claude_install ? html`<div class="col g2" style="padding-left:24px"><div class="row wrap g3">${d.cli_found ? '' : html`<button type="button" class="btn sm" data-act="installclaude" data-busy="Starting…" title="Runs Claude Code's own installer from claude.ai. About a minute; a notice says when it is done.">Install Claude Code</button>`}<button type="button" class="btn sm" data-act="signinclaude" ${d.cli_found ? '' : 'disabled'} title="Opens a window that runs Claude Code's sign-in; your browser opens on your Claude account. The window stays open and says whether it worked.">Sign in to Claude</button><button type="button" class="btn sm" data-act="checkclaude" data-busy="Asking Claude Code…" ${d.cli_found ? '' : 'disabled'} title="Asks Claude Code on this computer whether it is signed in. Nothing is sent to Claude.">Check sign-in</button></div>
        <p class="xs m">Sign in opens a black window. Pick a look, then your Claude account; your browser opens to sign in. When it says you are signed in, close that window, ${next} You need your own paid Claude plan (Pro or higher).</p></div>` : '';

export const claudeActs = {
  installclaude: () => post('claude-code/install').then(() => toast('Installing Claude Code. A notice says when it is done, in about a minute.')),
  signinclaude: () => post('claude-code/signin').then(() => { toast('A sign-in window opened and your browser follows. Sign in there, then come back and press Check sign-in.'); return false; }),
  checkclaude: () => post('claude-code/status').then(r => { toast(r.message); return false; }),
};
