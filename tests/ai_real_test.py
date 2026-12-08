"""Real end-to-end AI test for Prostuti.

Runs the actual app (web/) in a phone-sized headless Chromium, with a stand-in for the
Android bridge that makes the same real HTTPS calls to Google Gemini the APK makes.
Uses the GEMINI_API_KEY secret. Writes test-results/results.md + screenshots.
The key itself is never written to the results.
"""
import base64, functools, http.server, json, os, sys, threading, time, urllib.request, urllib.error

WEB = os.path.abspath(sys.argv[1] if len(sys.argv) > 1 else "web")
OUT = os.path.abspath("test-results")
os.makedirs(OUT, exist_ok=True)
KEY = os.environ.get("GEMINI_API_KEY", "").strip()
GROQ_KEY = os.environ.get("GROQ_API_KEY", "").strip()
SECRETS = [k for k in (KEY, GROQ_KEY) if k]
def scrub(t):
    for k in SECRETS: t = t.replace(k, "***")
    return t

from playwright.sync_api import sync_playwright

class Quiet(http.server.SimpleHTTPRequestHandler):
    def log_message(self, *a): pass
    def do_POST(self):  # /__proxy : performs the request like the Android bridge, in parallel threads
        n = int(self.headers.get("Content-Length", 0))
        req = json.loads(self.rfile.read(n))
        out = json.dumps(native_request(req["method"], req["url"], req["key"], req["body"])).encode()
        self.send_response(200); self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(out))); self.end_headers(); self.wfile.write(out)

srv = http.server.ThreadingHTTPServer(("127.0.0.1", 8765), functools.partial(Quiet, directory=WEB))
threading.Thread(target=srv.serve_forever, daemon=True).start()

calls = []      # every Gemini call: model, status, seconds
results = []    # every test step

def native_request(method, url, key, body):
    """Same behaviour as MainActivity.Bridge.request (80 s read timeout)."""
    t0 = time.time()
    groq = url.startswith("https://api.groq.com/")
    if groq:
        try: model = "groq:" + json.loads(body).get("model", "?") if method == "POST" else "groq:(list models)"
        except Exception: model = "groq:?"
    else:
        model = url.split("/models/")[-1].split(":")[0] if "/models/" in url else "(list models)"
    if not (groq or url.startswith("https://generativelanguage.googleapis.com/")):
        return {"status": 0, "b64": base64.b64encode(b"blocked url").decode()}
    try:
        req = urllib.request.Request(url, data=body.encode() if method == "POST" else None, method=method)
        req.add_header("Content-Type", "application/json; charset=utf-8")
        if key: req.add_header("Authorization" if groq else "x-goog-api-key", ("Bearer " + key) if groq else key)
        req.add_header("User-Agent", "Prostuti-test/1.0")
        with urllib.request.urlopen(req, timeout=80) as r:
            status, text = r.status, r.read().decode("utf-8", "replace")
    except urllib.error.HTTPError as e:
        status, text = e.code, e.read().decode("utf-8", "replace")
    except Exception as e:
        status, text = 0, str(e)
    dt = time.time() - t0
    info = ""
    if status == 200 and groq and method == "POST":
        try:
            j = json.loads(text); ch = j["choices"][0]; c = ch["message"].get("content") or ""
            try: json.loads(c); okj = "json ok"
            except Exception: okj = "not json"
            info = f"finish={ch.get('finish_reason')} tokens={j.get('usage', {}).get('completion_tokens')} {okj if body and 'response_format' in body else ''}"
        except Exception: info = "unreadable"
    if status != 200:
        try: info = json.loads(text)["error"]["message"][:160]
        except Exception: info = text[:160]
    calls.append({"model": model, "status": status, "sec": round(dt, 1), "info": scrub(info)})
    return {"status": status, "b64": base64.b64encode(text.encode()).decode()}

