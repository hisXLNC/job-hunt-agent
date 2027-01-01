# What changed

The newest version is first. The release build publishes the top section as the release's notes.

## 27.1.2

Another look through the whole program. Three of these faults came with 27.1.0: the missing Submit card, the closing, and
the skipped messages.

**Replies and interviews**

- **A message that couldn't be read at the first try is tried again.** An older one could be skipped for good. Your inbox
  is gone through once more, two weeks back.
- A doubtful message that waits for you is listed under Replies. It was counted there and not shown.
- "Tomorrow at 2" counts from the day the message was sent, not the day Job Hunt reads it.
- A message that came before your note no longer counts as the answer to it.
- An interview can be at a place. Type an address where the link goes. Interviews up to a year ahead are listed, and every
  past one can be shown.

**The side panel**

- **The Submit application card is back.** Reload the extension, or restart the browser, to get it.
- The panel knows more roles by their link, on BambooHR, Workable, SmartRecruiters and Jobvite, and where the address has
  accents or the job's number twice.

**What you type**

- "I sent it" keeps the words in the box, saved or not.
- "Write it again" on a follow-up writes a follow-up. It used to write a first note, as if you had never been in touch.
- On the phone, half-typed notes and letters stay when the page is drawn again.
- Add a role stays open while the page behind it changes, and a setting that couldn't be saved goes back to what it was.

**Searching and the rest**

- **A failed reading no longer makes Job Hunt close.** A fault in one role leaves the others alone.
- Ask Claude can't add anything to the end of a web address it opens. Words after a space got past the check before.
- Pay is read by the word next to the figure, so "$5,000 a month, paid biweekly" is pay by the month.
- A site that turns Job Hunt away is left alone at once, and a paid Apify run is not lost to a short fault there.
- Roles saved for later no longer count as ready to send.
- "Applied", marked by mistake and taken back, leaves no trace in your numbers.

## 27.1.1

- **Notices to you as a customer no longer count as an employer writing to you.** TestFlight invitations, orders, receipts
  and sign-in alerts from a company that also hires stay out of Replies. Most are recognised by their sender and subject
  on your computer, so they are neither opened nor passed to Claude.
- The ones already waiting under Replies are taken out, and so are their notices under the bell.
- While Claude is away, an automatic message with no word about a job in it waits without being shown. It is read once
  Claude is back.

## 27.1.0

A review of the whole program. What it found is fixed here.

**Claude and your inbox**

- **An expired sign-in to Claude is noticed.** Job Hunt says so, stops asking until you have signed in again, and then
  reads what waited. Before, it kept asking, hundreds of thousands of times in a few days.
- **Messages from employers show up while Claude is away.** They wait under Replies, marked as not read yet, and are read
  once Claude is back. After this update your inbox is gone through once more, two weeks back, for messages that were
  passed over.
- **Interview times use the time zone in the message.** 2 pm Pacific goes in your calendar at your own time. If the message
  names no zone, the notice says so.
- An answer to an old application finds its role, and "applied" gets the day the confirmation came.
- Changing an interview's time or notes while its prep pack is being written no longer loses the change.
- Meetings in your own calendar that were moved or cancelled, or that fall on "the second Tuesday", are on the right day.

**The browser side panel**

- **It no longer takes one job for another.** On Indeed and LinkedIn, and when you go on to another employer's site, it
  shows a role only when the page is that role's.
- Forms: a referee's or a manager's name, e-mail and phone are left for you, and so is the question about your current pay.

**CVs, pay and lists**

- **The CV you applied with is kept as it was** when you replace or remove it. Your roles waiting to be sent use the new one.
- Pay by the week, every two weeks or by the day is worked out properly, and cents in hourly pay stay.
- The spreadsheet of roles has all of them. It stopped at 20,000, and the oldest applications were left out.
- A role waits for its posting's text while your computer is offline. Before, it was given up on after three quick tries.

**Fewer requests, less disk**

- Employers' job boards are downloaded only when something on them changed, and only in the hours you chose for the quick
  check. A board that asks for a rest gets one.
- LinkedIn is never opened in the hidden browser, and a site that asks to slow down isn't asked again that way.
- The hidden browser's stored pages are cleared every day, and old lines in the record of calls to Claude are dropped.

**Safety**

- A daily copy of your data that fails is reported and tried again within the hour.
- A saved copy can be put back when the data itself is damaged. The damaged file is kept.
- Ask Claude: a web address nobody gave waits for your OK however it is written, and the button says when it would mute an
  employer.
- Job Hunt shows its key only to a program running in your own Windows account.
- Approving a side panel lets in the one whose code you saw.

## 26.12.68

- **Your Apify limit now lasts the month.** Job Hunt spreads the amount you allow over Apify's month. When spending runs
  ahead, a search asks for fewer titles, and the rest are searched first next time. Before, only the quick checks slowed
  down, so the full searches could use everything up in the first days.
- **A search no longer runs past the limit.** Each one is given only what is left of the month's amount. Before, a search
  that began just under the limit could end above it.
- **When a source waits for this**, the search says so, with the date Apify's next month starts.

## 26.12.67

Seven improvements for safety and for people other than its first user.

- **Only you can open Job Hunt's pages.** Another Windows account on the same computer is turned away. Your own browser is
  asked about once: open Job Hunt there, press **Ask to be let in**, and say yes in Job Hunt's window. If you use Job Hunt
  from the Claude app, close and open that app once after this update.
- **Warnings about messages that may be fake.** A sender whose address only looks like the employer's, a "recruiter" on
  a free mail address, a request for money or bank details: the message is marked and says why. The worst ones don't move a
  role along by themselves.
- **A password on your saved copies.** Settings, This computer, Saved copies. The copies are then encrypted. Nobody can
  open them without the password, and nobody can get it back for you.
- **Delete all my data**, at the bottom of Settings, This computer. Removing Job Hunt from Windows asks about it too.
- **The connection to your phone can be encrypted** on your own Wi-Fi: Settings, Connections, Job Hunt on your phone,
  **Encrypt it**. Phones added over Wi-Fi before have to be added again. Through Tailscale it always was.
- **Works better outside Canada.** Employers get their site and logo on their own country's addresses, pay is read in 57
  currencies, and files are in your country's English. Job sites are suggested for ten more countries. If Job
  Hunt has no list of the towns around your city, it asks Claude once. A city of the same name in another country is no
  longer taken for yours, and employers whose names aren't in Latin letters are no longer left out.
- **Getting started is easier.** The first step can install Claude Code and open its sign-in. The installer says before it
  starts that you need your own paid Claude plan, and what goes to Claude.
- Windows shows Job Hunt's name and version for the program itself. Signing the installer is prepared, and needs its owner
  to apply for it.

## 26.12.66

A security check of the whole program. What it found is fixed here.

- **Your keys and passwords are locked** with your Windows account: the Claude key, the mail password, the Google
  sign-in, the calendar's address, the phone topic, the VPN file and the keys for job sites. Before, anyone who got hold
  of Job Hunt's data file could read them. Existing ones are locked the first time this version starts.
- **Saved copies no longer hold keys or passwords**, and they are taken out of the copies you already have. If your copies
  are in a folder that syncs or that others can open, a notice says which keys are worth replacing. After moving to a new
  computer you connect Claude, your inbox and the job sites once more.
- **Claude is not told who you are when it searches the web.** Your name, e-mail address, phone number and links are left
  out, and it can no longer open any address it likes while it has your CV in front of it.
- **Phone access answers only your home network and Tailscale**, even if your router lets the internet in.
- **Your mail password goes only to the mail service you typed it for.** Change the service's address or your e-mail
  address and Job Hunt asks for the password again.
- **Phone notices need a secure address**, except for a server on your home network.
- **Built with the newest Go and libraries**, which close holes known in the older ones. From now on a version with a
  known hole that Job Hunt can reach is not published.
- **You need your own Claude plan.** The first step says so plainly: Job Hunt doesn't come with Claude.
- **What is sent where** is written down in full. The link is in the first step and beside the data folder, under
  Settings, This computer.

## 26.12.65

- **Employers' logos no longer use up your Claude plan.** They are found for free: from the posting, the employer's own
  site, a list of large employers Job Hunt now carries, and a free company lookup. Many that were missing now show, such
  as RBC, BMO, OPG and SickKids, and employers without a logo are looked for once more after this update. The few left
  over are asked of Claude together, at most one small request a day to the cheapest model, and each employer only once.
- **A limit on how much Job Hunt asks Claude in a day**, also with a Claude subscription. It starts at 400 requests. At
  the limit, Job Hunt stops reading new roles by itself until midnight. It still finds them, reads replies in your inbox
  and does what you press, up to twice as many requests. Change it under Settings, Connections, Claude.
- **You are told when something is off**: when Claude is asked far more than on an ordinary day, or when most requests
  fail. Once a day at most.
- **Claude Opus 5.6 and Sonnet 5.6** can be chosen, at the same prices as 5.5. Your choice stays as it is until you
  change it. With a subscription they need the latest Claude Code.

## 26.12.64

- **Job Hunt no longer fills your computer with Claude's records.** Claude Code kept a file for every request Job Hunt
  made. They grew to hundreds of thousands and slowed the Claude app to a crawl. No such file is kept any more.
- **A posting Claude can't read is no longer sent to it over and over.** It was tried again every half minute, for
  good, which also used up your Claude plan. Now it is tried six times over about two days, then kept without a score
  for you to open. If every posting fails, Job Hunt stops after a few and waits.
- **Searching no longer gets stuck when your Claude plan runs out.** It could stay "busy" until Job Hunt was restarted.
- **No reply is skipped.** If a message from an employer couldn't be read the first time, it was never looked at again.
  Now it is tried again, and after three tries it waits for you under Replies.
- **What you change while Job Hunt is working stands**: turning your inbox off, pausing for a few days, editing a
  letter, choosing another CV.
- When you change your CV while Claude is out of usage, the roles to score again wait for it. They were dropped before.
- One lead Claude can't make sense of no longer holds up all the others.
- A posting that disappears from an employer's page and comes back is open again.
- A yearly salary that also names the hours of the week is read as a yearly salary. "$95,000, 40 hours per week" was
  taken for $197 million a year, so it came first when sorting by pay and got past your pay floor.
- Phone notices without details no longer carry the posting's address, which names the employer.
- Pressing Send twice quickly sends one message. A saved draft or a saved copy of your data is only replaced once the
  new one is there.
- The code you scan to connect your phone uses your Wi-Fi address, not one that only exists inside the computer.

## 26.12.63

- **Use Job Hunt from the Claude app.** Ask the Claude app on this computer about your roles, or have it add and
  change them. Switch it on under Settings, Connections, Job Hunt in the Claude app. If the Claude app was set up with
  Job Hunt Classic, the same switch gives this Job Hunt its place.
- It follows the same rules as Ask Claude here: removing something, closing a role, sending mail or adding a web
  address waits for your OK in Job Hunt.
- In Task Manager it is called "Job Hunt connector for Claude", so it can't be mistaken for Job Hunt itself.

## 26.12.62

- **No more leftover tabs in Windows.** When Job Hunt read a job site in a hidden Edge and had to stop it early,
  Windows kept an entry for that tab until it was restarted, and these could pile up into the hundreds. Hidden tabs
  are no longer listed with Windows at all.

## 26.12.61

- **Michael Page is searched properly again.** When it had no jobs for one title, Job Hunt took that for a page that
  had moved and left the whole site alone for a day. Now it carries on with your other titles. The same goes for any
  other job site that answers this way.
- **Progress opens faster**, most of all once Job Hunt has seen many thousands of postings.

## 26.12.60

- **The old app is now called "Job Hunt Classic"** instead of "Job Hunt Old": in its shortcuts, in Windows' list of
  apps and everywhere Job Hunt mentions it. This one stays "Job Hunt". Nothing else about the old app changes.

## 26.12.59

- **Full searches no longer get skipped.** When a full search came due, Job Hunt could go on missing it until it was
  restarted, and ran only quick checks. Whether that happened depended on the moment the app had started. A search
  missed this way runs as soon as this version starts.

## 26.12.58

- **Quick checks now search LinkedIn and Indeed through Apify**, about once an hour, if you have those
  switched on. LinkedIn is asked for all your titles in one go, Indeed for three titles at a time. Before,
  Apify was used on full searches only.
- **Fewer postings are paid for twice.** LinkedIn through Apify is asked for what is new since each title was last
  searched, and a little before, where each full search used to ask for the whole day again. What a scraper
  had found when it stopped part-way is kept. The most postings
  a title may bring, which LinkedIn's usual scraper had stopped heeding, holds again (100).
- **A monthly spending limit for Apify**, $25 unless you change it, on the Apify cards under Settings,
  Searching. Job Hunt asks Apify what was used. When spending runs ahead of the month, quick checks ask
  less often; at the limit nothing more is asked until Apify's next month.
