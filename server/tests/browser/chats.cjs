/* Browser run-through of private chats: a student on the website, their friend in the Android app's web code, a teacher in
   the teacher panel and an admin.

   Friends send ready-made messages, then type once staff allow it. A phone number is refused, a report stops the chat and
   reaches staff, and a teacher writes with a student of their class and with the admin.

   Usage: node tests/browser/chats.cjs   (needs Playwright for Node)
   Env: BASE (DEV_LOGIN=true and a freshly seeded database; default http://127.0.0.1:8000), APP (where ../web is served,
        default http://127.0.0.1:5500), DATABASE_URL (needs psql on PATH or PSQL), ADMIN_EMAIL (one of the server's
        ADMIN_EMAILS), OUT (screenshot folder), CHROMIUM (a Chromium binary, optional). */
const { execFileSync } = require('node:child_process');
const { createHash, createHmac } = require('node:crypto');
const { mkdirSync } = require('node:fs');
const { chromium, expect: plain } = require('playwright/test');

const BASE = process.env.BASE || 'http://127.0.0.1:8000';
const APP = process.env.APP || 'http://127.0.0.1:5500';
const OUT = process.env.OUT || 'shots';
const PHONE = { viewport: { width: 390, height: 844 }, deviceScaleFactor: 2 };
const DESK = { viewport: { width: 1280, height: 900 }, deviceScaleFactor: 2 };
const TOKEN = 'pst_chat-check';
const expect = plain.configure({ timeout: 8000 });
const errors = [];
mkdirSync(OUT, { recursive: true });

const step = (name) => console.log('✓', name);
const sql = (query) =>
    execFileSync(process.env.PSQL || 'psql', [process.env.DATABASE_URL, '-Atqc', query], { encoding: 'utf8' }).trim();

async function shot(page, name) {
    await page.evaluate(() => scrollTo(0, 0));
    await page.waitForTimeout(300);
    await page.screenshot({ path: `${OUT}/${name}.png`, fullPage: true });
    const fits = await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth);
    if (!fits) errors.push(`${name} is wider than the screen`);
}

async function open(browser, screen) {
    const page = await (await browser.newContext(screen)).newPage();
    page.setDefaultTimeout(8000);
    page.on('console', (m) => {
        if (m.type() === 'error' && !m.text().includes('Failed to load resource'))
            errors.push(`${page.url()}: ${m.text()}`);
    });
    page.on('pageerror', (e) => errors.push(`${page.url()}: ${e}`));
    return page;
}

async function signIn(browser, name, email, screen) {
    const page = await open(browser, screen);
    await page.goto(`${BASE}/login`);
    await page.getByRole('button', { name: 'English', exact: true }).click();
    await expect(page.locator('html')).toHaveAttribute('lang', 'en');
    await page.fill('input[name=name]', name);
    await page.fill('input[name=email]', email);
    await page
        .locator('form', { has: page.locator('input[name=email]') })
        .getByRole('button')
        .last()
        .click();
    await expect(page).not.toHaveURL(/\/login$/);
    sql(`insert into students (user_id, level, track, created_at, updated_at)
        select id, 'ssc', 'ssc-science', now(), now() from users where email = '${email}'
        on conflict (user_id) do update set level = 'ssc', track = 'ssc-science'`);
    return page;
}

function totp(secret) {
    const letters = 'ABCDEFGHIJKLMNOPQRSTUVWXYZ234567';
    const bits = [...secret.replace(/[\s=]/g, '').toUpperCase()]
        .map((c) => letters.indexOf(c).toString(2).padStart(5, '0'))
        .join('');
    const key = Buffer.from(bits.match(/.{8}/g).map((b) => parseInt(b, 2)));
    const step = Buffer.alloc(8);
    step.writeBigUInt64BE(BigInt(Math.floor(Date.now() / 30000)));
    const digest = createHmac('sha1', key).update(step).digest();
    const code = digest.readUInt32BE(digest[digest.length - 1] & 15) & 0x7fffffff;
    return String(code % 1000000).padStart(6, '0');
}

