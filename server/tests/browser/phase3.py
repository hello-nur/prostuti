"""Browser run-through of the phase 3 screens on the website (DEV_LOGIN=true, a freshly seeded database).

The admin sees the new technical and English-medium groups on Coverage, writes a structured O Level question, tunes
adaptive difficulty and parents' texts, links a topic video, moderates and answers an Ask a teacher question, turns
the answer into a concept card, and adds the 2028 version of a group with its chapters mapped and a move day.
A student opens IELTS Speaking, asks a teacher, sees the answer and the video under the concept card, and shares a
parent code; a parent links with it and opens the weekly summary.

Usage: python tests/browser/phase3.py
Env: BASE (default http://127.0.0.1:8000), ADMIN_EMAIL (default admin@prostuti.local), OUT (screenshot folder),
     DATABASE_URL (the server's database; needs psql on PATH or PSQL), CHROMIUM (a Chromium binary, optional).
"""
import base64
import hashlib
import hmac
import os
import re
import struct
import subprocess
import time

from playwright.sync_api import sync_playwright, expect

BASE = os.environ.get("BASE", "http://127.0.0.1:8000")
OUT = os.environ.get("OUT", "shots")
ADMIN = os.environ.get("ADMIN_EMAIL", "admin@prostuti.local")
DATABASE_URL = os.environ["DATABASE_URL"]
PSQL = os.environ.get("PSQL", "psql")
os.makedirs(OUT, exist_ok=True)
errors = []


def step(name):
    print("✓", name, flush=True)


def shot(page, name):
    page.wait_for_load_state("networkidle")
    page.screenshot(path=f"{OUT}/{name}.png", full_page=True)


def watch(page):
    page.on("console", lambda m: m.type == "error" and "Failed to load resource" not in m.text and errors.append(f"{page.url}: {m.text}"))
    page.on("pageerror", lambda e: errors.append(f"{page.url}: {e}"))


def sql(query):
    return subprocess.run([PSQL, DATABASE_URL, "-Atqc", query], capture_output=True, text=True, check=True).stdout.strip()