- **Quick checks read Workday boards and careers pages** of employers you follow: up to six each time, each
  about once an hour. They were read on full searches only.
- **New source, off until you save it: Employers' career sites through Apify.** Postings straight from
  employers' own hiring systems, including employers you don't follow. It is asked once a day for at most 50
  postings, which costs up to 60 cents a day and counts towards the limit.
- "Where roles turn up" on Progress shows how many applications and interviews came from each source.

## 26.12.57

- **Jobs that 26.12.56 hid come back.** It took some different jobs for copies of one: with contract work
  ruled out, "Tax Manager (Contract)" was set aside and "Tax Manager (Permanent)" at the same employer went
  with it. "Contract", "Temporary" and "Part-time" now keep two titles apart, and so do C++ and C#. The next
  three full searches look a week back, so hidden jobs that are still listed come in.
- **An old copy no longer blocks a fresh one.** When one source's copy was set aside (too old, another
  place, pay under your floor), a copy that clearly says otherwise is now let in. A copy that only leaves the
  pay out is not, and a role you said no to stays closed.
- A role you said no to also stays closed when its title is in another script, such as Chinese or Arabic.
- The computer stays awake while follow-ups, thank-you notes, interview preparation and documents are being
  written, also when a quick check found the role.
- "Where roles turn up" on Progress no longer counts roles that were set aside, so "Only here" is what a
  source really adds. Copies already saved as two roles still count as two until they fall out of the period:
  the 7-day view is right soonest.

## 26.12.56

- **"Where roles turn up" on Progress counts the same job once.** It was making most sources look as if
  they found jobs nobody else did, for three reasons, all fixed:
  - The same posting reaching Job Hunt a second way under the same job key (an Indeed job found through
    Apify and then in an Indeed alert, or through the connector) wasn't noted as seen there too.
  - Two copies of a job matched only when the title was written exactly the same. Now "Sr." and "Senior",
    "Mgr" and "Manager", and "(Hybrid)", "Full-time" or the town on the end of a title don't keep two
    copies apart. Any other word still does, so "Senior Tax Analyst" and "Tax Analyst" stay two roles.
  - Job alert e-mails showed as one row per site ("Alert:indeed", "Alert:linkedin"), and the sources with
    keys had their inner names ("Jsearch", "Serpapi"). Now they read "Job alert mail", "Google for Jobs" and so on.
- The table has a new column, "Good fits only here": of what a source alone found, how many fit you 70 or
  more. That's the number to look at when deciding whether a paid source earns its keep.
- Only jobs found from now on are counted the new way, so give it a week or two before judging a source.
- Because copies of a job now match more often, a role you said no to also stays closed when it turns up
  again with its title written differently.

## 26.12.55

- **Click the version number** at the bottom left and Job Hunt looks for a newer version there and then,
  says what it found, and opens Updates with what changed in the version you have. Before, it only opened
  Settings, This computer, and did nothing when you were already there.
- Under "What changed in each version", each change is one item again instead of being cut at every line.

## 26.12.54

- **The computer can sleep again.** Under "Keep this computer awake", the usual choice kept Windows awake
  for every small job, and the check for new postings every 20 minutes was one of them. Each check reset
  Windows' sleep timer, so a computer set to sleep after 15 or 30 minutes never did. Now only full searches,
  preparing documents, installing an update and the other long jobs hold it awake, and none for more than two
  hours. The choice is now called "During full searches and writing". "Always" still means always.

## 26.12.53

- **Indeed through Apify.** A second way to search Indeed, for when the Indeed connector of your Claude
  account doesn't answer. A scraper on Apify runs Indeed's own search for each of your titles and hands
  back every posting with its whole description; it needs nothing from your Claude account. It is under
  Settings, Searching, Keys for job sources. If you already use LinkedIn through Apify, leave the token
  empty and press Save: the same token is used. Then press Test, which runs one real search for 10
  postings. With the usual scraper (curious_coder/indeed-scraper) 1,000 postings cost about 10 cents,
  taken from the same Apify credit as LinkedIn through Apify. Another scraper can be named in the card.
- A posting found this way is the same role as one from an Indeed alert, the connector or the side panel.
- When Apify will not take a search or has no scraper by the name given, both Apify cards now say so in
  Apify's words instead of "couldn't be reached".
- Under VPN for blocked sources, the Apify line now covers both LinkedIn and Indeed through it.
- Not tried against Apify itself from here: that needs your token. The first Test on your computer is the real check.

## 26.12.52

- "Tick top 5" is gone from Today. The box on each section line and the one at the top do the ticking.

## 26.12.51

- **Tick a whole section on Today.** Each section line (Ready to send, Worth preparing, People and
  follow-ups) has its own tick box and says how many rows it holds. The box takes every row under it,
  the ones you have not scrolled to yet included. The box at the top takes the whole list.
- **People and follow-ups can be ticked too.** The bar above the list offers only what fits the rows
  ticked, each with how many it is for: prepare, write the notes and follow-ups, I sent them, I applied,
  close as no reply, let them go, not for me. Writing still only writes: you read each one and send it
  yourself. A reply or an interview is still opened one at a time.
- If one row fails part way, the rows already done are unticked and the rest stay ticked to try again.

## 26.12.50

- **Rework a CV.** Under You, Your CVs, each CV has a Rework button. Job Hunt goes through the CV
  job by job and says each one again: one or two sentences on what the job was, then what you built
  or fixed there with what came of it, the biggest first, each number beside the work it measures.
  A summary made of adjectives is said in plain sentences made of its own facts.
- **The list of competencies goes into the jobs.** Where a job already shows a listed competency,
  the job uses the list's own words for it, and the list becomes a short block of the tools,
  systems and qualifications that screening software searches for. Nothing the list held is lost:
  a term no job says stays in the block.
- **Jobs that ended more than ten years ago are left off**, switchable one by one. The two most
  recent jobs always stay.
- **You see every change first.** Each job, the summary and the skills block are shown as they are
  beside as they would be, with a switch, and the whole CV as it would read is under them. A job is
  offered only when every number and every name in capitals in it is still there afterwards and no
  number was added; what fails that is sent back once and then dropped.
- **Your CV as it was is kept.** Make this my CV makes a new form that takes the old one's name,
  titles, words and letter style. The earlier form is listed under Your CVs for the roles you
  already applied to, which keep exactly the CV they went out with, and Use again goes back to it.
  Roles waiting to be sent are scored and written again from the form in use; an edit of your own
  to a tailored line stays where that line was not reworded.
- **What only you can say is asked, never written.** Where a business you founded or a job ended
  and the CV does not say what became of it, Job Hunt asks on Today (two questions at most). Your
  answer is kept as a fact and shown to you as a line for the CV before it goes on.
- Tailoring for a role keeps a line that says what was done and then what came of it in that order.
- For a role not yet sent, the tailored CV, the letter, the screening check and the answers a form
  asks for all read the form in use, so a job left off is left off everywhere.

## 26.12.49

- **Cover letters are short and to the point.** A new letter is now 80 to 130 words in a few plain
  lines: who you are for this role and the fact that shows it, what your work was in the role's own
  terms when your background is in another field, where you are, and that you would be glad to talk.
  No bullets, no bold.
- **No more "Dear Hiring Team".** The short letter opens with the name of the person the posting
  names, or with no greeting at all, and is addressed to the employer alone.
- **The longer layouts are still there.** Standard, Formal, Short with bullets and Warm can be chosen
  under You, What it does by itself, Letters and follow-ups, for one CV, or for any one role on its
  page. If your letters were on Standard you are moved to the short style once; choosing Standard
  again sticks. Letters already written stay as they are until you ask for them again.
- **Writing that reads as a person's.** What is written under your name (letters, follow-ups, notes,
  the case to a hiring manager, CV edits, answers to a form's questions, replies to mail) now follows a list of what readers have learned to
  spot as machine-written: stock words such as "leverage" and "spearheaded", "not just X but Y",
  things grouped in threes, a clause tacked on to say what a fact shows, dashes used as pauses. The
  list comes from Wikipedia's page "Signs of AI writing" with the stock phrases of job applications
  added. A letter that still has one is sent back once to be written plainly.
- **Your move, said plainly.** Once your arrival date has passed, a letter can say you have moved.
  Under You, Name, place and right to work, a new tick box says you moved with your family; a short
  letter may then say "with my family" and never more than that (no ages, no children, no reasons).
  It is off until you tick it.

## 26.12.48

- **The phone shows what Job Hunt is doing and how far along.** After "Search for new roles now", or
  anything else that takes a while (preparing a role, writing follow-ups), a line just above the tabs
  names what is running and the step it is on, with a bar and a percentage. It stays there on every
  page until the work is done, then says it finished and brings the list up to date.
- It looks only while something is running, and again when you open a page or press a button.

## 26.12.47

- **Every role is on the phone.** The phone's pages have a Roles tab: all the roles Job Hunt has
  found, not only today's. Find one by title or employer, pick which ones to see (all open, worth a
  look, ready to send, applied, in conversation, interview, offer, saved for later, set aside, not
  interested, ended)
  and put the newest, the best fit, the fewest applicants or the employer's name first.
- **It is one list.** Thirty roles come first and more appear as you scroll; the search and the two
  choices stay at the top. Opening a role and coming back puts you where you were.
- **Set aside shows every role it counts**, on the computer and the phone. Roles Job Hunt set aside
  before it had read them were counted in "Set aside" but left out of the list.
- The phone's six tabs keep their words on one line on a narrow screen.
- A paired phone can now ask for the list of roles. It still cannot add, change in bulk, tidy or
  export them.

## 26.12.46

- **Forms are filled in on an iPhone or iPad through a shortcut, as the old Job Hunt did.** With an
  application form open in Safari you tap Share, then Fill with Job Hunt. It types in your details and
  Job Hunt's answers to the form's questions, adds each job and school where the form wants them again,
  attaches your CV and letter, and stops. A box at the foot of the page says what was filled, what
  needs a check and what is left for you. You read it and press Submit yourself.
- **You make the shortcut once.** On the phone, Add, then "Fill in forms on this phone", gives the steps
  and makes the shortcut's two links. It is four actions: fetch the first link, run it on the page,
  send what it read to the second link, run what comes back. Safari only: Apple lets a shortcut touch a
  page in no other browser. Make the links with Job Hunt open at the address you will apply from (the
  Tailscale one works at home and away). No extra app is needed, so the Userscripts steps for an iPhone
  or iPad in the last version are gone; you can remove that app if you installed it.
- **The page itself never calls your computer.** The old shortcut put a script in the page that called
  Job Hunt, which needed a secure web address for the computer. Now the shortcut does the fetching and
  the page calls nowhere, so it is built to work at the same address the phone's pages use: your home
  Wi-Fi, or Tailscale switched on.
- **What a phone can now fetch.** Until now a paired phone could look and do a few things to a role.
  The shortcut's two links are a second key for that phone, and with them it is given, for the one form
  it is run on: your contact details, your work history and pay floor where the form asks for them,
  Job Hunt's answers, and the CV and letter of that role. The links are shown once, kept only in the
  shortcut, and end when you make new ones, remove the phone or turn phone access off.
- **A letter never goes into another employer's form.** The form is taken to be for a role when its
  address is that role's posting or application, or when you opened the role on the phone in the last
  45 minutes and the page's title or address holds the employer's whole name. Otherwise only your own
  details go in, and the box says so.
- **Lists that only show their choices when opened** are read while there is time (Safari gives a
  script a few seconds); the rest are read while filling, and the box then asks you to run the
  shortcut once more for them.
- Not tried on a real iPhone or iPad from here: it is checked in a browser against the same practice
  forms as the side panel. The steps follow Apple's guide to these two actions. Settings, Debugging on
  the computer shows how far each run of the shortcut got.
- On Android nothing changes: the add-on test from the last version is still there.

## 26.12.45

- **A first step towards filling in forms on a phone.** A phone's browser can't take the side panel, so
  an add-on is to do the same job: Userscripts in Safari on an iPhone or iPad (Apple lets only Safari
  take add-ons), Tampermonkey in Firefox on Android. On the phone, Add now has "Fill in forms on this
  phone": the steps for the phone in your hand, and a button that makes its link to install Job Hunt's
  script from.
- **This version is a test and fills nothing in.** Once installed, the script puts a box at the foot of
  example.com, and of the hiring systems' pages, saying whether it reached Job Hunt on your computer,
  whether a file came through whole, whether it could send something back, and whether the browser lets
  a file be attached to a form. Nobody could say beforehand whether a phone's add-on is allowed to
  do that from a job site's page, and the answer decides how the filling is built, so it comes first.
