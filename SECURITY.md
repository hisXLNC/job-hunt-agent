# Security

## Reporting a problem

Please don't describe a security problem in a public issue. Use **Report a vulnerability** under this repository's
Security tab. If that button isn't there, open an issue that says only that you have found a security problem, and wait
to be asked for the details.

Only the newest version is fixed. Job Hunt updates itself unless that was turned off.

## How it protects you

- Job Hunt's pages answer only your own computer. Other websites open in your browser can't reach them, and the side
  panel has to be approved once.
- Phone access is off until you turn it on. It answers only your home network and Tailscale, only phones that scanned a
  code from your screen, and it can't show settings, keys or saved copies.
- Keys and passwords are locked with your Windows account (DPAPI) and left out of saved copies.
- Postings, web pages and e-mails are treated as text that could be hostile. Claude can't run programs or open files on
  your computer when it reads them, and nothing it writes is run as code.
- While Claude has your details in front of it, it can search the web but can't open addresses, so a page can't trick
  it into carrying them off.
- An update is installed only if it comes from this repository's releases and matches the SHA-256 GitHub gives for it.
- A release is not published if the program can reach a known security hole in Go or in a library it uses.

## What it does not protect against

- Somebody who can use your Windows account, or a harmful program running in it. They can read Job Hunt's data as you
  can.
- Somebody else signed in to Windows on the same computer at the same time. They could open Job Hunt's pages while it
  is running.
- The installer is not signed, so Windows can't tell you who made it. Download it only from this repository.
