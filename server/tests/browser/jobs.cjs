/*
 * Browser check of the job circulars: staff post one with two posts, a visitor finds it on a phone in Bangla and on a
 * computer in the dark, and a student who prepares for jobs opens it from the menu.
 *
 * Usage: node tests/browser/jobs.cjs
 * Env: BASE (DEV_LOGIN=true, a fresh seeded database; default http://127.0.0.1:8000), ADMIN_EMAIL (an address in
 *      ADMIN_EMAILS that has no two-factor sign-in yet), OUT (screenshot folder), SCALE.
 */
const { chromium } = require('playwright');
const { createHmac } = require('node:crypto');
const assert = require('node:assert');
const fs = require('node:fs');

const BASE = process.env.BASE || 'http://127.0.0.1:8000';
const OUT = process.env.OUT || 'shots';
const ADMIN = process.env.ADMIN_EMAIL || 'admin@prostuti.local';
const SCALE = Number(process.env.SCALE || 1);
fs.mkdirSync(OUT, { recursive: true });
const errors = [];
const stamp = Date.now();
const title = `ব্রাউজার চেক নিয়োগ ${stamp}`;

function totp(key) {
    const bits = [...key]
        .map((c) => 'ABCDEFGHIJKLMNOPQRSTUVWXYZ234567'.indexOf(c).toString(2).padStart(5, '0'))
        .join('');
    const secret = Buffer.from(bits.match(/.{8}/g).map((b) => parseInt(b, 2)));
    const at = Buffer.alloc(8);
    at.writeBigUInt64BE(BigInt(Math.floor(Date.now() / 30000)));
    const sum = createHmac('sha1', secret).update(at).digest();
    return String((sum.readUInt32BE(sum.at(-1) & 15) & 0x7fffffff) % 1e6).padStart(6, '0');
}

async function open(browser, options) {
    const context = await browser.newContext({ deviceScaleFactor: SCALE, ...options });
    const page = await context.newPage();
    page.setDefaultTimeout(10_000);
    page.on(
        'console',
        (m) => m.type() === 'error' && !m.text().includes('Failed to load resource') && errors.push(m.text()),
    );
    page.on('pageerror', (e) => errors.push(String(e)));
    return page;
}

async function shot(page, name) {
    await page.waitForLoadState('networkidle');
    const wide = await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth);
    assert(wide <= 0, `${name} is ${wide}px too wide`);
    await page.screenshot({ path: `${OUT}/${name}.png`, fullPage: true });
}

async function signIn(page, name, email) {
    await page.goto(`${BASE}/login`);
    await page.getByRole('button', { name: 'English', exact: true }).click();
    await page.locator('html[lang=en]').waitFor();
    await page.fill('input[name=name]', name);
    await page.fill('input[name=email]', email);
    await page.click('text=Sign in for testing');
    await page.waitForURL((url) => !url.pathname.startsWith('/login'));
    await page.waitForLoadState('networkidle');
}

(async () => {
    const browser = await chromium.launch();
    // A day in Bangladesh, n days from now.
    const day = (n) => new Date(Date.now() + (n * 24 + 6) * 3600_000).toISOString().slice(0, 10);

    const admin = await open(browser, { viewport: { width: 1280, height: 900 } });
    await signIn(admin, 'Nur Owner', ADMIN);
    if (admin.url().endsWith('/two-factor')) {
        await admin
            .getByLabel('Code from your app')
            .fill(totp((await admin.locator('code').first().innerText()).replace(/\s/g, '')));
        await admin
            .getByRole('button', { name: /turn on|confirm|verify/i })
            .first()
            .click();
        await admin.waitForLoadState('networkidle');
    }
    await admin.goto(`${BASE}/admin/circulars`);
    await admin.getByLabel('Kind').selectOption('job');
    await admin.getByLabel('Organisation').fill('Browser Check Board');
    await admin.getByLabel('Title (English)').fill(`Browser check job ${stamp}`);
    await admin.getByLabel('Title (Bangla)').fill(title);
    await admin.getByLabel('Deadline (Bangladesh time)').fill(`${day(3)}T17:00`);
    await admin.getByLabel('Official notice link').fill('https://example.com/notice.pdf');
    await admin.getByLabel('Apply link').fill('https://example.com/apply');
    await admin.getByLabel('Category · ধরন').selectOption({ label: 'Bank · ব্যাংক' });
    await admin.getByLabel('How to apply').fill('নিবন্ধন করো।\nফি জমা দাও।');
    for (const [i, { name, places }] of [
        { name: 'অফিসার', places: '40' },
        { name: 'সহকারী', places: '2' },
    ].entries()) {
        await admin.getByRole('button', { name: 'Add a post' }).click();
        await admin.getByLabel(`Post ${i + 1}: name`).fill(name);
        await admin.getByLabel(`Post ${i + 1}: how many`).fill(places);
    }
    await shot(admin, 'jobs-admin');
    await admin.getByRole('button', { name: 'Post circular' }).click();
    await admin.locator('li', { hasText: title }).waitFor();
    console.log('✓ staff post a job circular with two posts');

    for (const { label, options } of [
        { label: 'phone', options: { viewport: { width: 390, height: 844 }, hasTouch: true, isMobile: true } },
        { label: 'computer-dark', options: { viewport: { width: 1280, height: 900 }, colorScheme: 'dark' } },
    ]) {
        const page = await open(browser, options);
        await page.goto(`${BASE}/jobs`);
        await shot(page, `jobs-list-${label}`);
        await page.getByRole('navigation', { name: 'ধরন' }).getByRole('link', { name: 'ব্যাংক' }).click();
        await page.waitForURL(/category=bank/);
        await page.getByRole('searchbox').fill(String(stamp));
        await page.getByRole('button', { name: 'খোঁজো' }).click();
        await page.waitForURL(/category=bank.*q=|q=.*category=bank/);
        await page.getByText('৪২').first().waitFor();
        await page.getByRole('link', { name: title }).click();
        await page.getByRole('heading', { name: title, level: 1 }).waitFor();
        await page.getByText('৪০টি পদ').waitFor();
        assert.equal(
            await page.getByRole('link', { name: /অফিসিয়াল সাইটে আবেদন করো/ }).getAttribute('href'),
            'https://example.com/apply',
        );
        await shot(page, `jobs-circular-${label}`);
        console.log(`✓ a visitor finds and opens it: ${label}`);
    }

    const student = await open(browser, { viewport: { width: 1280, height: 900 } });
    await signIn(student, 'Job Student', `jobs-${stamp}@example.com`);
    await student.getByRole('tab', { name: /job/i }).click();
    await student.getByLabel('BCS').first().check();
    await student.getByRole('button', { name: 'Save and start' }).click();
    await student.waitForURL(/\/(placement|dashboard)$/);
    await student.goto(`${BASE}/dashboard`);
    await student.getByRole('button', { name: 'Exams', exact: true }).click();
    await student.getByRole('link', { name: 'Job circulars' }).first().click();
    await student.getByRole('link', { name: `Browser check job ${stamp}` }).click();
    await student.getByRole('heading', { name: 'How to apply' }).waitFor();
    await student.getByText('3 days left').first().waitFor();
    await shot(student, 'jobs-student');
    console.log('✓ a job student opens it from the menu');

    await browser.close();
    assert.deepEqual(errors, []);
})().catch((e) => {
    console.error(e);
    process.exit(1);
});
