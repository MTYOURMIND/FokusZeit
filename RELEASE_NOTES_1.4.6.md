# FokusZeit v1.4.6 - Taskbar icon matches the desktop shortcut

This hotfix responds to a visible inconsistency reported on Windows: the taskbar icon looked pixelated and unlike the desktop shortcut.

## Fixed

- **One icon design, everywhere.** Removed individually hand-drawn, pixel-art taskbar icons introduced in 1.4.5. All smaller 16, 20, 24, 32, and 40 pixel icon layers are now made directly from the **actual existing 256px desktop stopwatch icon** using high-quality antialiased resizing. The original desktop 48/64/128/256 layers remain unchanged.
- **Matching Windows resources.** The embedded EXE and installer resources, the Chromium taskbar window icon, and every versioned web favicon now use the same original desktop artwork, including its clock hands, crown, diagonal tick, green background and rounded corners.
- **Browser icon cache invalidation.** Chromium favicons use new `v146` filenames; old `v145` assets and the pixel-art generation script are removed.
- **Regression coverage.** New Go tests require antialiased small icons and exact pixel parity between favicon images and corresponding native icon layers. Existing timer, Pomodoro, language, task, state-persistence, and Windows build tests remain in place.

## Updating on Windows

Close FokusZeit. If its icon was pinned to the Windows taskbar, **unpin that old shortcut** first. Install the new `FokusZeit-Setup.exe`, launch FokusZeit using the new Desktop shortcut, then pin it again. This refreshes Windows' pinned shortcut icon cache.

The taskbar icon will necessarily occupy fewer physical pixels than the desktop icon, but it now uses **the same source artwork**, not a separate simplified drawing. The color of any hover/selection tile behind the taskbar icon is controlled by Windows.

## Data safety

The installer updates program files only. Your paused timer, tasks, notes, focus history, preferences and local device ID remain in the separate user data directory. Offline operation is unchanged.

## Verification

Go test suite and Windows cross-compilation pass in CI. The physical Windows taskbar result cannot be fully validated on a Windows desktop from this environment; a real Windows installation is still the final visual check.
