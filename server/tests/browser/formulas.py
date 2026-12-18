"""Browser check of maths and chemistry notation in the Android app's screens (web/), with the network turned off.

Usage: pip install playwright && playwright install chromium && python tests/browser/formulas.py
Env: CHROMIUM, a Chrome binary to use instead of Playwright's own.
"""
import os
import pathlib
import sys

from playwright.sync_api import sync_playwright

APP = pathlib.Path(__file__).resolve().parents[3] / "web" / "index.html"
failures = []


def check(name, ok):
    print(("✓ " if ok else "✗ ") + name, flush=True)
    if not ok:
        failures.append(name)


with sync_playwright() as p:
    browser = p.chromium.launch(executable_path=os.environ.get("CHROMIUM") or None)
    page = browser.new_page(viewport={"width": 390, "height": 800})
    # Offline: only the app's own files load, as in the Android WebView without internet.
    page.route("**/*", lambda route: route.continue_() if route.request.url.startswith("file:") else route.abort())
    page.goto(APP.as_uri())
    page.wait_for_function("typeof window.mathHtml === 'function' && !!window.katex")

    inline = page.evaluate("mathHtml('Area is $\\\\pi r^2$ square units')")
    check("inline LaTeX renders with KaTeX", 'class="katex"' in inline and "Area is" in inline)
    display = page.evaluate("mathHtml('$$\\\\frac{a}{b}$$')")
    check("display LaTeX renders as a block", "katex-display" in display)
    chem = page.evaluate("mathHtml('Water is $\\\\ce{H2O}$')")
    check("chemistry renders with mhchem", 'class="katex"' in chem)
    broken = page.evaluate("mathHtml('Broken $\\\\frac{a$ stays')")
    check("invalid LaTeX shows the raw text", "katex" not in broken and "\\frac{a" in broken)
    plain = page.evaluate("mathHtml('<b>No maths</b> & costs 5 taka')")
    check("plain text is escaped", plain == "&lt;b&gt;No maths&lt;/b&gt; &amp; costs 5 taka")

    page.set_content('<div id="m"></div>')
    page.add_style_tag(path=str(APP.parent / "vendor" / "katex" / "katex.min.css"))
    page.add_script_tag(path=str(APP.parent / "vendor" / "katex" / "katex.min.js"))
    page.add_script_tag(path=str(APP.parent / "math.js"))
    page.evaluate("document.getElementById('m').innerHTML = mathHtml('$x^2 + y^2 = z^2$')")
    check("rendered maths has a visible size", page.locator("#m .katex").bounding_box()["width"] > 20)
    browser.close()

if failures:
    print(f"{len(failures)} checks failed", file=sys.stderr)
    sys.exit(1)