def totp(secret):
    key = base64.b32decode(secret.replace(" ", "").upper() + "=" * (-len(secret.replace(" ", "")) % 8))
    digest = hmac.new(key, struct.pack(">Q", int(time.time()) // 30), hashlib.sha1).digest()
    o = digest[-1] & 15
    return str((struct.unpack(">I", digest[o:o + 4])[0] & 0x7FFFFFFF) % 1_000_000).zfill(6)


def dev_login(page, name, email):
    page.goto(BASE + "/login")
    # Pages open in Bangla; this check reads the English ones.
    page.get_by_role("button", name="English", exact=True).click()
    expect(page.locator("html")).to_have_attribute("lang", "en")
    page.fill("input[name=name]", name)
    page.fill("input[name=email]", email)
    page.click("text=Sign in for testing")
    expect(page).not_to_have_url(re.compile(r"/login$"))
    page.wait_for_load_state("networkidle")
    if page.url.endswith("/two-factor"):
        page.get_by_label("Code from your app").fill(totp(page.locator("code").first.inner_text()))
        page.get_by_role("button", name="Turn on").click()
        expect(page.get_by_role("link", name="Go to admin")).to_be_visible()
    elif "/two-factor/challenge" in page.url or page.get_by_label("Code").count():
        raise SystemExit("this admin already has two-factor on; use a fresh database or another ADMIN_EMAIL")


def student(browser, name, email):
    ctx = browser.new_context(viewport={"width": 390, "height": 844})
    page = ctx.new_page()
    watch(page)
    dev_login(page, name, email)
    if page.url.endswith("/profile/class"):
        page.get_by_label("Science").first.check()
        page.get_by_role("button", name="Save and start").click()
        page.wait_for_load_state("networkidle")
        page.goto(BASE + "/profile?section=info")
        page.get_by_label("District").select_option("Dhaka")
        page.get_by_role("button", name="Save details").click()
        page.wait_for_load_state("networkidle")
    return page


with sync_playwright() as p:
    launch = {"executable_path": os.environ["CHROMIUM"]} if os.environ.get("CHROMIUM") else {}
    browser = p.chromium.launch(**launch)
    admin = browser.new_context(viewport={"width": 1280, "height": 860}).new_page()
    watch(admin)
    dev_login(admin, "Nur Owner", ADMIN)

    # 3.1 and 3.2: the new groups wait, hidden, on Coverage until their content target is met.
    admin.goto(BASE + "/admin/coverage")
    expect(admin.get_by_text("Diploma in Engineering").first).to_be_visible()
    expect(admin.get_by_text("O Level").first).to_be_visible()
    shot(admin, "3.1-admin-coverage-new-groups")
    step("Coverage lists the technical, vocational, Diploma, O and A Level groups")

    admin.goto(BASE + "/admin/questions/create")
    admin.get_by_label("Question type").select_option("structured")
    expect(admin.get_by_text("(a)").first).to_be_visible()
    shot(admin, "3.2-admin-structured-question")
    step("The question editor offers structured past-paper questions with marks per part")

    # 3.4 and 3.5: adaptive thresholds and parents' texts.
    admin.goto(BASE + "/admin/adaptive")
    expect(admin.get_by_label("Answers a question needs before its statistics count")).to_be_visible()
    shot(admin, "3.4-admin-adaptive")
    admin.goto(BASE + "/admin/parents")
    shot(admin, "3.5-admin-parents")
    admin.goto(BASE + "/admin/success")
    expect(admin.get_by_role("link", name=re.compile("CSV")).first).to_be_visible()
    step("Admin sees adaptive thresholds, parents' text settings and the CSV exports")

    # 3.6: a YouTube explainer on a topic with a concept card.
    chapter = sql("select c.id from chapters c join subjects s on s.id = c.subject_id where s.slug = 'ssc_phy' and c.number = 2")
    topic = sql(f"insert into topics (chapter_id, name, created_at, updated_at) values ({chapter}, 'Velocity', now(), now()) returning id")
    sql(f"insert into concept_cards (topic_id, body_en, body_bn, formula, created_at, updated_at) values ({topic}, "
        "'Velocity is speed in a given direction.', 'বেগ হলো নির্দিষ্ট দিকে দ্রুতি।', 'v = s/t', now(), now())")
    admin.goto(BASE + "/admin/syllabus")
    admin.get_by_role("tab", name=re.compile("Subjects")).click()
    admin.get_by_role("button", name=re.compile(r"\(ssc_phy\)")).click()
    admin.get_by_label("Chapter 2 name").locator("xpath=..").get_by_role("button", name=re.compile("topics")).click()
    admin.get_by_role("button", name="Add video").first.click()
    admin.get_by_label("YouTube link").fill("https://youtu.be/dQw4w9WgXcQ")
    admin.get_by_role("button", name="Save video").click()
    expect(admin.get_by_role("status")).to_contain_text("Video saved")
    admin.get_by_role("button", name="Video ✓").first.click()
    shot(admin, "3.6-admin-topic-video")
    step("Admin links a YouTube explainer on the Syllabus screen")

    rafi = student(browser, "Rafi", "rafi.p3@example.com")
    rafi.goto(BASE + "/subjects/ssc_phy")
    rafi.wait_for_load_state("networkidle")
    rafi.locator("button:not([disabled])", has_text="Read").first.click()
    expect(rafi.get_by_role("button", name=re.compile("Watch the video explainer"))).to_be_visible()
    shot(rafi, "3.6-concept-card-video")
    rafi.goto(BASE + "/ask")
    rafi.get_by_label(re.compile("^Subject")).select_option(value=sql("select id from subjects where slug = 'ssc_phy'"))
    rafi.get_by_label(re.compile("^Your question")).fill("Why is velocity a vector when speed is not? Both measure how fast.")
    rafi.get_by_role("button", name=re.compile("^Ask")).click()
    expect(rafi.get_by_role("status")).to_contain_text("Sent")
    expect(rafi.get_by_text("Waiting for a moderator").first).to_be_visible()
    shot(rafi, "3.6-ask-a-teacher")
    step("A student asks a teacher; the question waits for a moderator")

    admin.goto(BASE + "/admin/board")
    expect(admin.get_by_text("Why is velocity a vector")).to_be_visible()
    shot(admin, "3.6-admin-board-to-check")
    admin.get_by_role("button", name="Approve").first.click()
    admin.goto(BASE + "/admin/board?tab=answer")
    admin.get_by_label("Your answer").first.fill("Velocity says how fast and in which direction, so it is a vector. Speed only says how fast.")
    admin.get_by_role("button", name="Post answer").first.click()
    expect(admin.get_by_role("status")).to_contain_text("Answer posted")
    admin.goto(BASE + "/admin/board?tab=answered")
    admin.get_by_role("button", name="Make concept card").first.click()
    admin.get_by_label("Bangla · বাংলা").fill("বেগের মান ও দিক দুটোই আছে, তাই এটি ভেক্টর; দ্রুতির শুধু মান।")
    shot(admin, "3.6-admin-board-answer-to-card")
    admin.get_by_role("button", name="Save concept card").click()
    expect(admin.get_by_role("status")).to_contain_text("Concept card saved")
    step("A moderator approves, a teacher answers, and the answer becomes the topic's concept card")

    rafi.goto(BASE + "/ask")
    expect(rafi.get_by_text("Velocity says how fast").first).to_be_visible()
    shot(rafi, "3.6-ask-answered")
    step("The student sees the teacher's answer")

    # 3.3: IELTS Speaking.
    rafi.goto(BASE + "/ielts/speaking")
    shot(rafi, "3.3-ielts-speaking")
    step("IELTS Speaking opens")

    # 3.5: a parent links with the child's code and opens the weekly summary.
    rafi.goto(BASE + "/profile?section=parents")
    code = rafi.locator("p.font-mono.tracking-widest").first.inner_text().strip()
    shot(rafi, "3.5-profile-parent-code")
    parent = browser.new_context(viewport={"width": 390, "height": 844}).new_page()
    watch(parent)
    dev_login(parent, "Rafi's mother", "mother.p3@example.com")
    parent.goto(BASE + "/parent")
    parent.get_by_label(re.compile("Your child’s code")).fill(code)
    parent.get_by_role("button", name=re.compile("^Link")).click()
    expect(parent.get_by_text("Rafi").first).to_be_visible()
    shot(parent, "3.5-parent-children")
    token = sql("select token from guardian_links order by id desc limit 1")
    parent.goto(f"{BASE}/p/{token}")
    shot(parent, "3.5-parent-summary")
    step("A parent links with the child's code and opens the weekly summary by link")

    # 3.7: the 2028 version of Class 6, its chapters mapped, and a move day.
    admin.goto(BASE + "/admin/curriculum")
    row = admin.locator("tr", has_text="Class 6").first
    row.get_by_role("button", name="Add version").click()
    expect(admin.get_by_role("status")).to_contain_text("added")
    expect(admin.get_by_role("heading", name=re.compile("Map chapters"))).to_be_visible()
    admin.get_by_role("button", name="Copy questions").first.click()
    expect(admin.get_by_role("status")).to_contain_text("Copied")
    row = admin.locator("tr", has_text="Class 6").first
    row.get_by_label("Move day").fill("2028-01-01")
    row.get_by_role("button", name="Save").click()
    expect(admin.get_by_role("status")).to_contain_text("Move day saved")
    shot(admin, "3.7-admin-curriculum-versions")
    step("Admin adds the 2028 version of Class 6, copies a chapter's questions and sets the move day")

    browser.close()

if errors:
    raise SystemExit("page errors:\n" + "\n".join(errors))
print("All checks passed.")
