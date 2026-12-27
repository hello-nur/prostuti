/* Browser run-through of the paid plans: a student, a parent, a teacher and an admin.

   Payment is closed at first. The admin opens it and connects a phone, a student and a parent pay, the phone reports the
   money, and the student gets the exam plan. A teacher buys Teacher Pro and prints a paper as sets.

   Usage: node tests/browser/plans.cjs   (needs Playwright for Node)
   Env: BASE (DEV_LOGIN=true and a freshly seeded database; default http://127.0.0.1:8000), DATABASE_URL (needs psql on
        PATH or PSQL), ADMIN_EMAIL (one of the server's ADMIN_EMAILS), OUT (screenshot folder), CHROMIUM (a Chromium
        binary, optional). */
const { execFileSync } = require('node:child_process');
const { createHmac } = require('node:crypto');
const { mkdirSync } = require('node:fs');
const { chromium, expect: plain } = require('playwright/test');

const BASE = process.env.BASE || 'http://127.0.0.1:8000';
const OUT = process.env.OUT || 'shots';
const PHONE = { viewport: { width: 390, height: 844 }, deviceScaleFactor: 2 };
const DESK = { viewport: { width: 1280, height: 900 }, deviceScaleFactor: 2 };
const expect = plain.configure({ timeout: 8000 });
const errors = [];
mkdirSync(OUT, { recursive: true });

const step = (name) => console.log('✓', name);
const sql = (query) =>
    execFileSync(process.env.PSQL || 'psql', [process.env.DATABASE_URL, '-Atqc', query], { encoding: 'utf8' }).trim();
const idOf = (email) => Number(sql(`select id from users where email = '${email}'`));

/** A screenshot of the whole page, on a phone and a computer, checked for anything wider than the screen. */
async function shot(page, name, { theme = 'light' } = {}) {
    await page.evaluate((t) => (document.documentElement.dataset.theme = t), theme);
    for (const [size, screen] of Object.entries({ phone: PHONE, computer: DESK })) {
        await page.setViewportSize(screen.viewport);
        await page.evaluate(() => scrollTo(0, 0));
        await page.waitForTimeout(250);
        await page.screenshot({ path: `${OUT}/${name}-${theme}-${size}.png`, fullPage: true });
        const wide = await page.evaluate(() => document.documentElement.scrollWidth - innerWidth);
        if (wide > 0) errors.push(`${name} is ${wide}px wider than a ${size}`);
    }
}

async function signIn(browser, name, email, lang = 'English') {
    const page = await (await browser.newContext(DESK)).newPage();
    page.setDefaultTimeout(8000);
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

const study = (email, level = 'ssc', track = 'ssc-science') =>
    sql(`insert into students (user_id, level, track, created_at, updated_at)
        select id, '${level}', '${track}', now(), now() from users where email = '${email}'
        on conflict (user_id) do update set level = excluded.level, track = excluded.track`);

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

async function pay(page, trx, sender = '01812345678') {
    await page.getByLabel(/Mobile number it was sent from/).fill(sender);
    await page.getByLabel(/Transaction ID/).fill(trx);
    await page.getByRole('checkbox').check();
    await page.getByRole('button', { name: /^Send for/ }).click();
}

/** What the app on the staff phone sends when bKash says that money arrived. */
async function money(url, secret, trx, amount) {
    const text = `You have received Tk ${amount}.00 from 01812345678. Fee Tk 0.00. Balance Tk 5,310.00. TrxID ${trx} at 27/12/2026 11:00`;
    const body = JSON.stringify({ from: 'bKash', text });
    const answer = await fetch(url, {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json',
            'X-Signature': createHmac('sha256', secret).update(body).digest('hex'),
        },
        body,
    });
    if (answer.status !== 204) throw new Error(`the site answered ${answer.status} to the phone`);
}

async function approve(boss, trx) {
    await boss.goto(`${BASE}/admin/payments?status=waiting`);
    const card = boss.locator('li', { hasText: trx });
    await card.getByRole('button', { name: 'Approve' }).click();
    await boss.getByRole('dialog').getByRole('button', { name: 'Approve' }).click();
    await expect(card).toHaveCount(0);
}

