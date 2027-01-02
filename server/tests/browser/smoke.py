"""Browser run-through of the Prostuti website with local sign-in (DEV_LOGIN=true).

Usage: pip install playwright && playwright install chromium && python tests/browser/smoke.py
Env: BASE (default http://127.0.0.1:8000), ADMIN_EMAIL (an email listed in ADMIN_EMAILS, made admin by dev sign-in), OUT (screenshot folder).
"""
import base64
import hashlib
import hmac
import os
import re
import struct
import sys
import time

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


# keys holds each staff member's authenticator key, set up the first time they reach the two-factor page.
keys = {}


def totp(key, at=None):
    counter = int(at if at is not None else time.time()) // 30
    digest = hmac.new(base64.b32decode(key), struct.pack(">Q", counter), hashlib.sha1).digest()
    o = digest[-1] & 15
    return "%06d" % ((struct.unpack(">I", digest[o:o + 4])[0] & 0x7FFFFFFF) % 1000000)


def two_factor(page, email):
    """Staff must use two-factor sign-in: set it up on their first sign-in, or answer the challenge after."""
    page.wait_for_url(lambda url: "/login" not in url)
    page.wait_for_load_state("networkidle")
    if "/two-factor" not in page.url:
        return
    setup = "/challenge" not in page.url
    if setup:
        keys[email] = [re.search(r"Key: ([A-Z2-7]+)", page.inner_text("body")).group(1), None]
    key, used = keys[email]
    # Each code works once, so wait for the next one when this one was used already.
    if used == int(time.time()) // 30:
        time.sleep(31 - time.time() % 30)
    keys[email][1] = int(time.time()) // 30
    page.fill("input[name=code]", totp(key))
    page.keyboard.press("Enter")
    page.wait_for_load_state("networkidle")
    if setup:
        expect(page.get_by_text("Save your recovery codes")).to_be_visible()
        page.goto(BASE + "/admin")
    else:
        page.wait_for_url(lambda url: "/two-factor" not in url)


def in_english(page):
    """Pages open in Bangla. These checks read the English ones, so choose English on the sign-in page like a student does."""
    page.get_by_role("button", name="English", exact=True).click()
    expect(page.locator("html")).to_have_attribute("lang", "en")
    expect(page.get_by_role("button", name="English", exact=True)).to_have_attribute("aria-pressed", "true")


def dev_login(page, name, email):
    page.goto(BASE + "/login")
    in_english(page)
    page.fill("input[name=name]", name)
    page.fill("input[name=email]", email)
    page.click("text=Sign in for testing")
    page.wait_for_load_state("networkidle")


