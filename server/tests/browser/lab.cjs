/* Browser run-through of the 3D science lab: an admin, a free science student and a student of another group.

   A visitor without an account practises too. The lab is closed at first. The admin tries it, opens it with a limit, a student uses the limit up, the admin gives
   more, pauses biology and corrects a result, and the student sees each change.

   Usage: node tests/browser/lab.cjs   (needs Playwright for Node)
   Env: BASE (DEV_LOGIN=true and a freshly seeded database; default http://127.0.0.1:8000), DATABASE_URL (needs psql on
        PATH or PSQL), ADMIN_EMAIL (one of the server's ADMIN_EMAILS), OUT (screenshot folder), CHROMIUM (a Chromium
        binary, optional). */
const { execFileSync } = require('node:child_process');
const { createHmac } = require('node:crypto');
const { mkdirSync } = require('node:fs');
const { chromium, expect: plain } = require('playwright/test');

const BASE = process.env.BASE || 'http://127.0.0.1:8000';
const OUT = process.env.OUT || 'shots';
const PHONE = { width: 390, height: 844 };
const DESK = { width: 1280, height: 900 };
const expect = plain.configure({ timeout: 30_000 });
const errors = [];
mkdirSync(OUT, { recursive: true });

const step = (name) => console.log('✓', name);
// Reads the instruments the slow way: after three wrong numbers the lab says what an instrument shows.
async function measure(page) {
    const known = {};
    const rows = page.locator('.plab-table tbody tr');
    const before = await rows.count();
    for (let i = 0; i < 12; i++) {
        for (const field of await page.locator('.plab-field').all()) {
            const label = await field.locator('span').first().textContent();
            await field.locator('input').fill(known[label] ?? '0');
        }
        await page.locator('#lab-write').click();
        if ((await rows.count()) > before) return;
        const said = page.locator('.plab-book .plab-warn');
        if (await said.locator('b').count())
            known[(await said.textContent()).match(/^Look again: ([^.]+)\./)[1]] = await said
                .locator('b')
                .textContent();
    }
    throw new Error('no reading was accepted: ' + (await page.locator('.plab-book').textContent()));
}
const study = (email, level, track) =>
    execFileSync(process.env.PSQL || 'psql', [
        process.env.DATABASE_URL,
        '-qc',
        `insert into students (user_id, level, track, created_at, updated_at)
        select id, '${level}', '${track}', now(), now() from users where email = '${email}'
        on conflict (user_id) do update set level = excluded.level, track = excluded.track`,
    ]);

async function shot(page, name, { theme = 'light', size = 'computer', whole = false } = {}) {
    await page.evaluate((t) => (document.documentElement.dataset.theme = t), theme);
    await page.setViewportSize(size === 'phone' ? PHONE : DESK);
    await page.waitForTimeout(700);
    await page.screenshot({ path: `${OUT}/${name}-${theme}-${size}.png`, fullPage: whole });
    const wide = await page.evaluate(() => document.documentElement.scrollWidth - innerWidth);
    if (wide > 0) errors.push(`${name} is ${wide}px wider than a ${size}`);
}

async function signIn(browser, name, email, lang = 'English') {
    const page = await (await browser.newContext({ viewport: DESK, deviceScaleFactor: 2 })).newPage();
    page.setDefaultTimeout(30_000);
    page.on('console', (m) => {
        if (m.type() === 'error' && !m.text().includes('Failed to load resource'))
            errors.push(`${page.url()}: ${m.text()}`);
    });
    page.on('pageerror', (e) => errors.push(`${page.url()}: ${e}`));
    await page.goto(`${BASE}/login`);
    await page.getByRole('button', { name: lang, exact: true }).click();
    await expect(page.locator('html')).toHaveAttribute('lang', lang === 'English' ? 'en' : 'bn');
    await page.fill('input[name=name]', name);
    await page.fill('input[name=email]', email);
    await page
        .locator('form', { has: page.locator('input[name=email]') })
        .getByRole('button')
        .last()
        .click();
    await expect(page).not.toHaveURL(/\/login$/);
    return page;
}

function totp(secret) {
    const letters = 'ABCDEFGHIJKLMNOPQRSTUVWXYZ234567';
    const bits = [...secret.replace(/[\s=]/g, '').toUpperCase()]
        .map((c) => letters.indexOf(c).toString(2).padStart(5, '0'))
        .join('');
    const key = Buffer.from(bits.match(/.{8}/g).map((b) => parseInt(b, 2)));
    const time = Buffer.alloc(8);
    time.writeBigUInt64BE(BigInt(Math.floor(Date.now() / 30000)));
    const digest = createHmac('sha1', key).update(time).digest();
    const code = digest.readUInt32BE(digest[digest.length - 1] & 15) & 0x7fffffff;
    return String(code % 1000000).padStart(6, '0');
}