async function staff(browser) {
    const page = await signIn(browser, 'Prostuti Owner', process.env.ADMIN_EMAIL || 'admin@prostuti.local', DESK);
    await page.goto(`${BASE}/admin/chat-checks`);
    if (await page.getByLabel('Code from your app').count()) {
        await page.getByLabel('Code from your app').fill(totp(await page.locator('code').first().innerText()));
        await page.getByRole('button', { name: 'Turn on' }).click();
        await expect(page.getByRole('link', { name: 'Go to admin' })).toBeVisible();
        await page.goto(`${BASE}/admin/chat-checks`);
    }
    if (!page.url().endsWith('/admin/chat-checks'))
        throw new Error('this admin already has two-factor on; use a fresh database or another ADMIN_EMAIL');
    page.on('dialog', (d) => d.accept());
    return page;
}

const idOf = (email) => Number(sql(`select id from users where email = '${email}'`));

async function run(browser) {
    const boss = await staff(browser);
    await boss.goto(BASE + '/admin/settings?section=sms');
    await boss
        .getByRole('navigation', { name: 'Main' })
        .getByRole('button', { name: /^Settings/ })
        .click();
    await expect(boss.getByRole('button', { name: /^Accounts and staff/ })).toHaveAttribute('aria-expanded', 'true');
    await boss.screenshot({ path: `${OUT}/menu-settings.png` });
    await boss.getByRole('button', { name: /^Chat/ }).click();
    await boss.getByRole('link', { name: /^Chat settings/ }).click();
    await expect(boss.getByRole('heading', { name: /^Chat settings/ })).toBeVisible();
    await boss.setViewportSize(PHONE.viewport);
    await boss
        .getByRole('navigation', { name: 'Main' })
        .last()
        .getByRole('button', { name: /^Settings/ })
        .click();
    await expect(boss.getByRole('dialog').getByRole('link', { name: /^Chat settings/ })).toBeVisible();
    await boss.screenshot({ path: `${OUT}/menu-settings-phone.png` });
    await boss.setViewportSize(DESK.viewport);
    await boss.goto(BASE + '/admin/menu#settings');
    await expect(boss.getByRole('heading', { name: /^Accounts and staff/ })).toBeVisible();
    await shot(boss, 'admin-all-pages');
    step('Settings opens its sub-menus on computer and phone');
    const rafi = await signIn(browser, 'Rafi Hasan', 'rafi.chat@example.com', DESK);
    await (await signIn(browser, 'মিতু রহমান', 'mitu.chat@example.com', PHONE)).context().close();
    const [rafiId, mituId] = [idOf('rafi.chat@example.com'), idOf('mitu.chat@example.com')];
    sql(`insert into friendships (user_id, friend_id, accepted_at, created_at, updated_at) values (${rafiId}, ${mituId}, now(), now(), now());
        delete from api_tokens where user_id = ${mituId}; insert into api_tokens (user_id, name, token_hash, created_at, updated_at)
        values (${mituId}, 'check', '${createHash('sha256').update(TOKEN).digest('hex')}', now(), now())`);

    await rafi.goto(BASE + '/friends');
    await rafi.getByRole('button', { name: 'Write to মিতু রহমান' }).click();
    await expect(rafi.getByRole('heading', { name: 'মিতু রহমান' })).toBeVisible();
    await expect(rafi.getByLabel('Write a message')).toHaveCount(0);
    await rafi.getByRole('button', { name: "Let's practise together" }).click();
    await expect(rafi.locator('ol').getByText("Let's practise together")).toBeVisible();
    await shot(rafi, 'web-chat-ready');
    step('A friend sends a ready-made message');

    await boss.goto(BASE + '/admin/chat-settings');
    await boss.screenshot({ path: `${OUT}/bubble-admin.png` });
    await boss.getByLabel('Friends can type to each other').check();
    await boss.getByLabel('Students and teachers can type to each other').check();
    await boss.getByRole('tab', { name: /^Photos and files/ }).click();
    await boss.getByLabel('Friends can send photos and files').check();
    await boss.getByLabel('Students and teachers can send photos and files').check();
    await shot(boss, 'admin-chat-files');
    await boss.getByRole('tab', { name: /^Limits/ }).click();
    await boss
        .getByRole('group', { name: /Free students/ })
        .getByLabel('Largest file (MB)')
        .fill('1');
    await boss.getByRole('button', { name: 'Save chat rules' }).click();
    await expect(boss.getByText('Chat rules saved.')).toBeVisible();
    await shot(boss, 'admin-chat-limits');
    await boss.getByRole('tab', { name: /^Who can chat/ }).click();
    await expect(boss.getByLabel('Friends can type to each other')).toBeChecked();
    await shot(boss, 'admin-chat-rules');
    step('Staff turn typing and files on, and set the free limits');

    const app = await open(browser, PHONE);
    await app.goto(APP);
    await app.evaluate(
        ([token, server, id]) =>
            localStorage.setItem(
                'prostuti_v1',
                JSON.stringify({
                    aiChecked: true,
                    settings: { lang: 'bn', server },
                    profile: { name: 'মিতু রহমান', exam: 'SSC', group: 'science', version: 'bn' },
                    acct: { token, user: { id, name: 'মিতু রহমান' }, unread: 0, trackErr: '' },
                }),
            ),
        [TOKEN, BASE, mituId],
    );
    await app.goto(APP);
    await expect(app.locator('.bubble')).toBeVisible();
    await app.screenshot({ path: `${OUT}/bubble-app.png` });
    await app.locator('.bubble').click();
    // A ready-made message stays in the language of its writer, here English in a Bangla app.
    await expect(app.getByText("Let's practise together")).toBeVisible();
    await expect(app.locator('[data-a="chOpen"]')).toContainText('অনলাইন');
    await shot(app, 'app-chats');
    await app.locator('[data-a="chOpen"]').first().click();
    await app.locator('#chText').fill('আমার নম্বর ০১৭১২৩৪৫৬৭৮');
    await app.locator('[data-a="chSend"]').click();
    await expect(app.getByText('ফোন নম্বর, ইমেইল ও লিংক দেওয়া যাবে না')).toBeVisible();
    await expect(app.locator('#chText')).toHaveValue('আমার নম্বর ০১৭১২৩৪৫৬৭৮');
    await app.locator('#chText').fill('চলো, পদার্থবিজ্ঞান দিয়ে শুরু করি।');
    await app.locator('[data-a="chSend"]').click();
    await expect(app.locator('[role=log]').getByText('পদার্থবিজ্ঞান দিয়ে শুরু')).toBeVisible();
    await expect(app.locator('#chText')).toHaveValue('');
    step('The friend answers in the app; a phone number is refused');

    // A photo from the website: shown at once, then opened in the app, which sends a PDF back.
    const photo = await rafi.evaluate(() => {
        const c = document.createElement('canvas');
        [c.width, c.height] = [2400, 1600];
        const pen = c.getContext('2d');
        pen.fillStyle = '#fdf6e3';
        pen.fillRect(0, 0, 2400, 1600);
        pen.fillStyle = '#234';
        pen.font = '160px sans-serif';
        ['F = ma', 'm = 5 kg, a = 2 m/s²', 'F = 10 N'].forEach((line, i) => pen.fillText(line, 160, 400 + i * 400));
        return c.toDataURL('image/png').split(',')[1];
    });
    await rafi
        .getByLabel('Send a photo or file')
        .first()
        .setInputFiles({
            name: 'homework.png',
            mimeType: 'image/png',
            buffer: Buffer.from(photo, 'base64'),
        });
    await expect(rafi.getByText('homework.jpg')).toBeVisible();
    await rafi.getByLabel('Write a message').fill('Is this right?');
    await rafi.route('**/messages', async (route) => {
        await new Promise((done) => setTimeout(done, 1200));
        await route.continue();
    });
    await rafi.getByRole('button', { name: 'Send', exact: true }).click();
    await expect(rafi.locator('ol').getByText('Is this right?')).toBeVisible({ timeout: 500 });
    await expect(rafi.getByText('Sending…')).toBeVisible();
    await expect(rafi.getByText(/^Will be deleted on/)).toBeVisible();
    await expect(rafi.getByText('Sending…')).toHaveCount(0);
    await rafi.unroute('**/messages');
    await expect(app.locator('[role=log] img')).toBeVisible();
    await expect.poll(() => app.locator('[role=log] img').evaluate((i) => i.naturalWidth)).toBe(1600);
    const choose = async (name, size) => {
        const picked = app.waitForEvent('filechooser');
        await app.locator('[data-a="chFile"]').click();
        await app.getByRole('button', { name: 'PDF' }).click();
        await (
            await picked
        ).setFiles({ name, mimeType: 'application/pdf', buffer: Buffer.from('%PDF-1.4 '.padEnd(size, 'x')) });
    };
    await choose('big.pdf', 2 << 20);
    await expect(app.getByText('ফাইল সর্বোচ্চ ১ MB হতে পারে।')).toBeVisible();
    await choose('chapter-2.pdf', 300 << 10);
    await app.locator('[data-a="chSend"]').click();
    await expect(app.locator('[role=log]').getByText('chapter-2.pdf')).toBeVisible();
    const download = rafi.waitForEvent('download');
    await rafi.getByRole('link', { name: /chapter-2\.pdf/ }).click();
    if ((await download).suggestedFilename() !== 'chapter-2.pdf') throw new Error('the PDF came with another name');
    step('A photo and a PDF go both ways, and a file over the limit is refused');

    // The answer comes in by itself, and what Rafi is typing stays.
    await rafi.getByLabel('Write a message').fill('Yes, chapter 2');
    await expect(rafi.locator('ol').getByText('পদার্থবিজ্ঞান দিয়ে শুরু')).toBeVisible();
    await expect(rafi.getByLabel('Write a message')).toHaveValue('Yes, chapter 2');
    await rafi.route('**/messages', (route) => route.abort());
    await rafi.getByRole('button', { name: 'Send', exact: true }).click();
    await expect(rafi.getByText('Not sent')).toBeVisible();
    await rafi.unroute('**/messages');
    await rafi.getByRole('button', { name: 'Send again' }).click();
    await expect(rafi.getByText('Not sent')).toHaveCount(0);
    await expect(rafi.locator('ol').getByText('Yes, chapter 2')).toHaveCount(1);
    step('A message that did not go is sent again');
    await app.locator('#chText').fill('ঠিক আছে');
    await expect(rafi.locator('h2 + p')).toHaveText('typing…');
    await rafi.screenshot({ path: `${OUT}/web-chat-typing.png` });
    await expect(app.locator('[role=log]').getByText('Yes, chapter 2')).toBeVisible();
    await expect(app.locator('#chText')).toHaveValue('ঠিক আছে');
    await shot(app, 'app-chat');
    await shot(rafi, 'web-chat');
    await rafi.setViewportSize(PHONE.viewport);
    await shot(rafi, 'web-chat-phone');
    // On a phone the chat covers the screen, and its box stays inside it.
    const box = await rafi.getByLabel('Write a message').boundingBox();
    if (box.y + box.height > PHONE.viewport.height) throw new Error('the box is below the screen');
    await rafi.locator('ol img').first().click();
    await expect(rafi.getByRole('dialog', { name: 'homework.jpg' })).toBeVisible();
    await rafi.getByRole('button', { name: 'Close' }).click();
    await expect(rafi.getByRole('dialog', { name: 'homework.jpg' })).toHaveCount(0);
    await rafi.locator('ol').getByText('Yes, chapter 2').click();
    await expect(rafi.getByRole('button', { name: 'Delete' })).toBeVisible();
    await rafi.screenshot({ path: `${OUT}/web-chat-options-phone.png` });
    await rafi.getByRole('button', { name: 'Chat options' }).click();
    await expect(rafi.getByRole('button', { name: 'Stop messages' })).toBeVisible();
    await rafi.goto(BASE + '/chats');
    await shot(rafi, 'web-chats-phone');
    await rafi.setViewportSize(DESK.viewport);
    step('New messages show by themselves and keep what is being typed');

    await app.locator('[data-a="chMore"]').last().click();
    await app.getByRole('button', { name: 'রিপোর্ট করো ও বার্তা বন্ধ করো' }).click();
    await app.locator('#gpAsk').fill('খারাপ কথা');
    await app.locator('#gpOk').click();
    await expect(app.getByText('তুমি এই চ্যাটে বার্তা বন্ধ করেছ।')).toBeVisible();
    await boss.goto(BASE + '/admin/chat-checks');
    await expect(boss.getByText('Why it was reported: খারাপ কথা')).toBeVisible();
    await shot(boss, 'admin-chat-checks');
    await boss.setViewportSize(PHONE.viewport);
    await shot(boss, 'admin-chat-checks-phone');
    await boss.setViewportSize(DESK.viewport);
    await boss.getByRole('button', { name: 'Keep it' }).click();
    await expect(boss.getByText('No messages to check.')).toBeVisible();
    step('A report stops the chat and reaches staff');

    const teacher = await signIn(browser, 'Salma Akter', 'salma.chat@example.com', DESK);
    const salma = idOf('salma.chat@example.com');
    sql(`insert into user_roles (user_id, role_id, scope, created_at, updated_at) select ${salma}, id, '{}', now(), now() from roles where slug = 'teacher';
        update users set role = 'teacher', two_factor_policy = 'optional' where id = ${salma};
        insert into classrooms (teacher_id, name, invite_code, created_at, updated_at) values (${salma}, 'Class 9 Physics', 'CHAT99', now(), now());
        insert into classroom_members (classroom_id, user_id, created_at, updated_at) select id, ${rafiId}, now(), now() from classrooms where invite_code = 'CHAT99'`);
    await rafi.goto(BASE + '/classes');
    await rafi.getByRole('button', { name: 'Write to Salma Akter' }).click();
    await rafi.getByLabel('Write a message').fill('I did not understand question 4 of the homework.');
    await rafi.getByRole('button', { name: 'Send', exact: true }).click();
    await expect(rafi.locator('ol').getByText('question 4')).toBeVisible();
    await rafi.goto(BASE + '/dashboard'); // so that the answer stays unread
    await teacher.goto(BASE + '/teacher/chats');
    await teacher.getByRole('link', { name: /Rafi Hasan/ }).click();
    await teacher.getByLabel('Write a message').fill('Use the second law. I will show it tomorrow.');
    await teacher.getByRole('button', { name: 'Send', exact: true }).click();
    await expect(teacher.locator('ol').getByText('second law')).toBeVisible();
    await shot(teacher, 'teacher-chat');
    await teacher.goto(BASE + '/teacher/chats');
    await shot(teacher, 'teacher-chats');
    await teacher.getByRole('button', { name: 'Write to Prostuti Owner' }).click();
    await teacher.getByLabel('Write a message').fill('Can you add my school to the list?');
    await teacher.getByRole('button', { name: 'Send', exact: true }).click();
    await expect(teacher.locator('ol').getByText('my school')).toBeVisible();
    await boss.goto(BASE + '/admin/chats');
    await boss.getByRole('link', { name: /Salma Akter/ }).click();
    await expect(boss.locator('ol').getByText('my school')).toBeVisible();
    await shot(boss, 'admin-chat');
    await boss.goto(BASE + '/admin/chat-checks');
    await boss.getByRole('link', { name: /Salma Akter and Rafi Hasan/ }).click();
    await expect(boss.getByText('question 4')).toBeVisible();
    step('A teacher writes with a student and the admin, and staff can read the class chat');

    // An admin finds a student who is in no class of theirs, and the student sees who it is.
    sql(`update users set name = 'Miftahul Jannat' where email = 'mitu.chat@example.com'`);
    await boss.setViewportSize(PHONE.viewport);
    await boss.goto(BASE + '/admin/chats');
    await boss.getByLabel('Search by name').fill('Mifta');
    await boss.getByRole('button', { name: 'Search', exact: true }).last().click();
    await expect(boss.getByRole('button', { name: 'Write to Miftahul Jannat' })).toBeVisible();
    await boss.screenshot({ path: `${OUT}/admin-find-student-phone.png` });
    await boss.getByRole('button', { name: 'Write to Miftahul Jannat' }).click();
    await boss.getByLabel('Write a message').fill('Your report was fixed. Thank you!');
    await boss.getByRole('button', { name: 'Send', exact: true }).click();
    await expect(boss.locator('ol').getByText('Your report was fixed')).toBeVisible();
    await boss.setViewportSize(DESK.viewport);
    await app.goto(APP);
    await app.locator('.bubble').click();
    await app.locator('[data-a="chOpen"]', { hasText: 'Prostuti Owner' }).click();
    await expect(app.locator('#dmSub')).toHaveText('প্রস্তুতি টিম · অনলাইন');
    await expect(app.locator('[role=log]').getByText('Your report was fixed')).toBeVisible();
    await app.screenshot({ path: `${OUT}/app-chat-team.png` });
    step('An admin finds any student by name and writes to them');

    // The admin changes a message the student did not see yet, and the student one of theirs in the app.
    await boss.goto(BASE + '/admin/chats');
    await boss.getByRole('link', { name: /Salma Akter/ }).click();
    await boss.getByLabel('Write a message').fill('I will ad it tomorow');
    await boss.getByRole('button', { name: 'Send', exact: true }).click();
    await boss.locator('ol').getByText('I will ad it tomorow').click();
    await boss.getByRole('button', { name: 'Edit', exact: true }).click();
    await expect(boss.getByLabel('Write a message')).toHaveValue('I will ad it tomorow');
    await boss.getByLabel('Write a message').fill('I will add it tomorrow');
    await boss.screenshot({ path: `${OUT}/web-chat-edit.png` });
    await boss.getByRole('button', { name: 'Send', exact: true }).click();
    await expect(boss.locator('ol').getByText('I will add it tomorrow')).toBeVisible();
    await expect(boss.locator('ol').getByText(/^edited · \d+:\d\d [AP]M/)).toBeVisible();
    await expect(boss.getByLabel('Write a message')).toHaveValue('');
    await shot(boss, 'web-chat-edited');
    await boss.goto(BASE + '/admin/dashboard'); // so that the next message stays unseen
    await app.locator('#chText').fill('ধন্যবদ');
    await app.locator('[data-a="chSend"]').click();
    await app.locator('[role=log]').getByText('ধন্যবদ').click();
    await app.getByRole('button', { name: 'সম্পাদনা' }).click();
    await app.locator('#gpAsk').fill('ধন্যবাদ');
    await app.locator('#gpOk').click();
    await expect(app.locator('[role=log]').getByText('ধন্যবাদ', { exact: true })).toBeVisible();
    await expect(app.locator('[role=log]').getByText(/সম্পাদিত · .* [AP]M/)).toBeVisible();
    await app.screenshot({ path: `${OUT}/app-chat-edited.png` });
    step('A message is changed before it is seen');

    // Online turns into when they were last here, and each person hides it for themselves, but not from an admin.
    const line = rafi.locator('h2 + p');
    sql(`update chat_members set blocked_at = null`); // the report above stopped this chat
    await rafi.goto(BASE + '/chats');
    await rafi.getByRole('link', { name: /Miftahul Jannat/ }).click();
    await expect(line).toHaveText('Online');
    await app.getByRole('button', { name: 'পেছনে' }).or(app.locator('[data-a="back"]')).first().click();
    await app.locator('[data-a="chPrivacy"]').click();
    await app.screenshot({ path: `${OUT}/app-privacy.png` });
    await app.locator('#cp_presence').uncheck();
    await app.locator('[data-a="chPrivacySave"]').click();
    await expect(app.locator('#cp_presence')).toHaveCount(0);
    await expect(line).toHaveText('Last seen is hidden');
    await app.goto('about:blank');
    sql(`update users set last_seen_at = now() - interval '26 hours' where id = ${mituId}`);
    await boss.goto(BASE + '/admin/chats');
    await boss.getByRole('link', { name: /Miftahul Jannat/ }).click();
    await expect(boss.locator('h2 + p')).toHaveText(/^Offline · last seen Yesterday, \d+:\d\d [AP]M$/);
    await shot(boss, 'admin-chat-last-seen');
    await boss.getByRole('button', { name: 'Chat options' }).click();
    await boss.screenshot({ path: `${OUT}/admin-chat-menu.png` });
    await boss.getByRole('link', { name: 'Chat settings for everyone' }).last().click();
    await boss.getByRole('tab', { name: /^Safety/ }).click();
    await expect(boss.getByLabel(/^Admins can read every chat/)).toBeChecked();
    await rafi.getByRole('button', { name: 'My chat privacy' }).first().click();
    await rafi.screenshot({ path: `${OUT}/web-privacy.png` });
    await rafi.getByLabel(/^Friends can chat with me/).uncheck();
    await rafi.getByRole('button', { name: 'Save', exact: true }).click();
    await expect(rafi.getByText('You cannot write in this chat right now.')).toBeVisible();
    await boss.goto(BASE + '/admin/chat-checks?q=Rafi');
    await shot(boss, 'admin-read-chats');
    await boss.getByRole('link', { name: /Miftahul Jannat and Rafi Hasan|Rafi Hasan and Miftahul Jannat/ }).click();
    await expect(boss.getByText('Yes, chapter 2')).toBeVisible();
    step('Online, last seen, own privacy, and an admin who reads every chat');

    // Files are off for everyone, and on for one student an admin chose. What the admin sends opens for the other too.
    await boss.goto(BASE + '/admin/chat-settings');
    await boss.getByRole('tab', { name: /^Photos and files/ }).click();
    await boss.getByLabel('Friends can send photos and files').uncheck();
    await boss.getByLabel('Students and teachers can send photos and files').uncheck();
    await boss.getByRole('tab', { name: /^Chosen people/ }).click();
    await boss.getByRole('tab', { name: /^Photos and files/ }).click();
    await expect(boss.getByText('You have changes that are not saved yet.')).toBeVisible();
    await boss.getByRole('button', { name: 'Save chat rules' }).click();
    await expect(boss.getByText('Chat rules saved.')).toBeVisible();
    await expect(boss.getByText('You have changes that are not saved yet.')).toHaveCount(0);
    await boss.getByRole('tab', { name: /^Chosen people/ }).click();
    await boss.getByLabel('Search by name').fill('Rafi');
    await boss.getByRole('button', { name: 'Search', exact: true }).last().click();
    await boss.getByLabel('Photos and files of Rafi Hasan').selectOption('yes');
    await boss.getByLabel('Largest file (MB)').fill('3');
    await boss.getByRole('button', { name: 'Save Rafi Hasan' }).click();
    await expect(boss.getByText('Saved for Rafi Hasan.')).toBeVisible();
    await expect(boss.getByLabel('Photos and files of Rafi Hasan')).toHaveCount(2);
    await shot(boss, 'admin-chat-people');
    await boss.setViewportSize(PHONE.viewport);
    await shot(boss, 'admin-chat-people-phone');
    await boss.setViewportSize(DESK.viewport);
    await boss.goto(BASE + '/admin/chats');
    await boss.getByRole('link', { name: /Miftahul Jannat/ }).click();
    await boss
        .getByLabel('Send a photo or file')
        .first()
        .setInputFiles({ name: 'routine.png', mimeType: 'image/png', buffer: Buffer.from(photo, 'base64') });
    await boss.getByRole('button', { name: 'Send', exact: true }).click();
    await expect(boss.getByText(/^Will be deleted on/)).toBeVisible();
    await app.goto(APP);
    await app.locator('.bubble').click();
    await app.locator('[data-a="chOpen"]', { hasText: 'Prostuti Owner' }).click();
    await expect.poll(() => app.locator('[role=log] img').evaluate((i) => i.naturalWidth)).toBe(1600);
    await expect(app.locator('[data-a="chFile"]')).toHaveCount(0);
    await app.screenshot({ path: `${OUT}/app-admin-file.png` });
    await rafi.goto(BASE + '/dashboard');
    step('An admin chooses who sends files, and a student opens what the admin sends');

    // The floating button is on every page but the chats, and says how many have something new.
    const bubble = rafi.getByRole('link', { name: 'Messages, 1 new', exact: true });
    await rafi.goto(BASE + '/dashboard');
    await expect(bubble).toBeVisible();
    await rafi.screenshot({ path: `${OUT}/bubble.png` });
    await rafi.setViewportSize(PHONE.viewport);
    await rafi.screenshot({ path: `${OUT}/bubble-phone.png` });
    await rafi.setViewportSize(DESK.viewport);
    await bubble.click();
    await expect(rafi).toHaveURL(/\/chats$/);
    await expect(bubble).toHaveCount(0);
    await rafi.getByRole('link', { name: /Salma Akter/ }).click();
    await expect(rafi.getByLabel('Send a photo or file').first()).toBeAttached(); // chosen above
    step('The floating button opens the chats');

    // Older messages come in above, and what was being read stays in sight.
    sql(`insert into chat_messages (chat_id, user_id, kind, body, created_at, updated_at)
        select c.id, ${rafiId}, 'text', 'Line ' || n, now() - interval '1 day', now() from chats c, generate_series(1, 90) n
        where c.kind = 'friends' order by n`);
    const friends = await rafi.goto(BASE + '/chats').then(() => rafi.getByRole('link', { name: /Miftahul Jannat/ }));
    await friends.click();
    await expect(rafi.locator('ol').getByText('Line 90', { exact: true })).toBeInViewport();
    await rafi.getByRole('button', { name: 'Show older messages' }).click();
    await expect(rafi.locator('ol').getByText('Line 1', { exact: true })).toBeAttached();
    await expect(rafi.locator('ol').getByText('Line 42', { exact: true })).toBeInViewport();
    await rafi.getByRole('button', { name: 'Go to the last message' }).click();
    await expect(rafi.locator('ol').getByText('Line 90', { exact: true })).toBeInViewport();
    await app.goto(APP);
    await app.emulateMedia({ colorScheme: 'dark' });
    await app.evaluate("window.__pushOpen('/chats')");
    await app.locator('[data-a="chOpen"]', { hasText: 'Rafi Hasan' }).click();
    const older = (n) => app.locator('[role=log]').getByText('Line ' + n, { exact: true });
    await expect(older(90)).toBeInViewport();
    await app.screenshot({ path: `${OUT}/app-chat-dark.png` });
    await app.evaluate(() => scrollTo(0, 0));
    await app.locator('[data-a="chOlder"]').click();
    await expect(older(1)).toBeAttached();
    await expect(older(42)).toBeInViewport();
    step('Older messages load without losing the place');
}

(async () => {
    const browser = await chromium.launch(process.env.CHROMIUM ? { executablePath: process.env.CHROMIUM } : undefined);
    try {
        await run(browser);
    } catch (e) {
        // What every page showed when it went wrong.
        const pages = browser.contexts().flatMap((c) => c.pages());
        for (const [i, page] of pages.entries()) await page.screenshot({ path: `${OUT}/failed-${i}.png` });
        throw e;
    } finally {
        await browser.close();
    }
    if (errors.length) throw new Error(errors.join('\n'));
    console.log('all good');
})().catch((e) => {
    console.error(e);
    process.exit(1);
});