- **What the script can ask Job Hunt for:** a hello, a test file and a count of what it sent, and
  nothing of yours. It has a key
  of its own, of which Job Hunt keeps only a fingerprint. Making another link, removing the phone or
  switching phone access off ends it, and a page's own script can't read what it is sent.
- **Copy works on the phone's pages.** A phone reaches Job Hunt by a plain address, where browsers give
  a page no clipboard of the newer kind, so every Copy button said it couldn't. They now copy the older way.

Tried in a desktop browser dressed as an iPhone and as an Android phone, with a stand-in for the add-on,
on a page with the strictest rules about scripts. Not on a real phone, and not with the real add-ons:
that is what the test is for.

## 26.12.44

- **One "Sign in with Google" for your inbox and your calendar**, as the old Job Hunt had. Under
  Settings, Connections there is one button. Press it, choose your account on Google's page, tick the
  two boxes, and replies are noticed and interviews are kept in Google Calendar. No app password, no
  address and no mail server to type.
- **Nothing to make in Google Cloud Console**, when the release was built with Job Hunt's own sign-in
  key: the last line of each release's notes says whether it was. Without one, the screen shows the
  steps for making a key of your own, once; that key now covers the inbox as well as the calendar.
- **What Google's page will say is said first.** Beside mail, Google shows "Read, compose, send and
  permanently delete all your email from Gmail". It has no smaller permission for reading an inbox
  this way. Job Hunt goes on opening the inbox read-only and deletes nothing; drafts, labels and
  sending stay switches that start off, and a message goes only when you press Send on it.
- **Only what you tick is switched on.** Tick one box and that part works; the last page and the
  screen say what was left out and how to add it.
- **If Google ends the sign-in**, the inbox says it is not being read and a notice goes under the bell,
  rather than replies quietly going unnoticed.
- **Coming from the old Job Hunt it is one press, not none.** The old sign-in is not taken over: it
  also opened your Drive, which this Job Hunt does not ask for, and its permission for mail is not
  the one this way of reading needs. A notice under the bell says so once.
- **An app password still works**, under "Another mail service, or an app password instead" on the
  inbox's row, which now says what an app password is. An inbox already read with one is left as it
  is, and so is a calendar signed in with a key of your own.

Tried against stand-ins for Google and for its mail server, on this side only. Signing in to Google
itself needs a real account, so that part is not tried until someone presses the button.

## 26.12.43

- **More employers show their logo.** A logo is the icon of the employer's own website. Some sites
  name an icon that isn't there, or none at all, so the employer got its initials although its logo
  is at the top of its own page. Job Hunt now takes that picture when a site has no icon it can use:
  the one the page declares as its logo, or the first picture called a logo in the bar along its top
  (never a social network's or a client's), and only one that suits a small white square. A line of
  lettering much wider than tall can't be read at that size, and a white logo made for a dark bar
  can't be seen, so for those the initials stay.
- **Employers marked "no logo" are looked for once more.** "None found" stood for a week, and the
  website found for a name (or "none") was kept, so an employer that missed once kept its initials.
  Both are set aside once with this version.

Some will still show initials: an employer whose website can't be told from its name, and a site with
no picture of its own to take. Tried on a handful of real employers' sites; the rest with made-up ones.

## 26.12.42

- **Job Hunt on a wide phone screen** (a phone unfolded, a tablet): the page's name, the button that
  loads again and the five tabs keep to the same column as the cards. They were at the far edges of the
  screen, away from everything else.
- **A phone page left open brings itself up to date.** A tab left open on the phone went on showing the
  pages of the Job Hunt that was running when it was opened, even after the computer had taken a newer
  one. Coming back to the tab, or pressing the button that loads again, now fetches the newer pages,
  unless something typed isn't saved yet. This starts with this version: a tab opened before it needs
  one reload by hand.

Checked at 320, 390, 700 and 1000 wide in a desktop browser, light and dark; not on a real phone.

## 26.12.41

- **The inbox and Google Calendar you set up in the old Job Hunt come over.** Job Hunt looks in the old
  app's folder once and brings what it can: the inbox's address and how often it was read, the hours
  you take interviews in, and, if you made your own Google sign-in key for the old app, that key.
  Interviews the old app already put in Google Calendar are taken over where they stand, so nothing
  is entered twice. A notice under the bell says what came and what is left for you. Two things cannot
  come: the inbox is now read with an app password, which only you can make (Settings, Connections,
  "Your inbox"), and it stays off until you do; and Google asks you to press "Sign in with Google"
  once more, because this Job Hunt asks for the calendar only. If the old app signed in with the key
  that was built into it, that key cannot come, and the notice says so.
- **What you are typing stays when the page draws itself again.** Opening the Claude panel, changing
  the window's size, or something arriving in the background drew the page afresh and emptied any box
  you were typing in; a section you had opened closed again. Both now stay as you left them. A box
  you have just sent is drawn fresh.
- **Settings said things that weren't so.** With searching paused, "Search times" said On; it now says
  Paused. With sample answers instead of Claude, the Claude row and the first-run page said
  Connected; they say Sample answers.
- **The side panel named a screen that no longer exists** when pairing ("open You, then Connections").
  It now says Settings, Connections, "Getting it and pairing".
- The numbered instructions under Settings, Connections were drawn as a box with a border; they are a
  plain numbered list again.
- On a role, the "Your CV" heading was squeezed to one word a line with the Claude panel open; the
  buttons now go under it instead.
- The notices and what the find box found could lie on top of each other; opening one closes the other.
- An empty stage or closed list under Roles says so and offers "Show every open role", instead of
  "Roles appear as Job Hunt finds them".
- On the board, "Posted 2 h ago" and "3 applicants" each stay whole when the card is narrow.
- "Searching these titles" under Career path looked like a button but did nothing; it is a tag. The
  link beside each coming entry in the calendar was drawn as the main button on every line; it is an
  ordinary button.
- The first-run page shows its fourth step from the start, faded until your CV is read, so "Four
  things" is four.
- Settings, Debugging no longer runs off the side of a narrow window. A switch that is on, and the
  count beside Roles in the light menu, use the same solid colours as the rest.

The bring-over was tested with a made-up old folder, not with your real one. Nothing was tried on Windows.

## 26.12.40

- **Job Hunt on the phone has the same look as on the computer.** The phone's pages had their own
  older colours and a typeface the phone didn't have, so they fell back to whatever the phone uses;
  the words on buttons came out small, and tapping a box to type made the iPhone zoom in. They now use the program's own typeface, colours and corners, in light or dark
  as the phone is set. Everything typed in is large enough that the iPhone no longer zooms, and
  everything pressed is a thumb high.
- **Today on the phone is grouped as on the computer**: They are waiting, Ready to send, Worth
  preparing, People and follow-ups, with the four numbers on top. A tag says what a row asks only
  where a group holds more than one kind. A person on Today now opens that person.
- **A way back.** A role or a person has "‹ Today" (or wherever you came from) along the top, and going
  back lands where you were in the list. The page's name shows along the top once its heading has
  scrolled away.
- **A role on the phone** says the place and pay the short way ("Toronto, ON · Hybrid · C$110k–150k"),
  names its groups of buttons, and shows the letter as it prints, without the asterisks, with
  "Edit the letter" to change the words. "Copy" copies it without the asterisks too.
- **Interviews on the phone**: "Join" is the main button only within a day of the conversation.
- **The tabs along the bottom have their pictures.**
- The phone says things the computer's way: "under 25 applicants", "Shares your roots", and pairing
  is under Settings, Connections, "Job Hunt on your phone".
- **The words along the top of the computer's pages stand on one line.** "Today", the date beside it
  and the numbers were each centred in the bar, which put the larger title a pixel or two lower than
  the rest. They now share one baseline, on every screen.

Not tried on a real iPhone: the phone's pages were checked at iPhone sizes in a desktop browser.

## 26.12.39

- **Settings no longer shows the page's own markings as text.** Under Connections, a connected side
  panel read "Connected <span class="rel" title=…>11 days ago</span>". The same mistake was in the
  inbox and Google Calendar lines there, and in "What holds your fit back" on Career path. All five
  now read as they should ("Connected 11 days ago"), and a new check stops it coming back anywhere.

## 26.12.38

These change screens you approved earlier, so they now differ from the pictures in `design/mockups`.

- **A role's row carries its next step, by the same name everywhere.** On All roles and Fresh now
  every row said "Review", which only did what pressing the title does. Rows now say "Open and
  fill" or "Prepare", as on Today. A role with nothing to do next (applied, interviewing) has no
  button; its title opens it.
- **A shorter filter bar on All roles.** The "Filter" button is gone: the drop-downs already acted
  at once, and what you type applies when you press Enter or click away. The two spreadsheet
  buttons are one "Save as a file" menu, and "Add a role yourself" is "Add a role". It fits on one
  line.
- **A page about one thing says where Back goes instead of its title twice.** A role, a person, an
  employer, an interview, a lead and a reply show "‹ Roles" (or wherever you came from: "‹ Today")
  at the top left. The title is in the card just below; once that scrolls out of view it appears in
  the bar after all, so the screen always says what is open, once.
- **Your letter reads as it will print.** The box showed asterisks around the words that print in
  bold. It now shows them bold, with real bullets, and "Edit the letter" opens the words. What you
  type there is kept if the page redraws before you save.
- **Filters with nothing under them are left out** on All roles, People and an employer's
  postings, as Today already did. The one you chose always stays.
- **Small repeats removed.** Today's "Next up" card no longer ends with the counts the top bar
  shows. Interviews has no "List | Calendar" tabs (Calendar is in the menu, one line down); "Add a
  conversation" sits on the Coming up card. A source that needs a key says so once, not three
  times.
- **Progress: the "By level" table's first column is headed "Level"**, not "Where".

## 26.12.37

- **"Fresh now" shows one number everywhere.** The menu and the other tabs counted the last day;
  the Fresh tab listed the last two days, so one said 3 where the other said 4. Both now mean the
  same thing: read roles posted or first seen in the last two days. When there are more than the
  tab lists, it says so and links to all of them.
- **A person's row on Today names their employer once.** It read "Cedar & Pine Advisory · Partner ·
  Cedar & Pine Advisory".
- **Places are shortened only when it is safe.** The country is dropped only after a province or
  state Job Hunt recognises, so "Toronto, Montreal, Vancouver" keeps all three cities, a line with
  several places is left as written, and "(Hybrid)" at the end stays. A place that is only
  punctuation no longer leaves a stray dot.
- **Today's tag comes back when a filter still mixes kinds.** Under "Follow up", a row to chase and
  a row to close as no reply are different things, so each says which it is.

## 26.12.36

- **Today no longer says "Send" on every row under "Ready to send".** The tag on each row repeated
  the line above it. It is gone wherever a section line or the filter you chose already says what
  the rows are, and the title gets the room. It stays when you sort the list by a column, because
  then kinds are mixed and nothing else says which is which. "Tick top 5" moved beside "Role".
- **Places read the way you would say them.** "Toronto, Ontario, Canada" shows as "Toronto, ON" and
  "Old Town, City of Toronto" as "Old Town, Toronto", in every list and on a role. Each source
  writes places its own way; the full words are still there when you point at one.
- **Today's four filter drop-downs stay on one line,** and move down together in a narrow window.
  Before, the last one could drop to a line of its own.
- **"Searching is paused" is said once per screen.** On Sources, Employers and Titles it was in the
  tab bar and again in the card right under it.
- **Spacing and text sizes come from one scale.** Gaps of 3, 5, 9, 12 and 16 pixels and a dozen
  one-off heading sizes became the nearest step, so things across the screens moved by a pixel or
  two and now line up with each other. Of the 945 styles written into single places, 568 are gone.

## 26.12.35

- **The new look, on every screen.** This is "Crisp", the one you picked from the four. Buttons,
  fields and cards have a fine edge and a soft shadow instead of a grey outline, on a white page.
  The main button carries your colour; the button on each row of a list stays quiet so the rows
  read first. States (Send, Prepare, Follow up) are small flat tags, and filters are plain words
  that light up when chosen. Headings and column names are written in ordinary letters, not
  capitals. Today's "next up" card has the one wash of colour in the app.
- **The same letters on every computer.** Job Hunt now carries its own typeface (Geist, free to
  use; its licence is inside the program). Before, it asked for a typeface most PCs don't have and
  fell back to whatever Windows offered.
- **Dark and every look option still work.** Dark has its own version of the new look. Your
  colour (blue, green, plum, slate), the light or dark menu, roomy or compact lists and boxed or
  open pages are all kept; buttons are a little shorter than before in every one of them.
- **The look is now written down in one place.** Every colour, text size, space, corner and
  shadow has a name in one file, and a check fails if a new one is added anywhere else. This is
  what stops screens drifting apart again. The pages still hold many one-off sizes and gaps from
  before; they move onto the names over the next versions, a few screens at a time.