BRIDGE = """
window.__prints = [];
window.AndroidBridge = {
  openUrl: function (u) {},
  printHtml: function (t, h) { window.__prints.push(h); },
  copyText: function (t) {},
  request: function (id, method, url, key, body) {
    fetch("/__proxy", { method: "POST", body: JSON.stringify({ method: method, url: url, key: key, body: body }) })
      .then(function (r) { return r.json(); })
      .then(function (r) { window.__bridgeCb(id, r.status, r.b64); })
      .catch(function () { window.__bridgeCb(id, 0, btoa("proxy error")); });
  }
};
"""

def step(name, fn, page, limit):
    t0 = time.time(); ok = False; detail = ""
    n_before = len(calls)
    try:
        detail = fn(page, limit) or ""
        ok = True
    except Exception as e:
        detail = "FAILED: " + str(e).split("\n")[0][:300]
    dt = round(time.time() - t0, 1)
    try: page.screenshot(path=f"{OUT}/{len(results)+1:02d}_{name.replace(' ', '_')}.png")
    except Exception: pass
    used = [f"{c['model']}→{c['status']} ({c['sec']}s)" for c in calls[n_before:]]
    results.append({"name": name, "ok": ok, "sec": dt, "detail": scrub(detail), "calls": used})
    print(("PASS" if ok else "FAIL"), name, dt, "s |", detail[:200], "|", ", ".join(used), flush=True)

HIDE_TOAST = "() => { const t = document.querySelector('.toast'); if (t) t.style.display = 'none'; }"

def wait_until(page, js, limit):
    page.wait_for_function(js, timeout=limit * 1000, polling=500)

def onboard(page, limit):
    page.goto("http://127.0.0.1:8765/index.html"); page.wait_for_timeout(800)
    page.fill("#obName", "Test Student"); page.click("[data-a=obStep][data-d='1']")
    page.click("[data-a=obSet][data-val=HSC]"); page.click("[data-a=obStep][data-d='1']")
    page.click("[data-a=obSet][data-val=science]"); page.click("[data-a=obStep][data-d='1']")
    page.click("[data-a=obSet][data-val=bn]"); page.click("[data-a=obStep][data-d='1']")
    page.wait_for_selector(".admit")
    return "HSC Science, Bangla version"

def key_test(page, limit):
    page.click("[data-a=go][data-v=settings]")
    page.fill("#sGroq", GROQ_KEY); page.fill("#sKey", KEY); page.click("[data-a=testKey]")
    want = (1 if GROQ_KEY else 0) + (1 if KEY else 0)
    wait_until(page, f"() => (document.querySelector('#keyMsg').textContent.match(/[✓✗]/g) || []).length >= {want}", limit)
    msg = page.inner_text("#keyMsg").replace("\n", " | ")
    page.click("[data-a=back]")
    if "✓" not in msg: raise Exception(msg)
    return msg

def tutor(page, limit):
    page.click(".nav [data-v=tutor]")
    page.fill("#chatIn", "Explain Newton's 3rd law with examples"); page.click("[data-a=chatSend]")
    wait_until(page, "() => document.querySelectorAll('#chat .msg.a').length && !document.querySelector('#chat .msg.a .spin')", limit)
    txt = page.locator("#chat .msg.a").last.inner_text()
    if txt.startswith("⚠"): raise Exception(txt)
    return f"{len(txt)} chars: " + txt[:160].replace("\n", " ")

def gen_mcq(page, limit):
    page.click(".nav [data-v=subjects]")
    page.click("[data-a=go][data-id=hsc_phy]")
    page.click("[data-a=chapter][data-c='1']")
    page.evaluate(HIDE_TOAST)
    page.click("[data-a=chGen]")
    wait_until(page, "() => document.querySelector('.qtext') || (document.querySelector('.toast') && document.querySelector('.toast').style.display !== 'none')", limit)
    if not page.locator(".qtext").count(): raise Exception(page.inner_text(".toast"))
    n = page.locator(".qnav button").count()
    return f"{n} questions. Q1: " + page.inner_text(".qtext")[:150] + " | options: " + " / ".join(o.inner_text().replace("\n", " ") for o in page.locator(".opt").all())

