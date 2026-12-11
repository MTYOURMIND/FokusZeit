"""Checks upgrading a real v1.0 data folder and same-document mini interactions.

Run with --binary NEW_LINUX_BUILD --old-binary V1_0_LINUX_BUILD --browser CHROMIUM.
Windows placement/topmost and the native updater dialog require Windows runtime.
"""
import argparse
import json
from pathlib import Path
import signal
import subprocess
import tempfile
import time
import urllib.parse
import urllib.request
from playwright.sync_api import sync_playwright, expect


def check(binary, old_binary, browser_path, preview):
    checks = []
    with tempfile.TemporaryDirectory(prefix="fokuszeit-upgrade-") as directory:
        process = None
        origin = token = app_url = ""

        def start(path):
            nonlocal process, origin, token, app_url
            process = subprocess.Popen([path, "--headless", "--data-dir", directory], stdout=subprocess.PIPE, text=True)
            app_url = process.stdout.readline().strip()
            assert app_url.startswith("http://127.0.0.1:"), app_url
            origin = app_url.split("/?")[0]
            token = urllib.parse.parse_qs(urllib.parse.urlparse(app_url).query)["token"][0]

        def stop():
            if process and process.poll() is None:
                process.send_signal(signal.SIGINT)
                try:
                    process.wait(timeout=5)
                except subprocess.TimeoutExpired:
                    process.kill()
                    process.wait()

        def api(action=None, **payload):
            data = json.dumps({"action": action, **payload}).encode() if action else None
            request = urllib.request.Request(origin + ("/api/action" if action else "/api/state"), data=data,
                headers={"X-Fokus-Token": token, "Content-Type": "application/json"})
            with urllib.request.urlopen(request, timeout=5) as response:
                return json.load(response)

        def wait_state(test):
            deadline = time.monotonic() + 5
            while time.monotonic() < deadline:
                state = api()["state"]
                if test(state):
                    return state
                time.sleep(.05)
            raise AssertionError("Expected timer state not reached")

        def in_view(page, selector):
            box = page.locator(selector).bounding_box()
            assert box is not None, selector
            dimensions = page.viewport_size
            assert box["x"] >= -1 and box["y"] >= -1 and box["x"] + box["width"] <= dimensions["width"] + 1 and box["y"] + box["height"] <= dimensions["height"] + 1, (selector, box, dimensions)

        try:
            start(old_binary)
            api("set_subject", subject="MATH255")
            api("notes", notes="Notizen aus Version 1.0: unverändert übernehmen.")
            api("task_add", title="Erhaltene Lernaufgabe")
            api("start")
            time.sleep(.45)
            before = api("pause")["state"]
            stop()
            start(binary)
            upgraded = api()["state"]
            for key in ["timer", "notes", "tasks", "history", "daily", "settings", "subjects"]:
                assert before[key] == upgraded[key], key
            checks.append("Real v1.0 data opens unchanged in v1.1, including exact paused timer, tasks and notes")

            with sync_playwright() as p:
                browser = p.chromium.launch(executable_path=browser_path, headless=True, args=["--no-sandbox"])
                page = browser.new_page(viewport={"width": 1200, "height": 800}, locale="de-DE")
                errors = []
                actions = []
                page.on("pageerror", lambda error: errors.append(str(error)))
                page.on("request", lambda request: actions.append(request.post_data) if request.url.endswith("/api/action") else None)
                page.goto(app_url)
                expect(page.locator("#save-status")).to_contain_text("Gespeichert")
                paused = api()["state"]["timer"]
                action_count = len(actions)
                page.locator("#mini-toggle").click()
                expect(page.locator("body")).to_have_class("mini-mode")
                expect(page.locator("#mini-enlarge")).to_be_enabled()
                page.set_viewport_size({"width": 380, "height": 290})
                for selector in ["#timer-value", "#toggle-timer", "#mini-enlarge", "#pin-toggle", "#mini-save-status"]:
                    in_view(page, selector)
                expect(page.locator("#pin-toggle")).to_be_disabled()
                assert len(actions) == action_count
                assert api()["state"]["timer"] == paused
                checks.append("Entering mini never calls a timer mutation; 380×290 controls fit and unsupported native pin is honest")

                # Hide only the short unsupported-platform notification before the
                # internal screenshot; on the actual Windows app it does not appear.
                page.wait_for_timeout(3600)
                if preview:
                    page.screenshot(path=preview)
                page.set_viewport_size({"width": 320, "height": 230})
                for selector in ["#timer-value", "#toggle-timer", "#mini-enlarge", "#pin-toggle"]:
                    in_view(page, selector)
                assert page.evaluate("document.documentElement.scrollWidth <= innerWidth")
                checks.append("Mini also fits at320×230 without horizontal scrolling")

                page.locator("#reset-timer").click()
                expect(page.locator("#confirm-step")).to_contain_text("1 VON 2")
                in_view(page, "#confirm-cancel")
                page.locator("#confirm-accept").click()
                expect(page.locator("#confirm-step")).to_contain_text("2 VON 2")
                in_view(page, "#confirm-cancel")
                page.locator("#confirm-cancel").click()
                assert api()["state"]["timer"]["elapsedMs"] == paused["elapsedMs"]
                checks.append("Two-confirmation reset remains usable in tiny mini view; cancel retains progress")

                page.reload()
                expect(page.locator("body")).to_have_class("mini-mode")
                expect(page.locator("#mini-enlarge")).to_be_enabled()
                assert api()["state"]["timer"]["elapsedMs"] == paused["elapsedMs"]
                checks.append("Reload retains the per-window mini view and paused progress")

                page.locator("#toggle-timer").click()
                started = wait_state(lambda s: s["timer"]["running"])
                timer_id = started["timer"]["id"]
                action_count = len(actions)
                page.locator("#mini-enlarge").click()
                expect(page.locator("body")).not_to_have_class("mini-mode")
                page.set_viewport_size({"width": 800, "height": 400})
                in_view(page, "#toggle-timer")
                page.locator("#timer-face").click()
                page.keyboard.press("m")
                expect(page.locator("body")).to_have_class("mini-mode")
                expect(page.locator("#mini-enlarge")).to_be_enabled()
                page.locator("#timer-face").click()
                page.keyboard.press("Escape")
                expect(page.locator("body")).not_to_have_class("mini-mode")
                assert len(actions) == action_count
                current = api()["state"]["timer"]
                assert current["running"] and current["id"] == timer_id and current["elapsedMs"] >= started["timer"]["elapsedMs"]
                checks.append("Mini/normal/M/Escape preserve the same running timer; normal800×400 keeps Start/Pause visible")

                page.set_viewport_size({"width": 1200, "height": 800})
                page.locator('.header-actions .settings-trigger').click()
                page.locator("#quit-app").click()
                process.wait(timeout=6)
                disk = json.loads(Path(directory, "state.json").read_text())["state"]
                assert disk["timer"]["running"] is False and disk["timer"]["id"] == timer_id
                assert disk["notes"] == before["notes"] and disk["tasks"] == before["tasks"]
                checks.append("Explicit App beenden confirms save, pauses timer and stops backend without losing upgraded data")
                browser.close()
                assert not errors, errors
            return {"passed": len(checks), "checks": checks, "javascript_errors": errors}
        finally:
            stop()


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("--binary", required=True)
    parser.add_argument("--old-binary", required=True)
    parser.add_argument("--browser", required=True)
    parser.add_argument("--preview")
    a = parser.parse_args()
    print(json.dumps(check(a.binary, a.old_binary, a.browser, a.preview), ensure_ascii=False, indent=2))
