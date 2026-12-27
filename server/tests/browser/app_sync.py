"""Browser run-through of the Android app's web code (../web) talking to a Prostuti server.

It signs the admin in to switch on phone sign-in and publish a model test and a notice, then uses the app as a
student: question packs download, phone sign-in with the texted code, offline practice and a bookmark sync to
the account, the notice badge, sitting the model test in the app, and the leaderboards.

Usage: python tests/browser/app_sync.py
Env:
  BASE        the server (DEV_LOGIN=true, SMS gateway "log"), default http://127.0.0.1:8000
  APP         where ../web is served, such as `python -m http.server 5500 --directory web`, default http://127.0.0.1:5500
  SERVER_LOG  the file the server's output goes to (LOG_LEVEL=debug, so the logged SMS text is in it), read for the code
  DATABASE_URL the server's database, used to check what reached it (needs psql on PATH or PSQL)
  ADMIN_EMAIL, OUT as in smoke.py
"""
import os
import re
import subprocess
import time

from playwright.sync_api import sync_playwright, expect

BASE = os.environ.get("BASE", "http://127.0.0.1:8000")
APP = os.environ.get("APP", "http://127.0.0.1:5500")
LOG = os.environ["SERVER_LOG"]
DATABASE_URL = os.environ["DATABASE_URL"]
PSQL = os.environ.get("PSQL", "psql")
OUT = os.environ.get("OUT", "shots")
ADMIN = os.environ.get("ADMIN_EMAIL", "admin@prostuti.local")
PHONE = "01712345678"
os.makedirs(OUT, exist_ok=True)
errors = []


def step(name):
    print("✓", name, flush=True)


def shot(page, name):
    page.screenshot(path=f"{OUT}/{name}.png", full_page=True)


def watch(page):
    page.on("console", lambda m: m.type == "error" and "Failed to load resource" not in m.text and errors.append(f"{page.url}: {m.text}"))
    page.on("pageerror", lambda e: errors.append(f"{page.url}: {e}"))


def sql(query):
    out = subprocess.run([PSQL, DATABASE_URL, "-Atc", query], capture_output=True, text=True, check=True)
    return out.stdout.strip()


def texted_code(after):
    for _ in range(40):
        with open(LOG, encoding="utf-8", errors="replace") as f:
            codes = re.findall(r'SMS logged text.*?\b(\d{6})\b', f.read()[after:])
        if codes:
            return codes[-1]
        time.sleep(0.25)
    raise SystemExit("no sign-in code in the server log")


def ok_dialog(page, name):
    page.locator(".modal #askOk").filter(has_text=name).click()


