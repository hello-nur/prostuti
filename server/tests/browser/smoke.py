"""Browser run-through of the Prostuti website with local sign-in (DEV_LOGIN=true).

Usage: pip install playwright && playwright install chromium && python tests/browser/smoke.py
Env: BASE (default http://127.0.0.1:8000), ADMIN_EMAIL (an email listed in ADMIN_EMAILS, made admin by dev sign-in), OUT (screenshot folder).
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
# Answer options: every button on an unanswered question card except the Save toggle.
OPTION = "button:not([aria-pressed])"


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
    # Staff without a study profile land in the admin panel; the owner then picks a group to try the student pages.
    expect(page).to_have_url(re.compile(r"/admin$"))
    page.get_by_role("link", name="← Student site").click()
    expect(page).to_have_url(re.compile(r"/profile$"))
    expect(page.get_by_text("Welcome to Prostuti!")).to_be_visible()
    page.get_by_label("Science").first.check()  # SSC science
    page.get_by_label("District").select_option("Dhaka")
    shot(page, "03-profile")
    page.click("text=Save and continue")
    expect(page).to_have_url(re.compile(r"/dashboard$"))
    expect(page.get_by_text("Hello, Nur!")).to_be_visible()
    page.get_by_role("button", name="Your account").click()
    expect(page.get_by_role("link", name="Admin panel")).to_be_visible()
    page.keyboard.press("Escape")
    expect(page.get_by_role("link", name="Admin panel")).to_have_count(0)
    page.get_by_role("button", name="My study").click()
    page.get_by_role("link", name="Progress").first.click()
    expect(page).to_have_url(re.compile(r"/progress$"))
    page.goto(BASE + "/dashboard")
    shot(page, "04-dashboard")
    step("Owner lands in admin, then profile and dashboard work; menus open and owner sees Admin panel")

    # Practice one chapter
    page.click("text=Physics")
    expect(page).to_have_url(re.compile(r"/subjects/ssc_phy$"))
    shot(page, "05-subject")
    page.locator("li", has_text="Motion").get_by_role("button", name="Practise").click()
    expect(page).to_have_url(re.compile(r"/tests/\d+$"))
    first = page.locator("ol > li").first
    first.locator(OPTION).first.click()
    expect(first.get_by_text(re.compile(r"Correct!|Not correct\."))).to_be_visible()
    expect(first.locator("text=✓")).to_be_visible()
    shot(page, "06-practice-answered")
    step("Practice shows the answer and explanation right after choosing")

    # Save it for later
    first.get_by_role("button", name="☆ Save").click()
    expect(first.get_by_role("button", name="★ Saved")).to_be_visible()
    step("Saving a question works")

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
        cards.nth(i).locator(OPTION).nth(i % 4).click()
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

    for path, heading, name in [
        ("/bank", "Past board questions", "10a-bank"),
        ("/creative", "Creative questions (CQ)", "10b-creative"),
        ("/progress", "Your progress", "10d-progress"),
        ("/ai-practice", "AI practice", "10e-ai-practice"),
        ("/tutor", "AI tutor", "10f-tutor"),
    ]:
        page.goto(BASE + path)
        expect(page.get_by_role("heading", name=heading, exact=True)).to_be_visible()
        shot(page, name)
    page.goto(BASE + "/bookmarks")
    expect(page.get_by_text("1 saved.")).to_be_visible()
    shot(page, "10c-bookmarks")
    step("Board questions, creative questions, saved questions, progress, AI practice and tutor pages open")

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
        ("/admin/imports/new", "Import MCQs from Excel or CSV", "16-admin-import"),
        ("/admin/syllabus", "Syllabus", "17-admin-syllabus"),
        ("/admin/students", "Students", "18-admin-students"),
        ("/admin/staff", "Staff", "18-admin-staff"),
        ("/admin/settings", "Settings", "18a-admin-settings"),
        ("/admin/audit", "Audit log", "18b-admin-audit"),
        ("/two-factor", "Two-factor sign-in", "18c-two-factor"),
    ]:
        page.goto(BASE + path)
        expect(page.get_by_role("heading", name=heading, exact=True)).to_be_visible()
        shot(page, name)
    page.goto(BASE + "/admin/syllabus")
    page.get_by_role("tab", name=re.compile("Subjects and chapters")).click()
    expect(page.get_by_text("Physics").first).to_be_visible()
    step("Admin: AI, import, syllabus, students, staff, settings, audit log and two-factor pages open")

    # Add a teacher with a temporary password
    page.goto(BASE + "/admin/staff")
    page.get_by_role("button", name="Add staff").click()
    page.get_by_label("Name", exact=True).fill("Tania Teacher")
    page.get_by_label("Email", exact=True).fill("tania@prostuti.local")
    page.get_by_label("Role", exact=True).select_option("teacher")
    page.get_by_label("Temporary password", exact=True).fill("temporary-pass-1")
    page.click("text=Create staff account")
    expect(page.get_by_role("status")).to_contain_text("can now sign in")
    expect(page.get_by_text("tania@prostuti.local")).to_be_visible()
    shot(page, "18d-admin-staff-added")
    step("Admin adds a staff member with a temporary password")
    ctx.close()

    # The teacher signs in with it and must choose their own password
    ctx = browser.new_context(viewport={"width": 1280, "height": 860})
    page = ctx.new_page()
    watch(page)
    page.goto(BASE + "/login")
    page.get_by_role("link", name="Sign in with your email and password").click()
    page.get_by_label("Email", exact=True).fill("tania@prostuti.local")
    page.get_by_label("Password", exact=True).fill("temporary-pass-1")
    shot(page, "18e-staff-login")
    page.get_by_role("button", name="Sign in").click()
    expect(page).to_have_url(re.compile(r"/password$"))
    expect(page.get_by_role("heading", name="Choose your own password")).to_be_visible()
    page.get_by_label("Temporary password", exact=True).fill("temporary-pass-1")
    page.get_by_label("New password", exact=True).fill("tanias-own-password")
    page.get_by_label("New password again").fill("tanias-own-password")
    shot(page, "18f-staff-password")
    page.get_by_role("button", name="Save password").click()
    expect(page).to_have_url(re.compile(r"/admin$"))
    expect(page.get_by_role("heading", name="Overview")).to_be_visible()
    expect(page.get_by_role("link", name="Staff")).to_have_count(0)
    step("Staff sign in with email and password and replace the temporary one")
    ctx.close()

    # A normal student cannot reach admin
    ctx = browser.new_context(viewport={"width": 390, "height": 844})
    page = ctx.new_page()
    watch(page)
    dev_login(page, "Karim", "karim@example.com")
    page.get_by_text("Business Studies").first.click()
    page.click("text=Save and continue")
    expect(page.get_by_text("Hello, Karim!")).to_be_visible()
    page.get_by_role("button", name="Your account").click()
    expect(page.get_by_role("link", name="Admin panel")).to_have_count(0)
    page.keyboard.press("Escape")
    shot(page, "19-student-phone-dashboard")
    page.get_by_role("button", name="More").click()
    shot(page, "19a-student-phone-more")
    page.get_by_label("All pages").get_by_role("link", name="Saved").click()
    expect(page).to_have_url(re.compile(r"/bookmarks$"))
    expect(page.get_by_label("All pages")).to_have_count(0)
    page.get_by_role("link", name="Home", exact=True).click()
    expect(page).to_have_url(re.compile(r"/dashboard$"))
    step("Phone menu: tab bar and More sheet open the right pages")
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
