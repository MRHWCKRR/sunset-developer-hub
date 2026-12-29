# Architecture and integration plan

The custom target is the Rev L-era electrical candidate (Rev M mechanical updates are requirements only). P4 with 32 MiB PSRAM candidate hosts UI/app services; C6 handles wireless; RP2350 handles instrument tasks; ESP32 audio handles Bluetooth Classic. C5, GNSS, LoRa, LF RFID, IMU, haptics and fuel gauge were proposed but not routed in v11. Physical controls include four-way navigation, Back, Select, Home/Macro, volume and power; Home/Macro routing is unresolved. J32 actual GPIO is P4 49–53 and audio ESP32 32/33/25/26/27. Do not model them as RP2350 pins. There were 60 Main unconnected items and 11 ERC violations: no physical custom target writes are permitted.

## Next milestones
1. Define Sunset USB CDC RPC v1: hello/board ID/firmware/capabilities; sequence IDs, bounded messages, timeouts, heartbeat and cancellation. Separate telemetry namespaces by processor and units; identify unknown values as unavailable instead of synthetic.
2. Implement portable C/C++ HAL + real/mock adapters shared by native firmware and an LVGL desktop rendering target; replace current behavioral preview when shared UI exists.
3. Introduce capability leases for pin ownership and peripheral conflict detection, GPIO high impedance on release; require validated board revision and explicit output enable.
4. Add signed package manifests, SDK permission checks, Lua with execution/memory budgets, local staging/rollback, device transfer protocol.
5. Implement per-chip independent reset/boot and programming paths, signed target-specific firmware, checksum/readback, recovery and rollback based on engineer-confirmed hardware. Keep external programming fixtures available.
6. Add native macOS/Linux desktop adapters and packaging; run Windows physical-device integration tests and runtime memory profiling.

Physical testing checklist: on a known CYD development board verify USB enumeration, serial boot output at 115200, send only documented diagnostic commands, unplug/reconnect, validate output export. Programming requires disposable dev board and correct build artifact/offset, existing backups, proper boot loader mode. No custom PCB power-up or flash until engineering approval. This first version has no production credentials, telemetry server or cloud dependency.