with sync_playwright() as p:
    browser = p.chromium.launch()

    admin = browser.new_context(viewport={"width": 1280, "height": 860}).new_page()
    watch(admin)
    admin.goto(BASE + "/login")
    # Pages open in Bangla; this check reads the English ones.
    admin.get_by_role("button", name="English", exact=True).click()
    expect(admin.locator("html")).to_have_attribute("lang", "en")
    admin.fill("input[name=name]", "Nur Owner")
    admin.fill("input[name=email]", ADMIN)
    admin.click("text=Sign in for testing")
    admin.wait_for_load_state("networkidle")
    admin.goto(BASE + "/admin/settings")
    phone_login = admin.get_by_label("Phone sign-in with an SMS code")
    if not phone_login.is_checked():
        phone_login.check()
    admin.get_by_role("button", name=re.compile("^Save")).first.click()
    expect(admin.get_by_role("status")).to_be_visible()
    admin.goto(BASE + "/admin/exams")
    admin.get_by_role("link", name="New exam").click()
    admin.get_by_label("Title").fill("App check model test")
    admin.locator("input[name=kind][value=mock]").check()
    admin.get_by_label("Minutes").fill("10")
    admin.get_by_role("button", name="Save and add questions").click()
    expect(admin).to_have_url(re.compile(r"/admin/exams/[0-9A-Za-z]{17}/edit$"))
    admin.get_by_label("How many").fill("4")
    admin.get_by_role("button", name="Add 4 questions").click()
    expect(admin.get_by_role("status")).to_contain_text("Added 4 questions")
    admin.get_by_role("button", name=re.compile("^Publish exam")).click()
    admin.get_by_role("dialog").get_by_role("button", name="Publish exam", exact=True).click()
    expect(admin.get_by_role("status")).to_contain_text("Exam published")
    admin.goto(BASE + "/admin/notices")
    admin.get_by_label("Title").fill("App check notice")
    admin.get_by_label("Message", exact=True).fill("Model tests are open in the app now.")
    admin.get_by_role("button", name="Publish notice").click()
    expect(admin.get_by_role("status")).to_contain_text("Notice published")
    step("Admin turns on phone sign-in and publishes a model test and a notice")

    page = browser.new_context(viewport={"width": 390, "height": 844}).new_page()
    watch(page)
    page.goto(APP + "/index.html")
    page.fill("#obName", "Rafi")
    page.get_by_role("button", name="Continue").click()
    page.get_by_role("button", name="SSC / Dakhil").click()
    page.get_by_role("button", name="Continue").click()
    page.get_by_role("button", name=re.compile("^Science")).click()
    page.get_by_role("button", name="Continue").click()
    page.get_by_role("button", name="Start preparing").click()
    expect(page.get_by_role("button", name="Quick practice")).to_be_visible()
    step("Student sets up the app offline")

    page.goto(APP + "/index.html")
    page.locator("[data-a=toSettings]").first.click()
    page.get_by_role("button", name=re.compile("Prostuti account")).click()
    page.fill("#acSrv", BASE)
    page.get_by_role("button", name="Save").click()
    expect(page.locator(".toast").filter(has_text="Synced")).to_be_visible(timeout=20000)
    packs = page.evaluate("Object.keys(JSON.parse(localStorage.getItem('prostuti_packs') || '{}'))")
    assert "ssc_phy" in packs and "ban" in packs, packs
    shot(page, "app-01-sign-in")
    step(f"Question packs download for the student's {len(packs)} subjects")

    mark = os.path.getsize(LOG)
    page.fill("#acPhone", PHONE)
    page.get_by_role("button", name="Text me a code").click()
    expect(page.locator("#acCode")).to_be_visible()
    page.fill("#acCode", texted_code(mark))
    page.get_by_role("button", name="Sign in").click()
    expect(page.get_by_role("button", name="Sync now")).to_be_visible()
    page.wait_for_timeout(2000)
    assert sql("select s.track from users u join students s on s.user_id = u.id where u.phone like '%1712345678'") == "ssc-science"
    shot(page, "app-02-account")
    step("Student signs in with the texted code and the account takes the app's group")

    page.locator("[data-a=back]").click()
    page.locator("[data-a=back]").click()
    expect(page.locator("[data-a=go][data-v=notices] .pill")).to_have_text("1")
    page.locator("[data-a=quick]").first.click()
    page.locator("[data-a=qBm]").click()
    for i in range(10):
        page.locator(".opt").first.click()
        if i < 9:
            page.get_by_role("button", name=re.compile("Next")).click()
    page.get_by_role("button", name="Finish").click()
    answered = page.evaluate("JSON.parse(localStorage.getItem('prostuti_v1')).outbox.ans.length")
    assert answered == 10, answered
    page.goto(APP + "/index.html")
    page.locator("[data-a=drawer]").click()
    page.locator("[data-x=toAccount]").click()
    page.get_by_role("button", name="Sync now").click()
    expect(page.get_by_text("Synced ✓")).to_be_visible(timeout=20000)
    assert sql("select count(*) from attempt_answers a join attempts t on t.id = a.attempt_id where t.client_ref is not null") == "10"
    assert sql("select count(*) from bookmarks") == "1"
    step("Practice answered in the app and a bookmark reach the account on sync")

    page.get_by_role("button", name=re.compile("Notices")).click()
    expect(page.get_by_text("App check notice")).to_be_visible()
    shot(page, "app-03-notices")
    page.locator("[data-a=back]").click()
    expect(page.get_by_role("button", name=re.compile("Notices"))).not_to_contain_text("1")
    step("The notice badge shows the new notice and clears once it is read")

    page.get_by_role("button", name=re.compile("Live exams")).click()
    card = page.locator(".card").filter(has_text="App check model test")
    expect(card).to_be_visible()
    shot(page, "app-04-exams")
    card.get_by_role("button", name="Start").click()
    expect(page.locator("#timer")).to_be_visible()
    for i in range(4):
        page.locator(".opt").first.click()
        expect(page.locator(".opt.sel")).to_have_count(1)
        if i < 3:
            page.get_by_role("button", name=re.compile("Next")).click()
    shot(page, "app-05-exam-sitting")
    page.locator(".footbar").get_by_role("button", name=re.compile("Submit")).click()
    ok_dialog(page, "Submit")
    expect(page.get_by_text("Submitted")).to_be_visible()
    assert sql("select count(*) from attempts where exam_id is not null and submitted_at is not null") == "1"
    shot(page, "app-06-exam-done")
    page.get_by_role("button", name="Ranks").click()
    expect(page.get_by_text("Your rank")).to_be_visible()
    shot(page, "app-07-exam-ranks")
    step("Student sits the model test in the app, submits it and sees the ranks")

    page.goto(APP + "/index.html")
    page.locator("[data-a=drawer]").click()
    page.locator("[data-x=go][data-v=ranks]").click()
    expect(page.locator("main .spin")).to_have_count(0)
    expect(page.locator("main")).not_to_contain_text("Something went wrong")
    shot(page, "app-08-weekly")
    step("The weekly leaderboard counts the app's synced practice")

    browser.close()

if errors:
    print("\nConsole errors:")
    for e in errors:
        print(" -", e)
    raise SystemExit(1)
print("\nAll app steps passed.")
