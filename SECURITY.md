# Security

## Reporting a problem

Please don't describe a security problem in a public issue. Use **Report a vulnerability** under this repository's
Security tab. If that button isn't there, open an issue that says only that you have found a security problem, and wait
to be asked for the details.

Only the newest version is fixed. Job Hunt updates itself unless that was turned off.

## How it protects you

- Job Hunt's pages answer only your own computer and your own Windows account. Another person signed in to the same
  computer is turned away. Other websites open in your browser can't reach them, and another browser or the side panel
  has to be let in once.
- Phone access is off until you turn it on. It answers only your home network and Tailscale, only phones that scanned a
  code from your screen, and it can't show settings, keys or saved copies. It can be encrypted on your Wi-Fi with a
  certificate made on your computer.
- Keys and passwords are locked with your Windows account (DPAPI) and left out of saved copies.
- Saved copies can have a password. They are then encrypted with XChaCha20-Poly1305 and a key made from it with Argon2id.
- Messages from an address that only looks like the employer's, or that ask for money or bank details, are marked, and
  don't move a role along by themselves.
- Postings, web pages and e-mails are treated as text that could be hostile. Claude can't run programs or open files on
  your computer when it reads them, and nothing it writes is run as code.
- While Claude has your details in front of it, it can search the web but can't open addresses, so a page can't trick
  it into carrying them off.
- An update is installed only if it comes from this repository's releases and matches the SHA-256 GitHub gives for it.
- A release is not published if the program can reach a known security hole in Go or in a library it uses.

## What it does not protect against

- Somebody who can use your Windows account, or a harmful program running in it. They can read Job Hunt's data as you
  can.
- An administrator of the computer, who can open anybody's files.
- A fake message that is well made. The warnings catch the common tricks, not all of them.
- The installer is not signed, so Windows can't tell you who made it. Download it only from this repository.
