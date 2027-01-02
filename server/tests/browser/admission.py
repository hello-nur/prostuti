"""Browser check of the admission section, as an HSC science student on a phone and on a computer.

The student opens it from the menu, finds a unit, practises one chapter, builds their own mock test, opens a past
year and the likely questions as tests, and follows an exam from the calendar. The section is in Bangla only, also for a student who
reads the rest of the site in English.

Usage: python tests/browser/admission.py
Env: BASE (default http://127.0.0.1:8000), OUT (screenshot folder), CHROMIUM (a Chromium binary, optional), SCALE.
"""
import os
import re
import sys
import time

from playwright.sync_api import sync_playwright, expect

BASE = os.environ.get("BASE", "http://127.0.0.1:8000")
OUT = os.environ.get("OUT", "shots")
SCALE = float(os.environ.get("SCALE", "1"))
os.makedirs(OUT, exist_ok=True)
errors = []


def step(name):
    print("✓", name, flush=True)


def watch(page):
    page.on("console", lambda m: m.type == "error" and "Failed to load resource" not in m.text and errors.append(f"{page.url}: {m.text}"))
    page.on("pageerror", lambda e: errors.append(f"{page.url}: {e}"))


def fits(page, name):
    """Saves a picture and checks that nothing makes the page scroll sideways."""
    page.wait_for_load_state("networkidle")
    wide = page.evaluate("document.documentElement.scrollWidth - document.documentElement.clientWidth")
    assert wide <= 0, f"{name} is {wide}px too wide"
    page.screenshot(path=f"{OUT}/{name}.png", full_page=True)


