#!/bin/bash
# Package an already signed app bundle beside an Applications alias.
set -euo pipefail
APP="${1:?Usage: $0 /path/to/app /path/to/output.dmg}"
OUT="${2:?Specify output DMG}"
[[ -d "$APP/Contents" ]] || { echo "Invalid macOS application bundle" >&2; exit 2; }
[[ "$OUT" == *.dmg ]] || { echo "Output must end in .dmg" >&2; exit 2; }
mkdir -p "$(dirname "$OUT")"
OUT="$(cd "$(dirname "$OUT")" && pwd)/$(basename "$OUT")"
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT
mkdir "$TMP/volume"
codesign --verify --strict "$APP"
ditto "$APP" "$TMP/volume/Sunset Developer Hub.app"
ln -s /Applications "$TMP/volume/Applications"
cat > "$TMP/volume/Read Me.txt" <<'TXT'
Sunset Developer Hub

Drag Sunset Developer Hub.app to Applications, then eject this disk image.
Open the installed app from Applications.

The app is ad-hoc signed, not Apple-notarized. If macOS blocks this developer
preview and you trust the release, use the per-app Open Anyway option in
System Settings > Privacy & Security. Do not disable system-wide Gatekeeper.
TXT
hdiutil create -volname "Sunset Developer Hub" -srcfolder "$TMP/volume" -format UDZO -ov "$OUT"
hdiutil verify "$OUT"
echo "Built $OUT"
