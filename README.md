# Job Hunt

Job Hunt is a Windows program that looks for jobs for you. It searches job sites and employers' own pages through the
day, scores each new posting against your CV, and writes a CV and cover letter for the ones worth a look. It also keeps
track of who you applied to and who wrote back. You read everything first, and you are the one who sends it.

![Today, with the roles worth applying to first](design/crisp/today.jpg)

The person in the pictures is made up.

**You need your own paid Claude plan to use it.** Claude does the reading and writing, and Job Hunt doesn't come with it.

## What you need

- Windows 10 or 11.
- Your own Claude plan: Pro or higher. The free plan isn't enough. Job Hunt reaches it through
  [Claude Code](https://claude.com/claude-code), Anthropic's own program, on the same computer. If you don't have it, the
  first step has a button that installs it. You sign in to Claude Code yourself; Job Hunt never sees your Claude
  password. What Job Hunt asks counts towards your plan's limits.
- No plan? An API key from [console.anthropic.com](https://console.anthropic.com) works too. You pay Anthropic for what is
  used.
- Your CV as a Word file, a PDF or plain text.

To look around first, choose **Just look around** in the first step. You get sample answers and nothing is sent to
Claude.

## Installing

1. Download `JobHunt3-Setup.exe` from the [newest release](https://github.com/hisXLNC/job-hunt-agent/releases/latest).
2. Run it. It installs for you only, so it doesn't ask for an administrator.
3. Windows will probably say the publisher is unknown, because the installer isn't signed. Press **More info**, then
   **Run anyway**.

If you want to check the file before you run it, each release lists its SHA-256. In PowerShell:

    Get-FileHash .\JobHunt3-Setup.exe

The first start asks four things: how to reach Claude, where you want to work, your CV, and whether the job titles it
read from your CV are right. Searching starts after that. New versions install themselves unless you turn that off.

## What it will not do

- Send a message or submit an application by itself. You press Send or Submit, one at a time.
- Change your CV behind your back. Every change it made for a role is listed there, and you can undo each one.
- Answer questions about race, gender, disability, religion or age on a form.

## Your data

Everything Job Hunt knows is kept in a folder on your computer. There is no Job Hunt account and no Job Hunt server.
Some of it does go out, to Claude above all. [PRIVACY.md](PRIVACY.md) lists what goes where. You can put a password on the
copies it saves, and delete everything with one button.

Before you connect a job site, know that some of them, LinkedIn and Indeed among them, have terms against automated
searching. You can turn any source off under Roles, Sources.

## Where it works best

Canada. It knows Job Bank, Eluta and many Canadian employers and recruiters.

It works in other countries too, with LinkedIn, employers' own boards, Adzuna (19 countries), Jooble and the remote job
sites. It suggests local job sites for the United Kingdom, Ireland, the United States, Australia, Germany, India,
Singapore, Kuwait, Saudi Arabia and the United Arab Emirates, and you can add any other by its address. It learns the
towns around your city by asking Claude once. The pages are in English everywhere.

## Problems

**Problems and the debugging record**, at the bottom of Settings, This computer, shows what went wrong. E-mail addresses and keys are taken out of
the record before it is written, but it still names employers and roles, so read it before you post it in an issue.

For a security problem, see [SECURITY.md](SECURITY.md).

## Building it

You need the Go version named in `go.mod`. There is no other build step.

    go vet ./... && go test ./...
    go run ./cmd/jobhunt -demo

`-demo` starts it with a made-up person, sample answers and searching paused. `CLAUDE.md` describes how the code is laid
out and the rules it keeps. `installer/README.md` covers releases.

Job Hunt is an independent program. Anthropic, LinkedIn, Indeed, Google and the other services it works with have no part
in it.
