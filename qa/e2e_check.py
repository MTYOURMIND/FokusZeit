"""Focused browser + persistence integration checks. Requires Playwright.

Usage: python qa/e2e_check.py --binary /path/to/fokuszeit --browser /path/to/chromium
The distributed Windows binary itself is not executed by this Linux check.
"""
import argparse
import json
import os
from pathlib import Path
import signal
import subprocess
import tempfile
import time
import urllib.parse
import urllib.request
from playwright.sync_api import sync_playwright, expect


def run(binary, browser_path, preview):
    checks = []
    with tempfile.TemporaryDirectory(prefix="fokuszeit-e2e-") as folder:
        process = None

        def start_process():
            nonlocal process
            process = subprocess.Popen([binary, "--headless", "--data-dir", folder], stdout=subprocess.PIPE, text=True)
            app_url = process.stdout.readline().strip()
            assert app_url.startswith("http://127.0.0.1:"), app_url
            return app_url

        def stop_process(abrupt=False):
            nonlocal process
            if process and process.poll() is None:
                process.send_signal(signal.SIGKILL if abrupt else signal.SIGINT)
                try:
                    process.wait(timeout=5)
                except subprocess.TimeoutExpired:
                    process.kill()
                    process.wait()

        app_url = start_process()
        token = urllib.parse.parse_qs(urllib.parse.urlparse(app_url).query)["token"][0]
        origin = app_url.split("/?")[0]

        def api(action=None, **values):
            target = origin + ("/api/action" if action else "/api/state")
            body = json.dumps({"action": action, **values}).encode() if action else None
            request = urllib.request.Request(target, data=body, headers={"X-Fokus-Token": token, "Content-Type": "application/json"})
            with urllib.request.urlopen(request, timeout=5) as response:
                return json.load(response)

        def wait_for(predicate, timeout=5):
            deadline = time.monotonic() + timeout
            while time.monotonic() < deadline:
                state = api()["state"]
                if predicate(state):
                    return state
                time.sleep(.08)
            raise AssertionError("Backend condition not reached")

        try:
            with sync_playwright() as playwright:
                browser = playwright.chromium.launch(executable_path=browser_path, headless=True, args=["--no-sandbox"])
                page = browser.new_page(viewport={"width": 1200, "height": 800}, locale="de-DE")
                errors = []
                page.on("pageerror", lambda error: errors.append(str(error)))
                page.goto(app_url)
                expect(page.locator("#save-status")).to_contain_text("Gespeichert")
                assert page.evaluate("document.documentElement.scrollWidth <= innerWidth")
                assert page.locator("#toggle-timer").bounding_box()["y"] < 720
                if preview:
                    page.screenshot(path=preview, full_page=True)
                checks.append("Real UI loads without horizontal overflow; primary controls visible")

                page.locator("#subject-input").fill("MATH255 – Übung")
                page.locator("#subject-input").press("Enter")
                wait_for(lambda s: s["timer"]["subject"] == "MATH255 – Übung")
                page.locator("#toggle-timer").click()
                wait_for(lambda s: s["timer"]["running"])
                page.wait_for_timeout(1300)
                page.locator("#toggle-timer").click()
                paused = wait_for(lambda s: not s["timer"]["running"])
                elapsed = paused["timer"]["elapsedMs"]
                assert elapsed >= 1000, elapsed
                page.reload()
                expect(page.locator("#save-status")).to_contain_text("Gespeichert")
                assert api()["state"]["timer"]["elapsedMs"] == elapsed
                checks.append("Start/pause and page reload preserve exact paused elapsed time")

                page.locator("#reset-timer").click()
                expect(page.locator("#confirm-step")).to_contain_text("1 VON 2")
                assert api()["state"]["timer"]["elapsedMs"] == elapsed
                page.locator("#confirm-accept").click()
                expect(page.locator("#confirm-step")).to_contain_text("2 VON 2")
                assert api()["state"]["timer"]["elapsedMs"] == elapsed
                page.locator("#confirm-cancel").click()
                assert api()["state"]["timer"]["elapsedMs"] == elapsed
                page.locator("#reset-timer").click()
                page.locator("#confirm-accept").click()
                expect(page.locator("#confirm-step")).to_contain_text("2 VON 2")
                page.locator("#confirm-accept").click()
                expect(page.locator("#confirm-dialog")).not_to_be_visible()
                reset = wait_for(lambda s: s["timer"]["elapsedMs"] == 0)
                assert len(reset["history"]) == 1 and reset["history"][0]["focusMs"] == elapsed
                checks.append("Reset remains unchanged through first confirmation and cancel; final reset preserves learning history")

                page.locator('[data-mode="stopwatch"]').click()
                wait_for(lambda s: s["timer"]["mode"] == "stopwatch")
                page.locator("#toggle-timer").click()
                wait_for(lambda s: s["timer"]["running"])
                page.wait_for_timeout(1100)
                page.locator("#toggle-timer").click()
                wait_for(lambda s: not s["timer"]["running"])
                page.locator("#finish-session").click()
                page.locator("#confirm-accept").click()
                expect(page.locator("#confirm-step")).to_contain_text("2 VON 2")
                page.locator("#confirm-accept").click()
                expect(page.locator("#confirm-dialog")).not_to_be_visible()
                wait_for(lambda s: len(s["history"]) == 2)
                checks.append("Stopwatch and two-confirmation session finish work")

                page.locator('.navigation [data-view="plan"]').click()
                page.locator("#task-input").fill("ME343: Spline üben")
                page.locator('#task-form button[type="submit"]').click()
                expect(page.locator("#task-list")).to_contain_text("Spline üben")
                page.locator("#task-list .task-checkbox").check()
                wait_for(lambda s: len(s["tasks"]) == 1 and s["tasks"][0]["done"])
                notes = "Für morgen: Resonanz prüfen.\nTürkçe: öğrenme; Deutsch: Grüße."
                page.locator("#notes-input").fill(notes)
                wait_for(lambda s: s["notes"] == notes)
                expect(page.locator("#notes-status")).to_have_text("Gespeichert")
                page.reload()
                expect(page.locator("#save-status")).to_contain_text("Gespeichert")
                page.locator('.navigation [data-view="plan"]').click()
                expect(page.locator("#notes-input")).to_have_value(notes)
                checks.append("Tasks, completion state and Unicode multiline notes survive reload")

                page.locator('.header-actions .settings-trigger').click()
                page.locator("#theme-input").select_option("dark")
                page.locator('#settings-form button[type="submit"]').click()
                expect(page.locator("html")).to_have_attribute("data-theme", "dark")
                page.locator('.header-actions .settings-trigger').click()
                with page.expect_download() as download_info:
                    page.locator("#export-backup").click()
                backup_path = str(Path(folder) / "test-backup.json")
                download_info.value.save_as(backup_path)
                backup = json.loads(Path(backup_path).read_text())
                assert backup["notes"] == notes and backup["timer"]["running"] is False
                page.locator('.dialog-heading .close-settings').click()
                page.locator("#notes-input").fill("Zwischenstand nach Export")
                wait_for(lambda s: s["notes"] == "Zwischenstand nach Export")
                page.locator('.header-actions .settings-trigger').click()
                page.locator("#backup-input").set_input_files(backup_path)
                expect(page.locator("#confirm-step")).to_contain_text("1 VON 2")
                page.locator("#confirm-accept").click()
                expect(page.locator("#confirm-step")).to_contain_text("2 VON 2")
                assert api()["state"]["notes"] == "Zwischenstand nach Export"
                page.locator("#confirm-accept").click()
                expect(page.locator("#confirm-dialog")).not_to_be_visible()
                wait_for(lambda s: s["notes"] == notes)
                assert list(Path(folder).glob("before-import-*.json"))
                checks.append("Theme, JSON download and two-confirmation restore with recovery copy work")

                page.locator('.navigation [data-view="stats"]').click()
                expect(page.locator("#history-body tr")).to_have_count(2)
                with page.expect_download() as csv_info:
                    page.locator("#export-csv").click()
                csv_path = str(Path(folder) / "test-history.csv")
                csv_info.value.save_as(csv_path)
                assert "MATH255" in Path(csv_path).read_text(encoding="utf-8-sig")
                checks.append("Statistics show completed sessions; CSV export contains real session values")

                page.locator('.navigation [data-view="timer"]').click()
                page.locator("#focus-toggle").click()
                expect(page.locator("body")).to_have_class("focus-mode")
                page.keyboard.press("Escape")
                expect(page.locator("body")).not_to_have_class("focus-mode")
                page.set_viewport_size({"width": 390, "height": 844})
                assert page.evaluate("document.documentElement.scrollWidth <= innerWidth")
                checks.append("Focus view, Escape and small-width layout work")

                page.locator("#toggle-timer").click()
                wait_for(lambda s: s["timer"]["running"])
                page.wait_for_timeout(1150)
                page.close()
                closed = wait_for(lambda s: not s["timer"]["running"])
                saved_elapsed = closed["timer"]["elapsedMs"]
                assert saved_elapsed > 0
                checks.append("Closing the actual UI pauses and saves the timer")
                browser.close()
                assert not errors, errors

            stop_process()
            app_url = start_process()
            token = urllib.parse.parse_qs(urllib.parse.urlparse(app_url).query)["token"][0]
            origin = app_url.split("/?")[0]
            restored = api()["state"]
            assert not restored["timer"]["running"] and restored["timer"]["elapsedMs"] == saved_elapsed
            assert restored["notes"] == notes
            checks.append("Fresh backend process restores exact paused state and notes")

            api("start")
            time.sleep(1.35)
            stop_process(abrupt=True)
            checkpoint = json.loads(Path(folder, "state.json").read_text())["state"]["timer"]["elapsedMs"]
            time.sleep(.2)
            app_url = start_process()
            token = urllib.parse.parse_qs(urllib.parse.urlparse(app_url).query)["token"][0]
            origin = app_url.split("/?")[0]
            recovered = api()["state"]
            assert not recovered["timer"]["running"] and recovered["timer"]["elapsedMs"] == checkpoint
            checks.append("Forced process kill recovers last disk checkpoint paused without offline time")
            return {"passed": len(checks), "checks": checks, "javascript_errors": errors}
        finally:
            stop_process()


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("--binary", required=True)
    parser.add_argument("--browser", required=True)
    parser.add_argument("--preview")
    args = parser.parse_args()
    print(json.dumps(run(args.binary, args.browser, args.preview), ensure_ascii=False, indent=2))
