"""Browser run-through of the Prostuti website with local sign-in (DEV_LOGIN=true).

Usage: pip install playwright && playwright install chromium && python tests/browser/smoke.py
Env: BASE (default http://127.0.0.1:8000), ADMIN_EMAIL (an email listed in ADMIN_EMAILS), OUT (screenshot folder).
"""
import os
import re
import sys

from playwright.sync_api import sync_playwright, expect

BASE = os.environ.get("BASE", "http://127.0.0.1:8000")
OUT = os.environ.get("OUT", "shots")
ADMIN = os.environ.get("ADMIN_EMAIL", "admin@prostuti.local")
os.makedirs(OUT, exist_ok=True)
errors = []
steps = []


def step(name):
    steps.append(name)
    print("✓", name, flush=True)


def shot(page, name):
    page.screenshot(path=f"{OUT}/{name}.png", full_page=True)


def watch(page):
    page.on("console", lambda m: m.type == "error" and "Failed to load resource" not in m.text and errors.append(f"{page.url}: {m.text}"))
    page.on("pageerror", lambda e: errors.append(f"{page.url}: {e}"))


def dev_login(page, name, email):
    page.goto(BASE + "/login")
    page.fill("input[name=name]", name)
    page.fill("input[name=email]", email)
    page.click("text=Sign in for testing")
    page.wait_for_load_state("networkidle")