with sync_playwright() as p:
    browser = p.chromium.launch(executable_path=os.environ.get("CHROMIUM") or None)

    # Guest pages, desktop and phone
    for label, viewport in [("desktop", {"width": 1280, "height": 800}), ("phone", {"width": 390, "height": 844})]:
        ctx = browser.new_context(viewport=viewport)
        page = ctx.new_page()
        watch(page)
        page.goto(BASE + "/")
        expect(page.get_by_role("heading", name="5টা প্রশ্ন")).to_be_visible()
        shot(page, f"01-home-{label}")
        in_english(page)
        expect(page.get_by_role("heading", name="5 questions.")).to_be_visible()
        shot(page, f"01-home-{label}-en")
        ctx.close()
    step("Home page renders on desktop and phone, in Bangla first and in English when chosen")

    # Owner signs in, sets profile
    ctx = browser.new_context(viewport={"width": 1280, "height": 860})
    page = ctx.new_page()
    watch(page)
    page.goto(BASE + "/login")
    shot(page, "02-login")
    dev_login(page, "Nur Owner", ADMIN)
    two_factor(page, ADMIN)
    # Staff without a study profile land in the admin panel; the owner then picks a group to try the student pages.
    expect(page).to_have_url(re.compile(r"/admin$"))
    page.get_by_role("button", name="Your account").click()
    page.get_by_role("link", name="Student site").click()
    expect(page).to_have_url(re.compile(r"/profile/class$"))
    expect(page.get_by_text("Welcome to Prostuti!")).to_be_visible()
    page.get_by_label("Science").first.check()  # SSC science
    shot(page, "03-profile-class")
    page.get_by_role("button", name="Save and start").click()
    expect(page).to_have_url(re.compile(r"/dashboard$"))
    page.goto(BASE + "/profile")
    page.get_by_label("District").select_option("Dhaka")
    page.get_by_role("button", name="Save details").click()
    expect(page.get_by_role("status")).to_contain_text("Profile saved")
    shot(page, "03-profile")
    page.goto(BASE + "/dashboard")
    expect(page.get_by_text("Hello, Nur!")).to_be_visible()
    page.get_by_role("button", name="Your account").click()
    expect(page.get_by_role("link", name="Admin panel")).to_be_visible()
    page.keyboard.press("Escape")
    expect(page.get_by_role("link", name="Admin panel")).to_have_count(0)
    page.get_by_role("button", name="Me", exact=True).click()
    page.get_by_role("link", name="Progress").first.click()
    expect(page).to_have_url(re.compile(r"/progress$"))
    page.goto(BASE + "/dashboard")
    shot(page, "04-dashboard")
    step("Owner lands in admin, then profile and dashboard work; menus open and owner sees Admin panel")

    # Practice one chapter
    page.click("text=Physics")
    expect(page).to_have_url(re.compile(r"/subjects/ssc_phy$"))
    # Questions and chapters come in the Bangla version until the student picks the English one.
    expect(page.get_by_role("button", name="Bangla version")).to_have_attribute("aria-pressed", "true")
    expect(page.locator("h3", has_text="গতি").first).to_be_visible()
    page.get_by_role("button", name="English version").click()
    expect(page.get_by_role("button", name="English version")).to_have_attribute("aria-pressed", "true")
    expect(page.locator("h3", has_text="Motion")).to_be_visible()
    step("A subject opens in the Bangla version and changes to the English version")
    shot(page, "05-subject")
    # Read opens the chapter's own pages of the NCTB book. The pages come from Google Drive, so only the frame is checked.
    page.locator("li", has_text="Motion").get_by_role("link", name="Read").click()
    expect(page).to_have_url(re.compile(r"/read/[0-9A-Za-z]{17}$"))
    expect(page.get_by_role("heading", level=1, name="2. Motion")).to_be_visible()
    expect(page.get_by_role("button", name=re.compile("Next page|Try again"))).to_be_visible()
    shot(page, "05a-reader")
    step("Read opens a chapter's own pages of the textbook")
    page.goto(BASE + "/books")
    expect(page.get_by_role("heading", name="Books", exact=True)).to_be_visible()
    shot(page, "05b-books")
    page.locator("a[href='/books/ssc_bio']").click()
    expect(page.get_by_role("heading", name="Contents")).to_be_visible()
    shot(page, "05c-book")
    lesson = page.locator("a[href$='?lesson=2']")
    name = lesson.inner_text()
    lesson.click()
    expect(page.locator("article h1", has_text=name)).to_be_visible()
    step("A book on the shelf opens at its chapters, and a lesson opens as text")
    for lesson in [3, 4]:
        page.get_by_role("link", name=re.compile("^Next lesson")).click()
        page.wait_for_url(re.compile(f"lesson={lesson}$"))
    # The numbers are in the book's own digits.
    expect(page.locator("p:visible", has_text=re.compile("^[2২] of \\S+ lessons read$"))).to_be_visible()
    activity = page.get_by_role("region", name="Step by step")
    first = activity.locator("img").get_attribute("src")
    activity.get_by_role("button", name=re.compile("Next step")).click()
    expect(activity.locator("img")).not_to_have_attribute("src", first)
    shot(page, "05d-lesson")
    step("The next lesson marks the one before it as read, and a lesson's picture changes with its steps")
    page.goto(BASE + "/subjects/ssc_phy")
    for button in ["Practise", "Test"]:
        expect(page.locator("li", has_text="Motion").get_by_role("button", name=button)).to_be_visible()
    page.locator("li", has_text="Motion").get_by_role("button", name="Practise").click()
    expect(page).to_have_url(re.compile(r"/tests/[0-9A-Za-z]{17}$"))
    first = page.locator("ol > li").first
    first.locator(OPTION).first.click()
    expect(first.get_by_text(re.compile(r"Correct!|Not correct\."))).to_be_visible()
    expect(first.locator("[data-state=right]")).to_have_count(1)
    shot(page, "06-practice-answered")
    step("Practice shows the answer and explanation right after choosing")

    # Save it for later
    first.get_by_role("button", name="☆ Save").click()
    expect(first.get_by_role("button", name="★ Saved")).to_be_visible()
    step("Saving a question works")

    # One question at a time: the next button, the arrow keys and the list all move between them.
    expect(page.locator("ol > li").nth(1)).to_be_hidden()
    # On a phone the chat button would cover the way to the next question, so it is not there.
    chat = page.locator(".chat-bubble")
    expect(chat).to_be_visible()
    before = page.viewport_size
    page.set_viewport_size({"width": 390, "height": 844})
    expect(page.get_by_role("button", name="Next question")).to_be_visible()
    expect(chat).to_be_hidden()
    page.set_viewport_size(before)
    page.get_by_role("button", name="Next question").click()
    expect(page.get_by_text(re.compile(r"^Question 2 of \d+$"))).to_be_visible()
    expect(first).to_be_hidden()
    page.keyboard.press("ArrowRight")
    expect(page.get_by_text(re.compile(r"^Question 3 of \d+$"))).to_be_visible()
    side = page.get_by_role("complementary")
    side.get_by_role("button", name=re.compile("^Saved 1$")).click()
    expect(side.get_by_role("listitem")).to_have_count(1)
    side.get_by_role("button", name=re.compile(r"^Question 1, (correct|wrong)$")).click()
    expect(first).to_be_visible()
    step("Practice shows one question at a time, and the list jumps to any of them")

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
    expect(page).to_have_url(re.compile(r"/tests/[0-9A-Za-z]{17}$"))
    expect(page.locator("text=⏱")).to_be_visible()
    cards = page.locator("ol > li")
    # A long test comes in pages, so the total is read from the counter, not from the cards on this page.
    total = int(re.search(r"0/(\d+) answered", page.locator("main").inner_text()).group(1))
    for i in range(min(5, cards.count())):
        cards.nth(i).locator(OPTION).nth(i % 4).click()
        page.wait_for_load_state("networkidle")
    expect(page.get_by_text(f"5/{total} answered")).to_be_visible()
    expect(page.locator("[data-state=right]")).to_have_count(0)  # keys hidden during the test
    # Nothing but the test is on the page, and the question grid shows what is answered.
    expect(page.get_by_role("navigation", name="Main")).to_have_count(0)
    page.get_by_role("button", name="All questions").click()
    expect(page.get_by_role("button", name=re.compile(r"^Question \d+, answered"))).to_have_count(5)
    shot(page, "08-mock-running")
    page.get_by_role("button", name="Question 1, answered", exact=True).click()
    expect(page.get_by_role("button", name="Question 1, answered", exact=True)).to_have_count(0)
    page.get_by_role("button", name="Submit").click()
    page.get_by_role("dialog").get_by_role("button", name="Submit anyway").click()
    expect(page.get_by_text("Your score")).to_be_visible()
    expect(page.get_by_role("navigation", name="Main")).to_be_visible()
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
    expect(page.get_by_role("heading", name="Hello, Nur!")).to_be_visible()
    shot(page, "11-admin-overview")
    page.goto(BASE + "/admin/questions")
    expect(page.get_by_text(re.compile(r"^\d+ questions$"))).to_be_visible()
    shot(page, "12-admin-questions")
    page.get_by_role("link", name="Edit").first.click()
    expect(page.get_by_role("heading", name=re.compile(r"Question #\w+"))).to_be_visible()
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
        ("/admin/reading", "Reading · পড়ার অধ্যায়", "17a-admin-reading"),
        ("/admin/students", "Students", "18-admin-students"),
        ("/admin/staff", "Staff", "18-admin-staff"),
        ("/admin/settings", "Settings · সেটিংস", "18a-admin-settings"),
        ("/admin/audit", "Who changed what · কে কী বদলেছে", "18b-admin-audit"),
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
    page.get_by_label("Name", exact=True).fill("Test Teacher")
    page.get_by_label("Email", exact=True).fill("teacher@prostuti.local")
    page.get_by_label("Role", exact=True).select_option("teacher")
    page.get_by_label("Temporary password", exact=True).fill("temporary-pass-1")
    page.click("text=Create staff account")
    expect(page.get_by_role("status")).to_contain_text("can now sign in")
    expect(page.get_by_text("teacher@prostuti.local")).to_be_visible()
    shot(page, "18d-admin-staff-added")
    step("Admin adds a staff member with a temporary password")

    # Phase 2: build and publish a model test, a notice and a result
    page.goto(BASE + "/admin/exams")
    expect(page.get_by_role("heading", name="Exams", exact=True)).to_be_visible()
    page.get_by_role("link", name="New exam").click()
    page.get_by_label("Title").fill("Browser check model test")
    page.locator("input[name=kind][value=mock]").check()
    page.get_by_label("Minutes").fill("10")
    shot(page, "20-admin-exam-new")
    page.get_by_role("button", name="Save and add questions").click()
    expect(page).to_have_url(re.compile(r"/admin/exams/[0-9A-Za-z]{17}/edit$"))
    page.get_by_label("How many").fill("5")
    page.get_by_role("button", name="Add 5 questions").click()
    expect(page.get_by_role("status")).to_contain_text("Added 5 questions")
    page.get_by_role("button", name="Move question 1 down").click()
    page.wait_for_load_state("networkidle")
    page.get_by_role("button", name=re.compile("^Publish exam")).click()
    page.get_by_role("dialog").get_by_role("button", name="Publish exam", exact=True).click()
    expect(page.get_by_role("status")).to_contain_text("Exam published")
    expect(page.get_by_role("heading", name="Published: students can see this exam")).to_be_visible()
    shot(page, "21-admin-exam-edit")
    step("Exam manager builds a model test, adds and reorders questions, and publishes it")

    page.goto(BASE + "/admin/notices")
    page.get_by_label("Title").fill("Browser check notice")
    page.get_by_label("Message", exact=True).fill("Model tests are open now. Good luck!")
    page.get_by_label("Link (optional)").fill("/exams")
    page.get_by_role("button", name="Publish notice").click()
    expect(page.get_by_role("status")).to_contain_text("Notice published")
    shot(page, "22-admin-notices")
    step("Admin publishes a notice")

    day = lambda n: time.strftime("%Y-%m-%d", time.localtime(time.time() + n * 86400))
    page.goto(BASE + "/admin/circulars")
    page.get_by_label("Organisation").fill("Browser Check University")
    page.get_by_label("Title (English)").fill("Browser check admission")
    page.get_by_label("Title (Bangla)").fill("ব্রাউজার চেক ভর্তি")
    page.get_by_label("Deadline (Bangladesh time)").fill(day(10) + "T17:00")
    page.get_by_label("Exam day").fill(day(30))
    page.get_by_label("Exam time (Bangladesh time)").fill("10:00")
    page.get_by_label("Official link").fill("https://example.com/")
    page.get_by_role("button", name="Post circular").click()
    expect(page.get_by_text("Browser check admission")).to_be_visible()
    shot(page, "22a-admin-circulars")
    step("Admin posts a circular with its exam date")

    page.goto(BASE + "/admin/question-papers/create")
    field = lambda label: page.locator("label", has=page.locator("span", has_text=re.compile(f"^{re.escape(label)}$"))).locator("input, select")
    field("Year").fill("2024")
    field("Board").select_option("Dhaka")
    field("Subject").select_option(label="Physics (ssc_phy)")
    field("Time in minutes").fill("5")
    field("Evidence").fill("Browser check, not a real paper")
    field("Link to the original paper").fill("https://example.com/paper.pdf")
    page.get_by_label("Original file", exact=True).set_input_files({"name": "paper.txt", "mimeType": "text/plain", "buffer": b"paper"})
    expect(page.get_by_label("fingerprint")).to_have_value(hashlib.sha256(b"paper").hexdigest())
    field("Rights status").select_option("authorized")
    page.get_by_role("button", name="Create paper").click()
    expect(page.get_by_role("heading", name="SSC Physics, Dhaka Board 2024")).to_be_visible()
    page.get_by_role("link", name="Import the MCQs").click()
    page.get_by_label("Chapter").select_option(index=1)
    page.get_by_label("Paper text").fill(
        "1. Browser check: unit of paper force?\n(a) Joule (b) Newton (c) Watt (d) Pascal\nAns: b\n"
        "2. Browser check: unit of paper power?\n(a) Joule (b) Newton (c) Watt (d) Pascal\nAns: c")
    page.get_by_role("button", name="Read questions").click()
    expect(page.get_by_text("Check 2 questions")).to_be_visible()
    shot(page, "22b-admin-paper-import")
    page.get_by_role("button", name="Send to review queue").click()
    expect(page.get_by_text("MCQ 2", exact=True)).to_be_visible()
    page.once("dialog", lambda d: d.accept())
    page.get_by_role("button", name="Approve 2 waiting").click()
    expect(page.get_by_text("2 of 2 questions are approved")).to_be_visible()
    page.once("dialog", lambda d: d.accept())
    page.get_by_role("button", name="Publish the paper").click()
    expect(page.get_by_text("Students can open this paper", exact=True)).to_be_visible()
    shot(page, "22c-admin-paper")
    step("Admin adds a past paper, imports its questions, approves and publishes it")

    page.goto(BASE + "/admin/results")
    page.get_by_label("Title").fill("Browser check BCS preliminary")
    page.get_by_label("Official link").fill("https://bpsc.gov.bd/")
    page.get_by_role("button", name="Add as draft").click()
    expect(page).to_have_url(re.compile(r"/admin/results/[0-9A-Za-z]{17}/edit$"))
    page.get_by_text("Or paste the rolls", exact=True).click()
    page.locator("textarea[name=rolls]").fill("100234 100567\n100891, 2026")
    page.get_by_role("button", name="Read rolls").click()
    expect(page.get_by_role("status")).to_contain_text("Read 3 roll numbers")
    page.get_by_label(re.compile("^Published")).check()
    page.get_by_role("button", name="Save", exact=True).click()
    expect(page.get_by_role("status")).to_contain_text("Result published")
    shot(page, "23-admin-result")
    step("Admin adds a result, reads its rolls and publishes it")

    # The owner sits the model test and sees their rank
    page.goto(BASE + "/exams")
    page.get_by_role("link", name=re.compile("Browser check model test")).click()
    page.get_by_role("button", name="Start the exam").click()
    expect(page).to_have_url(re.compile(r"/tests/[0-9A-Za-z]{17}$"))
    expect(page.locator("text=⏱")).to_be_visible()
    cards = page.locator("ol > li")
    for i in range(cards.count()):
        cards.nth(i).locator(OPTION).first.click()
        page.wait_for_load_state("networkidle")
    page.get_by_role("button", name="Submit").click()
    page.get_by_role("dialog").get_by_role("button", name="Submit", exact=True).click()
    expect(page.get_by_text("Your score")).to_be_visible()
    page.get_by_role("link", name="See your rank").click()
    expect(page.get_by_role("cell", name=re.compile("Nur Owner"))).to_be_visible()
    shot(page, "24-exam-ranks")
    step("A student sits the model test, submits, and sees the ranks")
    ctx.close()

    # The teacher signs in with it and must choose their own password
    ctx = browser.new_context(viewport={"width": 1280, "height": 860})
    page = ctx.new_page()
    watch(page)
    page.goto(BASE + "/login")
    in_english(page)
    page.get_by_role("main").get_by_role("link", name="Staff sign-in").click()
    expect(page).to_have_url(re.compile(r"/staff/login$"))
    page.get_by_label("Email", exact=True).fill("teacher@prostuti.local")
    page.get_by_label("Password", exact=True).fill("temporary-pass-1")
    shot(page, "18e-staff-login")
    page.get_by_role("button", name="Sign in").click()
    expect(page).to_have_url(re.compile(r"/password$"))
    expect(page.get_by_role("heading", name="Choose your own password")).to_be_visible()
    page.get_by_label("Temporary password", exact=True).fill("temporary-pass-1")
    page.get_by_label("New password", exact=True).fill("Teacher@2026x")
    page.get_by_label("New password again").fill("Teacher@2026x")
    shot(page, "18f-staff-password")
    page.get_by_role("button", name="Save password").click()
    page.wait_for_url(lambda url: not url.endswith("/password"))
    two_factor(page, "teacher@prostuti.local")
    expect(page).to_have_url(re.compile(r"/teacher$"))
    expect(page.get_by_role("heading", name="Welcome, Test Teacher")).to_be_visible()
    shot(page, "18g-teacher-home")
    page.get_by_label("Name of the class").fill("Class 9, Science B")
    page.get_by_role("button", name="Open class").click()
    expect(page.get_by_text("Class code", exact=True)).to_be_visible()
    expect(page.get_by_role("link", name="Staff")).to_have_count(0)
    step("Staff sign in with email and password, replace the temporary one, and a teacher opens a class in the teacher panel")
    ctx.close()

    # A normal student cannot reach admin
    ctx = browser.new_context(viewport={"width": 390, "height": 844})
    page = ctx.new_page()
    watch(page)
    dev_login(page, "Karim", "karim@example.com")
    page.get_by_label("Business Studies").first.check()
    page.get_by_role("button", name=re.compile("^Save")).click()
    # A new student is offered the placement test first, and can skip it.
    expect(page).to_have_url(re.compile(r"/placement$"))
    shot(page, "19b-student-placement")
    page.get_by_role("link", name=re.compile("^Skip for now")).click()
    expect(page.get_by_text("Hello, Karim!")).to_be_visible()
    page.get_by_role("button", name="Your account").click()
    expect(page.get_by_role("link", name="Admin panel")).to_have_count(0)
    page.keyboard.press("Escape")
    shot(page, "19-student-phone-dashboard")
    bell = page.get_by_role("banner").get_by_role("button", name=re.compile("^Notifications"))
    expect(bell).to_have_accessible_name(re.compile(r"^Notifications, \d+ new$"))
    # The checklist for new students stays closed once closed.
    expect(page.get_by_role("heading", name=re.compile("^Getting started"))).to_be_visible()
    page.get_by_role("button", name="Close getting started").click()
    expect(page.get_by_role("heading", name=re.compile("^Getting started"))).to_have_count(0)
    page.reload()
    expect(page.get_by_text("Hello, Karim!")).to_be_visible()
    expect(page.get_by_role("heading", name=re.compile("^Getting started"))).to_have_count(0)
    page.get_by_role("button", name="Practise", exact=True).click()
    shot(page, "19a-student-phone-practise")
    page.get_by_label("Practise pages").get_by_role("link", name="Saved").click()
    expect(page).to_have_url(re.compile(r"/bookmarks$"))
    expect(page.get_by_label("Practise pages")).to_have_count(0)
    page.get_by_role("link", name="Home", exact=True).click()
    expect(page).to_have_url(re.compile(r"/dashboard$"))
    step("Phone menu: tab bar and its sheets open the right pages")

    bell.click()
    shot(page, "25a-phone-bell")
    page.get_by_role("link", name=re.compile(r"^Notices")).click()
    expect(page.get_by_text("Browser check notice")).to_be_visible()
    shot(page, "25-phone-notices")
    expect(bell).to_have_accessible_name("Notifications")
    step("The bell shows new notices and clears after reading them")

    page.goto(BASE + "/exam-calendar?groups=all")
    expect(page.get_by_role("heading", name="Browser check admission")).to_be_visible()
    page.get_by_role("listitem").filter(has_text="Browser check admission").get_by_role("button", name="I will sit this").click()
    expect(page.get_by_text("Your next exam")).to_be_visible()
    shot(page, "25a-phone-exam-calendar")
    page.goto(BASE + "/dashboard")
    expect(page.get_by_text("Browser check admission")).to_be_visible()
    step("A student follows an exam and Home counts down to it")

    page.goto(BASE + "/papers?groups=all")
    shot(page, "25b-phone-papers")
    page.get_by_role("link", name=re.compile("SSC Physics, Dhaka Board 2024")).click()
    expect(page.get_by_text("Browser check: unit of paper power?")).to_be_visible()
    page.get_by_role("button", name="Show all answers").click()
    expect(page.get_by_role("button", name="Hide answer", exact=True)).to_have_count(2)
    shot(page, "25c-phone-paper")
    page.get_by_role("button", name="Start the test").click()
    expect(page).to_have_url(re.compile(r"/tests/[0-9A-Za-z]{17}$"))
    expect(page.get_by_text("Browser check: unit of paper force?")).to_be_visible()
    shot(page, "25d-phone-paper-test")
    step("A student opens a whole past paper, sees its answers and sits it with a timer")

    page.goto(BASE + "/exams")
    expect(page.get_by_text("Browser check model test")).to_be_visible()
    shot(page, "26-phone-exams")
    # Home's race card leads to the leaderboard.
    page.goto(BASE + "/dashboard")
    page.get_by_role("link", name=re.compile("This week's race")).click()
    expect(page).to_have_url(re.compile(r"/leaderboard\?view="))
    expect(page.get_by_role("heading", level=1)).to_be_visible()
    # The leaderboard opens on the student's weekly league once they have one; the national board is one tap away.
    page.goto(BASE + "/leaderboard?view=national")
    expect(page.get_by_role("heading", name="This week's leaderboard")).to_be_visible()
    shot(page, "27-phone-leaderboard")
    page.goto(BASE + "/results")
    page.get_by_placeholder("Your roll number").fill("100567")
    page.get_by_role("button", name="Check").click()
    expect(page.get_by_role("status").filter(has_text="Roll 100567")).to_contain_text("passed")
    expect(page.locator("aside").get_by_text("Browser check BCS preliminary")).to_be_visible()
    page.get_by_label("Roll", exact=True).fill("123456")
    expect(page.get_by_text("SSC DHA 123456")).to_be_visible()
    shot(page, "28-phone-results")
    step("Phone: exams, leaderboard, roll search with My results, and the board SMS helper")

    # One language at a time: three pages in English, then the same three in Bangla after choosing it on the profile.
    bangla = re.compile("[\u0980-\u09ff]{3,}")
    pages = [("/tests", "My tests"), ("/mistakes", "My mistakes"), ("/leaderboard?view=national", "This week's leaderboard")]
    for path, heading in pages:
        page.goto(BASE + path)
        expect(page.locator("html")).to_have_attribute("lang", "en")
        expect(page.get_by_role("heading", level=1)).to_have_text(heading)
        expect(page.get_by_role("heading", level=1)).not_to_have_text(bangla)
    page.goto(BASE + "/profile?section=look")
    page.get_by_role("button", name="বাংলা", exact=True).click()
    expect(page.locator("html")).to_have_attribute("lang", "bn")
    shot(page, "28a-phone-profile-bangla")
    for path, heading in pages:
        page.goto(BASE + path)
        expect(page.locator("html")).to_have_attribute("lang", "bn")
        expect(page.get_by_role("heading", level=1)).to_have_text(bangla)
        expect(page.get_by_text(heading, exact=True)).to_have_count(0)
        shot(page, f"28b-phone{path.split('?')[0].replace('/', '-')}-bangla")
    page.goto(BASE + "/profile?section=info")
    page.locator("#target_exam").fill("SSC 2027")
    page.get_by_role("button", name="তথ্য সংরক্ষণ করো").click()
    expect(page.get_by_role("status")).to_have_text(bangla)
    # A phone shows the parts of the profile as a list first.
    page.goto(BASE + "/profile")
    expect(page.locator("#target_exam")).to_be_hidden()
    shot(page, "28c-phone-profile-list")
    page.get_by_role("link", name="থিম ও ভাষা").click()
    page.get_by_role("button", name="English", exact=True).click()
    expect(page.locator("html")).to_have_attribute("lang", "en")
    step("Three pages and a message show in one language, English or Bangla, as the student chose")

    # The student's own look: a drawn picture and the dark theme, both kept after the page loads again.
    page.goto(BASE + "/profile?section=info")
    page.get_by_role("radio", name="Tiger").check(force=True)
    page.get_by_role("button", name="Save details").click()
    expect(page.get_by_role("status")).to_contain_text("Profile saved")
    page.get_by_role("button", name="Switch to dark").click()
    expect(page.locator("html")).to_have_attribute("data-theme", "dark")
    # The page turns dark at once; the button changes when the choice is saved, and leaving before that would lose it.
    expect(page.get_by_role("button", name="Switch to light")).to_be_visible()
    page.goto(BASE + "/dashboard")
    expect(page.locator("html")).to_have_attribute("data-theme", "dark")
    shot(page, "28d-phone-dashboard-dark")
    page.get_by_role("button", name="Switch to light").click()
    expect(page.locator("html")).to_have_attribute("data-theme", "light")
    page.goto(BASE + "/profile?section=password")
    page.get_by_label("New password", exact=True).fill("a longer one")
    page.get_by_label("New password again").fill("another one")
    page.get_by_role("button", name="Save password").click()
    expect(page.locator(".text-bad")).to_be_visible()
    shot(page, "28e-phone-profile-password")
    step("A student picks a drawn picture and the dark theme, and both stay")

    page.goto(BASE + "/privacy")
    expect(page.get_by_role("heading", name="Privacy policy")).to_be_visible()
    shot(page, "29-privacy")
    step("Privacy policy is public")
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
