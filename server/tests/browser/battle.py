"""Browser run-through of a live battle between a student on the website and one in the Android app's web code.

A student opens a battle on a phone, another one of the same group is online in the app, is found by their
school's name and invited without being a friend, joins, and both play the same questions until the result shows on both screens.

Usage: python tests/browser/battle.py
Env: BASE (DEV_LOGIN=true, a seeded database; default http://127.0.0.1:8000), APP (where ../web is served, default
     http://127.0.0.1:5500), DATABASE_URL (needs psql on PATH or PSQL), ADMIN_EMAIL, OUT (screenshot folder),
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
APP = os.environ.get("APP", "http://127.0.0.1:5500")
DATABASE_URL = os.environ["DATABASE_URL"]
PSQL = os.environ.get("PSQL", "psql")
OUT = os.environ.get("OUT", "shots")
PHONE = {"viewport": {"width": 390, "height": 844}, "device_scale_factor": 2}
TOKEN = "pst_battle-check"
os.makedirs(OUT, exist_ok=True)
errors = []


def step(name):
    print("✓", name, flush=True)


def shot(page, name):
    page.wait_for_timeout(600)  # a seat's bubble fills in half a second
    page.screenshot(path=f"{OUT}/{name}.png", full_page=True)


def watch(page):
    page.on("console", lambda m: m.type == "error" and "Failed to load resource" not in m.text and errors.append(f"{page.url}: {m.text}"))
    page.on("pageerror", lambda e: errors.append(f"{page.url}: {e}"))


def sql(query):
    return subprocess.run([PSQL, DATABASE_URL, "-Atqc", query], capture_output=True, text=True, check=True).stdout.strip()


def student(browser, name, email, lang):
    page = browser.new_context(**PHONE).new_page()
    page.set_default_timeout(10000)
    watch(page)
    page.goto(BASE + "/login")
    if lang == "en":
        page.get_by_role("button", name="English", exact=True).click()
        expect(page.locator("html")).to_have_attribute("lang", "en")
    page.fill("input[name=name]", name)
    page.fill("input[name=email]", email)
    page.locator("form", has=page.locator("input[name=email]")).get_by_role("button").last.click()
    expect(page).not_to_have_url(re.compile(r"/login$"))
    who = sql(f"select id from users where email = '{email}'")
    sql(f"insert into students (user_id, level, track, created_at, updated_at) values ({who}, 'ssc', 'ssc-science', now(), now()) "
        "on conflict (user_id) do update set level = 'ssc', track = 'ssc-science'")
    return page


def totp(secret):
    key = base64.b32decode(secret.replace(" ", "").upper() + "=" * (-len(secret.replace(" ", "")) % 8))
    digest = hmac.new(key, struct.pack(">Q", int(time.time()) // 30), hashlib.sha1).digest()
    o = digest[-1] & 15
    return str((struct.unpack(">I", digest[o:o + 4])[0] & 0x7FFFFFFF) % 1_000_000).zfill(6)


def battles(app):
    app.goto(APP)
    app.locator('[data-a="drawer"]').click()
    app.get_by_role("button", name="লাইভ ব্যাটল").click()


with sync_playwright() as p:
    launch = {"executable_path": os.environ["CHROMIUM"]} if os.environ.get("CHROMIUM") else {}
    browser = p.chromium.launch(**launch)
    expect.set_options(timeout=8000)
    host = student(browser, "Rafi Hasan", "rafi.battle@example.com", "en")
    guest = student(browser, "মিতু রহমান", "mitu.battle@example.com", "bn")
    mitu = sql("select id from users where email = 'mitu.battle@example.com'")
    sql(f"delete from api_tokens where user_id = {mitu}; insert into api_tokens (user_id, name, token_hash, created_at, updated_at) "
        f"values ({mitu}, 'check', '{hashlib.sha256(TOKEN.encode()).hexdigest()}', now(), now())")

    app = browser.new_context(**PHONE).new_page()
    app.set_default_timeout(10000)
    watch(app)
    app.goto(APP)
    app.evaluate("""([token, server]) => localStorage.setItem('prostuti_v1', JSON.stringify({ aiChecked: true,
        settings: { lang: 'bn', server }, profile: { name: 'মিতু রহমান', exam: 'SSC', group: 'science', version: 'bn' },
        acct: { token, user: { name: 'মিতু রহমান' }, unread: 0, trackErr: '' } }))""", [TOKEN, BASE])
    battles(app)
    expect(app.get_by_text("নতুন ব্যাটল শুরু করো")).to_be_visible()
    shot(app, "battle-app-start")
    sql(f"""with school as (insert into schools (name_en, name_bn, type, district, created_at, updated_at)
        values ('Uttara Model College', 'উত্তরা মডেল কলেজ', 'college', 'Dhaka', now(), now()) returning id)
        update students set school_id = (select id from school) where user_id = {mitu}""")

    host.goto(BASE + "/friends")
    expect(host.get_by_text("Online").first).to_be_visible()
    shot(host, "friends-web")
    host.get_by_role("searchbox").fill("uttara model")
    expect(host).to_have_url(re.compile("q=uttara"))
    expect(host.get_by_text("Uttara Model College").first).to_be_visible()
    shot(host, "friends-web-search")
    host.get_by_role("button", name="Add friend").first.click()
    cancel = host.get_by_role("button", name="Cancel the request to")
    expect(cancel).to_have_count(2)
    shot(host, "friends-web-asked")
    cancel.first.click()
    expect(cancel).to_have_count(0)
    expect(host.get_by_role("button", name="Add friend").first).to_be_visible()
    step("A student is found by their school, asked to be friends, and the request is taken back")

    host.goto(BASE + "/battles")
    host.get_by_label("Subject").select_option(label="Physics")
    shot(host, "battle-web-start")
    host.get_by_role("button", name="Next: invite players").click()
    expect(host.get_by_text("Waiting for players")).to_be_visible()
    shot(host, "battle-web-lobby")
    host.get_by_role("searchbox").fill("মিতু")
    expect(host).to_have_url(re.compile("q="))
    host.get_by_role("button", name="Invite", exact=True).first.click()
    expect(host.get_by_text("Invited, no answer yet")).to_be_visible()
    step("The host invites them from the lobby, though they are not friends")

    battles(app)
    expect(app.get_by_text("তোমাকে ডাকা হয়েছে")).to_be_visible()
    shot(app, "battle-app-invited")
    app.locator('[data-a="btYes"]').first.click()
    expect(app.get_by_text("শুরু করা পর্যন্ত অপেক্ষা")).to_be_visible()
    shot(app, "battle-app-lobby")
    start = host.get_by_role("button", name="Start now with 2 players")
    expect(start).to_be_visible()
    shot(host, "battle-web-start-now")
    start.click()
    expect(app.get_by_text("তৈরি হও")).to_be_visible(timeout=8000)
    shot(host, "battle-web-countdown")
    shot(app, "battle-app-countdown")
    step("Both see the countdown")

    expect(host).to_have_url(re.compile(r"/tests/[0-9A-Za-z]{17}$"), timeout=20000)
    expect(app.locator("#timer")).to_be_visible(timeout=20000)
    mine = [q.strip() for q in sql("select string_agg(aa.question_id::text, ',' order by aa.position) from attempt_answers aa join attempts a on a.id = aa.attempt_id where a.mode = 'battle' group by a.id order by a.id desc limit 2").split("\n")]
    assert len(mine) == 2 and mine[0] == mine[1], mine
    shot(host, "battle-web-questions")
    step("The same questions open by themselves on both")

    app.locator(".opt").first.click()
    expect(app.locator(".opt.sel")).to_be_visible()
    app.locator('[data-a="exSubmit"]').last.click()
    app.locator(".modal #askOk").click()
    expect(app.get_by_text("অন্যদের জন্য অপেক্ষা")).to_be_visible(timeout=8000)
    shot(app, "battle-app-waiting")
    host.get_by_role("button", name=re.compile("Submit")).first.click()
    host.get_by_role("button", name="Submit anyway").click()
    expect(host.get_by_text("Your right answers")).to_be_visible(timeout=8000)
    expect(app.get_by_text("তোমার সঠিক উত্তর")).to_be_visible(timeout=8000)
    shot(host, "battle-web-result")
    shot(app, "battle-app-result")
    step("Both see the result")

    app.get_by_role("button", name="উত্তর দেখো").click()
    expect(app.locator(".opt.ok").first).to_be_visible()
    host.get_by_role("link", name="See answers").click()
    expect(host.get_by_role("link", name="Back to the battle")).to_be_visible()
    app.goto(APP)
    app.evaluate("window.__pushOpen('/friends')")
    app.locator("#frSearch").fill("rafi")
    expect(app.locator("#frPeople")).to_contain_text("Rafi Hasan")
    expect(app.locator("#frPeople .li")).to_have_count(1)
    shot(app, "friends-app")
    app.locator('#frPeople [data-a="frAsk"]').click()
    expect(app.locator('#frPeople [data-a="frCancel"]')).to_be_visible()
    app.goto(APP)
    app.evaluate("window.__pushOpen('/friends')")
    expect(app.get_by_text("তোমার পাঠানো অনুরোধ")).to_be_visible()
    shot(app, "friends-app-asked")
    app.locator('[data-a="frCancel"]').first.click()
    expect(app.locator('[data-a="frCancel"]')).to_have_count(0)
    step("The app sends a friend request and takes it back")
    guest.goto(BASE + "/battles")
    expect(guest.get_by_role("heading", name="লাইভ ব্যাটল")).to_be_visible()
    shot(guest, "battle-web-bangla")
    boss = student(browser, "Nur Owner", os.environ.get("ADMIN_EMAIL", "admin@prostuti.local"), "en")
    boss.goto(BASE + "/admin/study-groups")
    if boss.get_by_label("Code from your app").count():
        boss.get_by_label("Code from your app").fill(totp(boss.locator("code").first.inner_text()))
        boss.get_by_role("button", name="Turn on").click()
        expect(boss.get_by_role("link", name="Go to admin")).to_be_visible()
        boss.goto(BASE + "/admin/study-groups")
    elif not boss.url.endswith("/admin/study-groups"):
        raise SystemExit("this admin already has two-factor on; use a fresh database or another ADMIN_EMAIL")
    expect(boss.get_by_label("Questions in a battle")).to_have_value("10")
    boss.locator("form", has=boss.get_by_text("Save battle rules")).screenshot(path=f"{OUT}/battle-admin.png")
    for page in (host, guest, app):
        assert page.evaluate("document.documentElement.scrollWidth <= innerWidth"), f"{page.url} is wider than the screen"
    browser.close()

assert not errors, json.dumps(errors, ensure_ascii=False, indent=1)
print("all good")