- Not changed yet: the phone pages and the browser side panel keep their old look for now.

## 26.12.34

- **Corners match.** Every button, field, drop-down and menu button now has the same corner, every
  card and pop-up list the next size up, and small tags and logo tiles the size below. Before, the
  small drop-downs beside a row of buttons were rounder or squarer than the buttons, and the sizes
  across the screens were a dozen different numbers. The small drop-downs are also the same height
  as the small buttons.
- **"Sources" means one thing.** The list of every job source, and how each is doing, is under
  Roles → Sources. The row in Settings is now called "Keys for job sources", because keys are all
  it holds, and it says where the list is.
- **The button beside a source that isn't set up says what it needs.** "Add its key" for a source
  that needs a key, "Connect your inbox" for job-alert e-mails (it opens the inbox setting, not the
  keys), and "Set it up" for Indeed.
- **All roles says "Review" too.** The last version said every list did; that list still said
  "Review and apply" and "Open".

## 26.12.33

- **The menu ends with You and Settings.** They sit at the foot of the menu under a line, and the
  group above them is now called "How it is going" (Progress, Career path). Before, a group headed
  "You" held an item also called "You", with Settings beside it.
- **One name for each action.** Going to the employer's site is "Open and fill" wherever your CV
  and letter are ready, and "Open the posting" before that; a small arrow marks every button that
  leaves Job Hunt. Opening a role inside Job Hunt is "Review" in every list.
- **The steps on a role read 1 to 5 in one line.** A finished step turns green and keeps its
  number. Step 4 opens the employer's site and step 5 is the "I applied" button; they were only
  labels. Posting and History sit apart at the end as look-ups.
- **Sources tells resting from broken.** A source that asked Job Hunt to slow down, or has no
  requests left for now, shows "Resting until" with the time, in grey, and has no button to try it
  early. A refused key, changed pages or a country turned away still say "Not working". The top of the page is one line
  of short labels (paused, how many are not working, how many are resting), and the row buttons
  are plain: "Show the 5" and "Try again". The Sources tab counts only what is not working.
- **Settings, This computer: one choice to a row.** Start with Windows, Windows notifications,
  staying awake, waking for searches, the browser, the morning summary, installing new versions
  and light or dark are each changed where they stand, with a switch or a list, and saved at once.
  The row that held six of them behind "Change" and a Save button is gone.

## 26.12.32

- **A bigger plan reaches further in each search.** How many of your titles and places a search
  asks a keyed source now follows its daily number: half the day's number is shared among the
  full searches (at least 8 each) and quick checks ask up to a fortieth of it (at least 3). On
  Adzuna's paid licence at 200 a day that is 33 per full search and 5 per quick check, where it
  was 8 and 3. Put in what your licence allows and the searches follow.

## 26.12.31

- **Adzuna has a Plan: Test key or Paid licence.** On a paid licence Job Hunt asks Adzuna up to
  200 times a day, as it did before; on the test key, 25. Choose it under Settings, Searching,
  More job sources, Adzuna. A number you typed yourself stays whichever plan you choose.

## 26.12.30

- **Google for Jobs through SerpApi**, a new source under Settings, Searching, More job sources.
  It reads the same Google for Jobs listings as JSearch, on a SerpApi key. SerpApi's free plan
  gives 250 searches a month, so Job Hunt asks it at most 8 times a day, on full searches only.
  Use it instead of JSearch or beside it: a job found through both is one role.
- Sources that need a key are no longer all called free; each says what its plan allows.

## 26.12.29

- **Adzuna is no longer called free.** Its developer key is for testing: a few hundred requests,
  then Adzuna asks for a paid licence. Job Hunt now asks it at most 25 times a day instead of 200,
  so a test key lasts. A limit you set yourself stays as it is.

## 26.12.28

- **Stop Job Hunt is a row of its own** under Settings, This computer, Running here, no longer
  inside Data folder.
- The Settings menu no longer has an "About you" entry that looked like a fifth group: a line under
  the groups says your details, CVs and what you look for are under You.
- Changing light or dark, the colour or the lists updates the Look row's summary at once.

## 26.12.27

- **You and Settings are two menu items again.** You holds everything about you: your details,
  CVs, what Job Hunt knows, answers for forms, Arriving, and what you look for and want (titles,
  places, what matters, hard limits and pay). Settings holds how Job Hunt works: Searching (job
  sources, VPN, search times), What it does by itself, Connections and This computer. Old links
  still land in the right place.
- **This computer is rows like the rest.** Updates, the data folder, the look, CVs and letters as
  files, saved copies, Job Hunt Old, what changed and the debugging page are each one row with a
  summary, opened in place. Rows with nothing to change say Show.
- Find a setting in Settings also finds what is under You and takes you there.

## 26.12.26

- **Settings is one place, in five groups.** The menu item is now Settings, with About you, The
  search, What it does by itself, Connections and This computer down the side, and one Find a
  setting box. Old links still land in the right group.
- **The search holds what Job Hunt looks for, where and when:** titles, places, what you want,
  hard limits, more job sources, the VPN and search times. The lowest salary and Never show now
  sit with the hard limits. The fit a role needs, and letters and follow-ups, are under What it does
  by itself; the browser side panel is under Connections.
- Rows are grouped in cards with a line on what each card is for, and a blue Set up marks what
  isn't set up yet. With the Claude panel open, the groups become tabs across the top and the
  columns stack.

## 26.12.25

- **Eluta and Himalayas keep up with a long title list.** Like Job Bank, they are asked your titles
  put plainly ("Senior Tax Technology Manager" becomes "Technology Manager"), six at most for
  Eluta and four for Himalayas. With dozens of titles, each still comes round within a day or two,
  and Eluta's Oshawa and Burlington searches come up every second search or so.

## 26.12.24

- **Eluta covers the whole GTA.** Eluta searches about 50 km around a town, so for your first two
  titles Job Hunt now also asks it about Oshawa and Burlington, the edges of the Toronto area.
- **Jobgether and NoDesk show jobs open to people in Canada.** The suggestions now read each
  site's "Remote jobs in Canada" page, and Jobgether names each job's employer.
- **Talent.com shows each job's own town**, so ones outside your area are set aside before Claude
  reads them.
- Hiring Cafe is no longer suggested: its search can't be limited to Toronto and showed mostly
  United States jobs.

## 26.12.23

- **Eluta waits when it asks.** When Eluta shows its "User Verification" check instead of results,
  Job Hunt now leaves it alone for six hours and says Eluta asked it to slow down, instead of
  saying its pages had changed. Job Hunt never answers the check itself. Eluta is asked about four
  titles a search instead of six, which makes the check less likely.

## 26.12.22

- **Three more searches, on by themselves.** Job Hunt now also searches **Eluta** (Canadian jobs
  taken straight from employers' own websites), **Himalayas** (remote roles open to people in your
  country) and **We Work Remotely** (remote roles; ones limited to another part of the world are
  left out). Each can be switched off under Roles, Sources. Himalayas shares one allowance with
  everyone who asks without a key, so it is asked two titles a search and rests when it says to.
- **More job sites to add with one click.** Under Roles, Sources, "suggested": Talent.com,
  Wellfound, Dice, Hiring Cafe, Jobgether, Skip the Drive and NoDesk. Each role shows its real
  employer, not the site's name. Talent.com and Hiring Cafe are read in Edge or Chrome on your
  computer.
- Jobillico, Glassdoor, CareerBuilder and FlexJobs could not be read from where this was built, so
  they are not suggested. Any of them can still be added by its address with "Add a job site or
  recruiter", and Glassdoor's job-alert e-mails are read when your inbox is connected.
- A role you said no to stays closed when a remote board shows the same job.
- A site that asks Job Hunt to wait is left alone as long as it asked, not just three hours.
- Job Hunt can now reach sites, Eluta among them, that still use an older kind of secure
  connection.

## 26.12.21

- **Click the icon by the clock to open Job Hunt.** A click or a double click on the icon opens
  the window. Its menu (search now, check the inbox, updates, stop) is on the right button.

## 26.12.20

- **The red number on Roles is the fresh ones.** While fresh roles wait under Fresh now, the
  menu shows how many, in red. With none, it shows how many roles there are, as before.

## 26.12.19

- **Today names what is next.** A card above the list shows the nearest conversation of the
  coming week (or, with none booked, the first reply waiting) with its one button. The list
  below keeps every row.
- **A role's page in tabs.** Why it fits, CV and letter, Check, Posting and History are shown
  one at a time under the heading, each with how far it is. A role that is ready opens on what
  gets sent. People, mail and your notes stay beside every tab.
- **Radar is part of Roles.** One menu entry, with tabs: Fresh now, All roles, Board, Sources,
  Employers, Titles. Old links to Radar open the same tabs.
- **Replies and Interviews use the full width.** "Paste a message" and "Add a conversation"
  open from a button, as on People and Leads.
- **Career path as a ladder.** Each step of a path is on its own line with its pay at the
  right, so pay is no longer broken across lines in a narrow card.
- **A colour of your own.** Settings, The app, How it looks has a Colour row: Blue, Green,
  Plum or Slate, in light and dark. Green, amber and red keep their meaning.

## 26.12.18

- **Light or dark from any page.** A button beside the bell in the top bar switches between
  Light, Dark and Match Windows, and links to the other looks (menu, lists, blocks) under
  Settings, The app.

## 26.12.17

Three looks, each its own switch under Settings, The app, How it looks. They combine, and work
in light and in dark:

- **Menu: Light or Dark.** Light is now what you get: the menu takes the page's own colours, so
  the work in the middle is what stands out. Dark is the menu as it was.
- **Lists: Roomy or Compact.** Compact tightens rows, buttons, the top bar and the menu, so more
  rows show without scrolling. Roomy, as before, unless you choose.
- **Blocks: Boxes or Open page.** Open page drops the grey ground and the boxes; a thin line
  separates blocks. Boxes, as before, unless you choose. A block with a colour of its own (a
  question, a warning), a role's heading and forms keep their box.

Ask Claude to switch any of them, or use "Find a setting".

## 26.12.16

Five changes to the screens, from the proposals:

- **The menu is in groups**: Find, Reach out, Dates, You. Settings shares one entry with You
  ("You and settings"); it was already a tab there. In a narrow or short window a thin line
  stands in for each heading.
- **Today is in sections**: They are waiting, Ready to send, Worth preparing, People and
  follow-ups. Only rows that are ready to act on keep a solid button; "Prepare", "Write a note",
  "Copy note" and "Write follow-up" are outlined. Sort by a column or pick one kind and the
  section lines step aside. The order, the sort header and the filters are as they were.
- **Roles reads like Today**: fit is "87 → 98" instead of two rings, the time is "3 h" and the
  applicant count stands alone. Titles get the room back, and the list no longer sticks out of
  its box in a narrow window. The rings stay on the role's own page.
- **A role shows its steps** under the heading: Why it fits, Your CV, Letter, Check, Open and
  fill, I applied. Done steps are ticked and the next one is marked. Pressing one of the first
  four moves the page to that part; the strip starts and sends nothing.
- **People and Leads use the whole width.** "Add someone" and "Add a lead" are buttons at the
  top that open the same form; the smaller cards sit under the list.

## 26.12.15

Nothing cut short in the lists:

- **Pay shows whole.** The Pay column on Radar, Today and an employer's page is now as wide as
  the longest pay in the list, and pay is said shorter: "CA$121,400–CA$167,500 a year" is
  "C$121.4k–167.5k". On a narrow Roles list a long pay takes two lines instead of pushing the
  table past its card.
- **Fit shows whole** ("59 → ≈65" was losing its last figure).
- **A long title or employer line takes a second line** instead of ending in "…", and the
  "worth knowing" tags wrap when there are three.
- **Radar's fresh list drops columns a narrow window has no room for**, as Today does; pay and
  fit always stay.
- A calendar entry takes two lines in a narrow month.
- The demo's postings now name pay, in the forms job boards use.

## 26.12.14

- **Radar's "Fresh now" shows the same details as Today.** Each fresh role is a row with where
  it is worked, pay, fit now and tailored, when it was posted, how many have applied and what
  is worth knowing (a step up, a closing date, applied there before). The list now takes the
  full width, with recent searches under it.

## 26.12.13

- **The Calendar is back as a screen of its own**, in the menu under Interviews, laid out like
  the old Job Hunt's. "Coming up" lists the next 30 days day by day: interviews and
  conversations with their times, follow-ups that fall due and the days postings close, each
  with its button. Under it is the month at a glance, then the last two weeks folded away.
  "Download for Outlook or Apple" and the calendar's address are at the top. The Month tab
  that was under Interviews now opens this screen, and old links to it still work.

