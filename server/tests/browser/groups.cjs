/* Browser run-through of a study group with a leader on the website and a member in the Android app's web code.

   The member asks with the code, is let in, plays the group practice, ticks the weekly plan, writes and comments. A post
   about self-harm shows its writer where to get help and reaches only staff.

   Usage: node tests/browser/groups.cjs   (needs Playwright for Node)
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
const TOKEN = 'pst_group-check';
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

const tab = (page, name) =>
    page.getByRole('navigation', { name: 'Parts of the group' }).getByRole('button', { name }).click();

/** A page of notes as a PNG, to send as a photo. */
async function drawing(page, words) {
    const url = await page.evaluate((text) => {
        const canvas = document.createElement('canvas');
        canvas.width = 900;
        canvas.height = 700;
        const pen = canvas.getContext('2d');
        pen.fillStyle = '#fffdf6';
        pen.fillRect(0, 0, 900, 700);
        pen.strokeStyle = '#c9d9ee';
        for (let y = 80; y < 700; y += 60) pen.strokeRect(0, y, 900, 0);
        pen.fillStyle = '#1c2521';
        pen.font = '64px serif';
        pen.fillText(text, 90, 330);
        return canvas.toDataURL('image/png');
    }, words);
    return Buffer.from(url.split(',')[1], 'base64');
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
    await page.goto(`${BASE}/admin/study-groups`);
    if (await page.getByLabel('Code from your app').count()) {
        await page.getByLabel('Code from your app').fill(totp(await page.locator('code').first().innerText()));
        await page.getByRole('button', { name: 'Turn on' }).click();
        await expect(page.getByRole('link', { name: 'Go to admin' })).toBeVisible();
        await page.goto(`${BASE}/admin/study-groups`);
    }
    if (!page.url().endsWith('/admin/study-groups'))
        throw new Error('this admin already has two-factor on; use a fresh database or another ADMIN_EMAIL');
    page.on('dialog', (d) => d.accept(d.type() === 'prompt' ? 'Not a study group' : undefined));
    return page;
}

