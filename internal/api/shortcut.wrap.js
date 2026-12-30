(function () {
// What every script the Shortcut runs is wrapped in: the Shortcut is answered once, whatever
// happens, so the person never sees "Invalid JavaScript" for a problem that has words.
var jhSaid = false;
function jhSay(x) { if (jhSaid) return; jhSaid = true; completion(x); }
try {
//__BODY__
} catch (e) {
  jhSay(JSON.stringify({ v: 1, error: 'Job Hunt could not run on this page: ' + String((e && e.message) || e).slice(0, 200) }));
}
})();