## 26.12.12

- **Keywords are checked for every posting Job Hunt reads, by itself.** Before, the words a
  screening system looks for were counted against your CV only after a CV was prepared for the
  role. Now every role that has been read shows them under "Why": which are already in your CV
  as it is, and which are missing. It costs no Claude request. Once a CV is prepared, the count
  is against that CV, as before.

## 26.12.11

Screens:

- **A role you applied to is half as long.** Once a role is applied to or closed, "What gets
  sent" and "Before you send" fold to one line, "What you sent", and open when you press it.
  A role still being prepared is unchanged.
- **Menus say what each choice does**, under its name, instead of only when the mouse rests on it.
- **What a button does shows when you reach it with the keyboard**, the same words a mouse
  gets on hover.
- **A lead's "Make it a role", "Watch this employer" and "Read it again" each say what they do**
  on the page, and so does the follow-up row on a role.
- **Claude's card for an e-mail says "Send" and "Don't send"**, not "Do it".
- On the phone, one person who knows you is no longer "1 people".

## 26.12.10

Writing to leads, counted and sent from Job Hunt:

- **Send a lead's note from Job Hunt.** With sending switched on for your mail (Replies, the
  inbox card), a lead's note and its one follow-up get a "To" box, "Save as a Gmail draft" and
  "Send". The address Job Hunt found is filled in for you to check. Send asks once more, sends
  that one message from your own address and marks the lead as written to. A first note goes
  once and a follow-up goes once, after it. Claude can do the same: its Send waits for your button.
- **Notes today, against a goal you set.** Leads shows how many notes you sent today, to people
  and leads together. Set "Notes a day" under You, Letters and follow-ups, and Today shows the
  count against it. No goal is set unless you set one.
- **A post nobody has reacted to yet is read as having none.** Before, the side panel left such
  a post as "not known", so the newest posts were not marked Fresh. Checked against an
  imitation of LinkedIn's page, not yet on LinkedIn itself.
- **The demo has a fresh lead** (posted two hours ago, 14 reactions) so the Fresh mark, the
  e-mail lookup and the note can be tried.

## 26.12.9

The rest of what the review of the older code found:

- **Form filling never types into a field you cannot see.** A field made see-through, a pixel
  in size, pushed off the page or folded away inside a box is now left alone. Before, the side
  panel could put your name, e-mail or phone into such a field.
- **The hidden browser reaches only the public internet.** When a job page turns a plain request
  away, Job Hunt opens it in a browser out of sight. Whatever that page redirects to or loads,
  it can no longer open this computer, your router or anything else on your network.
- **"Look for a newer version" only looks.** Asked through Claude or pressed on the page, it no
  longer installs. With updating by itself on, the install still happens on Job Hunt's own
  check, or when you press Install.
- **A first bring-over keeps what it brings.** Roles the old Job Hunt had prepared are no longer
  cleared out moments after being brought over. Clearing them is yours to ask for in Settings.
- **A role you said no to stays closed when it is added again**, by a pasted posting, a lead,
  the side panel or Claude. Only "Bring back" on the role itself reopens it.

## 26.12.8

Leads, from the tips you sent:

- **Fresh hiring posts.** When the side panel sends posts to Leads it now also reads how long
  each has been up and how many reactions it has. A post up for under a day with under 100
  reactions is marked "Fresh", comes first in the list, and you are told about it. A post whose
  age or reactions the page did not show is never called fresh.
- **Find their e-mail.** On a lead with a named person, "Find their e-mail" has Claude search
  for a work address. It runs only when you press it, and the answer says how sure it is: read
  on a public page, the employer's pattern, or a guess.
- **News every day, funding first.** Looking for news by itself now runs once a day instead of
  a few times a week, looks at the last seven days first, and puts funding rounds (seed and
  Series A included) ahead of other news. At a small or newly funded company the founder comes
  first under "Who to write to", and up to three people are named.
- **Five-line notes, or your own.** A note Job Hunt writes for a lead is now five short lines.
  "Write it myself" gives you an empty box with the five points to make, taken from what Job
  Hunt already read, without asking Claude.
- "Bring back" on a role set aside because you muted its employer now says to take the mute
  off first, instead of bringing it back only until the next start.

## 26.12.7

The screen changes from the ideas page:

- Roles in a narrow window, or with Claude's panel open: titles no longer wrap over five lines,
  the filter row wraps instead of shrinking, and the table stays inside its card. Every column
  and sort header is still there.
- Today on a wide window shows the role's whole name; Where and Type appear only when there is
  room for them.
- Where a posting names no pay, the Pay column shows a quiet dash instead of "Not named" on
  every row. "Posted" stays on one line.
- On a role, its name, fit and buttons stay in view while you scroll, in a slimmer bar. For a
  role that is ready to send, what gets sent and the check come first.
- Radar while paused: "Resume searching" is the main button. "Search now, ignore the schedule"
  is now "Look back a week", on Radar and on Roles.
- Progress shows plain counts until a line has five or more, then the share. Weeks before your
  first application or note are folded into one column.
- People and Leads keep their explanation to one line once you have started.
- "Top 5" on Today is now "Tick top 5", and the "Look again" buttons on Career path say beside
  them what they cost, instead of only in hover text.

## 26.12.6

From the review of the older code:

- Muting an employer now sets aside its roles you have done nothing with. Roles you prepared,
  bookmarked, saved for later, applied to or added yourself stay. Taking the mute off brings
  back the roles the mute set aside and no others. Employers already muted are tidied the same
  way, and a lifted limit or rating floor no longer brings a muted employer's roles back.
  When you ask Claude to mute an employer or take a mute off, it now waits for your button.
- When Claude asks to send an e-mail, the card under its reply now shows the address it goes
  to, the subject and the whole message. Before it showed a clipped line, and a long name
  written around the address could hide where the message was going. What the card shows is
  exactly what is sent.
- Putting a saved copy back, or carrying on from another computer, no longer brings back a
  phone or side panel you had taken off: who may reach this computer stays as it was here.

## 26.12.5

- Bringing over the old Job Hunt again never closes a role you have since prepared or applied to
  in this app, even if the old app has it as not interested.

## 26.12.4

From a review of the older code:

- A job you said no to in the old Job Hunt stays said no to when it is brought over, also when
  this app had already found the same posting.
- The saved copy made before old roles are cleared out is no longer the first one removed when
  older copies are tidied away.
- Switching Google for Jobs on or off through Claude no longer tries its key at the other
  service the key can come from.
- Claude now waits for your button before it changes the searching choices (which can set old
  roles aside), adds a career path's titles to your search, or turns on updating by itself.
  Renaming a CV through Claude can no longer change the titles searched for.
- A release can only be built from the rewrite's own branch, also when it is run by hand.

## 26.12.3

- A change from your answers that is already on your CV keeps its "Take back" if it is then set
  aside. Before, setting it aside left the change on the CV with no way to undo it.

## 26.12.2

- An employer you muted stays muted when Job Hunt puts it together with the same employer under
  another name (BMO and Bank of Montreal). Before, the merge could bring it back as followed or
  suggested.

## 26.12.1

- When the check finds none of a role's missing words in your work, the role now says so ("None
  of these is in your work, so none is ticked") and "Work in the ticked words" is no longer the
  blue button.

## 26.12.0

- **Words your work shows are worked in by themselves.** When Job Hunt prepares a role, it now
  looks for the posting's missing words in your work said another way (the 26.11.74 check), and
  works in the ones your CVs or facts truly show, on the line that shows them. Words nothing you
  have done supports stay out. The role says which words it worked in, and "Put it back" under the
  CV undoes it. Skipped when you put your own CV file on the role. One or two more requests per
  prepared role.

## 26.11.74

- **Do I show these in other words?** Under "Words a screening system looks for" on a role, the
  words your CV lacks as written can now be looked for in your work said another way. Claude goes
  through your CVs and facts and, for each word, says "Same thing" or "Close" with the line that
  shows it (and the employer), or that nothing you have done is it. Words your work shows stay
  ticked, and "Work in the ticked words" then puts the posting's word on the line that shows it;
  words it doesn't are unticked, so they stay out. One request; nothing changes until you press.

## 26.11.73

- **BMO and Bank of Montreal are one employer.** Postings name some employers in more than one
  way, and each name became an employer of its own. Job Hunt now knows the usual other names of
  the big Canadian banks and insurers and of the large firms (BMO, RBC, TD, CIBC, Scotiabank,
  National Bank, Desjardins, Sun Life, Manulife, Intact, PwC, EY, Deloitte and others), and puts
  together, once, the ones you already have: the roles, people and notes of both under one name,
  followed if either was. A role you said no to under one name stays said no to under the other.

## 26.11.72

- **What's new reads properly.** Each change in the list after an update is one bullet again;
  the lines of a longer one were shown as bullets of their own. The same in the update notice on
  Settings.

## 26.11.71

- **Answers that would make your CV stronger.** When you answer a question Job Hunt asked (while
  tailoring, or from an application form), Claude checks whether it is something your CV should
  say for every application, not only for that role: a tool, a certification, a responsibility, a
  result. If it is, the bell tells you and Today shows the change, the line as it is and as it
  would be, with why. "Put it on my CV" changes your CV for every role prepared from then on; "Edit
  the wording first" lets you change it before; "No thanks" sets it aside. Nothing changes until you
  press. Changes you put on are listed under the CV on You, each with "Take back". Plain answers
  (yes or no, notice period, pay, right to work) never are. One short request per CV, after each
  answer.

## 26.11.70

- **Your answers to form questions are reused, as promised.** When an application form asked
  something Job Hunt wasn't sure of and you answered it, the answer was kept only as a
  fact, so the next form with the same question went back to Claude. It is now also saved with your
  form answers (You, Answers saved for forms) and filled in as it is on every form that asks it.

## 26.11.69

- **Your letter layout is back.** New letters follow the template the old Job Hunt used: the date,
  "ATTN: <employer> Hiring Team", a bold subject, "Dear Hiring Team," (or the person the posting
  names), an opening that quotes one thing the posting asks for and how you meet it, 3 or 4
  bullets each starting with a bold theme and a real result from your CV, an honest line if it
  asks for something you don't have, a closing paragraph, and "All the best,". Formal letters keep
  "Sincerely,". Letters already written stay as they are; choosing a letter style for one
  writes it again in the new layout. Copy and the side panel leave the bold marks out.
- **See the letter as it will be sent.** On a role, under your letter, the page itself: your
  letterhead, the closing and your signature. For the CV, "Open the PDF" shows its pages.
- **Your signature from the old Job Hunt.** The picture of your signature the old app put on your
  letters is brought over by itself, unless you've added one here (You, Letters and follow-ups).

## 26.11.68

- **Pay no longer cut off.** Pay written without commas ("CAD 85500–185000") was shown in full
  and cut off in the Pay column. It now reads "C$85.5k–185k", like the others; "110 000 $" reads
  "$110k". Point at a pay to see it as the posting wrote it.
- **"Ratings, old roles and budget" said Off while ratings were being looked up.** It now says On
  when any of the four is on.

## 26.11.67

- **What holds your fit back.** On Career path, "Find what holds my fit back" groups what the
  readings of the last 60 days' roles found missing or only partly shown, with how many roles ask
  for each. Where your CV already shows it under other words, it says where, and offers one true
  sentence you can keep as a fact with one press; every later reading and tailoring then uses it.
  Where it is a real gap, it names the smallest honest step that closes it. One request to Claude,
  only when you press. It needs at least 8 read roles.
- **New postings at the employers you follow, sooner.** Between searches, Job Hunt looks at the job
  boards of the employers you follow every five minutes (up to 15 at a time, in turn; Workday and
  plain careers pages wait for the regular search). A new role that fits is read and prepared at
  once, and a strong one reaches your phone if phone notices are on (Settings). Pausing searches
  pauses this too.

## 26.11.66

- **Indeed through the side panel.** Indeed turns programs away, so Job Hunt can't search it itself.
  Open an Indeed search in your browser with the side panel showing, and it reads the jobs on the
  page by itself and hands the new ones that fit your titles and city to Job Hunt, which reads them
  against your CV like any search's finds. The text of each new job is read slowly, one at a time,
  from the page you're on. "Read this page again" does it over. Sorting Indeed by date finds roles
  while they're fresh. The side panel needs reloading once to be allowed on Indeed (it does this
  itself when it sees the new version).
- **Sort and filter by pay on Roles.** Press Pay to put the highest first (roles that name none
  come last either way); the new pay filter keeps "Pay named" or "$80k / $100k / $120k / $150k a
  year and up". Hourly pay counts over a year.
