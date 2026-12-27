"""Browser run-through of task 2.12 and 2.13 screens on the website (DEV_LOGIN=true).

The admin writes a chapter's formula sheet, adds an A/B switch, sets prices and adds a sponsor. Students see the sheet
link and download the PDF, the sponsor credit on the public track page only, are refused a blocked word in their name,
and report a group member; the admin then sees the report in Community.

Usage: python tests/browser/sheets_reports_costs.py
Env: BASE (default http://127.0.0.1:8000), ADMIN_EMAIL (default admin@prostuti.local), OUT (screenshot folder),
     DATABASE_URL (the server's database, to look up a chapter id; needs psql on PATH or PSQL),
     CHROMIUM (a Chromium binary, optional).
"""
import base64
import hashlib
import hmac
import json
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
# A 1×1 green PNG for the sponsor's logo.
LOGO = base64.b64decode("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAIAAACQd1PeAAAADElEQVR4nGNgYPgPAAEDAQAIicLsAAAAAElFTkSuQmCC")


def step(name):
    print("✓", name, flush=True)


def shot(page, name):
    page.screenshot(path=f"{OUT}/{name}.png", full_page=True)


def watch(page):
    page.on("console", lambda m: m.type == "error" and "Failed to load resource" not in m.text and errors.append(f"{page.url}: {m.text}"))
    page.on("pageerror", lambda e: errors.append(f"{page.url}: {e}"))


