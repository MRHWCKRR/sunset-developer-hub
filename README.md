# Sunset Developer Hub 0.1.3

Cross-platform, offline portable desktop workstation for Sunset. The executable contains the full application and uses the Windows system WebView2 runtime; no Node, Go or Python installation is needed for simulation or serial monitoring. This release uses Go + WebView2 rather than Tauri because the development host is macOS and a portable Windows binary can be cross-built without MSVC/Rust. The UI and backend are platform-neutral; Native adapters use WebView2 on Windows and Cocoa/WKWebView on macOS. Linux still has browser development mode.

## Downloads

**[Download the latest release](https://github.com/MRHWCKRR/sunset-developer-hub/releases/latest)**

Each release contains Windows x86, Windows x64, macOS ARM64 DMG, macOS Intel x64 DMG, Linux x64, and GitHub-generated source archives. Linux is currently a browser-backed preview. The repository and release downloads are public.

## Run
Download the Windows x86 or x64 ZIP, extract it and launch SunsetDeveloperHub.exe. Windows 10/11 with Microsoft Edge WebView2 Runtime required (normally already installed). The binary is unsigned; Windows may present a publisher warning. Verify the supplied SHA-256 before running. It does not require administrator access. No remote service, account or AI usage required. Extensions are saved in the user's configuration directory.

On macOS 13+, open the Apple Silicon or Intel DMG, drag Sunset Developer Hub.app into Applications, eject the disk image, and launch the installed app. No external runtime is required. The app is ad-hoc signed, not Apple-notarized; macOS may require explicit local approval in System Settings > Privacy & Security. For ESP32 programming, esptool must be installed separately and visible in PATH.

## First release
- Behavioral Sunset OS simulator, CYD 480x320 and custom 1280x720 profiles, clickable touch UI, directional/selection/home/back/power/volume controls and keyboard navigation.
- Virtual GPIO, SD, battery, brightness, volume, Wi-Fi/Bluetooth/link, synthetic CPU/RAM/storage, fault injection, self-test, crash and recovery.
- Declarative JSON app studio with immediate preview, package installation/launch/removal, manifest export.
- Native serial enumeration, connect at supported baud rates, read/write text, export physical serial output. A port is never automatically identified as Sunset. Opening a serial port may reset a development board.
- Firmware file staging in simulated mode; separate physical ESP32 programming path for CYD/DevKit with esptool v5+ installed in PATH, actual detected port, explicit 4 KiB aligned offset and typed confirmation. Uses chip identification before attempting a write. Know the image and build-specific offset; do not guess. Chip identification isn't board identity. No custom PCB flashing, real recovery, automatic offsets or real coprocessor updates yet.
- Logs and diagnostic JSON export; real serial output does not masquerade as synthetic telemetry.

Simulator is not cycle-accurate and does not compile or run ESP-IDF/CYD firmware, decode media or execute arbitrary SDK code. App SDK is an intentionally constrained preview contract, not a production firmware ABI. Real-device telemetry/GPIO/extension transfer need a versioned firmware RPC protocol and hardware validation. The engineering handover is not a manufacturing release.

## Build
Install Go 1.25+ and Node 22+ (Node is only needed for frontend tests). From the repository root:

```sh
npm test
npm run check
go test ./...
go build -o sunset-hub .
```

Windows PowerShell x64 portable build:
```powershell
$env:GOOS="windows"
$env:GOARCH="amd64"
$env:CGO_ENABLED="0"
go build -trimpath -ldflags="-s -w -H=windowsgui" -o Sunset-Developer-Hub-0.1.3-win-x64.exe .
```

macOS native app bundle (install Xcode Command Line Tools first):

```sh
./scripts/build-macos.sh arm64
./scripts/build-macos.sh universal
```

On macOS/Linux, for browser development mode: run `go run . -browser` to start the locally authenticated backend and open the default browser. Stop it with Ctrl+C. Serial enumeration depends on OS drivers and permissions.

For Linux x64, extract the tar.gz and run `./sunset-developer-hub -browser` in a terminal. Keep it open until finished.

## Publishing a release

1. Update the version in `package.json`, the UI version, macOS Info.plist (including its build number) and create `docs/releases/vX.Y.Z.md`.
2. Commit the release and push main.
3. Create and push a matching Git tag, e.g. `git tag v0.1.3 && git push origin v0.1.3`.
4. The Publish GitHub release workflow builds all five packages, checks that every expected download exists, then publishes a Latest release. GitHub generates the source archives itself. Existing releases are never overwritten.

## Architecture
- `ui/model.js`: pure virtual hardware/state transitions and SDK manifest validation, no native API calls.
- `ui/app.js`: UI, user intent, native bridge API; all external content rendered as escaped text.
- `internal/bridge`: real serial and optional esptool subprocess, port validation, bounded buffers, local persistence. No generic shell command endpoint.
- `main.go`: embedded assets, random loopback port and random per-run token, origin/host checks, static CSP.
- `desktop_windows.go`: WebView2 adapter; `desktop_other.go`: browser development adapter. `desktop_darwin.go` / `desktop_darwin.m`: native Cocoa/WKWebView, including local file picking and export save sheets. A future Linux adapter can use WebKitGTK.
- `tests/`: deterministic frontend tests; Go backend tests cover local token/origin/host checks and firmware input validation.

## Engineering references
- [Sunset OS](https://github.com/MRHWCKRR/Sunset) commit 44d317678c2b9742f1bfc0f37b64e287daa6ec69, CYD v0.4.3
- [Sunset Dashboard](https://github.com/MRHWCKRR/Sunset-dashboard) commit 63f7d6f, existing media converter (not bundled)
- Sunset_Engineering_Handover.zip, Library version 11 (2026-12-28): START_HERE, Expansion_actual.csv, Audit_summary and controls update.
- Sunset_Feature_Feasibility_Research.md, 2026-12-29: P4 host, RP2350 instruments, C6 wireless, audio ESP32, capability broker and desktop mock HAL.
- See docs/architecture.md for milestones and known limits.

Third-party libraries: go-webview2 (MIT), go-winloader (MIT), go.bug.st/serial (BSD-3-Clause), golang.org/x/sys (BSD-3-Clause); see THIRD_PARTY_NOTICES.txt. WebView2 runtime and esptool are separate dependencies.

## In-app updates

Settings → Software updates checks GitHub at startup and every 30 minutes. Enable automatic downloads to prepare updates silently while working, then select Restart & install. The signed release manifest is embedded in release notes; the download is checked against its SHA-256 and Ed25519 signature before replacement. No GitHub account is required. Install macOS in Applications and extract Windows/Linux packages into a writable folder. Saved workspace data remains in the user configuration directory. OS-level signing/notarization is separate.
