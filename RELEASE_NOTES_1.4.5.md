# FokusZeit v1.4.5 - Windows taskbar icon hotfix

This is a focused Windows visual-quality update. No online services, new menus, or changes to the timer data format are introduced.

## Root cause fixed

The live Chromium app-window title uses **EM DASH** (`— FokusZeit`), but the native Windows title validator accepted only **EN DASH** (`– FokusZeit`). As a result, the previous `WM_SETICON` code silently rejected the actual FokusZeit window and left the taskbar icon to the browser fallback. v1.4.5 accepts both separators while still verifying the exact launched browser executable, its top-level Chrome window class, and its FokusZeit title. It also reapplies the correct icon after a verified mini-window interaction.

## Taskbar graphics

- Custom **pixel-aligned** 16, 20, 24, 32 and 40 px icon layers with stronger stopwatch strokes and no enlarged low-resolution raster. Larger 48, 64, 128 and 256 px desktop icon artwork remains unchanged.
- The same nine sizes are embedded in the main Windows executable, the installer, and the ICO favicon. Chromium now receives explicit 16/20/24/32/40/48/256 px PNG favicon choices with versioned URLs to avoid reusing the old favicon cache.
- The startup native icon worker revalidates the actual FokusZeit window and applies the DPI-matched `ICON_SMALL` and `ICON_BIG` icons again after Chromium finishes loading.
- Windows AppUserModel identity or system-wide icon cache settings are **not** changed or disabled.

## Data and compatibility

Your timer, notes, tasks, daily totals, language, and device ID remain in the separate local data directory. Standard in-place setup keeps these records. If an old taskbar pin retains the cached browser icon, unpin it, close FokusZeit, update the application and pin the new taskbar button.

## Verification

The source includes a Windows-only regression test for the original live title mismatch, new native-size icon checks, frontend asset/HTTP tests, and the existing timer, Pomodoro, language, and persistence tests. GitHub Actions runs these tests and cross-builds the official Windows installer.

**Note:** Native Windows taskbar rendering still depends on each PC's Windows Explorer icon cache and DPI settings; a real-machine visual check is recommended after updating. The EXE is not code-signed and may display a SmartScreen warning.
