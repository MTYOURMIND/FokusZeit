# FokusZeit

![FokusZeit v1.4.4 desktop preview](docs/FokusZeit-v1.4.4.png)

**A calm, offline-first focus timer and task planner for Windows, by MTYOURMIND.**

FokusZeit puts your timer first. It includes a countdown, stopwatch, Pomodoro mode, a mini window with always-on-top, notes, deadline-based tasks, a history of your focus sessions, and backup/restore. There are no accounts, subscriptions, advertisements, group features, or online service requirements for daily use.

**Publisher:** MTYOURMIND  
**Current version:** 1.4.6  
**Interface language on a fresh install:** English; six-language interface with immediate preview, Save to persist, Cancel to restore your previous selection.  
**Windows:** Windows 10/11, x64; requires an installed Edge, Chrome or Brave for the app window.

## Install (one file)

1. Download **`FokusZeit-Setup.exe`** from the [Releases page](https://github.com/MTYOURMIND/FokusZeit/releases).
2. Run the setup file once. It will install to `%LOCALAPPDATA%\Programs\FokusZeit\FokusZeit.exe` and create **FokusZeit** shortcuts on the **Desktop** and in the **Start menu**.
3. FokusZeit opens when installation completes. No administrator permissions, account, or separate updater are required.

The installer upgrades an existing app in the standard installation location automatically. It also searches known earlier, portable 1.0–1.4.1 release files under your Desktop and Downloads (including subfolders) and renames **only checksum-matched original executable files** to `.bak`. Unknown files are never deleted or modified. Existing desktop shortcuts are updated to point to the installed application. Old code/source folders are not removed.

**Your study data stays separate** in `%APPDATA%\FokusZeit`. The installer never removes or resets that folder; your paused timer, notes, tasks, history and device ID stay intact. If you have important records, use **Settings → Export backup** before upgrading.

## Automatic updates (GitHub Releases)

After a release is published to the `MTYOURMIND/FokusZeit` repository, installed copies can check the latest public GitHub Release on startup and download a newer `FokusZeit-Setup.exe` **only when the timer is paused**. FokusZeit verifies the file size and SHA-256 digest supplied in the GitHub Release API, and then runs the same installer automatically. It will never interrupt a running focus session. If the network is down, it simply runs offline and tries again on a later launch.

Updates cannot operate before a public repository and an appropriately named GitHub Release exist. The app is unsigned; on some PCs Microsoft Defender SmartScreen may show an unknown publisher warning. Do not disable SmartScreen system-wide.

## Visual clarity (v1.4.4)

The footer now uses readable 12–13px text instead of tiny 9–10px captions, with improved contrast and native text rendering. A refined vector stopwatch icon is rasterized individually at **9 Windows sizes (16–256px)** and embedded in both the main EXE and installer. Windows PerMonitorV2 awareness is retained; the CSS is verified at several viewport sizes and 100%, 125%, 150% and 200% display scaling. The original minimal interface is unchanged. In v1.4.4, Chromium app-mode also uses the same high-resolution icon as the executable, and the redundant footer slogan has been removed. See [v1.4.4 release notes](RELEASE_NOTES_1.4.4.md).

## Features

- Countdown with custom length, stopwatch, and Pomodoro sessions. Timer modes always respond; after starting a session, changing modes asks for two confirmations before archiving the previous focus time.
- Optional mini window, always on top, millisecond display.
- Persistent **paused** state after closing, restarting or powering off; resets require **two confirmations**.
- Date-based tasks with priorities, notes, creation timestamps, deadlines, completion history, and overdue previews.
- Today/week/total focus minutes, activity history, and CSV export.
- Local device ID, full backup/restore, optional Windows startup, dark/light mode.
- English (default on new installs), German, Turkish, French, Spanish, Italian language options. The entire interface, including timers, tasks, mini window, dialogs, statistics and settings, is translated in all six languages. Selecting a language previews it immediately; saving makes it persistent. Closing Settings without saving restores the previous language.

### Privacy and performance

The timer, planner, notes and statistics work without internet and are saved locally. Only the optional automatic update check communicates with GitHub; there are no analytics or advertising trackers. The Go core does not embed a browser runtime: it opens your existing supported browser in a focused window. Actual total RAM consumption also depends on the browser. No specific RAM ceiling is guaranteed.

## Build from source

Prerequisites: Go **1.23+**. On Windows, open PowerShell in the repository root:

```powershell
./build_windows.ps1
```

This builds:

- `dist/FokusZeit.exe`: application executable.
- `dist/FokusZeit-Setup.exe`: self-contained offline installer, with SHA-256-checked embedded app.
- `dist/SHA256SUMS.txt`: installer checksum.

You can also build from Linux/macOS with a cross-compiling Go toolchain; see `scripts/build_release.sh`.

Run tests with `go test ./...` (including nine icon/resource consistency checks). The production asset route is covered by `TestEveryShippedFrontendAssetIsServedByRealRouter` to prevent the former 1.4.1 blank/stuck interface regression. Live-backend browser regression suites: `python qa/production_asset_ui_e2e.py` and `python qa/visual_scaling_check.py` (requires Chromium and Playwright). Windows shortcuts, SmartScreen, and live self-update still require verification on a real Windows machine prior to a public production release.

## Releases under MTYOURMIND

The public repository is **`MTYOURMIND/FokusZeit`**. Release automation builds a self-contained Windows installer whenever a version tag is pushed. GitHub Actions (`.github/workflows/release.yml`) builds and attaches `FokusZeit-Setup.exe` to the corresponding release automatically. See [docs/RELEASING.md](docs/RELEASING.md) for exact commands and a checklist. Updates are published as versioned GitHub Releases with SHA-256 checksums.

## License

[MIT License](LICENSE). See [THIRD_PARTY_NOTICES.txt](THIRD_PARTY_NOTICES.txt) for third-party notices.

## Windows taskbar / desktop icon parity (v1.4.6)

Version 1.4.5's special pixel-drawn small icons looked different from the desktop shortcut. **Version 1.4.6 removes the separate taskbar artwork.** The existing 256px desktop icon is the single source for every smaller, antialiased icon size. The EXE, setup, browser favicon and native Win32 window icon all use the same stopwatch design. The native window title fix is retained. If an old pinned icon remains, unpin it, close the app, install v1.4.6 and pin again. See [release notes](RELEASE_NOTES_1.4.6.md).