def sql(query):
    return subprocess.run([PSQL, DATABASE_URL, "-Atc", query], capture_output=True, text=True, check=True).stdout.strip()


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

    admin.goto(BASE + "/admin/questions")
    props = json.loads(admin.locator("script[data-page]").text_content())["props"]
    physics = next(s["id"] for s in props["subjects"] if s["slug"] == "ssc_phy")
    chapter = next(c["id"] for c in props["chapters"] if c["subject_id"] == physics and c["number"] == 1)
    admin.goto(f"{BASE}/admin/chapters/{chapter}/sheet")
    admin.get_by_label("Sheet").fill("# গতির সমীকরণ · Equations of motion\n- v = u + at\n- s = ut + ½at²\n- v² = u² + 2as\n"
                                     "## Speed and velocity · দ্রুতি ও বেগ\n**Velocity** has a direction; θ is the angle, Δv the change.")
    admin.get_by_role("button", name="Save sheet").click()
    expect(admin.get_by_role("status")).to_contain_text("Sheet saved")
    shot(admin, "p2-12-admin-sheet")
    step("Admin writes the chapter's formula sheet")

    admin.goto(BASE + "/admin/success")
    admin.get_by_label("Key the code checks").fill("new_home")
    admin.get_by_label("Name", exact=True).fill("New home page")
    admin.get_by_label("Share (%)").fill("50")
    admin.get_by_role("button", name="Add switch").click()
    expect(admin.get_by_role("status")).to_contain_text("Switch added")
    expect(admin.get_by_text("On for 50% of students")).to_be_visible()
    shot(admin, "p2-12-admin-ab-switches")
    step("Admin adds an A/B switch and sees the two groups compared")

    admin.goto(BASE + "/admin/costs")
    admin.get_by_label("Server bill a month (৳)").fill("3100")
    admin.get_by_role("button", name="Save prices").click()
    expect(admin.get_by_role("status")).to_contain_text("Prices saved")
    admin.get_by_label("Sponsor name").fill("Green Bank Foundation")
    admin.get_by_label("Link").last.fill("https://greenbank.example/csr")
    admin.locator("input[type=file]").set_input_files({"name": "logo.png", "mimeType": "image/png", "buffer": LOGO})
    admin.locator("label", has_text="SSC · Science").last.locator("input").check()
    expect(admin.locator("label", has_text="Class 3").last.locator("input")).to_be_disabled()
    admin.get_by_role("button", name="Add sponsor").click()
    expect(admin.get_by_role("status")).to_contain_text("Sponsor added")
    shot(admin, "p2-13-admin-costs")
    step("Admin sets the server bill and adds a sponsor; Class 1–5 groups cannot be picked")

    public = browser.new_context(viewport={"width": 390, "height": 844}).new_page()
    watch(public)
    public.goto(BASE + "/learn/ssc/ssc-science")
    expect(public.get_by_text("Supported by Green Bank Foundation")).to_be_visible()
    shot(public, "p2-13-track-sponsor")
    public.goto(BASE + "/learn/primary/class-3")
    expect(public.get_by_text("Green Bank")).to_have_count(0)
    public.goto(BASE + "/learn/ssc/ssc-science/ssc_phy/1")
    link = public.get_by_role("link", name=re.compile("Formula sheet"))
    expect(link).to_be_visible()
    expect(public.get_by_text("Green Bank")).to_have_count(0)
    shot(public, "p2-12-chapter-sheet-link")
    pdf = public.request.get(BASE + link.get_attribute("href"))
    assert pdf.ok and pdf.headers["content-type"] == "application/pdf" and pdf.body().startswith(b"%PDF-"), pdf.status
    with open(f"{OUT}/p2-12-sheet.pdf", "wb") as f:
        f.write(pdf.body())
    step("The public track page credits the sponsor (not Class 1–5 or chapter pages); the sheet downloads as a PDF")

    rafi = student(browser, "Rafi", "rafi.p2@example.com")
    rafi.goto(BASE + "/profile?section=info")
    rafi.get_by_label("Your name").fill("F.u.c.k Boy")
    rafi.get_by_role("button", name="Save details").click()
    expect(rafi.get_by_text("Please choose another name")).to_be_visible()
    step("A blocked word in a name is refused")

    rafi.goto(BASE + "/subjects/ssc_phy")
    rafi.locator("button:not([disabled])", has_text="Read").first.click()
    expect(rafi.get_by_role("link", name=re.compile("summary sheet"))).to_be_visible()
    expect(rafi.get_by_text("Green Bank")).to_have_count(0)
    shot(rafi, "p2-12-subject-sheet")
    rafi.goto(BASE + "/groups")
    rafi.get_by_role("button", name="Start a group").click()
    rafi.get_by_label("Group name", exact=True).fill("Physics Crew")
    rafi.get_by_role("button", name="Start", exact=True).click()
    expect(rafi.get_by_role("heading", name="Physics Crew")).to_be_visible()
    rafi.get_by_role("button", name="Members", exact=True).click()
    code = rafi.locator("button.tracking-widest").inner_text().strip()

    mim = student(browser, "Mim", "mim.p2@example.com")
    mim.goto(BASE + "/groups")
    mim.get_by_placeholder("Code or key from a friend").fill(code)
    mim.get_by_role("button", name="Join", exact=True).click()
    expect(mim.get_by_text("Cancel request")).to_be_visible()
    rafi.reload()
    rafi.get_by_role("button", name=re.compile("^Manage")).click()
    rafi.get_by_role("button", name="Let in").click()
    expect(rafi.get_by_text("Nobody is waiting.")).to_be_visible()
    mim.goto(BASE + "/groups")
    mim.get_by_text("Physics Crew", exact=True).click()
    mim.get_by_role("button", name="Members", exact=True).click()
    mim.once("dialog", lambda d: d.accept("Sends rude messages"))
    mim.get_by_role("button", name="More about Rafi").click()
    mim.get_by_role("button", name="Report", exact=True).click()
    expect(mim.get_by_role("status")).to_contain_text("Thank you")
    shot(mim, "p2-12-group-report")
    step("A student reports a group member")

    admin.goto(BASE + "/admin/study-groups")
    expect(admin.get_by_text("Sends rude messages")).to_be_visible()
    shot(admin, "p2-12-admin-community")
    admin.once("dialog", lambda d: d.accept("Please be kind."))
    admin.get_by_role("button", name="Warn").click()
    expect(admin.get_by_role("status")).to_contain_text("warned")
    step("The admin sees the report and warns the student")

    browser.close()

if errors:
    raise SystemExit("page errors:\n" + "\n".join(errors))
print("All checks passed.")
