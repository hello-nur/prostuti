"""Browser check of the past papers page: a student picks SSC or HSC, a subject and a year, and the real paper opens.

Runs on a phone in Bangla and on a computer in English, as an SSC science student.

Usage: python tests/browser/board_papers.py
Env: BASE (DEV_LOGIN=true, a seeded database; default http://127.0.0.1:8000), OUT (screenshot folder), SCALE,
     CHROMIUM (a Chromium binary, optional).
"""
import os
import re
import time

from playwright.sync_api import sync_playwright, expect

BASE = os.environ.get("BASE", "http://127.0.0.1:8000")
OUT = os.environ.get("OUT", "shots")
SCALE = float(os.environ.get("SCALE", "1"))
os.makedirs(OUT, exist_ok=True)
errors = []

WORDS = {
    "en": ("Physics", "Change subject", "HSC", "Physics 1st paper"),
    "bn": ("পদার্থবিজ্ঞান", "বিষয় বদলাও", "এইচএসসি", "পদার্থবিজ্ঞান ১ম পত্র"),
}


def shot(page, name):
    page.wait_for_load_state("networkidle")
    wide = page.evaluate("document.documentElement.scrollWidth - document.documentElement.clientWidth")
    assert wide <= 0, f"{name} is {wide}px too wide"
    page.screenshot(path=f"{OUT}/{name}.png", full_page=True)


with sync_playwright() as p:
    browser = p.chromium.launch(**({"executable_path": os.environ["CHROMIUM"]} if os.environ.get("CHROMIUM") else {}))
    for label, viewport, lang in [("phone", (390, 844), "bn"), ("desktop", (1280, 860), "en")]:
        ctx = browser.new_context(viewport={"width": viewport[0], "height": viewport[1]}, device_scale_factor=SCALE)
        page = ctx.new_page()
        page.set_default_timeout(10_000)
        page.on("console", lambda m: m.type == "error" and "Failed to load resource" not in m.text and errors.append(m.text))
        page.on("pageerror", lambda e: errors.append(str(e)))
        page.goto(BASE + "/login")
        page.get_by_role("button", name="English", exact=True).click()
        expect(page.locator("html")).to_have_attribute("lang", "en")
        page.fill("input[name=name]", "Board Paper Student")
        page.fill("input[name=email]", f"papers-{label}-{int(time.time())}@example.com")
        page.click("text=Sign in for testing")
        expect(page).to_have_url(re.compile(r"/profile/class$"))
        page.get_by_role("tab", name=re.compile("SSC")).click()
        page.get_by_label("Science").first.check()
        page.get_by_role("button", name="Save and start").click()
        page.wait_for_url(re.compile(r"/(placement|dashboard)$"))
        page.goto(BASE + "/papers")
        if lang == "bn":
            page.evaluate("""() => fetch('/language', {
                method: 'PUT',
                headers: {
                    'Content-Type': 'application/json',
                    'X-XSRF-TOKEN': decodeURIComponent(document.cookie.match(/XSRF-TOKEN=([^;]+)/)[1]),
                },
                body: JSON.stringify({ language: 'bn' }),
                redirect: 'manual',
            })""")
            page.reload()
            expect(page.locator("html")).to_have_attribute("lang", "bn")
        physics, change, hsc, first = WORDS[lang]

        page.wait_for_load_state("networkidle")
        shot(page, f"{label}-1-subject")
        page.get_by_role("button", name=physics, exact=True).click()
        papers = page.locator("a[href*='sattacademy.com']")
        expect(papers).to_have_count(7)
        for i, year in enumerate(range(2026, 2019, -1)):
            expect(papers.nth(i)).to_contain_text(str(year))
            assert f"year={year}" in papers.nth(i).get_attribute("href")
            assert papers.nth(i).get_attribute("target") == "_blank"
        shot(page, f"{label}-2-year")
        page.get_by_role("button", name=change).click()
        page.get_by_role("button", name=hsc, exact=True).click()
        page.get_by_role("button", name=first, exact=True).click()
        expect(papers).to_have_count(6)
        shot(page, f"{label}-3-hsc")
        print("✓", label, flush=True)
        ctx.close()
    browser.close()
assert not errors, errors
print("all good")
