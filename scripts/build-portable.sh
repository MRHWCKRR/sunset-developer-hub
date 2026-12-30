#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"
OS="${1:?Usage: $0 windows|linux 386|amd64 [destination]}"
ARCH="${2:?Specify 386 or amd64}"
DEST="${3:-$ROOT/dist}"
VERSION="$(node -p "require('./package.json').version")"
[[ "$VERSION" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || { echo "Invalid release version" >&2; exit 2; }
case "$OS-$ARCH" in
  windows-386) LABEL=x86; EXT=zip;;
  windows-amd64) LABEL=x64; EXT=zip;;
  linux-amd64) LABEL=x64; EXT=tar.gz;;
  *) echo "Unsupported target: $OS-$ARCH" >&2; exit 2;;
esac
mkdir -p "$DEST"
DEST="$(cd "$DEST" && pwd)"
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT
NAME="Sunset-Developer-Hub-$VERSION-$OS-$LABEL"
STAGE="$TMP/$NAME"
mkdir "$STAGE"
cp THIRD_PARTY_NOTICES.txt "$STAGE/"
if [[ "$OS" == windows ]]; then
  GOOS=windows GOARCH="$ARCH" CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -H=windowsgui" -o "$STAGE/SunsetDeveloperHub.exe" .
  cat > "$STAGE/README.txt" <<'TXT'
Sunset Developer Hub — Windows portable
Extract the entire ZIP and launch SunsetDeveloperHub.exe.
Requires Microsoft Edge WebView2 Runtime. This binary is unsigned.
ESP32 physical programming requires separately installed esptool in PATH.
No installer, administrator privileges or account is required for simulation.
TXT
  (cd "$TMP" && zip -q -r "$DEST/$NAME.$EXT" "$NAME")
else
  GOOS=linux GOARCH="$ARCH" CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o "$STAGE/sunset-developer-hub" .
  chmod +x "$STAGE/sunset-developer-hub"
  cat > "$STAGE/README.txt" <<'TXT'
Sunset Developer Hub — Linux x64 browser-backed desktop preview
Extract the archive, open a terminal in its folder and run:
  ./sunset-developer-hub -browser
A local-only server opens in the system browser using xdg-open. If it does not
open automatically, use the local URL printed by the terminal. Ctrl+C quits
the server. Keep the terminal open while using the app.
No Go, Node or Python installation is required for the simulator.
Serial device permissions and drivers vary by distro; do not run as root.
Physical ESP32 programming requires separately installed esptool in PATH.
TXT
  tar -C "$TMP" -czf "$DEST/$NAME.$EXT" "$NAME"
fi
echo "Built $DEST/$NAME.$EXT"
