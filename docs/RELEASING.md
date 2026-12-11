# Publishing FokusZeit for MTYOURMIND

This repo is configured to build a Windows installer on GitHub Actions. Publishing is a deliberate step; no build script uploads private files, and releases are not created until you push a matching version tag.

## First publication

1. In GitHub, sign into the correct account **MTYOURMIND** (or an account authorized to publish to that organization).
2. Create a new **public** repository named `FokusZeit`, with **no initial README** (this repository already has one).
3. From this folder:

   ```bash
   git init
   git branch -M main
   git add .
   git commit -m "Initial public release of FokusZeit 1.4.2"
   git remote add origin https://github.com/MTYOURMIND/FokusZeit.git
   git push -u origin main
   git tag v1.4.2
   git push origin v1.4.2
   ```

4. The **GitHub Release** workflow compiles `FokusZeit-Setup.exe`, checks SHA-256, runs tests, and uploads the finished EXE to **Releases**.
5. Check the release **Assets** include the expected name exactly: `FokusZeit-Setup.exe`. Only after that can existing installations receive automatic updates through the public GitHub Releases API.

## For later releases

Update version strings in `main.go`, `cmd/fokuszeit-setup/main_windows.go` and the version check in `.github/workflows/release.yml`; build and test, merge to main, then push a matching tag. Never re-use an old tag for changed binaries.

## Windows testing checklist

- [ ] Install on a clean Windows 10 or 11 account and confirm Desktop/Start links.
- [ ] Run without Internet, ensure timer and task planner work.
- [ ] Verify new install starts in **English** and language preference persists on later launches.
- [ ] Confirm `locale.js` actually loads (HTTP 200) in the installed Windows app, Pomodoro/stopwatch/countdown buttons work and no `Connecting…` hang remains.
- [ ] Try a mode change after pausing: first and second confirmations must be explicit, and saved progress must remain in history.
- [ ] Install over 1.0–1.4.1, check pause, notes, tasks and all recorded history remain.
- [ ] Check old executable is archived, not deleted, and source folders are untouched.
- [ ] Open mini window, always-on-top, millisecond display and double-confirm reset.
- [ ] Verify installer rerun leaves existing user data intact.
- [ ] Publish a subsequent version and test automatic update through GitHub Releases, including offline fallback and never interrupting an active session.
- [ ] Check Windows SmartScreen warning for unsigned installer. Consider Authenticode code signing for trustworthy public distribution.
