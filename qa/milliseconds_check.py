"""Real app/browser checks for the millisecond display, using temporary data only."""
import argparse
import copy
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
    checks, errors = [], []
    with tempfile.TemporaryDirectory(prefix="fokuszeit-ms-") as folder:
        process = None
        origin = token = app_url = ""

        def start(path):
            nonlocal process, origin, token, app_url
            process = subprocess.Popen([path, "--headless", "--data-dir", folder], stdout=subprocess.PIPE, text=True)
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

        def format_ms(value):
            seconds, ms = divmod(value, 1000)
            hours, seconds = divmod(seconds, 3600)
            minutes, seconds = divmod(seconds, 60)
            return (f"{hours}:{minutes:02d}:{seconds:02d}" if hours else f"{minutes:02d}:{seconds:02d}") + f",{ms:03d}"

        def fits(page):
            for selector in ["#timer-seconds", "#timer-milliseconds", "#toggle-timer", "#reset-timer"]:
                r = page.locator(selector).bounding_box()
                v = page.viewport_size
                assert r and r["x"] >= -1 and r["y"] >= -1 and r["x"] + r["width"] <= v["width"] + 1 and r["y"] + r["height"] <= v["height"] + 1, (selector, r, v)
            assert page.evaluate("document.documentElement.scrollWidth <= innerWidth")

        def reset(page):
            page.locator("#reset-timer").click()
            expect(page.locator("#confirm-step")).to_contain_text("1 VON 2")
            page.locator("#confirm-accept").click()
            expect(page.locator("#confirm-step")).to_contain_text("2 VON 2")
            page.locator("#confirm-accept").click()
            expect(page.locator("#confirm-dialog")).not_to_be_visible()

        try:
            start(old_binary)
            api("set_mode", mode="stopwatch")
            api("notes", notes="Lernstand aus 1.1 — bleibt erhalten.")
            api("task_add", title="Aufgabe vor dem Millisekunden-Update")
            api("start")
            time.sleep(.437)
            old_state = api("pause")["state"]
            stop()
            start(binary)
            for key in ["timer", "notes", "tasks", "history", "settings", "daily", "subjects"]:
                assert api()["state"][key] == old_state[key], key
            checks.append("Real v1.1 data loads unchanged, including exact paused milliseconds, notes and tasks")

            with sync_playwright() as p:
                browser = p.chromium.launch(executable_path=browser_path, headless=True, args=["--no-sandbox"])
                page = browser.new_page(viewport={"width": 1200, "height": 800}, locale="de-DE")
                page.on("pageerror", lambda error: errors.append(str(error)))
                page.goto(app_url)
                expect(page.locator("#timer-value")).to_have_text(format_ms(old_state["timer"]["elapsedMs"]))
                page.locator("#toggle-timer").click()
                expect(page.locator("#toggle-timer span")).to_have_text("Pausieren")
                samples = page.evaluate("""() => new Promise(resolve => {
                  const samples = [], started = performance.now();
                  function take() {
                    samples.push(document.querySelector('#timer-value').textContent);
                    if (performance.now() - started >= 2200) resolve(samples);
                    else requestAnimationFrame(take);
                  } requestAnimationFrame(take);
                })""")
                def parse(text):
                    whole, ms = text.strip().split(",")
                    values = [int(x) for x in whole.split(":")]
                    total = 0
                    for x in values:
                        total = total * 60 + x
                    return total * 1000 + int(ms)
                values = [parse(s) for s in samples]
                assert len(set(values)) >= 45, len(set(values))
                assert all(b >= a for a, b in zip(values, values[1:])), values
                assert "," not in page.title(), page.title()
                page.locator("#toggle-timer").click()
                expect(page.locator("#toggle-timer span")).to_have_text("Fortsetzen")
                paused = api()["state"]["timer"]["elapsedMs"]
                expected = format_ms(paused)
                expect(page.locator("#timer-value")).to_have_text(expected)
                page.wait_for_timeout(400)
                expect(page.locator("#timer-value")).to_have_text(expected)
                page.reload()
                expect(page.locator("#timer-value")).to_have_text(expected)
                checks.append(f"Smooth monotonic running display ({len(set(values))} distinct frames in2.2s); exact pause/reload; seconds-only title")

                page.locator("#mini-toggle").click()
                expect(page.locator("body")).to_have_class("mini-mode")
                for w, h in [(380, 290), (320, 230)]:
                    page.set_viewport_size({"width": w, "height": h})
                    fits(page)
                page.locator("#reset-timer").click()
                page.locator("#confirm-accept").click()
                expect(page.locator("#confirm-step")).to_contain_text("2 VON 2")
                page.locator("#confirm-cancel").click()
                assert api()["state"]["timer"]["elapsedMs"] == paused
                expect(page.locator("#timer-value")).to_have_text(expected)
                reset(page)
                expect(page.locator("#timer-value")).to_have_text("00:00,000")
                checks.append("Mini380×290 and320×230 fit; two-confirmation reset/cancel preserves exact fractions")
                page.locator("#mini-enlarge").click()
                expect(page.locator("body")).not_to_have_class("mini-mode")
                page.set_viewport_size({"width": 1200, "height": 800})

                for mode, initial in [("countdown", "50:00,000"), ("pomodoro", "25:00,000")]:
                    page.locator(f'[data-mode="{mode}"]').click()
                    expect(page.locator("#timer-value")).to_have_text(initial)
                    page.locator("#toggle-timer").click()
                    expect(page.locator("#toggle-timer span")).to_have_text("Pausieren")
                    page.wait_for_timeout(410)
                    page.locator("#toggle-timer").click()
                    expect(page.locator("#toggle-timer span")).to_have_text("Fortsetzen")
                    timer = api()["state"]["timer"]
                    expect(page.locator("#timer-value")).to_have_text(format_ms(timer["durationMs"] - timer["elapsedMs"]))
                    reset(page)
                checks.append("Countdown and Pomodoro use the exact remaining milliseconds with correct minute rollover")

                base = api()["state"]
                def import_timer(mode, elapsed, duration=0):
                    state = copy.deepcopy(base)
                    state["timer"].update(mode=mode, phase="focus", durationMs=duration, elapsedMs=elapsed, running=False, completed=False, archived=False, startedAt="2026-12-11T11:00:00Z")
                    challenge = api("import_prepare", backup=state)["importChallenge"]
                    api("import_confirm", challenge=challenge)
                    page.reload()
                    expected = format_ms(elapsed if mode == "stopwatch" else duration - elapsed)
                    expect(page.locator("#timer-value")).to_have_text(expected)

                for elapsed, literal in [(0,"00:00,000"),(999,"00:00,999"),(59999,"00:59,999"),(60000,"01:00,000"),(3599999,"59:59,999"),(3600000,"1:00:00,000"),(314_567_999_999,"87379:59:59,999")]:
                    import_timer("stopwatch", elapsed)
                    expect(page.locator("#timer-value")).to_have_text(literal)
                import_timer("stopwatch", 3_723_427)
                expect(page.locator("#timer-value")).to_have_text("1:02:03,427")
                for w, h in [(1200,800),(800,400),(390,800)]:
                    page.set_viewport_size({"width":w,"height":h})
                    assert page.evaluate("document.documentElement.scrollWidth <= innerWidth")
                page.set_viewport_size({"width":1200,"height":800})
                page.locator("#mini-toggle").click()
                expect(page.locator("body")).to_have_class("mini-mode")
                for elapsed in [3_723_427, 315_359_999_999]:
                    import_timer("stopwatch", elapsed)
                    for w,h in [(380,290),(320,230)]:
                        page.set_viewport_size({"width":w,"height":h})
                        fits(page)
                checks.append("Exact zero/second/minute/hour boundaries and long-hour mini layouts fit")

                import_timer("countdown", 59750, 60000)
                expect(page.locator("#timer-value")).to_have_text("00:00,250")
                page.locator("#toggle-timer").click()
                expect(page.locator("#timer-value")).to_have_text("00:00,000")
                expect(page.locator("#toggle-timer span")).to_have_text("Neue Einheit")
                checks.append("Countdown completes at00:00,000 without negative fractions")

                import_timer("stopwatch", 3427)
                page.set_viewport_size({"width":380,"height":290})
                page.locator("#warning-banner").evaluate("element => element.hidden = true")
                page.locator("#toast").evaluate("element => element.hidden = true")
                page.locator("#completion-notice").evaluate("element => element.hidden = true")
                if preview:
                    page.screenshot(path=preview)
                before_restart = api()["state"]["timer"]
                page.close()
                stop()
                start(binary)
                page = browser.new_page(viewport={"width":1200,"height":800})
                page.on("pageerror", lambda error: errors.append(str(error)))
                page.goto(app_url)
                expect(page.locator("#timer-value")).to_have_text("00:03,427")
                assert api()["state"]["timer"] == before_restart
                checks.append("New process restores the exact paused display00:03,427")
                assert not errors, errors
                browser.close()
        finally:
            stop()
    return {"checks":checks,"javascriptErrors":errors}


if __name__ == "__main__":
    parser=argparse.ArgumentParser()
    parser.add_argument("--binary",required=True)
    parser.add_argument("--old-binary",required=True)
    parser.add_argument("--browser",required=True)
    parser.add_argument("--preview")
    a=parser.parse_args()
    print(json.dumps(check(a.binary,a.old_binary,a.browser,a.preview),ensure_ascii=False,indent=2))
