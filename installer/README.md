# Releasing Job Hunt for Windows

A release is made by GitHub, not by hand:

1. Put the new version in `VERSION` and describe it at the top of `CHANGELOG.md`.
2. Commit and push to `redesign`.

`.github/workflows/release.yml` then builds the program and the installer on Windows, runs the
tests there, checks Go and the libraries for known security holes, installs it, starts it, updates
over a running copy, removes it, scans it with Windows Defender, and only then publishes release `v<version>` with `JobHunt3-Setup.exe`.
A version that is already published is never built again.

Running copies look for a newer release through the day. They install it by themselves once Job Hunt isn't
busy, or offer it, as the person chose under Settings.

`installer/versions.sh` writes the name and version into the programs during the release. Signing them is prepared but not
switched on: [SIGNING.md](SIGNING.md).

## Sign in with Google

"Sign in with Google" (Settings, Connections) needs a sign-in key: a "Desktop app" client made in
Google Cloud Console. The release build puts one into the program when the repository has the
secret `GOOGLE_CLIENT_JSON` (the whole client file, from `{` to `}`; the old Job Hunt was built
with the same secret). The build checks the file is of the right kind and keeps it out of its log.
Each release's notes end with whether that build has it. A build without it still works: the
person makes a key of their own once, following the steps on that screen. A build made by hand
has none unless it is given one:

    go build -ldflags "-X jobhunt/internal/engine.BuiltinGoogle=$(base64 -w0 client.json)" ./cmd/jobhunt

## The Claude app's connector

`JobHuntConnector.exe` (`cmd/connector`) is installed beside the program. An update renames the one the Claude app
has open, which carries on until the Claude app closes, and puts the new one in its place. Removing Job Hunt takes it out of the
Claude app's settings. Its name in Task Manager comes from `connector.rc`:

    cd installer && x86_64-w64-mingw32-windres --use-temp-file --preprocessor=cat -O coff -o ../cmd/connector/rsrc_windows_amd64.syso connector.rc

## The icon

`installer/logo.svg` is the logo and `jobhunt.ico` the same picture in the sizes Windows wants.
To put the icon inside the program after changing it:

    cd installer && x86_64-w64-mingw32-windres --use-temp-file --preprocessor=cat -O coff -o ../cmd/jobhunt/rsrc_windows_amd64.syso jobhunt.rc

The result is checked in, so this is only needed when the icon changes.