with sync_playwright() as p:
    launch = {"executable_path": os.environ["CHROMIUM"]} if os.environ.get("CHROMIUM") else {}
    browser = p.chromium.launch(**launch)
    for label, viewport in [("phone", {"width": 390, "height": 844}), ("desktop", {"width": 1280, "height": 860})]:
        ctx = browser.new_context(viewport=viewport, device_scale_factor=SCALE)
        ctx.set_default_timeout(10_000)
        page = ctx.new_page()
        watch(page)
        page.goto(BASE + "/login")
        # The site is in English for this student, and admission stays in Bangla.
        page.get_by_role("button", name="English", exact=True).click()
        expect(page.locator("html")).to_have_attribute("lang", "en")
        page.fill("input[name=name]", "Admission Student")
        page.fill("input[name=email]", f"admission-{label}-{int(time.time())}@example.com")
        page.click("text=Sign in for testing")
        expect(page).to_have_url(re.compile(r"/profile/class$"))
        page.get_by_role("tab", name=re.compile("HSC")).click()
        page.get_by_label("Science").first.check()
        page.get_by_role("button", name="Save and start").click()
        page.wait_for_url(re.compile(r"/(placement|dashboard)$"))
        page.goto(BASE + "/dashboard")
        page.get_by_role("navigation", name="Quick start").get_by_role("link", name="Admission").click()
        expect(page.get_by_role("heading", name="ভর্তি প্রস্তুতি", level=1)).to_be_visible()
        fits(page, f"admission-units-{label}")

        page.get_by_role("searchbox").fill("DU C")
        expect(page.get_by_role("link", name=re.compile("ঢাবি C ইউনিট"))).to_be_visible()
        page.get_by_role("searchbox").fill("ঢাবি A")
        page.get_by_role("link", name=re.compile("ঢাবি A ইউনিট")).click()
        expect(page.get_by_role("heading", name="ঢাবি A ইউনিট (বিজ্ঞান)", exact=True)).to_be_visible()
        step(f"{label}: an HSC student finds a unit from Home")

        page.get_by_role("button", name="অধ্যায় বাছাই").first.click()
        fits(page, f"admission-practice-{label}")
        page.get_by_role("button", name=re.compile("তাপগতিবিদ্যা")).click()
        expect(page).to_have_url(re.compile(r"/tests/[0-9A-Za-z]{17}$"))
        page.go_back()
        step(f"{label}: a chapter opens as practice")

        page.get_by_role("button", name="বিগত প্রশ্ন").click()
        expect(page).to_have_url(re.compile(r"tab=papers$"))
        assert page.locator("a[href*='admissioncircular']").count() == 0
        fits(page, f"admission-papers-{label}")
        page.get_by_role("button", name=re.compile("শিক্ষাবর্ষ 2025-26")).click()
        expect(page).to_have_url(re.compile(r"/tests/[0-9A-Za-z]{17}$"))
        fits(page, f"admission-past-year-{label}")
        page.go_back()
        step(f"{label}: a past year opens as a test on this site")

        page.get_by_role("button", name="সম্ভাব্য", exact=True).click()
        fits(page, f"admission-likely-{label}")
        page.get_by_role("button", name=re.compile("সম্ভাব্য প্রশ্নে পরীক্ষা দাও")).click()
        expect(page).to_have_url(re.compile(r"/tests/[0-9A-Za-z]{17}$"))
        page.go_back()
        step(f"{label}: likely questions open as a test")

        page.get_by_role("button", name="মক টেস্ট", exact=True).click()
        for box in page.get_by_role("checkbox").all()[1:]:
            box.uncheck()
        amount = page.get_by_role("spinbutton").first
        amount.fill("900")
        most = int(amount.input_value())
        assert 0 < most <= 100, most
        amount.fill("6")
        page.get_by_label("সময় (মিনিট)").fill("12")
        page.get_by_role("button", name="0.5", exact=True).click()
        fits(page, f"admission-mock-{label}")
        page.get_by_role("button", name="মক টেস্ট শুরু করো: 6টি প্রশ্ন, 12 মিনিট").click()
        expect(page).to_have_url(re.compile(r"/tests/[0-9A-Za-z]{17}$"))
        fits(page, f"admission-mock-running-{label}")
        step(f"{label}: the student's own mock test starts")

        # Medical and dental: from the menu or the search, one tap to the real test, real questions by year, and the facts.
        page.goto(BASE + "/admission")
        page.get_by_role("searchbox").fill("bds")
        page.get_by_role("link", name=re.compile("মেডিকেল এমবিবিএস ও বিডিএস")).click()
        page.get_by_role("button", name="বিগত প্রশ্ন").click()
        page.get_by_role("button", name="BDS", exact=True).click()
        fits(page, f"medical-past-{label}")
        page.get_by_role("button", name=re.compile("2020-21")).first.click()
        expect(page).to_have_url(re.compile(r"/tests/[0-9A-Za-z]{17}$"))
        fits(page, f"medical-past-question-{label}")
        page.go_back()
        page.get_by_role("button", name="তথ্য", exact=True).click()
        page.get_by_label("এসএসসি জিপিএ").fill("5")
        page.get_by_label("এইচএসসি জিপিএ").fill("৪.৯২")
        page.get_by_label("পরীক্ষার নম্বর").fill("72.5")
        page.get_by_label(re.compile("আগের বছর এইচএসসি")).check()
        expect(page.get_by_role("status").filter(has_text="/ 200")).to_contain_text("168.54 / 200")
        page.get_by_text("সরকারি মেডিকেল কলেজ (এমবিবিএস)").click()
        fits(page, f"medical-info-{label}")
        page.get_by_role("button", name="মক টেস্ট", exact=True).click()
        fits(page, f"medical-mock-{label}")
        page.get_by_role("button", name="নিজের মতো মক টেস্ট বানাও").click()
        expect(page.get_by_role("button", name="মক টেস্ট শুরু করো: 100টি প্রশ্ন, 75 মিনিট")).to_be_visible()
        page.get_by_role("button", name=re.compile("পরীক্ষা শুরু করো: .*75 মিনিট")).click()
        expect(page).to_have_url(re.compile(r"/tests/[0-9A-Za-z]{17}$"))
        fits(page, f"medical-test-{label}")
        step(f"{label}: the medical unit has its real test, past questions and facts")

        page.goto(BASE + "/admission?tab=calendar")
        fits(page, f"admission-calendar-{label}")
        page.get_by_role("searchbox").fill("রুয়েট")
        exam = page.get_by_role("listitem").filter(has_text="রুয়েট ভর্তি পরীক্ষা")
        exam.get_by_role("button", name="এই পরীক্ষা দেব").click()
        expect(exam.get_by_role("button", name="আমার তালিকায় আছে")).to_be_visible()
        page.get_by_role("button", name=re.compile("আমার তালিকা \\(1\\)")).click()
        expect(exam).to_be_visible()
        step(f"{label}: an exam from the calendar goes on the student's list")
        ctx.close()
    browser.close()

if errors:
    print("\n".join(errors))
    sys.exit(1)
print("Admission checks passed")