- **Pay Claude finds.** Once, about ten minutes after this update, Claude is asked for the pay of
  open roles that still say "Not named" after Job Hunt's own reading. Only postings with a line
  that could hold pay are asked about, at most 60, and only those lines are sent.
- **LinkedIn is asked more gently.** At most 12 searches an hour, 15 to 30 seconds apart, instead of
  one after another. What doesn't fit waits for the next search, which picks up where this one
  stopped, so every title is still searched through the day.

## 26.11.65

- **Roles in Ottawa (and other cities) for a search in Toronto.** A job site searched for your city
  sometimes sends back roles from farther away, and Job Hunt took the site's word for where they
  were. A role that names another city's job market (Ottawa, Montreal, St. Catharines, London and
  so on) is now set aside as "Based somewhere else". Roles that are remote, that name a town Job
  Hunt doesn't know (it may be next door), or that you added under You, Places, are kept. The ones
  already in your lists are set aside once after this update, if you haven't touched them: nothing
  prepared, saved or applied to.
- **Pay on Roles** now has a column of its own, next to Fit.
- **Pay reads cleanly:** "$85,500.00 - $185,000.00" shows as "$85.5k–$185k", not "$85.5k.00–$185k",
  and "CA$85.00/hr" as "CA$85/h".

## 26.11.64

- **Pay "Not named" when the posting names it.** Job Hunt reads the pay out of a posting's text when
  the job site gives none of its own, and it missed several common ways of writing it: "$90K -
  $110K" on a line of its own, "Hiring range: …", "the range for this role is …", "This role pays
  …" and "110 000 $ – 130 000 $". It also kept only the bottom of a range written
  "$90,000.00/yr - $110,000.00/yr", and didn't look for pay at all in a posting whose text came from
  its own page rather than the job site. All fixed. Claude now also notes the pay when it reads a
  role, so one the text reading still misses is filled in. The roles you already have are read again
  for pay once, on this computer, without asking Claude.

## 26.11.63

- **Why fit looked lower than in the old Job Hunt.** Read the same way, a role gets about the same
  score in both: the same few roles read with each prompt came out within a few points. What
  differed is the number shown. The old app showed the fit of the tailored CV, and before
  tailoring its forecast of that ("~78"). Job Hunt 3 showed your CV as it stands, with "–" until a
  role was prepared. The second number now shows the forecast, faint and as "≈78", until the CV is
  tailored, on Today, Roles and each employer's page.
- **How fit is scored** now spells out what it means (how well you fit and how likely an
  interview is, against the CV that suits the role best), credits experience that is the same work
  under another name, and doesn't count a preferred or "nice to have" item, or a certification you
  hold, as a missing must-have.

## 26.11.62

- **The assistant says yes.** It was told it couldn't send mail, see files or change settings, so
  it refused. It now reaches every screen: Leads, Career path, What is working, sources and the VPN,
  the inbox's switches, Google Calendar, search times, notifications, theme, updates, backups and
  the files folder. When it can't do the very thing, it does the nearest and says what it did.
- **"Where is my CV?"** It puts a copy in your files folder, opens the folder and gives you the
  whole path. CVs are otherwise kept inside Job Hunt's data, not as files of their own.
- **"E-mail me my CV."** It sends it, as an attachment, to your own address (the one your inbox is
  connected with) at once. A role's tailored CV, letter, or both, as Word or PDF, the same.
- **E-mail to anyone else**, removing things, installing an update, putting back a saved copy and
  changing your profile still wait for one press of the button under its reply.
- **Keys and passwords** are never typed into the conversation, which is kept and sent to Claude
  with every message. It opens the screen and tells you the one thing to paste there.

## 26.11.61

- **Adzuna: "no listings for your country".** Job Hunt took the country only from the Country box
  in your profile, and gave up when that was empty or written in a way it didn't know. It now
  reads more spellings, and otherwise works the country out from the city you want to work in
  (Toronto, ON is Canada). The message, when it does appear, says what to check, and nothing
  rests for a day because of it.
- **LinkedIn: "asked Job Hunt to slow down" through the VPN.** A VPN server's address is shared by
  many people, and LinkedIn throttles those first. When LinkedIn says slow down while it goes
  through the VPN, Job Hunt now takes it off the VPN by itself and asks again over your own
  connection at once. A rest it was given while on the VPN is ended by this update.
- **Indeed and Adzuna are tried afresh** after this update, so the old messages go.

## 26.11.60

- **Logos no longer queue behind Claude.** An employer the company lookup doesn't know is asked of
  Claude, which takes a while, and each one held a place in the queue while it waited, so six such
  employers stopped every other logo. The place is now given up meanwhile, and Claude is asked
  for them together, one request at a time.
- **A logo asked for again reaches every tile.** The page's second try was lost when the page
  was redrawn in between, and only one of an employer's tiles got it.
- **No more wrong logo from a look-alike name.** The company lookup lists someone else's website
  under "TD Bank"; a website that doesn't carry the employer's name is no longer taken, and one
  taken earlier is dropped with its picture.
- **Indeed's second try is kept to Indeed.** When Job Hunt reads your own Claude Code settings to
  find the Indeed connector, every other connector there is refused by name and your settings
  can't loosen the permission check, so text in a posting can't reach anything else.

## 26.11.59

- **Logos that were found but never shown.** When a logo took a while to find, or the page redrew
  while it was being looked for, the page was told "no logo", remembered that for up to an hour
  and never asked again. Now only a settled "none" is remembered; otherwise the page asks again by
  itself after a few seconds. A lookup that got no answer is tried again in a few minutes instead
  of being marked "none" for a week.
- **Logos are faster.** They are fetched as soon as a role is found, and for the roles already on
  your list when Job Hunt starts, instead of when a page first shows them. Twice as many are
  fetched at once, and a website that hangs no longer holds up the others.
- **Indeed through Claude says what is actually wrong.** Job Hunt used to take Claude's guess that
  Indeed "isn't connected". It now reads the connector's state from Claude Code itself: connected
  but needs signing in again, connected but not answering, or not on the Claude account Claude
  Code is signed in to (and which connectors it does have). It also waits an hour, not twelve.
- **The assistant can read Career path**, and the page says which CVs it was made from: all of
  your CVs are read together.

## 26.11.58

- **Sign in to Claude works and says what happened.** The button used to open Claude Code itself,
  which shows no sign-in when it thinks it is signed in already and closes at once when something
  is wrong. It now runs Claude Code's own sign-in: your browser opens on your Claude account, and
  the window stays open to say "Signed in" or show the reason it didn't finish. A new **Check
  sign-in** button asks Claude Code whether it is signed in, and when Claude refuses a request
  Job Hunt now shows Claude Code's own words instead of only "isn't signed in".
- **Logos where the lookup can't be reached.** If the company lookup doesn't know an employer or
  can't be reached from where you are, Job Hunt asks Claude for the employers' websites, a page
  of them in one small request, and uses an answer only when it fits the name. "Employers' logos"
  can also be ticked under VPN for blocked sources, and is ticked by itself when the lookup turns
  your country away.

## 26.11.57

- **Logos for far more employers.** Job Hunt now finds an employer's website from its name (TD is
  td.com, PwC Canada is pwc.com, Affirm is affirm.com), and when the site turns Job Hunt away it
  takes the icon from Google's copy instead. A name is matched exactly, so an employer is never
  given someone else's logo; one with no website to be found keeps its letters. Employers marked
  "no logo" before are looked at again.
- **Which sources work, at a glance.** VPN for blocked sources now lists every source with how it
  did in the searches (Working, Problem and why, Not run yet, Not set up), when it was last asked
  and how many postings it gave. **Test each** runs one small search on every ticked source
  through the VPN, all at once, and says under each whether it worked. The summary line counts
  them: "7 sources: 4 working, 2 with a problem, 1 not run yet".

## 26.11.56

- **A VPN for any source that turns away your country**, not just Adzuna: Settings, Connections,
  **VPN for blocked sources**. Choose one WireGuard file from your VPN account (Proton VPN:
  account.protonvpn.com, Downloads, WireGuard configuration), then tick the sources that should go
  through it: LinkedIn public search, Job Bank, FreeHire, Adzuna, Jooble, Google for Jobs, LinkedIn
  through Apify. Once a file is there, a source that refuses your country is ticked by itself and
  asked again straight away. Everything else in Job Hunt and on your computer stays on your own
  connection. **Check** connects to the server and says whether it answered. A file chosen for
  Adzuna in 26.11.55 carries on.

## 26.11.55

- **Adzuna through a VPN.** If Adzuna turns away the country you are in, give Job Hunt a WireGuard
  file from your VPN account (Proton VPN: account.protonvpn.com, Downloads, WireGuard
  configuration) under Settings, Connections, More job sources, Adzuna, "Through a VPN". Only
  Adzuna's requests go through that server, from inside Job Hunt: the rest of Job Hunt and your
  computer stay on your own connection, and the VPN app doesn't need to be open. Choosing the file
  runs one Adzuna search straight away to show whether it answers. The file's private key stays
  in Job Hunt's data file and is sent to no one.

## 26.11.54

- **LinkedIn asks to slow down far less.** Every LinkedIn request in Job Hunt now waits 3 to 5
  seconds after the last one, and after any "too many" answer LinkedIn is left alone for 20
  minutes at once. If a search is turned away again, the rest grows (2, 4, 8, 16, up to 24 hours)
  and the next checks ask about fewer titles; each clean check earns that back. Quick checks ask
  about 10 titles instead of 15.
- **Adzuna turned away by country.** When Adzuna refuses the country you are in, Sources says
  so plainly instead of blaming the key, and Job Hunt asks again every three days. Jooble, Google
  for Jobs and LinkedIn carry most of the same postings.
- **Every recruiter and job site has its own row** in Radar, Sources: its state, when it was last
  looked at, how many postings it gave and how many were new, and a Postings link for just that
  site.
- **Indeed through Claude has a Test button** in Settings, Connections, which runs one real search
  and says what came back or what is missing.

## 26.11.53

- **Employer logos almost everywhere.** Job Hunt used to take a logo only from the employer's own
  website, which it rarely knows for roles found on LinkedIn, so most showed a letter. It now
  uses the logo LinkedIn and Google for Jobs show beside each posting, and keeps the employer's
  website when Google for Jobs names it. Roles already on your list get their logo the next
  time a search sees them again.

## 26.11.52

- **Job Hunt is now just "Job Hunt"**: its shortcuts, Start menu and Windows' list of apps no
  longer say "Job Hunt 3". The previous app's shortcuts and its entry in the list of apps become
  **"Job Hunt Old"**, and the bring-over card calls it that too. Nothing of the old app is removed,
  and your data stays where it is. A desktop shortcut you kept is kept under the new name.

## 26.11.51

The last pieces from the old Job Hunt.

- **Interview prep reads up on the employer.** Each prep pack now has what Claude read on the web
  about the employer (what it does now, recent news, the team), each with a link to the page, and
  uses it for the questions to ask them.
- **Letters are addressed the way the posting asks.** When a posting names who to write to, the
  letter says "ATTN: Name, Title" and "Dear Name,"; when it gives a reference or competition
  number, the subject quotes it ("Application for Tax Manager (Ref. 12345)"). Applies to roles
  read from now on.
