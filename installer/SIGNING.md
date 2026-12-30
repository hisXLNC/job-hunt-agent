# Signing the installer

Windows shows "unknown publisher" for a program that isn't signed. A signature puts a checked name on it and proves
nobody changed the file on the way. Windows may still warn for a while after the first signed release, until enough
people have installed it.

The release is ready for it: `.github/workflows/release.yml` has the signing steps, and they are skipped until the
repository has the variable `SIGNPATH_ORGANIZATION` and the secret `SIGNPATH_TOKEN`. Once it has both, all three files
(the program, the Claude connector and the installer) are signed, and a release that comes back unsigned is not
published.

## Which kind

Checked on 30 December 2026.

| | SignPath Foundation | Microsoft Artifact Signing |
| --- | --- | --- |
| Cost | Free | About 10 US dollars a month |
| Name people see | SignPath Foundation | The owner's own legal name |
| Who can have it | Open source projects | Single developers in the United States and Canada only |
| Asks for | An open source licence, two-step sign-in on GitHub, a yes from the owner for each release | A paid Azure account and an identity check |

The steps in the release are for SignPath, because it costs nothing and keeps the owner's name off the download. For
Microsoft's service the two "Sign" steps would be replaced by its own.

## Getting it from SignPath

These need the owner; nobody else can do them.

1. Choose an open source licence and add it to the repository as `LICENSE`. MIT is the shortest and lets anybody reuse
   the code. GPL-3.0 makes anybody who passes on a changed copy share their code too.
2. Turn on two-step sign-in on GitHub (Settings, Password and authentication).
3. Apply at [signpath.org](https://signpath.org) with the repository's address. They look at the project by hand and can
   say no.
4. After they say yes, add this to `README.md` under a heading "Code signing policy": "Free code signing provided by
   SignPath.io, certificate by SignPath Foundation", who approves a release, and a link to `PRIVACY.md`.
5. In SignPath, make a project called `job-hunt` with a signing policy `release-signing` and two artifact
   configurations: `programs` (a zip with `JobHunt3.exe` and `JobHuntConnector.exe`, both signed) and `installer` (a zip
   with `JobHunt3-Setup.exe`). Have both check that the product name is Job Hunt.
6. In this repository's settings, under Secrets and variables, Actions, add the variable `SIGNPATH_ORGANIZATION` (the
   organization's id) and the secret `SIGNPATH_TOKEN` (a token of a SignPath user that may only submit).

From then on a release stops twice and waits up to two hours each time for a yes in SignPath: once for the programs and
once for the installer.
