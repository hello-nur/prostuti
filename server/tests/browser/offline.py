"""Browser check that the website installs and keeps downloaded subjects for practice with the network off.

A student signs in (DEV_LOGIN=true), downloads Physics for offline use, then the network is turned off: opening the
home page falls back to the offline page, which practises from the downloaded questions.

Usage: python tests/browser/offline.py
Env: BASE (default http://127.0.0.1:8000), OUT (screenshot folder), CHROMIUM (a Chromium binary, optional).
"""
import json
import os
import re
import sys

from playwright.sync_api import sync_playwright, expect

BASE = os.environ.get("BASE", "http://127.0.0.1:8000")
OUT = os.environ.get("OUT", "shots")
os.makedirs(OUT, exist_ok=True)
errors = []


def step(name):
    print("✓", name, flush=True)


with sync_playwright() as p:
    launch = {"executable_path": os.environ["CHROMIUM"]} if os.environ.get("CHROMIUM") else {}
    browser = p.chromium.launch(**launch)
    ctx = browser.new_context(viewport={"width": 390, "height": 844})
    page = ctx.new_page()
    page.on("pageerror", lambda e: errors.append(f"{page.url}: {e}"))

    manifest = page.request.get(BASE + "/manifest.json")
    assert manifest.ok, manifest.status
    data = json.loads(manifest.text())
    assert data["display"] == "standalone" and any(i["sizes"] == "512x512" for i in data["icons"]), data
    step("Manifest is served with a 512px icon")

    page.goto(BASE + "/login")
    # Pages open in Bangla; this check reads the English ones.
    page.get_by_role("button", name="English", exact=True).click()
    expect(page.locator("html")).to_have_attribute("lang", "en")
    page.fill("input[name=name]", "Offline Student")
    page.fill("input[name=email]", "offline@student.test")
    page.click("text=Sign in for testing")
    # Opening Home before the sign-in has finished would cancel it.
    page.wait_for_url(lambda url: "/login" not in url)
    page.goto(BASE + "/dashboard")
    if "/profile" in page.url:
        page.get_by_label("Science").first.check()  # SSC science
        page.get_by_role("button", name=re.compile("^Save")).click()
        # Leaving before the save finishes would cancel it and send the student back to the class page.
        page.wait_for_url(re.compile(r"/(placement|dashboard)$"))
    step("Student signed in")

    page.goto(BASE + "/subjects/ssc_phy")
    page.evaluate("navigator.serviceWorker.ready")
    step("Service worker is active")
    page.get_by_role("button", name="Download for offline").click()
    expect(page.get_by_role("button", name="Saved for offline")).to_be_visible()
    page.screenshot(path=f"{OUT}/offline-01-download.png", full_page=True)
    step("Physics downloaded for offline")

    ctx.set_offline(True)
    page.goto(BASE + "/dashboard")
    expect(page.get_by_role("heading", name="Practise offline")).to_be_visible()
    page.get_by_role("button", name="Physics").click()
    page.get_by_role("button", name="Mixed practice").click()
    page.locator("button.opt").first.click()
    expect(page.locator("button.opt.ok")).to_have_count(1)
    page.screenshot(path=f"{OUT}/offline-02-practice.png", full_page=True)
    step("With the network off, the home page falls back to offline practice from the downloaded pack")

    ctx.set_offline(False)
    browser.close()

if errors:
    print("Page errors:", *errors, sep="\n  ")
    sys.exit(1)
print("Offline check passed.")
