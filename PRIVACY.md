# What Job Hunt keeps, and what is sent where

Job Hunt runs on your computer. It has no account to sign up for and no server of its own, and it reports nothing to
the people who make it. To do its job it does talk to other services, and this page lists them.

## Kept on your computer

Everything Job Hunt knows is in one folder, `%APPDATA%\Job Hunt 3`: your CVs, the roles and people it found, what it
wrote for you, the messages it read about your search, and a record of what it did, for finding faults. Settings, This
computer has a button that opens it.

Keys and passwords in that folder are locked with your Windows account, so a copied file gives nobody your mail or your
Claude account. The rest of the folder is not encrypted. Anyone who can use your Windows account can read it, so sign
out or lock the screen on a computer you share.

A copy of your data is saved every day in the folder you choose. If that is a Google Drive, OneDrive or Dropbox folder,
that company stores your CV and your roles too. Copies never hold keys or passwords.

Removing Job Hunt leaves this folder alone, so nothing is lost if you install it again. To remove your data as well,
delete the folder and the saved copies.

## Sent out

| Where | What | When |
| --- | --- | --- |
| Claude (Anthropic) | Your CV with your name and contact details, your profile and answers, the postings it reads, notes about people when it writes to them, and messages about your search | Whenever it reads or writes for you. It goes through your own Claude account or key, under Anthropic's terms for it |
| Claude's web search | What you do and where you want to work. Your name, e-mail address, phone number and links are taken out first | Looking for people, news and employers |
| Another AI service, if you add one | Your CV, your profile and the postings, and what it writes if you let it do everything. Never your mail | Off until you turn it on |
| Job sites and employers' pages | The titles and city you search for. They also see your internet address, as they would if you opened the page | At each search |
| Searches that need a key (Adzuna, Jooble, Apify and others) | Titles, city and your key for that service | Only the ones you add |
| Clearbit, Google's and DuckDuckGo's icon services | An employer's name or web address, to find its logo | When a new employer turns up |
| Your mail service | Your sign-in. Job Hunt reads who each new message is from and its subject, and opens only the ones about your search | If you connect your inbox |
| Google Calendar | Interviews, if you let Job Hunt add them | If you sign in with Google |
| ntfy.sh, or your own ntfy server | A short notice. Without details switched on it names no employer. Anyone who knows your topic can read your notices, so it has to be hard to guess | If you turn on phone notices |
| GitHub | A question whether there is a newer version, with nothing about you | Several times a day |

Things that are not sent:

- What is in your own calendar never goes to Claude.
- Messages in your inbox that have nothing to do with your search are not opened. Job-alert e-mails are read on your
  computer and not passed to Claude.
- Keys and passwords go only to the service they belong to.

## Your phone and your browser

If you let your phone open Job Hunt, the phone talks straight to your computer over your Wi-Fi or through Tailscale. The
Wi-Fi connection is not encrypted, so don't use it on a network you share with strangers.

The browser side panel reads a page when you use it there, and talks only to the Job Hunt on your computer.

## Google

"Sign in with Google" uses a sign-in key made for Job Hunt. Your mail and calendar pass between your computer and Google
and go through nobody else. You can take the permission back at any time at
[myaccount.google.com/connections](https://myaccount.google.com/connections).
