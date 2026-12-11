# FokusZeit v1.4.4 — Taskbar icon and footer cleanup

This maintenance release fixes an issue left in 1.4.3: while the Windows executable contained a crisp multi-resolution icon, the actual FokusZeit window is a Chromium app-mode window and showed an unrelated, low-detail favicon on the Windows taskbar.

## Changes

- **Correct icon at its source:** replace the old inline 64-unit browser favicon with versioned `.ico` and 32/48/256px PNGs exported from the same genuine multi-size icon embedded in the EXE and installer.
- **Improve the live Windows taskbar icon:** when launching a verified FokusZeit Chromium app-mode window, apply the actual EXE icon using the appropriate Windows DPI sizes. The worker stops after startup and does not run continuously. No unrelated application windows are changed.
- **Remove the unwanted footer slogan** ("One step at a time" / "Adım adım.") entirely, in all languages. The footer now contains only version and local-storage information.
- **Make the remaining footer easier to read:** 14px on desktop and 13px on narrow screens.
- Keep the existing minimal green-and-white design, all six UI languages, timer, Pomodoro, tasks, data files, and two-step reset unchanged.

## Validation

- Go backend and Windows cross-build passed; frontend favicon assets are verified through the **actual HTTP router**, including size, MIME type and ICO equality.
- Browser/real-backend checks covered 11 major workflows, including Pomodoro, task history, language changes, Save/Cancel, mini window, and disk persistence after restart.
- Optical CSS tests covered 100%, 125%, 150% and 200% device scales with no clipping or JavaScript errors.
- The real Windows taskbar icon cannot be visually tested in this Linux CI environment. If a **previously pinned** taskbar button retains the old icon, unpin it, run the updated FokusZeit from the Desktop shortcut, and pin that new button again; Windows may cache old icons.

## Update from v1.4.3

Download `FokusZeit-Setup.exe` from this Release. Close FokusZeit and run the installer; there is no need to uninstall. Your local timer, tasks, notes, statistics and installation-specific device ID remain in `%APPDATA%\\FokusZeit` and are not removed by the installer.

The installer is unsigned, so Windows SmartScreen may warn. Only run if you trust the files from the official MTYOURMIND/FokusZeit repository.