AUDIT = []
def audit(page, limit):
    """Independent audit: Groq's strongest model with maximum thinking re-solves every stored AI question."""
    qs = page.evaluate("JSON.parse(localStorage.getItem('prostuti_v1')).ai")
    if not qs: raise Exception("no AI questions stored")
    items = [{"i": i, "q": q["q"], "options": q["o"]} for i, q in enumerate(qs)]
    body = json.dumps({"model": "openai/gpt-oss-120b", "reasoning_effort": "high", "temperature": 0, "response_format": {"type": "json_object"},
        "messages": [{"role": "system", "content": "You are a meticulous Bangladesh NCTB subject expert. Reply only with JSON."},
                     {"role": "user", "content": "Solve each MCQ. Return {\"items\":[{\"i\":0,\"correct\":0,\"note\":\"...\"}]} where correct is the 0-based index of the single correct option, or -1 if none/more than one is correct. note: one short reason.\n" + json.dumps(items, ensure_ascii=False)}]})
    for attempt in range(4):
        r = native_request("POST", "https://api.groq.com/openai/v1/chat/completions", GROQ_KEY, body)
        text = base64.b64decode(r["b64"]).decode()
        if r["status"] != 429: break
        time.sleep(20)
    if r["status"] != 200: raise Exception("audit call failed " + str(r["status"]) + " " + text[:200])
    out = json.loads(json.loads(text)["choices"][0]["message"]["content"])
    v = {int(x["i"]): x for x in out.get("items", [])}
    agree = 0
    for i, q in enumerate(qs):
        j = v.get(i, {}); ok = int(j.get("correct", -9)) == int(q["a"]); agree += ok
        AUDIT.append((ok, q["s"], q["c"], q["q"], q["o"], q["a"], j.get("correct"), str(j.get("note", ""))[:160], q.get("uv", False)))
    if agree < len(qs): raise Exception(f"auditor disagrees on {len(qs) - agree} of {len(qs)} questions")
    return f"auditor agrees on {agree}/{len(qs)} questions"

import unicodedata, re as _re
def _norm(t):
    t = unicodedata.normalize("NFKD", str(t)); t = "".join(c for c in t if not ("\u0300" <= c <= "\u036f"))
    t = _re.sub(r"[।.,;:!?'\"“”‘’()\[\]{}+\-*/=<>^_|×÷·→]", " ", t.lower()); return _re.sub(r"\s+", " ", t).strip()
def _sim(a, b):
    A, B = set(w for w in _norm(a).split() if len(w) > 1 or w.isdigit()), set(w for w in _norm(b).split() if len(w) > 1 or w.isdigit())
    x, y = _norm(a).replace(" ", ""), _norm(b).replace(" ", "")
    G, H = set(x[i:i+3] for i in range(len(x) - 2)), set(y[i:i+3] for i in range(len(y) - 2))
    j = lambda P, Q: (len(P & Q) / len(P | Q)) if P and Q else 0
    return max(j(A, B), j(G, H))