- **A second look at titles.** A posting whose title's wording doesn't match yours (another word
  for the same job, another country's wording) gets one quick check by Claude before it is set
  aside; the same work under another name is brought back and read. Only titles are sent.
- **Pay floor fixed.** A floor set per hour, day or month was compared with yearly pay, so it
  never set anything aside. Pay in another currency than where you will work is never compared
  with your floor.
- **More cities count their own area**, as Toronto does: Edmonton, Winnipeg, Halifax, Hamilton,
  Kitchener-Waterloo, Victoria, Quebec City, San Francisco, Los Angeles, Chicago, Boston,
  Seattle, Dubai, Sydney, Melbourne, Singapore, Dublin and Manchester.

## 26.11.50

The rest of the old Job Hunt, rebuilt.

- **Settings** has its own page, with a menu down the side: Connections, Browser side panel, The
  app, Debugging. Old links still land in the right place.
- **Mail.** Job Hunt writes a reply, follow-up or thank-you only when you press Write it. New
  switches on the inbox card, all off at first: save drafts in Gmail in the thread; send one
  message with one press from your own address (it shows who, the subject and the text first);
  label the mail it reads (JobHunt/Applied, JobHunt/Recruiters); find recruiters in two years of
  mail. Recruiters can be saved as a spreadsheet.
- **Submit application.** After the side panel fills a form, it lists what was filled and a Submit
  button that sends that one form when you press it, then marks the role applied.
- **Google Calendar, both ways**, with a key you make once (steps in Settings, Connections):
  interviews go in with a prep block and reminders; moves and deletions there come back here.
  An interview deleted there keeps its notes with the role.
- **Another AI** (ChatGPT, Gemini, Grok, Groq, OpenRouter or a model on your computer) can do the
  searching or everything; Claude takes over whenever it fails.
- **Search.** Say what you want (level, permanent or contract, industries, deal-breakers, career
  path) and roles are tagged On path / Off path. Every place you list is searched for every
  title. Each source shows what became of each posting. Set-aside roles can be scored again;
  Search now ignores the schedule; search times are suggested from when roles were posted; a
  pasted key is tried before it is saved. New employers are found by themselves, dead job boards
  dropped, company ratings looked up (★, and an optional floor), untouched roles cleared after
  30/60/90 days (off at first), budget mode (off at first), a model per task, and Indeed through
  your Claude account's connector (Claude Code sign-in).
- **Leads**: a new page for hiring posts the side panel reads on LinkedIn, funding news, and leads
  you paste. Each is sized up with who to write to; the note is written when you ask.
- **Progress** goes deeper: 7/30/90 days, results by CV, fit, kind of role and pay, where roles
  turn up, Claude's weekly reading, and what your no's say, fed into tailoring (can be switched off).
- **This computer.** Wakes the PC for searches and says when Windows slept; keeps your tailored
  CVs and letters in a folder; installs and signs in to Claude Code with one button; a folder
  picker; a choice of browser; a "Send to Job Hunt" bookmark and optional pick-up of copied job links.
- **Side panel** updates itself, fills a job site's own profile from your CV, and adds a
  posting's hiring team to People.
- **Two computers.** Carry on where you left off on another computer; "Hand over" saves a fresh
  copy; an applications spreadsheet is kept in the copies folder.
- **Phone.** Edit letters, ask for changes, write follow-ups, People, add a role from a link,
  search now, and add Job Hunt to the home screen.
- **CVs.** Each CV has its own titles, words and letter style, Find more titles, Replace file, a
  screening check and what Claude read. Replacing a CV rewrites waiting roles and keeps your edits.
- **LinkedIn through Apify.** Test now runs one real search (10 postings, about a cent) and marks
  the source Working, or says plainly when nothing came back. Saving a key only checks the key.
- A note you write on a lead is no longer lost if the lead is being sized up at the same moment.
- Also: LinkedIn note length 300 or 200, Write all follow-ups, a role beside the list on wide
  screens, and a daily reminder until an update is installed.

## 26.11.49

- Testing a job source under Connections (Google for Jobs and the others) no longer breaks the
  page with "ago is not defined". A new check stops a page that uses a missing helper from
  being released.
- Releases no longer download the installer builder, which failed when its site was down, and a
  release that fails for an outside reason is tried once more by itself.

## 26.11.48

- The old Job Hunt's keys for Adzuna, Jooble, Google for Jobs and Apify now come over. If you
  already brought your data over, they come over once on the next start. A key you already set
  here is never replaced.
- New source: LinkedIn through Apify (You, Connections, More job sources). It runs LinkedIn's own
  search through a scraper on Apify, so postings arrive with their whole description and
  applicant count. It is used on full searches only, one run per title. Apify bills per posting.

## 26.11.47

- **Applicant counts are honest, and exact when you open the posting.** Job Hunt reads LinkedIn without signing in, where a new posting only says "Be among the first 25 applicants"; that was kept as 24 and shown as "24 applicants", so every fresh role looked the same. It now says "under 25 applicants" (and "100+" or "200+" where LinkedIn gives only a bound). When you open a LinkedIn posting with the side panel open, it reads the exact count LinkedIn shows you signed in (exact under 100) and Job Hunt keeps it; a later search that sees only "under 25" does not overwrite it. Update the side panel too: Load unpacked again, or reload it on the extensions page.

## 26.11.46

- **Long requests through your Claude sign-in no longer fail on Windows.** Reading your career path stopped with "The filename or extension is too long": Job Hunt put your CV and profile on Claude Code's command line, which Windows caps at about 32,000 characters. They now go through a private file that is removed straight after.

## 26.11.45

- **Career path shows where each route leads, and its ceiling.** Pay in 3, 5 and 10 years was the starting role with raises, which kept the numbers low. It is now the pay of the role you would hold by then as you are promoted, named under each figure, with a new Ceiling column: the top of the route as people usually reach it and what it pays. The currency is written out (C$, and "in Canadian dollars"), not a bare $. Your career page reads itself again once to fill these in.

## 26.11.44

- **Today's numbers sit in the top bar, beside "Today".** Ready to send, applied this week, in conversation and people who know you no longer take a row of their own, so the list starts higher. On a narrower window the ones that don't fit drop out whole; hover a number for its detail.

## 26.11.43

- **"Never show" limits apply to roles already found.** Ticking contract, part-time or internships under Never show (or the pay floor, or the age of postings) only stopped new postings; the ones already in your lists stayed. Now every role you haven't saved or applied to that a limit rules out is set aside at once, with the reason, including ones Job Hunt prepared on its own (their CV and letter are kept). Untick a limit and the roles it set aside come back. Roles you said not interested to never come back. Limits you set earlier are applied the first time this version starts.

## 26.11.42

- **The old Job Hunt's jobs are cleared out, except the ones you applied to.** Once, on the first start of this version: every job brought over from the old app that you never applied to goes, with its letter and history. Kept: everything you applied to (with interviews, offers and noes, the CV and letter sent), and every job you said not interested to, still closed, so it never comes back. A copy of everything is saved first, under Settings, Saved copies ("Before clearing the old Job Hunt's jobs"), and can be put back. Bringing things over from the old app again now brings only what you applied to.

## 26.11.41

- **A sharp icon on the taskbar.** Job Hunt's window took its icon at the smallest size and Windows stretched it on a scaled screen, so it looked blurred next to other apps. It now takes the size your screen draws.

## 26.11.40

- **Words a screening system looks for** now matches whole words only. Short ones like "AI" or "ERP" were being ticked when they only appeared inside other words ("trained", "enterprise").
- **Applied there before?** now also counts applications brought over from the old Job Hunt, and ones where you sent your own CV file.
- With your own CV file chosen, **Check my CV** and the word check read your file, not Job Hunt's version.
- **On their own site** only links an open posting with the same title in the same town.
- **Near misses on Today** are the ones tailoring would carry over your bar, not every role a little under it.

## 26.11.39

- **Before you send**, on every role with a CV ready. **Check my CV** reads the CV exactly as it will be sent and says, for each thing the posting asks for, whether it is shown, unclear or missing, with **Make it clear** for the unclear ones. **Words a screening system looks for** shows which of the posting's words are in your CV; tick the missing ones and **Work in the ticked words** (only where your CV or facts support them). **Will a screening system read it?** checks for a missing phone or e-mail, undated roles, length and odd symbols.
- **Copy-and-paste kit**: name, e-mail, phone, LinkedIn, city, current title, right to work and each role's title, dates and text, one Copy each, for forms that make you type it all.
- **Use your own CV or letter file** for a role. The downloads and the side panel then hand over your file instead of Job Hunt's, until you press **Use Job Hunt's again**.
- **Applied there before?** A new CV for an employer you already applied to stays close to the one they have, and the role page says so, with **See what differs**.
- **Fit once tailored**: before anything is written, a role shows what its fit would likely reach once tailored. Near misses that tailoring would lift over your bar now stay on Today instead of being set aside.
- **An offer**: paste it on the role and Job Hunt weighs it up (against the market and your pay floor), lists what's worth asking for and drafts the reply. **They said no**: a short, gracious reply to send. **Practise this interview** opens Claude to ask you one question at a time.
- **On their own site**: for a role found on LinkedIn or another board, Job Hunt looks for the same posting on the employer's own careers site, so you can apply there.
- **Your handwritten signature** in letters: add a picture of it under You → Letters and follow-ups and it goes under the closing in every letter, Word and PDF.

## 26.11.38

- **About you, one line per group.** You, What to look for, Hard limits, What matters to you, Letters and follow-ups, and What Job Hunt does by itself each show what is set in one line. Each opens where it sits and saves on its own, so there is no long form with one Save at the bottom. The long list of nearby places is folded away. "Find a setting" opens the right group.
- **Titles with a comma are kept whole.** Saving About you (or the first-run setup) split a title like "Director, Tax Technology" into "Director" and "Tax Technology". Titles now split only at line breaks. If you saved your titles before, look at What to look for once and join any that were split.

## 26.11.37

- **Career path is back**, as its own page under Progress. Claude reads your CV and shows three ways it can go from here: a step up, sideways, or the same level somewhere new. Each shows how well your CV fits today, what it pays now and in 3, 5 and 10 years (Claude's estimate; check it), what's missing, and **Search these titles**.
- **The plan** for a route lists each gap, how many of the postings Job Hunt saw ask for it, the smallest thing that closes it and how long that takes. **Mark done** stays done when the plan is read again.
- Also: titles to try this week, and how your own applications to that kind of role have gone. It is read again every Monday, or press **Look again now**.
- Every number of postings is counted by Job Hunt from what it has actually seen, not guessed. Until it has seen a few for a route it says so.
- Connections: the "More job sources" line no longer says sources are set up when they have no key.

## 26.11.36

- **Radar in four tabs: Fresh now, Sources, Employers, Titles.** Sources lists every place Job Hunt looks with the ones that aren't working first, each with what went wrong and a button: **Set it up**, **Try now**, or **Fix the 3** for employers' boards that didn't answer. The tab shows a red count when something is wrong, and the top card links straight to it.
- **Connections, one row each.** Claude, your inbox, your calendar, phone notices, Job Hunt on your phone, more job sources, search times and this computer are each one line saying whether it is working, and open where they sit. Everything that was on the page is still there. "Find a setting" opens the right row.

## 26.11.35

- **Which sources aren't working, at a glance.** Radar's top card now says when a source isn't working ("LinkedIn isn't working", "3 sources aren't working") with a link to **Where Job Hunt looks**, which now sits above the employers list instead of below it. Employers' own job boards that didn't answer are named, each with the reason.
- Key fields no longer look like password fields to password managers, so they don't offer to save or suggest a password there.
- If Job Hunt's own window can't open once, it is tried again the next time instead of using a plain window for the rest of the session. Why it couldn't open is written to the log ("Copy details" under You → The app and debugging).
- Where each employer's logo came from is written to the same log.

## 26.11.34

- **1Password (and other password managers) stop prompting in Job Hunt.** The key, inbox and calendar fields looked like a sign-in form to them. Every field now tells them it is not one.
- **Job Hunt's own window, even when it can't start.** It is meant to open as its own window (since 26.11.29). On a computer where that part of Windows is missing or fails, it used to fall back to an Edge window with your own browser profile, so your extensions, 1Password among them, ran inside it and it looked like a browser. The fallback now uses a profile of Job Hunt's own with no extensions, and the reason is written to the log so "Copy details" shows it.

## 26.11.33

- **Wrong employer logos, second fix.** The window kept the old wrong pictures for up to a week, so the yellow icon stayed on BMO, Rogers and others; it now asks again. "(Canada)" in an employer's name was taken for a short name, which gave CIBC the logo of canada.com. A guessed address is now also refused when it is a domain for sale, or when it sends you on to a site without the employer's name. Logos are looked up once more after this update.

## 26.11.32

- **No more Next button.** Today, Roles, Radar, Replies, People and an employer's roles are each one list: the whole page scrolls, and the filters and the sort header row stay at the top while it does. More rows come in by themselves as you near the end. Sorting and filters work across everything.
- **Employer logos**: a logo is only taken from a site that carries the employer's name, so a job site's or Telegram's icon no longer stands in for an employer. Employers with no known site have their own address tried (for example cibc.com), and used only when the page there names them. Logos are looked up again once after this update.
- **The "⋯" menu opens upward** when the row is near the bottom of the window, and closes when you click elsewhere.
- The "Posted" filter on Today is no longer cut off, and "While you were away" no longer says the first search hasn't run when there are roles in the list.
- **Your own fit bars** (You → Profile): the fit from which a role is kept, the fit from which Job Hunt prepares the CV and letter by itself, and how many it prepares per search. Also "what matters to you in a job", which Claude reads with every role.
- **Interview hours** (You → Connections → Your calendar): the hours and length you can do, and how many times to offer. Replies to interview invitations come with those free times filled in, and an interview time and link in an e-mail is put on your Interviews page by itself.

## 26.11.31

More back from the old app (second batch):

- **Pay is read from the posting's own text.** Most sources give no pay field, so the pay floor used to miss most postings. Now "Salary range: $85,000 - $105,000 per year" or "$42.50/hour" in the text counts, for new postings and for the ones already here. It only fills an empty pay, and leaves it empty when it is not sure.
- **The role page**: your own **notes** on a role; **edit the wording** of any tailored change yourself; **questions on the application form** (paste them, get answers to copy); and **Not for me** now asks why, which the reading of later roles takes into account, with "Never show this employer" in the same list.
- **The side panel attaches PDFs** (what most forms want) and offers Word as well. It keeps to Word by itself when a PDF could not show every letter. Reload the side panel once after this update.
- **Four weeks without a reply**: Today offers to close the application as "no reply" or keep waiting a week. It opens again by itself if they write.
- **Pause searching for a day, three days, a week or two**; it starts again by itself.
- What Claude writes is cleaned before it is kept: no hidden characters and no long dashes.

## 26.11.30

Back from the old app (first batch; the full list is kept in `design/parity.md`):

- **A "we received your application" e-mail marks the role as applied**, even if you never pressed "I applied". If Job Hunt never found that role, it is added as applied so it is counted and followed up. A role you marked not interested is never brought back this way.
- **Archived mail is read too** (Gmail's All Mail), so a confirmation you archived is not missed. Your own sent mail is skipped. You can set how often the inbox is checked (You → Connections → Your inbox).
- **Reminders**: the evening before an interview (with the prep pack ready), "How did it go?" about an hour and a half after one, two days before a posting closes, and a **morning summary** of what needs you (on Mondays with last week's numbers). Choose the hour, or turn it off, under You → Connections → On this computer.
- **After an interview**: say how it went (another round, an offer, waiting, a no) and the role moves with it; a **thank-you** is drafted for you to copy or open in your mail.
- **Phone notices are private by default**: they say what kind of thing happened, not the role or employer, because they pass through the ntfy server. Tick "Name the role and the employer" to get the old wording back. New: "Only interviews and offers", and interviews and offers are sent as urgent. Reminders and replies now reach the phone too.
- **Start with Windows** is a switch in Job Hunt (You → Connections → On this computer, and the icon by the clock), not only in the installer. The icon's menu also has **Check my inbox now**.

## 26.11.29

- **Job Hunt has its own window again**, like the old app. It is no longer a browser window, so there is no address bar and none of the browser's extensions or their banners ("... is debugging this browser" came from an extension in your browser). It opens **where you left it, at the size you left it**, maximised if it was. Postings and other outside links open in your normal browser, where the side panel is.
- Starting Job Hunt while it is running brings its window forward. A click on a notification opens that page in Job Hunt's window.
- **An update never cuts a search short.** It waits until the search, the reading and the writing in hand have finished, starts nothing new meanwhile, then installs. "Install now" during a search says so and does the same. The window comes back by itself afterwards.
- **A search that was cut short is picked up at the next start** (the computer shut down, Job Hunt was stopped), so nothing it had not reached yet is missed.

## 26.11.28

- **Job Hunt on your phone.** Under You → Connections, turn on "Let my phone connect", press "Add a phone" and point the phone's camera at the code. The phone's browser then shows Today, a role with its fit and your letter, the CV and letter as PDF, replies and interviews, and you can mark a role applied, not for you or saved for later. Nothing is installed on the phone. It works on your own Wi-Fi while this computer is on; with Tailscale on both it works from anywhere. A phone can't reach keys, passwords, settings or saved copies.
- **Your Google Calendar.** Paste your calendar's secret address (the steps are on the card) and Job Hunt reads it, read-only: your own entries show on the month under Interviews, an interview that lands on one is flagged, and the times you are free are listed ready to copy into a reply. What it reads stays on this computer and is never given to Claude. Outlook and iCloud addresses work too. Each interview has an **Add to Google Calendar** button.
- **Your data in Google Drive or OneDrive.** Under You → The app → Saved copies, "Keep copies in Google Drive" (or OneDrive, Dropbox) puts the saved copies in that drive's folder, refreshed every three hours, so they are off this computer and can be restored on another one.
- **Phone notices explained step by step**, with what to do when the test doesn't arrive. With phone access on, a notice opens the role in Job Hunt on the phone.
- **The side panel fills far more forms**: Workday (step by step, with work history, education and skills), Greenhouse, Lever, Ashby, Workable, SmartRecruiters, SuccessFactors, iCIMS and Zoho Recruit, and ordinary forms with custom dropdowns and tick boxes. It says what it filled, what it left for you and what needs a check. It never presses Submit or Next.
- Side panel: Alt+Shift+F fills the form; right-click a field for "Job Hunt: fill this in"; after you send an application it offers to mark the role applied; answers you typed are offered as "Remember this answer?" (never passwords, ID or bank details); expected salary is filled from the role's pay or your floor and marked for a check; "Copy the panel's log" for reporting a problem.

## 26.11.27

Second batch from going through everything the old Job Hunt did.

- **PDF**: your CV and letter download as PDF as well as Word, or both in one PDF (letter first) for forms that take a single file. Files are named "Your Name - Employer - CV.pdf". PDF covers Western European letters; for other scripts use Word.
- **Letter styles**: Standard, Formal, Short or Warm. Your usual one is set under You and can be changed for any one role, with your own closing line.
- **Ask for changes** under the letter and the tailored CV: say what you want different and it is written again. "Put it back" restores the one before.
- **Follow up**: when an application has had no reply after 8 days (your choice under You; 0 turns it off), Today suggests one short follow-up. Job Hunt writes it; you send it. One per application.
- **Save for later** on a role (tomorrow, in 3 days, next week). It leaves Today and comes back by itself.
- **Undo**: "I applied" and "Not for me" show Undo for ten seconds, and "I didn't send it" puts an applied role back.
- **A weekly goal** (10 applications unless you change it): Today shows "4 of 10" and Progress shows the last eight weeks against it.
- **Clear taken-down roles** under Roles → Ended closes roles whose posting is gone, or that no search has seen for 30 days, and that you never prepared or applied to. Nothing is deleted.
- **More job sources**: Adzuna, Jooble and Google for Jobs (through JSearch), each with your own free key, under You → Connections. Job-alert e-mails from job sites in your inbox are read for postings too. Radar shows what every source found.
- **Dark theme** (light, dark, or follow Windows) under You → The app.
- **The bell** keeps what happened while you were away.
- **A month calendar** on Interviews, and a calendar file other calendars can read.
- **Put back a saved copy**: Job Hunt keeps dated copies of your data and can restore one, under You → The app.
- **Best 10 and Top 5** on Today; **Find a setting** on You; hovering over "3 h ago" shows the exact time.
- Pages re-fit themselves when the Claude panel opens or the window changes size.

## 26.11.26

First batch from going through everything the old Job Hunt did.

- **Windows notifications**: a fresh role that fits (with its fit, age and applicant count) and "X wrote to you". A click opens it in Job Hunt. Switch and "Show a test" under You → Connections → On this computer.
- **An icon by the clock**: its menu opens Job Hunt, searches now, checks for updates or stops it.
- **Keeps the computer awake** while it is working (or always, or never: your choice). A sleeping computer finds nothing.
- **You set when it searches**: the times of the full searches, how often the quick check for brand-new postings runs (10 minutes to 2 hours, or off) and between which hours. You → Connections → When Job Hunt searches.
- **Hard limits** under You: postings older than a number of days, roles that pay under your floor, and contract, part-time or internship roles can be set aside without being read. Until now the pay floor only put a tag on the role.
- **Keyboard**: j and k move through a list, Enter opens, x ticks, p prepares, a marks applied, n is "not for me", o opens the posting, c asks Claude, / goes to the find box, ? lists the keys.
- **Save as a spreadsheet** on Roles: every role as a file Excel opens.
- **What changed in each version** is listed under You → The app. Job Hunt now looks for a newer version every half hour.

## 26.11.25

- **Job Hunt updates itself.** It looks for a newer version every few hours. When there is one it downloads the installer, checks it is exactly the file that was published, installs it quietly while it isn't in the middle of something, and comes back by itself on the new version. Your data, your desktop shortcut and your "start with Windows" choice are left as they are.
- **"Install now"** in the bottom left and under You → The app, for when you don't want to wait. "Check for a newer version" looks at once.
- **A switch, "Install new versions by themselves"**, under You → The app. Turn it off and Job Hunt only tells you.
- **"What's new"**: after an update Job Hunt shows once what changed since the version you were on.
- This one version still has to be installed by hand. Every later one installs itself.

## 26.11.24

- **Every employer has its own page.** Its postings (part of the company, where, type, pay, fit, posted, applicants, where each stands) with filters and sorting, your history there, the people you know there, what it does, what working there is like (Claude reads public employee reviews when you press "Look it up"), what happened lately, and your own notes.
- **Employer names are links everywhere**: Today, Radar, Roles, a role's page, People, Replies, Interviews and the find box all open the employer's page.
- **Real employer pictures.** Job Hunt takes each employer's icon from the employer's own website (never from an outside service) and keeps it; the coloured letters stay where a site has none.
- **The window can be any size.** Lists show as many rows as fit the window and page for the rest. In a narrow window the menu folds to icons and the less important columns step aside; in a wide one the columns spread instead of one column taking everything. Pay is written short ("$110k–$150k") so it is no longer cut off.
- **Tick several roles and act once**: Prepare, I applied or Not for me, on Today and on Roles.
- **Fit rings use the old colours again**: green from 80, amber from 60, red below.
- **"You" is called You again**, and keeps the Browser side panel tab.
- **Roles that showed with no score.** When a posting's text couldn't be fetched, the role was shown unscored and never tried again. Job Hunt now reads the posting's own page as a second way, tries again on the next passes, and keeps unscored roles out of "Fresh now".

## 26.11.23

- Today is one compact list, as in the design you saw: every thing to do is a row, about a dozen fit on a screen. Each role shows remote, hybrid or on site, full-time, part-time or contract (read from the posting), pay, both fit scores, how long ago it was posted and how many have applied.
- A "Worth knowing" column says what would change your mind: "Applied here once" (or twice), "Posted 3 times", "Closes Fri 4 Dec", "Under your pay floor", "Part-time", "Open 45 days", "A step up", "Through a recruiter", and the one requirement your CV does not cover.
- Sort by clicking a column heading (to do, employer, pay, fit, posted, applicants); filter by kind, where, type, pay, fit and how recently it was posted. Twenty to a page.
- Each row has one main button; everything else (I applied, Not for me, Read what's sent, and so on) is under ⋯. An employer's name opens everything from that employer.
- The question Job Hunt needs answered is now one slim strip instead of a tall box.

## 26.11.22

- One place says what Job Hunt is doing: the panel at the bottom left. It shows each thing in progress with its bar and a Stop button, when the next check is, and the version you are running. The second status at the top is gone. After you stop something it says so, says when Job Hunt will start by itself again, and has "Carry on now".
- Versions are dated again, like the old Job Hunt's: year.month.count. This is 26.11.22; it follows the old app's 26.11.21 and the three first releases of the rewrite (3.0.0 to 3.0.2). The program, the installer, Windows' list of apps, the side panel and GitHub all show the same number.
- "You" is now called Settings, with a gear. It has a page of its own for the browser side panel: a Download button, the folder it is already in on this computer with "Open the folder", and the five steps to put it in Chrome or Edge.
- Debugging for everything: Job Hunt writes down each search and page it fetches, each call to Claude, each background job, each request and each error (in the program and in its pages) in debug.log in your data folder. Settings → The app and debugging shows the newest lines and has "Copy debug details" and "Save as a file". Your name, e-mail addresses and keys are left out.

## 3.0.2

(Published as 3.0.2, before versions were dated.)


- Everything Job Hunt does in the background now shows at the top of every page with a progress bar and a Stop button: searching, reading new roles, preparing a CV and letter, finding people, bringing things over. After you stop something, Job Hunt leaves it alone for half an hour unless you ask for it.
- The Job Hunt logo is back: in the app, on the desktop and Start menu, in the installer and the side panel.
- Fit scores are coloured by how good they are: green, blue, amber, red.
- Rest the pointer on a button to read what it does (what Mute does, for example).
- Pay is shown in the list of roles when the posting names it.
- The second "Ask Claude" box on Today is gone; the one at the top right does the same.

## 3.0.1

(Published as 3.0.1, before versions were dated.)

- Bringing things over from the old Job Hunt now shows a progress bar: what it is doing (which CV, how many jobs) and how far along it is.

## 3.0.0

(Published as 3.0.0, before versions were dated.)

The first release of the rewritten Job Hunt. It installs next to the old Job Hunt and does not change it.

- A proper installer: no administrator needed, Start menu and desktop shortcuts, and an entry under Windows' installed apps to remove it.
- Job Hunt can start quietly with Windows so it keeps searching (a tick box in the installer).
- On first run it offers to bring everything over from the old Job Hunt: roles, CVs, people, interviews and watched job sites.
- Searches LinkedIn, company boards, Job Bank, FreeHire, job sites, recruiters and plain careers pages.
- Tells you when a newer version is ready, with a download link.