/** Opens a staff page, setting up two-factor on the way when it asks. */
async function openStaff(page, path) {
    await page.goto(BASE + path);
    if (await page.getByLabel('Code from your app').count()) {
        await page.getByLabel('Code from your app').fill(totp(await page.locator('code').first().innerText()));
        await page.getByRole('button', { name: 'Turn on' }).click();
        await page.waitForLoadState('networkidle');
        await page.goto(BASE + path);
    }
}

/** Mixes one of the suggested pairs and waits for its result. */
async function mix(page, pair) {
    await page.locator(`[data-try="${pair}"]`).click();
    await expect(page.locator('#lab-replay')).toBeVisible({ timeout: 180_000 });
}

async function save(admin) {
    await admin.getByRole('button', { name: 'Save settings' }).click();
    await expect(admin.getByText('Everything is saved.')).toBeVisible();
}

async function run(browser) {
    const student = await signIn(browser, 'Lab Student', 'lab.student@example.com');
    study('lab.student@example.com', 'ssc', 'ssc-science');
    await student.goto(`${BASE}/lab`);
    await expect(student.getByText('The science lab is not open for your group right now.')).toBeVisible();
    step('The lab is closed at first');

    const admin = await signIn(browser, 'Admin', process.env.ADMIN_EMAIL || 'admin@example.com');
    await openStaff(admin, '/admin/lab/preview?stage=hsc');
    await expect(admin.locator('.plab-tabs [role=tab]')).toHaveCount(4);
    await mix(admin, 'hcl+na2co3');
    await shot(admin, 'preview-mixing');
    step('The admin tries the lab while it is closed');

    await admin.goto(`${BASE}/admin/lab`);
    await admin.getByLabel('The lab is').selectOption('everyone');
    const chemistry = admin.getByRole('group', { name: 'Chemistry' });
    await chemistry.getByLabel('Free a day').fill('1');
    await admin.getByLabel('Practices a day without an account').fill('1');
    await admin.getByLabel('Free practices a day, all subjects').fill('15');
    await save(admin);
    await shot(admin, 'admin', { whole: true });
    await shot(admin, 'admin', { whole: true, size: 'phone' });
    await admin.setViewportSize(DESK);
    step('The admin opens the lab with one free chemistry practice a day');

    const visitor = await (await browser.newContext({ viewport: DESK, deviceScaleFactor: 2 })).newPage();
    visitor.setDefaultTimeout(30_000);
    visitor.on('pageerror', (e) => errors.push(`${visitor.url()}: ${e}`));
    await visitor.goto(BASE);
    await visitor.getByRole('button', { name: 'English', exact: true }).click();
    await expect(visitor.getByRole('heading', { name: 'Do the experiment yourself.' })).toBeVisible();
    await visitor.getByRole('heading', { name: 'Do the experiment yourself.' }).scrollIntoViewIfNeeded();
    await visitor.waitForLoadState('networkidle');
    await shot(visitor, 'home', { whole: true });
    await shot(visitor, 'home', { whole: true, size: 'phone' });
    await visitor.setViewportSize(DESK);
    // The menu folds away while the page is scrolled down.
    await visitor.evaluate(() => scrollTo(0, 0));
    await visitor.locator('header').getByRole('link', { name: '3D lab' }).click();
    await expect(visitor.locator('.plab-tabs [role=tab]')).toHaveCount(4);
    await mix(visitor, 'hcl+na2co3');
    await expect(visitor.locator('.plab-warn').getByText('You have used today’s practices.')).toBeVisible();
    await shot(visitor, 'visitor-limit', { size: 'phone' });
    await visitor.setViewportSize(DESK);
    await shot(visitor, 'visitor', { whole: true });
    await visitor.getByRole('link', { name: 'Admission', exact: true }).click();
    await expect(visitor.getByText('You have used today’s practices.')).toBeVisible();
    await expect(visitor.getByText('Practices a day: 1 without an account, 15 with a free account.')).toBeVisible();
    await visitor.getByRole('button', { name: 'Free account: 15 practices a day' }).click();
    await expect(visitor).toHaveURL(/\/register$/);
    step('A visitor finds the lab on the front page, practises once and is asked to sign up');

    await student.goto(`${BASE}/lab`);
    await expect(student.locator('.plab-tabs [role=tab]')).toHaveCount(4);
    await shot(student, 'student-start', { size: 'phone' });
    await mix(student, 'hcl+na2co3');
    await expect(student.locator('.plab-warn').getByText('You have used today’s practices.')).toBeVisible();
    await shot(student, 'student-limit', { size: 'phone' });
    await student.reload();
    await expect(student.locator('.plab-warn').getByText('You have used today’s practices.')).toBeVisible();
    step('The student uses it up, and it stays used up');

    await chemistry.getByLabel('Free a day').fill('5');
    await admin.getByRole('group', { name: 'Biology' }).getByLabel('On', { exact: true }).uncheck();
    await save(admin);
    await student.reload();
    await expect(student.locator('.plab-tabs [role=tab]')).toHaveCount(3);
    await expect(student.getByRole('tab', { name: 'Biology' })).toHaveCount(0);
    await expect(student.getByText('You have used today’s practices.')).toHaveCount(0);
    step('More practices and no biology reach the student');

    await student.getByRole('tab', { name: 'Physics' }).click();
    await student.getByRole('button', { name: "Ohm's law" }).click();
    await student.locator('#lab-write').click();
    await expect(student.getByText('Close the switch first.')).toBeVisible();
    await student.locator('#lab-switch').click();
    for (const at of ['2', '14', '34']) {
        await student.locator('#lab-rheo').fill(at);
        if (at === '14') await student.locator('[data-look=volt]').click();
        await measure(student);
    }
    await expect(student.locator('.plab-graph circle')).toHaveCount(3);
    await expect(student.getByText('Accepted value')).toBeVisible();
    await student.getByText('Viva questions').click();
    await student.getByText('Why is the ammeter in series?').click();
    await expect(student.getByText('All the current must pass through it')).toBeVisible();
    await student.locator('.plab-graph').scrollIntoViewIfNeeded();
    await shot(student, 'ohm');
    await shot(student, 'ohm', { size: 'phone', theme: 'dark', whole: true });
    await student.setViewportSize(DESK);
    await student.evaluate(() => (document.documentElement.dataset.theme = 'light'));
    step('The student reads the meters, writes three readings and gets the graph and the resistance');

    await admin.getByLabel('Find a result').first().fill('Washing soda');
    await admin.getByRole('button', { name: /^Dilute hydrochloric acid \+ Washing soda/ }).click();
    const equation = admin.getByLabel(/^Equation/);
    const right = await equation.inputValue();
    await equation.fill('HCl + Na2CO3 -> NaCl + H2O + CO2');
    await admin.getByRole('button', { name: 'Save', exact: true }).click();
    await expect(admin.getByText(/not balanced/)).toBeVisible();
    await equation.fill(right);
    await admin.getByLabel('What students see, English').fill('It fizzes and foams.');
    await admin.getByLabel('A teacher checked this').check();
    await admin.getByRole('button', { name: 'Save', exact: true }).click();
    await expect(admin.getByText('1 of 91 checked by a teacher')).toBeVisible();
    await student.reload();
    await mix(student, 'hcl+na2co3');
    await expect(student.getByText('It fizzes and foams.')).toBeVisible();
    step('A corrected result reaches the student, and an unbalanced equation does not');

    const other = await signIn(browser, 'Commerce Student', 'lab.commerce@example.com');
    study('lab.commerce@example.com', 'ssc', 'ssc-business');
    await other.goto(`${BASE}/dashboard`);
    await expect(other.locator('a[href="/lab"]')).toHaveCount(0);
    await other.goto(`${BASE}/lab`);
    await expect(other.getByText('The science lab is not open for your group right now.')).toBeVisible();
    step('A student of another group has no lab');

    const bangla = await signIn(browser, 'মিতু', 'lab.mitu@example.com', 'বাংলা');
    study('lab.mitu@example.com', 'admission', 'med');
    await bangla.goto(`${BASE}/lab`);
    await bangla.locator('[data-try="cuso4+nh3"], [data-try]').first().click();
    await expect(bangla.locator('[data-o]').first()).toBeVisible();
    await shot(bangla, 'admission-bangla', { size: 'phone', theme: 'dark' });
    await bangla.locator('[data-o]').first().click();
    await expect(bangla.locator('#lab-next')).toBeVisible({ timeout: 180_000 });
    await shot(bangla, 'admission-bangla-result', { theme: 'dark' });
    step('An admission student guesses first, in Bangla');
}

void (async () => {
    // Without a graphics card, Chromium draws WebGL on the processor.
    const browser = await chromium.launch({
        executablePath: process.env.CHROMIUM,
        args: ['--use-gl=swiftshader', '--enable-unsafe-swiftshader'],
    });
    try {
        await run(browser);
    } finally {
        await browser.close();
    }
    if (errors.length) {
        console.error(errors.join('\n'));
        process.exit(1);
    }
})();
