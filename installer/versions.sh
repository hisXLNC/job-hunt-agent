#!/bin/bash
# Writes the name and version into the two programs just built, as Windows shows them in a file's
# properties, in Task Manager and when the firewall asks. Run by the release, before signing.
#   installer/versions.sh 26.12.66 dist
set -euo pipefail
v="$1"; dir="$2"; tmp=.versions; mkdir -p "$tmp"
name() { # file, description
  cat > "$tmp/res.json" <<JSON
{ "RT_VERSION": { "#1": { "0000": {
  "fixed": { "file_version": "$v.0", "product_version": "$v.0" },
  "info": { "0409": { "FileDescription": "$2", "ProductName": "Job Hunt", "FileVersion": "$v", "ProductVersion": "$v", "OriginalFilename": "$1" } } } } } }
JSON
  go run github.com/tc-hib/go-winres@v0.3.3 patch --no-backup --in "$tmp/res.json" "$dir/$1"
}
name JobHunt3.exe "Job Hunt"
name JobHuntConnector.exe "Job Hunt connector for Claude"
rm -rf "$tmp"
