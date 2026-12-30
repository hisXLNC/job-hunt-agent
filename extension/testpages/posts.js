// Checks how the side panel reads a post's age and reactions (page.js,
// pageGrabPosts) against an imitation of LinkedIn's feed markup.
//
//   node extension/testpages/posts.js     (needs Playwright)
//
// A count the page shows is read as shown; counts that are there but cannot be
// read stay unknown; a post with its Like button and no counts at all has none
// yet. Nothing in this folder ships with the side panel.
const fs = require('fs'), path = require('path');
const { chromium } = require('playwright');
(async () => {
  const b = await chromium.launch(); const p = await b.newPage();
  await p.goto('file://' + path.join(__dirname, 'posts', 'feed.html'));
  await p.addScriptTag({ content: fs.readFileSync(path.join(__dirname, '..', 'page.js'), 'utf8') });
  const got = await p.evaluate(() => { const r = pageGrabPosts(); return (r.posts || r).map(x => [x.author, x.age, x.likes]); });
  await b.close();
  const want = [['Ana Example', '2h •', '14'], ['Ben Example', '5h •', ''], ['Cy Example', '20m •', '0'], ['Di Example', '', '']];
  const bad = JSON.stringify(got) !== JSON.stringify(want);
  console.log(bad ? 'posts: WRONG\n got  ' + JSON.stringify(got) + '\n want ' + JSON.stringify(want) : 'posts: ok');
  process.exit(bad ? 1 : 0);
})();