async function run(browser) {
    const student = await signIn(browser, 'Nadia Rahman', 'nadia.plan@example.com');
    study('nadia.plan@example.com');
    await student.goto(`${BASE}/plus`);
    await expect(student.getByText('Payment opens soon')).toBeVisible();
    await shot(student, 'plus-closed');
    step('Plus takes no money before the admin opens payment');

    const boss = await signIn(browser, 'Prostuti Owner', process.env.ADMIN_EMAIL || 'admin@prostuti.local');
    await openStaff(boss, '/admin/plans');
    await expect(boss.getByText('Nobody can pay yet.')).toBeVisible();
    const bkash = boss.getByRole('group', { name: 'bKash' });
    await bkash.getByRole('checkbox').check();
    await boss.getByRole('button', { name: 'Save plans' }).click();
    await expect(bkash.getByText('Write where people send the money')).toBeVisible();
    await bkash.getByLabel('Number people send money to').fill('01700-000000');
    await boss.getByRole('group', { name: 'Nagad' }).getByRole('checkbox').check();
    await boss.getByRole('group', { name: 'Nagad' }).getByLabel('Number people send money to').fill('01900000000');
    await boss.getByRole('button', { name: 'Save plans' }).click();
    await expect(boss.getByText('Everything is saved.')).toBeVisible();
    await expect(boss.getByText('Nobody can pay yet.')).toHaveCount(0);
    await shot(boss, 'admin-plans');
    await shot(boss, 'admin-plans', { theme: 'dark' });
    step('The admin opens payment');

    await student.reload();
    await student.getByRole('button', { name: '3 months' }).click();
    await expect(student.getByText('Tk 249', { exact: true })).toBeVisible();
    await student.getByRole('button', { name: 'Get Prostuti Plus' }).click();
    await shot(student, 'plus-pay');
    await shot(student, 'plus-pay', { theme: 'dark' });
    await pay(student, 'x');
    await expect(student.getByText(/write the transaction ID/i)).toBeVisible();
    await pay(student, 'BKTEST0001');
    await expect(student.getByText('We are checking the payment')).toBeVisible();
    await expect(student.getByText(/^The plan is on until .* while we check$/)).toBeVisible();
    await shot(student, 'plus-waiting');
    step('A student pays for Plus, and has it while the payment is looked for');

    await signIn(browser, 'Mrs Rahman', 'mother.plan@example.com').then(async (parent) => {
        const child = await signIn(browser, 'Tanvir Ahmed', 'tanvir.plan@example.com');
        study('tanvir.plan@example.com');
        await child.context().close();
        sql(`insert into guardian_links (guardian_id, student_id, token, created_at, updated_at)
            values (${idOf('mother.plan@example.com')}, ${idOf('tanvir.plan@example.com')}, 'plan-check', now(), now());
            update users set is_parent = true where email = 'mother.plan@example.com'`);
        await parent.goto(`${BASE}/parent`);
        await shot(parent, 'parent');
        await parent.getByRole('link', { name: /Prostuti Plus/ }).click();
        await parent.getByRole('button', { name: 'Get Prostuti Plus' }).click();
        await pay(parent, 'BKTEST0002');
        await expect(parent.getByText('We are checking the payment')).toBeVisible();
        await shot(parent, 'parent-plus');
    });
    step('A parent pays for a child');

    await boss.goto(`${BASE}/admin/payments/received`);
    await boss.getByLabel('Name of the phone').fill('Old phone at home');
    await boss.getByRole('button', { name: 'Connect a phone' }).click();
    await expect(boss.getByText('Set up Old phone at home now')).toBeVisible();
    const [url, secret] = await boss.locator('code').allInnerTexts();
    await money(url, secret, 'BKTEST0001', 249);
    await expect(student.getByText('Being checked')).toHaveCount(0, { timeout: 15000 });
    await expect(student.getByText('Approved', { exact: true })).toBeVisible();
    step('The phone reports the money, and the open page of the student shows Plus by itself');

    await boss.getByText('Paste messages or a statement').click();
    await boss.getByLabel(/^Whole messages/).fill('BKTEST0002 9 01812345678\nOTHER12345 500 01911111111');
    await boss.getByRole('button', { name: 'Add and check' }).click();
    await expect(boss.getByText('OTHER12345')).toBeVisible();
    await shot(boss, 'admin-received');
    await shot(boss, 'admin-received', { theme: 'dark' });
    await boss.goto(`${BASE}/admin/payments`);
    await expect(boss.getByText('Tk 9 came, but the price is Tk 99.')).toBeVisible();
    await boss.getByLabel('Method').selectOption('nagad');
    await expect(boss.getByText('No payments here')).toBeVisible();
    await boss.getByLabel('Method').selectOption('bkash');
    await expect(boss.getByText('2 payments, Tk 249 approved')).toBeVisible();
    await shot(boss, 'admin-payments');
    await shot(boss, 'admin-payments', { theme: 'dark' });
    await approve(boss, 'BKTEST0002');
    step('A payment with too little money waits, and the admin decides');

    await student.goto(`${BASE}/exam-plan`);
    await student.getByRole('button', { name: 'Change the date' }).click();
    const exam = new Date(Date.now() + 60 * 86400000).toISOString().slice(0, 10);
    await student.getByLabel('Date of my exam').fill(exam);
    await student.getByRole('button', { name: 'Make my plan' }).click();
    await expect(student.getByText('60 days left')).toBeVisible();
    sql(`insert into mastery (user_id, chapter_id, topic_id, answered, correct, accuracy, score, days, level, last_on, created_at, updated_at)
        select ${idOf('nadia.plan@example.com')}, x.chapter_id, case when x.n = 1 then null else x.topic_id end, 12, 5, 42, 42, 1, 2, current_date, now(), now()
        from (select tp.chapter_id, tp.id as topic_id, g.n from topics tp join questions q on q.topic_id = tp.id and q.status = 'published' and q.type = 'mcq'
            join subject_track st on st.subject_id = q.subject_id join tracks t on t.id = st.track_id and t.slug = 'ssc-science'
            cross join generate_series(1, 2) as g(n) limit 2) x on conflict do nothing`);
    await student.reload();
    await shot(student, 'exam-plan');
    await shot(student, 'exam-plan', { theme: 'dark' });
    await student.getByRole('article').getByRole('button', { name: 'Practise' }).first().click();
    await expect(student).toHaveURL(/\/tests\/[0-9A-Za-z]{17}/);
    await student.goto(`${BASE}/plus`);
    await expect(student.getByText(/On until/)).toBeVisible();
    await shot(student, 'plus-on');
    step('The student follows the exam plan');

    const teacher = await signIn(browser, 'Kamal Hossain', 'kamal.plan@example.com');
    sql(`insert into user_roles (user_id, role_id, scope, created_at, updated_at)
        select ${idOf('kamal.plan@example.com')}, id, '{}', now(), now() from roles where slug = 'teacher';
        update users set role = 'teacher' where email = 'kamal.plan@example.com'`);
    await openStaff(teacher, '/teacher');
    await shot(teacher, 'teacher-home');
    sql(`insert into teacher_papers (teacher_id, subject_id, school, title, chapter_ids, question_ids, version, minutes, created_at, updated_at)
        select ${idOf('kamal.plan@example.com')}, subject_id, 'Motijheel Model School', 'Class test', '[]', jsonb_agg(id), 'en', 20, now(), now()
        from (select id, subject_id from questions where status = 'published' and type = 'mcq' and subject_id = (
            select subject_id from questions where status = 'published' and type = 'mcq' group by subject_id order by count(*) desc limit 1) limit 12) q group by subject_id`);
    await teacher.goto(`${BASE}/teacher/papers`);
    await teacher
        .getByRole('link', { name: /Class test/ })
        .first()
        .click();
    await expect(teacher.getByText('Made with Prostuti')).toBeVisible();
    const paper = teacher.url();
    await expect(teacher.getByText('Made with Prostuti')).toBeVisible();
    await teacher.getByRole('link', { name: /come with Teacher Pro/ }).click();
    await shot(teacher, 'teacher-plan');
    await shot(teacher, 'teacher-plan', { theme: 'dark' });
    await teacher.getByRole('button', { name: 'Get Teacher Pro' }).click();
    await pay(teacher, 'BKTEST0003');
    await expect(teacher.getByText('We are checking the payment')).toBeVisible();
    await approve(boss, 'BKTEST0003');
    await teacher.goto(paper);
    await expect(teacher.getByText('Made with Prostuti')).toHaveCount(0);
    const order = () => teacher.locator('.paper-page ol > li').first().innerText();
    const one = await order();
    await teacher.getByRole('button', { name: 'Set B' }).click();
    await expect(teacher.getByText('Set: B')).toBeVisible();
    if ((await order()) === one) errors.push('set B starts with the same question');
    await shot(teacher, 'teacher-sets');
    await teacher.emulateMedia({ media: 'print' });
    await teacher.pdf({ path: `${OUT}/set-b.pdf`, preferCSSPageSize: true });
    step('A teacher prints a paper as sets');

    const young = await signIn(browser, 'Little One', 'little.plan@example.com');
    study('little.plan@example.com', 'primary', 'class-5');
    await young.goto(`${BASE}/plus`);
    await expect(young).toHaveURL(/\/dashboard/);
    await young.getByRole('button', { name: 'Your account' }).click();
    await expect(young.getByRole('link', { name: 'Prostuti Plus' })).toHaveCount(0);
    step('A Class 5 student sees nothing to buy');

    const bangla = await signIn(browser, 'মিতু রহমান', 'mitu.plan@example.com', 'বাংলা');
    study('mitu.plan@example.com');
    await bangla.goto(`${BASE}/plus`);
    await bangla.locator('button[aria-expanded]', { hasText: 'প্রস্তুতি প্লাস' }).click();
    await shot(bangla, 'plus-bangla');
    step('The page in Bangla');
}

void (async () => {
    const browser = await chromium.launch(process.env.CHROMIUM ? { executablePath: process.env.CHROMIUM } : {});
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