with sync_playwright() as p:
    browser = p.chromium.launch()

    # Guest pages, desktop and phone
    for label, viewport in [("desktop", {"width": 1280, "height": 800}), ("phone", {"width": 390, "height": 844})]:
        ctx = browser.new_context(viewport=viewport)
        page = ctx.new_page()
        watch(page)
        page.goto(BASE + "/")
        expect(page.get_by_role("heading", name="Prepare for your exams, free.")).to_be_visible()
        shot(page, f"01-home-{label}")
        ctx.close()
    step("Home page renders on desktop and phone")

    # Owner signs in, sets profile
    ctx = browser.new_context(viewport={"width": 1280, "height": 860})
    page = ctx.new_page()
    watch(page)
    page.goto(BASE + "/login")
    shot(page, "02-login")
    dev_login(page, "Nur Owner", ADMIN)
    expect(page).to_have_url(re.compile(r"/profile$"))
    expect(page.get_by_text("Welcome to Prostuti!")).to_be_visible()
    page.get_by_label("Science").first.check()  # SSC science
    page.get_by_label("District").select_option("Dhaka")
    shot(page, "03-profile")
    page.click("text=Save and continue")
    expect(page).to_have_url(re.compile(r"/dashboard$"))
    expect(page.get_by_text("Hello, Nur!")).to_be_visible()
    expect(page.get_by_role("link", name="Admin")).to_be_visible()
    shot(page, "04-dashboard")
    step("Sign-in, profile and dashboard work; owner sees Admin link")

    # Practice one chapter
    page.click("text=Physics")
    expect(page).to_have_url(re.compile(r"/subjects/ssc_phy$"))
    shot(page, "05-subject")
    page.locator("li", has_text="Motion").get_by_role("button", name="Practise").click()
    expect(page).to_have_url(re.compile(r"/tests/\d+$"))
    first = page.locator("ol > li").first
    first.locator("button").first.click()
    expect(first.get_by_text(re.compile(r"Correct!|Not correct\."))).to_be_visible()
    expect(first.locator("text=✓")).to_be_visible()
    shot(page, "06-practice-answered")
    step("Practice shows the answer and explanation right after choosing")

    # Report the question
    first.get_by_role("button", name="Report a mistake").click()
    page.get_by_role("dialog").locator("select").select_option("typo")
    page.get_by_role("dialog").locator("textarea").fill("Test report from the browser check")
    page.click("text=Send report")
    expect(page.get_by_role("status")).to_contain_text("Thanks!")
    step("Reporting a question works")

    # Mock test
    page.goto(BASE + "/tests/new")
    page.get_by_label("Use Chemistry").check()
    page.get_by_label("Use Biology").check()
    shot(page, "07-mock-builder")
    page.click("text=Start test")
    expect(page).to_have_url(re.compile(r"/tests/\d+$"))
    expect(page.locator("text=⏱")).to_be_visible()
    cards = page.locator("ol > li")
    total = cards.count()
    for i in range(min(5, total)):
        cards.nth(i).locator("button").nth(i % 4).click()
        page.wait_for_load_state("networkidle")
    expect(page.get_by_text(f"5/{total} answered")).to_be_visible()
    expect(cards.first.locator("text=✓")).to_have_count(0)  # keys hidden during the test
    shot(page, "08-mock-running")
    page.once("dialog", lambda d: d.accept())
    page.get_by_role("button", name="Submit").click()
    expect(page.get_by_text("Your score")).to_be_visible()
    shot(page, "09-mock-result")
    page.get_by_role("button", name="Mistakes only").click()
    step(f"Mock test: timer, hidden answers, submit and result ({total} questions)")

    page.goto(BASE + "/tests")
    expect(page.locator("text=Mock").first).to_be_visible()
    shot(page, "10-history")
    step("Test history lists both tests")

    # Admin panel
    page.goto(BASE + "/admin")
    expect(page.get_by_role("heading", name="Overview")).to_be_visible()
    shot(page, "11-admin-overview")
    page.goto(BASE + "/admin/questions")
    expect(page.get_by_text("436 questions")).to_be_visible()
    shot(page, "12-admin-questions")
    page.get_by_role("link", name="Edit").first.click()
    expect(page.get_by_role("heading", name=re.compile(r"Question #\d+"))).to_be_visible()
    shot(page, "13-admin-edit")
    page.goto(BASE + "/admin/questions/create")
    page.get_by_label("Subject").select_option(label="Physics (ssc_phy)")
    page.get_by_label("Chapter").select_option(index=1)
    page.fill("#stem", "Browser check: what is the SI unit of force?")
    opts = page.locator("fieldset input.field")
    for i, text in enumerate(["Newton", "Joule", "Watt", "Pascal"]):
        opts.nth(i).fill(text)
    page.fill("#explanation", "Force is measured in newtons (N).")
    page.click("text=Save question")
    expect(page.get_by_role("status")).to_contain_text("Question saved")
    step("Admin: overview, question list, editor and new question work")

    page.goto(BASE + "/admin/reports")
    expect(page.get_by_text("Test report from the browser check")).to_be_visible()
    shot(page, "14-admin-reports")
    page.get_by_role("button", name="Dismiss (question is right)").first.click()
    expect(page.get_by_role("status")).to_contain_text("dismissed")
    step("Admin: report appears and can be dismissed")

    for path, heading, name in [
        ("/admin/ai", "Write questions with AI", "15-admin-ai"),
        ("/admin/imports/new", "Import questions from a CSV file", "16-admin-import"),
        ("/admin/syllabus", "Syllabus", "17-admin-syllabus"),
        ("/admin/users", "Users", "18-admin-users"),
    ]:
        page.goto(BASE + path)
        expect(page.get_by_role("heading", name=heading)).to_be_visible()
        shot(page, name)
    step("Admin: AI, import, syllabus and users pages open")

    page.get_by_role("button", name="Sign out").click() if page.get_by_role("button", name="Sign out").count() else None
    ctx.close()

    # A normal student cannot reach admin
    ctx = browser.new_context(viewport={"width": 390, "height": 844})
    page = ctx.new_page()
    watch(page)
    dev_login(page, "Karim", "karim@example.com")
    page.get_by_text("Business Studies").first.click()
    page.click("text=Save and continue")
    expect(page.get_by_text("Hello, Karim!")).to_be_visible()
    expect(page.get_by_role("link", name="Admin")).to_have_count(0)
    shot(page, "19-student-phone-dashboard")
    res = page.goto(BASE + "/admin")
    assert res.status == 403, res.status
    step("A normal student has no admin link and gets 403 on /admin")
    ctx.close()

    browser.close()

print()
print(f"{len(steps)} steps passed")
if errors:
    print("Browser console errors:")
    for e in errors:
        print(" -", e)
    sys.exit(1)
print("No browser console errors")
