# FokusZeit 1.4.2 — Critical startup/UI repair

**Developer:** MTYOURMIND  
**Date:** 11 December 2026  
**Default language (new installations):** English

## Root cause

Version 1.4.1 embedded `web/locale.js` in the Go executable but did **not** list `locale.js` in the production HTTP route allowlist. Its request returned HTTP 404. `app.js` then attempted to use `window.FokusZeitLocale` before the locale module existed; the startup script crashed and the static German `Verbinden …` text stayed on screen. Timer mode buttons, including Pomodoro, never attached their event handlers. The older in-memory browser test bypassed the actual HTTP route and missed this critical defect.

## Fixes

- Production HTTP router now serves `/locale.js` with JavaScript MIME type and `Cache-Control: no-store`.
- New Go regression test extracts all JS/CSS paths from the shipped HTML and requires successful responses from the real router, including `locale.js`.
- New live-server browser integration test downloads the exact shipped app HTML, CSS and JavaScript from the production Go router and sends timer/task/settings requests to a real Go backend. The test runs in a real Chromium browser; because this CI blocks loopback-page navigation, it uses a test-only bridge to the actual backend (not a simulated backend).
- Countdown, stopwatch and Pomodoro tabs are active on a fresh timer. If the current session is protected, tapping another mode opens a **two-step confirmation** rather than appearing unresponsive. The actual change, reset and archival happen together in the backend after the second confirmation.
- A missing planner Due date translation is fixed for English, Turkish, German, French, Spanish and Italian.
- The setup supports upgrading the standardized installed app and recognizes the original 1.4.1 standalone binary by its exact SHA-256, in addition to earlier known releases. No arbitrary EXE is renamed.

## Data safety

On upgrade, the installer replaces the app, not the study data under `%APPDATA%\FokusZeit`. The state format remains version 1. A test created a real 1.4.1 data folder and opened it with the new 1.4.2 executable, verifying **exact** paused milliseconds, language, notes, tasks, history, daily totals and device ID.

## Validation performed

- `go test -race ./...` and `go vet ./...` passed.
- Real production router served index, `app.css`, `app.js` and `locale.js` successfully.
- 11 live-backend browser checkpoints passed, including Pomodoro, mode switch confirmation, six languages and Save/Cancel/reload, planner editing, notes, mini view, double-reset and process restart. No uncaught JS exceptions.
- Six-language isolated regression test and backend language-persistence test passed.
- Windows x64 application and one-file setup cross-compiled successfully. The installer payload digest is embedded and verified when run.

**Not verified on an actual Windows PC:** native app-window APIs, SmartScreen, Desktop shortcut installation and the Windows update flow. No software can honestly be guaranteed bug-free. Test on one Windows machine before publishing a broad release.