UNIQ = []
def second_set(page, limit):
    before = page.evaluate("JSON.parse(localStorage.getItem('prostuti_v1')).ai.filter(q=>q.s==='hsc_phy'&&q.c===1).map(q=>q.q)")
    page.click(".nav [data-v=subjects]"); page.click("[data-a=go][data-id=hsc_phy]"); page.click("[data-a=chapter][data-c='1']")
    page.evaluate(HIDE_TOAST); page.click("[data-a=chGen]")
    wait_until(page, "() => document.querySelector('.qtext') || (document.querySelector('.toast') && document.querySelector('.toast').style.display !== 'none' && !document.querySelector('.modal'))", limit)
    if not page.locator(".qtext").count(): raise Exception(page.inner_text(".toast"))
    after = page.evaluate("JSON.parse(localStorage.getItem('prostuti_v1')).ai.filter(q=>q.s==='hsc_phy'&&q.c===1).map(q=>q.q)")
    new = [q for q in after if q not in before]
    worst = []
    for a in new:
        for b in before:
            worst.append((_sim(a, b), a, b))
    worst.sort(reverse=True)
    UNIQ.extend([("OLD", q) for q in before] + [("NEW", q) for q in new] + [("PAIR %.2f" % w[0], w[1] + "  ~  " + w[2]) for w in worst[:6]])
    topics = page.evaluate("Object.keys(JSON.parse(localStorage.getItem('prostuti_v1')).topicUse).length")
    page.click("[data-a=back]")
    if page.locator("#askOk").count(): page.click("#askOk")
    page.wait_for_timeout(300)
    if page.locator("[data-a=tab][data-v=home]").count(): page.locator("[data-a=tab][data-v=home]").first.click()
    hi = worst[0][0] if worst else 0
    if hi >= 0.6: raise Exception(f"near-duplicate found (similarity {hi:.2f})")
    return f"{len(new)} new questions; most similar pair to the first set = {hi:.2f}; {topics} subtopics used so far"

def explain(page, limit):
    page.locator(".opt").first.click(); page.click("[data-a=qExplain]")
    wait_until(page, "() => !document.querySelector('.card .spin') && (document.querySelector('.card.small') || !document.querySelector('[data-a=qExplain]'))", limit)
    if not page.locator(".card.small").count(): raise Exception("no explanation shown")
    t = page.inner_text(".card.small")
    page.click("[data-a=back]")
    if page.locator("#askOk").count(): page.click("#askOk")
    page.wait_for_timeout(300)
    if page.locator("[data-a=tab][data-v=home]").count(): page.locator("[data-a=tab][data-v=home]").first.click()
    return t[:200].replace("\n", " ")

def cq(page, limit):
    page.click(".nav [data-v=subjects]")
    page.click("[data-a=go][data-id=hsc_che]")
    page.click("[data-a=chapter][data-c='6']")
    page.click("[data-a=chCQ]")
    wait_until(page, "() => document.querySelector('.cq') || document.querySelector('[data-a=cqAgain]')", limit)
    if not page.locator(".cq").count(): raise Exception(page.inner_text("main")[:200])
    return f"{page.locator('details.ans').count()} parts. Stem: " + page.locator(".cq").first.inner_text()[:150].replace("\n", " ")

def notes(page, limit):
    page.click(".nav [data-v=subjects]")
    page.click("[data-a=go][data-id=hsc_phy]")
    page.click("[data-a=chapter][data-c='4']")
    page.click("[data-a=chNotes][data-k=formula]")
    wait_until(page, "() => document.querySelectorAll('#chat .msg.a').length && !document.querySelector('#chat .msg.a .spin')", limit)
    txt = page.locator("#chat .msg.a").last.inner_text()
    if txt.startswith("⚠"): raise Exception(txt)
    page.locator("[data-a=msgPdf]").last.click()
    n = page.evaluate("window.__prints.length")
    if not n: raise Exception("PDF not produced")
    return f"{len(txt)} chars, PDF html {len(page.evaluate('window.__prints[window.__prints.length-1]'))} bytes: " + txt[:140].replace("\n", " ")

def mock60(page, limit):
    page.click(".nav [data-v=mock]")
    page.select_option("#mN", "60"); page.wait_for_timeout(150); page.select_option("#mT", "60"); page.wait_for_timeout(150)
    page.click("[data-a=mockSrc][data-v=ai]")
    page.evaluate(HIDE_TOAST)
    page.click("[data-a=mockStart]")
    wait_until(page, "() => document.querySelector('.qtext') || (document.querySelector('.toast') && document.querySelector('.toast').style.display !== 'none' && !document.querySelector('.modal'))", limit)
    if not page.locator(".qtext").count(): raise Exception(page.inner_text(".toast"))
    n = page.locator(".qnav button").count(); t = page.inner_text("#timer")
    page.click("[data-a=back]"); page.click("#askOk")
    if n < 45: raise Exception(f"only {n} of 60 questions")
    return f"{n} of 60 questions, timer {t}"

