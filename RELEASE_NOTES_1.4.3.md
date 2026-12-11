# FokusZeit v1.4.3 — Visual clarity patch

**Publisher:** MTYOURMIND  
**Type:** Visual quality and Windows display compatibility; no new features.

## Improvements

- Readable **13 px desktop footer** (minimum 12 px on narrow layouts) instead of the former **9–10 px** text. More legible foreground color and comfortable spacing, including dark mode.
- Native text antialiasing instead of forcing `-webkit-font-smoothing: antialiased` on Windows Chromium windows.
- Brand subtitle and muted metadata no longer rely on the smallest font sizes at desktop zoom.
- Redesigned **per-size, high-resolution Windows stopwatch icon**, with **16, 20, 24, 32, 40, 48, 64, 128 and 256 px** versions. All nine variants are embedded directly into the application's and installer's Windows resources.
- Explicitly verified **Per-Monitor V2 DPI awareness** and synchronized Windows VERSIONINFO / manifest metadata for **1.4.3**.
- Added resource integrity regression tests so a future icon upgrade cannot silently leave the Windows EXE/taskbar icon behind.
- Preserved the existing minimalist green interface, its SVG controls, offline support, six-language UI and light/dark themes.

## Upgrading

Download `FokusZeit-Setup.exe` from [the v1.4.3 GitHub Release](https://github.com/MTYOURMIND/FokusZeit/releases/tag/v1.4.3) and run it. It upgrades the existing installation and updates Desktop/Start Menu shortcuts. Your data remains in `%APPDATA%\FokusZeit` and is not deleted. An existing *pinned* taskbar shortcut may need to be unpinned and pinned again for Windows to clear its icon cache.

## Verification

- `go test ./...` verifies the timer, Pomodoro, persistence, locale assets, 9 ICO frames, matching embedded Windows resources and DPI manifest.
- `python qa/visual_scaling_check.py` checks computed font sizes and clipping across several viewport widths and `deviceScaleFactor` settings using a real local backend and Chromium.
- `python qa/production_asset_ui_e2e.py` validates the shipped frontend through the local Go backend, including timers, language selection and persistence.
- Go `windows/amd64` offline installer is assembled by `build_windows.ps1` / `scripts/build_release.sh` and GitHub Actions.

**Limitations:** Native Windows shell icon cache and SmartScreen behaviour cannot be fully tested from Linux; the EXE is not code-signed. No absolute RAM limit is claimed. The package does not include any telemetry or server features.
