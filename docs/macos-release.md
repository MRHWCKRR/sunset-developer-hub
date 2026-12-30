# macOS port — 0.1.1

## Install
Extract the arm64 ZIP on Apple Silicon (M1–M5 and later compatible systems) or Universal ZIP on Apple Silicon/Intel. The archive contains Sunset Developer Hub.app; move it to Applications if desired. Minimum deployment target macOS 13.0. No Go, Node, Python or additional browser installation is required for normal use.

The .app is ad-hoc signed and signature-verified, not Developer ID signed/notarized. macOS Gatekeeper may block the first launch of a downloaded build; if you trust this exact project build, use the system's ordinary per-app Open Anyway approval. Do not disable Gatekeeper system-wide. Real ESP32 flashing requires an independently installed esptool available to the application process; a Finder-launched app may not inherit shell PATH. Terminal launch of Contents/MacOS/SunsetDeveloperHub is supported for development with an appropriate PATH.

## Changes
- Native Cocoa window with WKWebView, Dock icon, resize/full screen, standard keyboard/edit menu, and Cmd+Q/Cmd+W.
- Same embedded UI, virtual hardware model, and Go serial backend as Windows.
- Native open panel for firmware selection and save sheet for generated exports, restricted to the local app origin.
- Local-only authenticated backend, no externally loaded webpages or popups.
- Reproducible arm64 and x86_64 builds and Universal app bundle, with ad-hoc signing and ZIP packaging.
- Windows build remains available and Linux development browser fallback remains intact.

## Verification
- Node frontend checks and all 5 model tests passed.
- Go packages tested on arm64; 2 backend tests passed.
- Built arm64 binary and x86_64 binary; lipo confirmed Universal app has both slices.
- Both app bundles passed codesign --verify --strict.
- Apple Silicon app launched on development Mac. Native UI visually inspected and successful simulator navigation, serial-port dropdown populated from macOS, firmware file chooser and diagnostics save sheet opened and canceled.
- No real development board was connected; physical serial transfer/flashing not tested. Intel slice compiled but has not been executed on Intel hardware. No Apple notarization service was used.