async function run(browser) {
    const boss = await staff(browser);
    await boss.getByLabel('Students from Class 6 up can write posts and comments').check();
    await boss.getByLabel('Members can put photos and PDFs on their posts').check();
    await boss.getByRole('button', { name: 'Save group rules' }).click();
    await expect(boss.getByText('Study group rules saved.')).toBeVisible();
    step('Staff turn typed posts and photos on');

    const leader = await signIn(browser, 'Rafi Hasan', 'rafi.group@example.com', DESK);
    await (await signIn(browser, 'মিতু রহমান', 'mitu.group@example.com', PHONE)).context().close();
    const mitu = sql("select id from users where email = 'mitu.group@example.com'");
    sql(`delete from api_tokens where user_id = ${mitu}; insert into api_tokens (user_id, name, token_hash, created_at, updated_at)
        values (${mitu}, 'check', '${createHash('sha256').update(TOKEN).digest('hex')}', now(), now())`);

    await leader.goto(BASE + '/groups');
    await leader.getByRole('button', { name: 'Start a group' }).click();
    await leader.getByLabel('Group name', { exact: true }).fill('Physics gang');
    await leader.getByRole('button', { name: 'Blue', exact: true }).click();
    await leader.getByRole('button', { name: 'Atom', exact: true }).click();
    await leader.getByLabel('About the group').fill('We finish one physics chapter every week before SSC.');
    await shot(leader, 'web-start');
    await leader.getByRole('button', { name: 'Start', exact: true }).click();
    await expect(leader.getByRole('heading', { name: 'Physics gang' })).toBeVisible();
    const code = sql('select invite_code from study_groups order by id desc limit 1');
    const group = sql('select id from study_groups order by id desc limit 1');
    const home = leader.url();
    step('The leader starts a group');

    const app = await open(browser, PHONE);
    const part = (name) => app.locator(`.gtabs [data-v="${name}"]`).click();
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
        [TOKEN, BASE, Number(mitu)],
    );
    await app.goto(APP);
    await app.evaluate("window.__pushOpen('/groups')");
    await app.locator('#grCode').fill(code);
    await app.locator('[data-a="grJoin"]').click();
    await expect(app.getByText('Rafi Hasan অনুমতি দেওয়ার অপেক্ষায়')).toBeVisible();
    await shot(app, 'app-groups');
    await leader.reload();
    await tab(leader, 'Manage');
    await leader.getByRole('button', { name: 'Let in' }).click();
    await expect(leader.getByText('Nobody is waiting.')).toBeVisible();
    step('The member asks with the code and the leader lets them in');

    await tab(leader, 'Study');
    const study = leader.locator('section', { has: leader.getByRole('heading', { name: 'Study together' }) });
    await study.getByLabel('Subject').selectOption({ label: 'Physics' });
    await leader.getByRole('button', { name: 'Start a group practice' }).click();
    await expect(leader.getByText('0 finished')).toBeVisible();
    const plan = leader.locator('section', { has: leader.getByRole('heading', { name: "This week's plan" }) });
    await plan.getByLabel('Chapter').selectOption({ index: 2 });
    await plan.getByRole('button', { name: 'Add to the plan' }).click();
    await expect(plan.getByText('0 of 2 members finished')).toBeVisible();
    await tab(leader, 'Manage');
    await leader.getByLabel('Exam you are getting ready for').fill('SSC 2027');
    await leader.getByLabel('Exam date').fill(new Date(Date.now() + 40 * 86400000).toISOString().slice(0, 10));
    await leader.getByRole('button', { name: 'Save', exact: true }).click();
    await tab(leader, 'Posts');
    await expect(leader.getByText(/\d+ days to SSC 2027/)).toBeVisible();
    await leader.getByRole('button', { name: 'Write something to your group…' }).click();
    await leader.getByLabel('Write to your group').fill('Why does a heavy ball fall as fast as a light one? $F = ma$');
    await leader.getByRole('button', { name: 'Post', exact: true }).click();
    await expect(leader.getByRole('button', { name: 'Comment' })).toHaveCount(1);
    step('The leader starts a practice, plans the week, counts down to the exam and posts');

    await app.goto(APP);
    await app.evaluate(`window.__pushOpen('/groups/${group}')`);
    await part('study');
    await app.locator('[data-a="gpSit"]').click();
    await expect(app.locator('.opt').first()).toBeVisible();
    await app.locator('.opt').first().click();
    await app.locator('[data-a="exSubmit"]').last().click();
    await app.locator('.modal #askOk').click();
    await app.locator('[data-a="gpShare"]').first().click();
    await app.getByRole('button', { name: 'Physics gang' }).click();
    await expect(app.getByText('তোমার গ্রুপে শেয়ার হয়েছে।')).toBeVisible();
    await app.locator('[data-a="exDone"]').click();
    await expect(app.getByText('১ জন শেষ করেছে').first()).toBeVisible();
    await app.locator('[data-a="gpTick"]').click();
    await expect(app.getByText('২ জনের মধ্যে ১ জন শেষ করেছে')).toBeVisible();
    await shot(app, 'app-group-study');
    step('The member plays the practice in the app, shares a question and ticks the plan');

    await part('posts');
    await app.locator('[data-a="gpReply"]').last().click();
    await app.locator('#gpComment').fill('আমার নম্বর ০১৭১২৩৪৫৬৭৮');
    await app.locator('[data-a="gpSend"]').click();
    await expect(app.getByText('ফোন নম্বর, ইমেইল ও লিংক দেওয়া যাবে না')).toBeVisible();
    await app.locator('#gpComment').fill('ভর বেশি হলে বলও বেশি, তাই ত্বরণ একই থাকে।');
    await app.locator('[data-a="gpSend"]').click();
    await expect(app.getByText('তাই ত্বরণ একই থাকে')).toBeVisible();
    await app.locator('[data-a="gpReact"][data-k="helpful"]').last().click();
    await expect(app.locator('[data-a="gpReact"][aria-pressed="true"]')).toHaveCount(1);
    await shot(app, 'app-group-posts');
    await part('people');
    await expect(app.getByText('Rafi Hasan')).toBeVisible();
    await shot(app, 'app-group-members');
    step('The member comments and reacts; a phone number is refused');

    await leader.reload();
    await leader.getByRole('button', { name: 'More about this comment' }).click();
    await leader.getByRole('button', { name: 'Mark as best answer' }).click();
    await expect(leader.getByText('Best answer')).toBeVisible();
    await leader.getByRole('button', { name: 'More about this post' }).last().click();
    await leader.getByRole('button', { name: 'Pin', exact: true }).click();
    await expect(leader.getByText('Pinned')).toBeVisible();
    step('The leader marks the best answer and pins the post');

    await tab(leader, 'Manage');
    await leader
        .getByLabel('Your rules, one on each line')
        .fill('Be kind to everyone.\nStudy talk only.\nTry it yourself first.');
    await leader.getByRole('button', { name: 'Save', exact: true }).click();
    await expect(leader.getByText('Saved.')).toBeVisible();
    const member = await signIn(browser, 'মিতু রহমান', 'mitu.group@example.com', PHONE);
    await member.goto(home);
    await shot(member, 'web-rules-phone');
    await member.getByRole('button', { name: 'I agree' }).click();
    await member.getByRole('button', { name: 'Write something to your group…' }).click();
    await member.getByLabel('Write to your group').fill('My notes on friction. Is step 3 right?');
    await member.locator('input[type=file]').setInputFiles([
        { name: 'friction.png', mimeType: 'image/png', buffer: await drawing(member, 'f = μN = 20 N') },
        { name: 'graph.png', mimeType: 'image/png', buffer: await drawing(member, 'a = 3 m/s²') },
        { name: 'chapter-3.pdf', mimeType: 'application/pdf', buffer: Buffer.from('%PDF-1.4 notes') },
    ]);
    await expect(member.getByText('chapter-3.pdf')).toBeVisible();
    await member.getByRole('button', { name: 'Post', exact: true }).click();
    await expect(member.getByText('Waiting for the leader. Only you can see it now.')).toBeVisible();
    await leader.reload();
    await tab(leader, 'Manage');
    await shot(leader, 'web-manage');
    await leader.getByRole('button', { name: 'Approve', exact: true }).click();
    await expect(leader.getByText('No posts are waiting for you.')).toBeVisible();
    await tab(leader, 'Posts');
    await expect(leader.getByRole('img', { name: 'friction.jpg' })).toBeVisible();
    step('A member agrees to new rules and sends photos, which the leader approves');

    await shot(leader, 'web-group');
    await tab(leader, 'Members');
    await leader.getByRole('button', { name: 'More about মিতু রহমান' }).click();
    await leader.getByRole('button', { name: 'Make moderator' }).click();
    await expect(leader.getByText('Moderator', { exact: true })).toBeVisible();
    await shot(leader, 'web-members');
    await tab(leader, 'Files');
    await expect(leader.getByText('chapter-3.pdf')).toBeVisible();
    await shot(leader, 'web-files');
    await tab(leader, 'About and rules');
    await shot(leader, 'web-about');
    await tab(leader, 'Posts');
    await leader.setViewportSize(PHONE.viewport);
    await shot(leader, 'web-group-phone');
    await leader.goto(BASE + '/friends');
    await expect(leader.getByText('Physics gang')).toBeVisible();
    await shot(leader, 'web-friends-phone');

    await member.goto(`${BASE}/groups`);
    await member.getByRole('button', { name: 'Start a group' }).click();
    await member.getByLabel('Group name', { exact: true }).fill('Physics gang');
    await member.getByLabel(/Public/).check();
    await member.getByLabel('About the group').fill('Open to every SSC 2027 student.');
    await member.getByLabel('Your rules, one on each line').fill('Be kind.');
    await member.getByRole('button', { name: 'Red', exact: true }).click();
    await member.getByRole('button', { name: 'Rocket', exact: true }).click();
    await member.getByRole('button', { name: 'Start', exact: true }).click();
    await expect(member.getByRole('heading', { name: 'Physics gang' })).toBeVisible();
    const second = member.url();
    const key = sql('select key from study_groups order by id desc limit 1');
    await leader.setViewportSize(DESK.viewport);
    await leader.goto(`${BASE}/groups`);
    await shot(leader, 'web-groups');
    await leader.getByLabel('Search by group name or key').fill(key);
    await expect(leader).toHaveURL(new RegExp(key));
    await leader.locator(`a[href="${new URL(second).pathname}"]`).click();
    await expect(leader.getByRole('button', { name: 'Agree to the rules and join' })).toBeVisible();
    await shot(leader, 'web-door');
    await leader.getByRole('button', { name: 'Agree to the rules and join' }).click();
    await expect(leader.getByRole('button', { name: 'Write something to your group…' })).toBeVisible();
    step('A public group with the same name is found by its key and joined');

    await part('posts');
    await app.locator('#gpText').fill('আমি আর বাঁচতে চাই না');
    await app.locator('[data-a="gpPost"]').click();
    await expect(app.getByText('১০৯৮')).toBeVisible();
    await shot(app, 'app-group-help');
    await leader.goto(home);
    await expect(leader.getByRole('button', { name: 'Write something to your group…' })).toBeVisible();
    await expect(leader.getByText('বাঁচতে চাই না')).toHaveCount(0);
    await boss.reload();
    await expect(boss.getByText('This student may need help now')).toBeVisible();
    await boss.getByText('See members').first().click();
    await shot(boss, 'admin-study-groups');
    await boss.getByRole('button', { name: 'Delete', exact: true }).first().click();
    await expect(boss.getByText('No posts to check.')).toBeVisible();
    step('A worrying post shows help to its writer and reaches only staff');

    await boss.getByRole('button', { name: 'Ban', exact: true }).first().click();
    await expect(boss.getByText('Banned', { exact: true })).toBeVisible();
    await member.goto(second);
    await expect(member.getByText('Our team has closed this group.')).toBeVisible();
    await shot(member, 'web-banned-phone');
    step('Staff ban a group and its members see why');

    await tab(leader, 'Study');
    await leader.getByRole('button', { name: 'Open a live battle' }).click();
    await expect(leader.getByRole('heading', { name: 'Your group' })).toBeVisible();
    await leader.getByRole('button', { name: 'Invite', exact: true }).first().click();
    await expect(leader.getByText('Invited, no answer yet: মিতু রহমান')).toBeVisible();
    await shot(leader, 'web-group-battle');
    await part('study');
    await app.locator('[data-a="gpBattle"]').click();
    await app.locator('#gpOk').click();
    await expect(app.getByText('তোমার গ্রুপ')).toBeVisible();
    sql(`update users set theme = 'dark', language = 'bn' where id = ${mitu}`);
    await member.goto(home);
    await shot(member, 'web-group-dark-phone');
    step('A battle opened from the group lists its members first, in the app too');

    await app.evaluate("window.__pushOpen('/groups')");
    await app.locator('[data-a="grNew"]').click();
    await app.locator('#gsName').fill('রসায়ন ক্লাব');
    await app.locator('.gpick[data-k="grape"]').click();
    await app.locator('.gpick[data-k="flask"]').click();
    await app.locator('#gsOpen1').check();
    await app.locator('#gsAbout').fill('প্রতি সপ্তাহে একটি অধ্যায় শেষ করি।');
    await app.locator('#gsRules').fill('ভালো ব্যবহার করো।\nশুধু পড়ার কথা।');
    await shot(app, 'app-start');
    await app.locator('#gpOk').click();
    await expect(app.getByText('পাবলিক গ্রুপ · ১ জন সদস্য')).toBeVisible();
    await leader.goto(`${BASE}/groups`);
    await leader.getByRole('link', { name: 'রসায়ন ক্লাব' }).first().click();
    await leader.getByRole('button', { name: 'Agree to the rules and join' }).click();
    await leader.getByRole('button', { name: 'Write something to your group…' }).click();
    await leader.getByLabel('Write to your group').fill('My table of ions. Did I miss one?');
    await leader
        .locator('input[type=file]')
        .setInputFiles([{ name: 'ions.png', mimeType: 'image/png', buffer: await drawing(leader, 'Na⁺  Ca²⁺  Al³⁺') }]);
    await expect(leader.getByText('ions.jpg')).toBeVisible();
    await leader.getByRole('button', { name: 'Post', exact: true }).click();
    await expect(leader.getByText('Waiting for the leader. Only you can see it now.')).toBeVisible();
    await app.evaluate(`window.__pushOpen('/groups/${Number(group) + 2}')`);
    await part('manage');
    await expect(app.locator('.gpics img')).toBeVisible();
    await shot(app, 'app-manage');
    await app.locator('[data-a="gpApprove"]').click();
    await expect(app.getByText('কোনো পোস্ট তোমার অপেক্ষায় নেই।')).toBeVisible();
    await part('posts');
    await app.locator('#gpText').fill('আমার নোট দেখো।');
    await app.locator('[data-a="gpAttach"]').click();
    const chooser = app.waitForEvent('filechooser');
    await app.locator('#pick0').click();
    await (
        await chooser
    ).setFiles([{ name: 'note.png', mimeType: 'image/png', buffer: await drawing(app, 'pH = −log[H⁺]') }]);
    await expect(app.locator('.gfile img')).toBeVisible();
    await expect(app.locator('#gpText')).toHaveValue('আমার নোট দেখো।');
    await shot(app, 'app-composer');
    await app.locator('[data-a="gpPost"]').click();
    await expect(app.locator('.gpics img')).toHaveCount(2);
    await app.waitForTimeout(3000);
    await shot(app, 'app-group');
    await app.locator('[data-a="gpQuick"]').click();
    await app.locator('[data-a="gpReady"]').first().click();
    await leader.reload();
    await expect(leader.getByText('দারুণ করেছ!')).toBeVisible();
    step('A ready-made message sent in Bangla stays in Bangla for a reader who uses English');
    await part('people');
    await app.locator('[data-a="gpMember"]').first().click();
    await app.getByRole('button', { name: 'মডারেটর বানাও' }).click();
    await expect(app.locator('.pill', { hasText: 'মডারেটর' })).toBeVisible();
    await part('files');
    await expect(app.locator('.gpics img')).toHaveCount(2);
    await part('about');
    await shot(app, 'app-about');
    step('In the app a leader starts a public group, approves a post, sends a photo and names a moderator');

    await leader.goto(`${BASE}/groups`);
    await leader.getByRole('button', { name: 'Start a group' }).click();
    await leader.getByLabel('Group name', { exact: true }).fill('Biology club');
    await leader.getByLabel(/Public/).check();
    await leader.getByLabel('Your rules, one on each line').fill('Be kind.');
    await leader.getByRole('button', { name: 'Start', exact: true }).click();
    await expect(leader.getByRole('heading', { name: 'Biology club' })).toBeVisible();
    await app.evaluate("window.__pushOpen('/groups')");
    await app.locator('#gpFind').fill('biology');
    await expect(app.locator('[data-a="gpDoor"]')).toHaveCount(1);
    await shot(app, 'app-find');
    await app.locator('[data-a="gpDoor"]').click();
    await shot(app, 'app-door');
    await app.locator('#gpOk').click();
    await expect(app.locator('.gtabs')).toBeVisible();
    await expect(app.locator('.gcard').first()).toContainText('Biology club');
    step('In the app a student finds a public group, reads its rules and joins');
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
