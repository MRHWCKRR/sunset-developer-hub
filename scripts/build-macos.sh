#!/bin/bash
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"
VERSION="$(/usr/libexec/PlistBuddy -c 'Print CFBundleShortVersionString' packaging/macos/Info.plist)"
[[ "$VERSION" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || { echo "Invalid version" >&2; exit 2; }
ARCH="${1:-universal}"
DEST="${2:-$ROOT/dist}"
mkdir -p "$DEST"
DEST="$(cd "$DEST" && pwd)"
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT
export MACOSX_DEPLOYMENT_TARGET=13.0
export CGO_ENABLED=1
export GOOS=darwin
export CLANG_MODULE_CACHE_PATH="$TMP/modules"
case "$ARCH" in
  arm64|amd64) TARGETS=("$ARCH");;
  universal) TARGETS=(arm64 amd64);;
  *) echo "Usage: $0 [arm64|amd64|universal] [destination]" >&2; exit 2;;
esac
for target in "${TARGETS[@]}"; do
  GOARCH="$target" go build -trimpath -ldflags="-s -w" -o "$TMP/hub-$target" .
done
APP="$TMP/Sunset Developer Hub.app"
mkdir -p "$APP/Contents/MacOS" "$APP/Contents/Resources"
cp packaging/macos/Info.plist "$APP/Contents/Info.plist"
cp THIRD_PARTY_NOTICES.txt "$APP/Contents/Resources/"
if [[ "$ARCH" == universal ]]; then
  lipo -create "$TMP/hub-arm64" "$TMP/hub-amd64" -output "$APP/Contents/MacOS/SunsetDeveloperHub"
else
  cp "$TMP/hub-$ARCH" "$APP/Contents/MacOS/SunsetDeveloperHub"
fi
chmod +x "$APP/Contents/MacOS/SunsetDeveloperHub"
# AppIcon.icns is a checked-in build asset generated from icon.swift.
cp packaging/macos/AppIcon.icns "$APP/Contents/Resources/AppIcon.icns"
plutil -lint "$APP/Contents/Info.plist"
codesign --force --sign - --timestamp=none "$APP"
codesign --verify --strict --verbose=2 "$APP"
lipo -archs "$APP/Contents/MacOS/SunsetDeveloperHub"
LABEL="$ARCH"
[[ "$ARCH" != amd64 ]] || LABEL=x64
NAME="Sunset-Developer-Hub-$VERSION-macOS-$LABEL"
# The release package is a drag-to-Applications disk image. The app is also
# retained locally for development and signature validation.
ditto "$APP" "$DEST/$NAME.app"
"$ROOT/scripts/package-macos-dmg.sh" "$APP" "$DEST/$NAME.dmg"
shasum -a 256 "$DEST/$NAME.dmg" | sed "s|$DEST/||" > "$DEST/$NAME.sha256"
echo "Built $DEST/$NAME.dmg"