def mock(page, limit):
    page.click("[data-a=back]")
    page.click(".nav [data-v=mock]")
    page.click("[data-a=mockPreset][data-n='30']")
    page.click("[data-a=mockSrc][data-v=ai]")
    page.evaluate(HIDE_TOAST)
    page.click("[data-a=mockStart]")
    wait_until(page, "() => document.querySelector('.qtext') || (document.querySelector('.toast') && document.querySelector('.toast').style.display !== 'none' && !document.querySelector('.modal'))", limit)
    if not page.locator(".qtext").count(): raise Exception(page.inner_text(".toast"))
    return f"{page.locator('.qnav button').count()} questions, timer {page.inner_text('#timer')}"

with sync_playwright() as p:
    br = p.chromium.launch()
    ctx = br.new_context(viewport={"width": 390, "height": 844}, device_scale_factor=2)
    ctx.add_init_script(BRIDGE)
    page = ctx.new_page()
    errors = []
    page.on("pageerror", lambda e: errors.append(str(e)))
    step("onboarding", onboard, page, 30)
    if not (KEY or GROQ_KEY):
        results.append({"name": "API key secrets", "ok": False, "sec": 0, "detail": "Neither GROQ_API_KEY nor GEMINI_API_KEY is set", "calls": []})
    else:
        step("key test", key_test, page, 120)
        step("AI tutor chat", tutor, page, 120)
        step("generate 10 MCQs", gen_mcq, page, 240)
        step("independent audit of the 10 MCQs", audit, page, 120)
        step("explain answer", explain, page, 120)
        step("second set of 10, same chapter (uniqueness)", second_set, page, 240)
        step("creative question", cq, page, 180)
        step("AI mock 30 questions", mock, page, 240)
        page.click("[data-a=back]"); page.click("#askOk")
        step("chapter formulas + PDF", notes, page, 120)
        step("AI mock 60 questions / 60 min", mock60, page, 300)
    STATS = page.evaluate("window.__aiStats")
    model = page.evaluate("(function(){var s=(JSON.parse(localStorage.getItem('prostuti_v1')||'{}').settings||{});return 'Groq: '+(s.groqModel||'-')+' / Gemini: '+(s.model||'-');})()")
    br.close()

lines = ["# Prostuti real AI test", "", f"Keys used: Groq {'yes' if GROQ_KEY else 'no'}, Gemini {'yes' if KEY else 'no'}", "", f"Saved model after test: `{model}`", "",
         "| Step | Result | Time | Details |", "|---|---|---|---|"]
for r in results:
    lines.append(f"| {r['name']} | {'✅ PASS' if r['ok'] else '❌ FAIL'} | {r['sec']} s | {r['detail'].replace('|', '/')[:300]} |")
lines += ["", "## Every AI call", "", "| # | Model | Status | Seconds | Info |", "|---|---|---|---|---|"]
for i, c in enumerate(calls, 1):
    lines.append(f"| {i} | {c['model']} | {c['status']} | {c['sec']} | {c['info'].replace('|', '/')} |")
lines += ["", "## Every AI question with its answer key (for review)", ""]
for ok, sid, c, q, o, a, aud, note, uv in AUDIT:
    lines.append(f"- {'✅' if ok else '❌'} [{sid} ch{c}{' UNCHECKED' if uv else ''}] {q} — " + " / ".join(("**" + x + "**") if k == a else x for k, x in enumerate(o)) + f" (auditor: {aud}; {note})")
lines += ["", "## Uniqueness check: first set vs second set (same chapter)", ""] + [f"- {k}: {v}" for k, v in UNIQ]
lines += ["", "App stats: " + json.dumps(STATS, ensure_ascii=False)]
lines += ["", "Page errors: " + ("none" if not errors else "; ".join(errors)[:500])]
open(f"{OUT}/results.md", "w").write("\n".join(lines))
print("\n".join(lines))
srv.shutdown()
sys.exit(0 if all(r["ok"] for r in results) else 1)
