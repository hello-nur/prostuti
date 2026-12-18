"""Browser check of several profiles in the Android app's web code (../web), with no server: each profile keeps its own
progress, a new profile starts empty, and opening a profile needs its 4-digit PIN.

Usage: python tests/browser/app_profiles.py
Env:
  APP  where ../web is served, such as `python -m http.server 5500 --directory web`, default http://127.0.0.1:5500
  OUT  screenshot folder, default shots
  CHROMIUM  a Chromium binary, optional
"""
import json
import os
import re

from playwright.sync_api import sync_playwright, expect

APP = os.environ.get("APP", "http://127.0.0.1:5500")
OUT = os.environ.get("OUT", "shots")
os.makedirs(OUT, exist_ok=True)
errors = []


def step(name):
    print("✓", name, flush=True)


def state(page, key):
    return json.loads(page.evaluate(f"localStorage.getItem('{key}')") or "null")


def onboard(page, name=None):
    if name:
        page.fill("#obName", name)
    page.get_by_role("button", name="Continue").click()
    page.get_by_role("button", name="SSC / Dakhil").click()
    page.get_by_role("button", name="Continue").click()
    page.get_by_role("button", name=re.compile("^Science")).click()
    page.get_by_role("button", name="Continue").click()
    page.get_by_role("button", name="Start preparing").click()
    expect(page.get_by_role("button", name="Quick practice")).to_be_visible()


with sync_playwright() as p:
    launch = {"executable_path": os.environ["CHROMIUM"]} if os.environ.get("CHROMIUM") else {}
    browser = p.chromium.launch(**launch)
    page = browser.new_context(viewport={"width": 390, "height": 844}).new_page()
    page.on("pageerror", lambda e: errors.append(f"{page.url}: {e}"))
    page.goto(APP + "/index.html")
    onboard(page, "Rafi")
    page.locator("[data-a=quick]").first.click()
    for i in range(3):
        page.locator(".opt").first.click()
        page.get_by_role("button", name=re.compile("Next")).click()
    rafi_answers = len(state(page, "prostuti_v1")["stats"]["ans"])
    assert rafi_answers >= 3, rafi_answers
    step("Rafi sets up the app and answers three questions")

    page.goto(APP + "/index.html")
    page.locator("[data-a=toSettings]").first.click()
    page.get_by_role("button", name=re.compile("Profiles on this phone")).click()
    page.fill("#pfName", "Mim")
    page.fill("#pfAddPin", "2222")
    page.get_by_role("button", name="Add and open").click()
    expect(page.locator("#pfAddErr")).to_contain_text("your own 4-digit PIN")
    page.fill("#pfMine", "1111")
    shot = f"{OUT}/app-profiles-add.png"
    page.screenshot(path=shot, full_page=True)
    page.get_by_role("button", name="Add and open").click()
    expect(page.locator("#obName")).to_have_value("Mim")
    onboard(page)
    profiles = state(page, "prostuti_profiles")
    assert [x["name"] for x in profiles["list"]] == ["Rafi", "Mim"], profiles
    mim = state(page, "prostuti_v1_" + profiles["list"][1]["id"])
    assert mim["profile"]["name"] == "Mim" and len(mim["stats"]["ans"]) == 0, mim["stats"]
    assert len(state(page, "prostuti_v1")["stats"]["ans"]) == rafi_answers
    step("Rafi adds Mim with a PIN; Mim starts with empty progress and Rafi's stays")

    # A new visit asks who is studying, and each profile needs its own PIN.
    page2 = page.context.new_page()
    page2.on("pageerror", lambda e: errors.append(f"{page2.url}: {e}"))
    page2.goto(APP + "/index.html")
    expect(page2.get_by_role("heading", name="Who is studying?")).to_be_visible()
    page2.screenshot(path=f"{OUT}/app-profiles-who.png", full_page=True)
    page2.locator("[data-a=whoPick]").filter(has_text="Rafi").click()
    page2.fill("#whoPin", "2222")
    page2.get_by_role("button", name="Open").click()
    expect(page2.locator("#whoErr")).to_contain_text("Wrong PIN")
    page2.fill("#whoPin", "1111")
    page2.get_by_role("button", name="Open").click()
    expect(page2.get_by_role("button", name="Quick practice")).to_be_visible()
    page2.locator("[data-a=toSettings]").first.click()
    expect(page2.locator("main")).to_contain_text("Rafi")
    step("Opening a profile needs its own PIN")

    # Mim's answers go to Mim only.
    page2.get_by_role("button", name=re.compile("Profiles on this phone")).click()
    page2.get_by_role("button", name="Switch").click()
    page2.locator("[data-a=whoPick]").filter(has_text="Mim").click()
    page2.fill("#whoPin", "2222")
    page2.get_by_role("button", name="Open").click()
    page2.locator("[data-a=quick]").first.click()
    page2.locator(".opt").first.click()
    page2.get_by_role("button", name=re.compile("Next")).click()
    profiles = state(page2, "prostuti_profiles")
    assert len(state(page2, "prostuti_v1_" + profiles["list"][1]["id"])["stats"]["ans"]) == 1
    assert len(state(page2, "prostuti_v1")["stats"]["ans"]) == rafi_answers
    step("Each profile's answers stay in that profile")

    browser.close()

if errors:
    raise SystemExit("page errors:\n" + "\n".join(errors))
print("All profile checks passed.")
