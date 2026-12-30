// Checks the chapters in database/seeders/data/reading, with the code that shows them to students, and draws a page to look
// at them without running the site. The guide is docs/writing-lessons.md.
//
//   npm run lessons                 checks every chapter
//   npm run lessons ssc_phy         lists the chapters of a subject and what is written
//   npm run lessons ssc_phy/3       checks one chapter and makes its preview

import { existsSync, mkdirSync, readdirSync, readFileSync, writeFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath, pathToFileURL } from 'node:url';
import katex from 'katex';
import 'katex/contrib/mhchem';

const root = join(dirname(fileURLToPath(import.meta.url)), '..');
const reading = join(root, 'database/seeders/data/reading');
const data = (name) => JSON.parse(readFileSync(join(root, 'database/seeders/data', name), 'utf8'));
const { bookLessons, drawnAt, pictureOf } = await import('../resources/js/lib/bookText.ts').catch((error) => {
    console.error(`This needs Node 22.18 or newer, and here is ${process.version}. ${error.message}`);
    process.exit(1);
});

const maxLetters = 200_000; // MaxBody in handlers/adminreading
const kinds = ['steps', 'try', 'slider', 'tap'];

/** Every subject's chapters as the site numbers them: the textbook's where it is known, else the starter syllabus's. */
function syllabus() {
    const books = data('book_chapters.json');
    const starter = data('school.json').chapters;
    const all = {};
    for (const s of data('catalog.json').subjects) {
        const names = s.chapters?.length ? s.chapters : (starter[s.slug] ?? []);
        all[s.slug] = { name: s.name_en, chapters: books[s.slug] ?? names.map((n) => ({ en: n })) };
    }
    return all;
}

/** Splits an activity's picture, or a file, into its tags and says what is wrong with it. */
function drawingProblems(svg) {
    const problems = [];
    if (!/^<svg[^>]*\sviewBox="/.test(svg.trim())) problems.push('has no viewBox');
    if (!/^<svg[^>]*\sxmlns="http:\/\/www\.w3\.org\/2000\/svg"/.test(svg.trim())) problems.push('has no xmlns');
    if (/<(script|foreignObject|image)\b|\son\w+=|(href|src)=["'](?!#)/i.test(svg)) {
        problems.push('has a script, a picture or a link in it, which does not show');
    }
    const open = [];
    for (const [, end, name, attributes, closed] of svg.matchAll(
        /<(\/?)([a-zA-Z][\w:-]*)((?:[^<>"']|"[^"]*"|'[^']*')*?)(\/?)>/g,
    )) {
        if (end && open.pop() !== name) return [...problems, `is broken near </${name}>`];
        if (!end && !closed) open.push(name);
        if (/=[^"'\s]/.test(attributes.replace(/"[^"]*"|'[^']*'/g, '""'))) {
            problems.push(`has an attribute without quotes in <${name}>`);
        }
    }
    if (open.length) problems.push(`does not close <${open.pop()}>`);
    if (/&(?!#?\w+;)/.test(svg)) problems.push('has a bare &, write &amp;');

    return problems;
}

/** The activities of a lesson, also those in boxes. */
const activities = (blocks) =>
    blocks.flatMap((b) => (b.kind === 'box' ? activities(b.blocks) : kinds.includes(b.kind) ? [b] : []));
const partsOf = (a) => a.steps ?? a.options ?? a.bands ?? a.spots;

/** Checks one version's text. Errors must be fixed; warnings are to look at. */
function check(body, version) {
    const errors = [];
    const warnings = [];
    const lessons = bookLessons(body);
    const lines = body.replace(/\r\n/g, '\n').split('\n');

    if (body.length > maxLetters) errors.push(`is ${body.length} letters long, and ${maxLetters} is the most`);
    if (!lessons.length || lessons[0].name) errors.push('has no opening before its first "## " lesson');
    if (lessons.filter((l) => l.name).length < 2) errors.push('has fewer than 2 lessons ("## Name")');

    let fence = 0;
    const picture = /^!\[(.*)\]\((.*)\)$/;
    lines.forEach((line, i) => {
        const at = `line ${i + 1}: `;
        const text = line.trim();
        if (line.startsWith('```')) {
            if (fence) {
                if (text !== '```') errors.push(`${at}an activity opens before the one of line ${fence} is closed`);
                fence = 0;
            } else {
                if (!kinds.includes(text.slice(3))) errors.push(`${at}"${text}" is not one of ${kinds.join(', ')}`);
                fence = i + 1;
            }
        } else if (/^\s+```/.test(line)) {
            errors.push(`${at}an activity must start at the beginning of the line`);
        }
        const found = text.match(picture);
        if (found) {
            const file = join(root, 'public', found[2]);
            if (!found[1].trim()) warnings.push(`${at}the picture has no words for people who cannot see it`);
            if (!found[2].startsWith('/images/')) {
                errors.push(`${at}${found[2]} is not a picture of this site`);
            } else if (!existsSync(file)) {
                errors.push(`${at}there is no file public${found[2]}`);
            } else if (file.endsWith('.svg')) {
                const svg = readFileSync(file, 'utf8');
                for (const p of drawingProblems(svg)) errors.push(`${at}public${found[2]} ${p}`);
                if (svg.length > 100_000) warnings.push(`${at}public${found[2]} is large for a phone`);
            }
        } else if (text.startsWith('![')) {
            errors.push(`${at}a picture stands alone on its line, as ![what it shows](/images/…)`);
        }
        if (!fence && /^#\s/.test(line)) errors.push(`${at}"# " is only for the parts of an activity`);
        if (!fence && /<\/?[a-z]+[^>]*>/i.test(line)) warnings.push(`${at}HTML shows as plain text`);
        for (const [maths] of text.startsWith('<svg') ? [] : text.matchAll(/\$\$[^$]+\$\$|\$[^$]+\$/g)) {
            try {
                katex.renderToString(maths.replace(/^\$+|\$+$/g, ''), { throwOnError: true, strict: 'ignore' });
            } catch (error) {
                errors.push(`${at}the maths ${maths} cannot be read: ${error.message.split('\n')[0]}`);
            }
        }
    });
    if (fence) errors.push(`line ${fence}: this activity is not closed with \`\`\``);

    const made = lessons.flatMap((l) => activities(l.blocks)).length;
    const wanted = lines.filter((l) => /^(> ?)?```(steps|try|slider|tap)\s*$/.test(l)).length;
    if (made !== wanted) {
        errors.push(`shows ${made} of its ${wanted} activities: the others miss a part, a picture or a "range:" line`);
    }

    const names = new Set();
    for (const lesson of lessons) {
        const where = lesson.name ? `lesson "${lesson.name}"` : 'the opening';
        if (names.has(lesson.name)) errors.push(`${where} is there twice`);
        names.add(lesson.name);
        const list = activities(lesson.blocks);
        if (lesson.name && !list.length) warnings.push(`${where} has nothing to do in it`);
        for (const a of list) checkActivity(a, where, errors, warnings);
    }
    if ((version === 'bn') !== /\p{Script=Bengali}/u.test(body)) errors.push('is not in its language');

    return { errors, warnings, lessons };
}

function checkActivity(a, where, errors, warnings) {
    const say = (list, words) => list.push(`${where}, ${a.kind}: ${words}`);
    const parts = partsOf(a);
    for (const p of parts) {
        if (!p.text) say(errors, `"${p.name}" has no text`);
        if (a.kind === 'steps' && !pictureOf(p)) say(errors, `"${p.name}" has no picture`);
        if (p.svg) for (const words of drawingProblems(p.svg)) say(errors, `the drawing of "${p.name}" ${words}`);
    }
    if (parts.length < 2) say(errors, 'needs 2 parts or more');
    if (a.kind !== 'steps' && !a.question) say(errors, 'has no question before its first part');
    if (a.kind === 'try' && !pictureOf(a.before)) say(warnings, 'has no picture before the student chooses');
    if (a.kind === 'slider') {
        const { from, to } = a.range;
        if (!a.picture.svg) say(errors, 'needs its drawing in the text, as <svg …>, so that it can move');
        else if (drawnAt(a.picture, from, a.range).svg === drawnAt(a.picture, to, a.range).svg) {
            say(errors, 'its drawing does not move: write numbers such as {10..200} in it');
        }
        for (const value of [from, (from + to) / 2, to]) {
            const { svg } = drawnAt(a.picture, value, a.range);
            if (/[{}]/.test(svg)) say(errors, `the drawing keeps a { or } that is not {number..number}`);
            for (const words of drawingProblems(svg)) say(errors, `the drawing ${words}`);
        }
        if (a.bands[0].from > from) say(errors, `says nothing from ${from} to ${a.bands[0].from}`);
        for (const b of a.bands) if (b.from > to || b.from < from) say(errors, `never reaches "${b.name}"`);
    }
    if (a.kind === 'tap') {
        if (a.picture.svg) for (const words of drawingProblems(a.picture.svg)) say(errors, `the drawing ${words}`);
        // On a small phone the picture is about 288 by 180, and a finger needs 44 for each mark on it.
        a.spots.forEach((s, i) => {
            for (const t of a.spots.slice(0, i)) {
                if (Math.hypot((s.x - t.x) * 2.88, (s.y - t.y) * 1.8) < 42) {
                    say(errors, `the marks "${t.name}" and "${s.name}" cover each other on a phone`);
                }
            }
        });
    }
}

/** Both versions teach the same: the same lessons, with the same activities in the same places. */
function compare(bn, en) {
    const shape = (l) => activities(l.blocks).map((a) => `${a.kind} of ${partsOf(a).length}`);
    if (bn.length !== en.length) return [`has ${bn.length - 1} lessons in Bangla and ${en.length - 1} in English`];

    return bn.flatMap((l, i) => {
        const [a, b] = [shape(l).join(', ') || 'no activity', shape(en[i]).join(', ') || 'no activity'];
        return a === b ? [] : [`lesson ${i} has ${a} in Bangla and ${b} in English`];
    });
}

const escape = (s) => s.replace(/[&<>"]/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;' })[c]);
const words = (s) =>
    s
        .split(/(\$\$[^$]+\$\$|\$[^$]+\$)/)
        .map((part) => {
            if (!/^\$.+\$$/.test(part)) {
                return escape(part)
                    .replace(/\*\*(.+?)\*\*/g, '<b>$1</b>')
                    .replace(/\*(.+?)\*/g, '<i>$1</i>');
            }
            return katex.renderToString(part.replace(/^\$+|\$+$/g, ''), { output: 'mathml', throwOnError: false });
        })
        .join('');
const image = (p) => {
    const src = p.src.startsWith('/') ? pathToFileURL(join(root, 'public', p.src)).href : pictureOf(p);
    return src ? `<img src="${escape(src)}" alt="">` : '';
};

/** One part of an activity with its picture; marks are the places to tap on it. */
const card = (p, name, picture = p, marks = '') =>
    `<div class="card"><div class="pic">${image(picture)}${marks}</div><b>${words(name)}</b><p>${words(p.text ?? '')}</p></div>`;

function html(block) {
    switch (block.kind) {
        case 'heading':
            return `<h3>${words(block.text)}</h3>`;
        case 'paragraph':
            return `<p>${words(block.text)}</p>`;
        case 'list': {
            const items = block.items.map((i) => `<li>${words(i)}</li>`).join('');
            return block.ordered ? `<ol start="${block.start}">${items}</ol>` : `<ul>${items}</ul>`;
        }
        case 'table': {
            const row = (cells, tag) => `<tr>${cells.map((c) => `<${tag}>${words(c)}</${tag}>`).join('')}</tr>`;
            return `<table>${row(block.head, 'th')}${block.rows.map((r) => row(r, 'td')).join('')}</table>`;
        }
        case 'figure':
            return card({ text: block.caption }, '', { src: block.src, svg: '' });
        case 'box':
            return `<aside>${block.blocks.map(html).join('')}</aside>`;
    }
    let cards = [];
    if (block.kind === 'steps') cards = block.steps.map((s) => card(s, s.name));
    if (block.kind === 'try') {
        cards = [
            card({}, 'Before', block.before),
            ...block.options.map((o) => card(o, o.name, pictureOf(o) ? o : block.before)),
        ];
    }
    if (block.kind === 'slider') {
        const { from, to, unit } = block.range;
        const shown = block.bands.map((b) => ({ ...b, at: b.from }));
        cards = [...shown, { at: to, name: 'the end', text: '' }]
            .filter((b, i, all) => i === 0 || i < all.length - 1 || all[i - 1].at < to)
            .map((b) =>
                card(b, `${b.at} ${unit} · ${b.name}`, drawnAt(block.picture, Math.max(from, b.at), block.range)),
            );
    }
    if (block.kind === 'tap') {
        const marks = block.spots
            .map((s, i) => `<i class="mark" style="left:${s.x}%;top:${s.y}%">${i + 1}</i>`)
            .join('');
        cards = [
            card({}, 'Places to tap', block.picture, marks),
            ...block.spots.map((s, i) => card(s, `${i + 1}. ${s.name}`, pictureOf(s) ? s : { src: '', svg: '' })),
        ];
    }

    return `<section><small>${block.kind}</small><h4>${words(block.question ?? '')}</h4><div class="cards">${cards.join('')}</div></section>`;
}

/** Writes a page with both versions side by side, where every state of every activity is seen at once. */
function preview(slug, number, versions) {
    const count = Math.max(...Object.values(versions).map((l) => l.length));
    const rows = Array.from({ length: count }, (_, i) =>
        Object.entries(versions).map(
            ([version, lessons]) =>
                `<article lang="${version}"><h2>${escape(lessons[i]?.name ?? '')}</h2>${(lessons[i]?.blocks ?? []).map(html).join('')}</article>`,
        ),
    );
    const file = join(root, 'storage/framework', `lesson-${slug}-${number}.html`);
    mkdirSync(dirname(file), { recursive: true });
    writeFileSync(
        file,
        `<!doctype html><meta charset="utf-8"><title>${slug} ${number}</title><style>
body{font:16px/1.7 'Noto Serif','Noto Serif Bengali',serif;margin:1rem;color:#1c2521;background:#e9ece8}
.row{display:grid;grid-template-columns:repeat(${Object.keys(versions).length},minmax(0,1fr));gap:1rem;margin-bottom:1rem}
article{background:#fffdf7;border-radius:1rem;padding:1rem 1.5rem}aside{background:#e9f2e6;border-radius:.5rem;padding:.2rem 1rem}
section{border:2px solid #0b5d4540;border-radius:1rem;padding:.7rem;background:#fff;margin:1rem 0}h4{margin:.2rem 0 .6rem}
.cards{display:grid;grid-template-columns:repeat(auto-fill,minmax(230px,1fr));gap:.7rem;font-size:.85rem;line-height:1.5}
.card p{margin:0}.pic{position:relative}img{width:100%;aspect-ratio:8/5;object-fit:contain;border:1px solid #ccc;border-radius:.5rem}
.mark{position:absolute;transform:translate(-50%,-50%);width:1.6rem;height:1.6rem;border-radius:50%;background:#0b5d45;color:#fff;text-align:center;font-style:normal}
table{border-collapse:collapse}td,th{border:1px solid #bbb;padding:.2rem .6rem}</style>
${rows.map((r) => `<div class="row">${r.join('')}</div>`).join('\n')}`,
    );

    return file;
}

/** Checks a chapter's files, prints what it finds and returns the number of errors. */
function checkChapter(slug, number, subjects, alone) {
    const chapter = subjects[slug]?.chapters[number - 1];
    let failed = 0;
    const say = (mark, text) => console.log(`  ${mark} ${text}`);
    const versions = {};
    console.log(`${slug}/${number}${chapter ? ` · ${chapter.en || chapter.bn}` : ''}`);
    if (!chapter) {
        say('✗', `the site has no chapter ${number} in "${slug}", and it would not update with this file`);
        failed++;
    }
    for (const version of ['bn', 'en']) {
        const file = join(reading, slug, `${number}.${version}.md`);
        if (!existsSync(file)) {
            if (chapter?.bn && chapter?.en) say('!', `${number}.${version}.md is not written yet`);
            continue;
        }
        const { errors, warnings, lessons } = check(readFileSync(file, 'utf8').trim(), version);
        versions[version] = lessons;
        for (const e of new Set(errors)) say('✗', `${number}.${version}.md ${e}`);
        if (alone) for (const w of new Set(warnings)) say('!', `${number}.${version}.md ${w}`);
        failed += errors.length;
    }
    if (versions.bn && versions.en) {
        for (const e of compare(versions.bn, versions.en)) {
            say('✗', e);
            failed++;
        }
    }
    if (alone && Object.keys(versions).length) {
        say(failed ? '✗' : '✓', failed ? `${failed} to fix` : 'nothing to fix');
        console.log(`  Look at it in a browser: ${pathToFileURL(preview(slug, number, versions)).href}`);
    }

    return failed;
}

/** Lists a subject's chapters with their textbook pages and the versions that are written. */
function list(slug, subject) {
    const book = data('books.json')[slug];
    console.log(`${subject.name} (${slug})`);
    if (book?.bn) console.log(`  Bangla book:  ${book.bn}`);
    if (book?.en && book.en !== book.bn) console.log(`  English book: ${book.en}`);
    subject.chapters.forEach((c, i) => {
        const written = ['bn', 'en'].filter((v) => existsSync(join(reading, slug, `${i + 1}.${v}.md`)));
        const pages = [
            c.bn_pages && `bn pages ${c.bn_pages.join('-')}`,
            c.en_pages && `en pages ${c.en_pages.join('-')}`,
        ];
        const about = [...pages, written.length ? `written: ${written.join(', ')}` : 'not written'].filter(Boolean);
        console.log(`  ${i + 1}. ${[c.en, c.bn].filter(Boolean).join(' · ')} (${about.join('; ')})`);
    });
}

const subjects = syllabus();
const [slug, number] = (process.argv[2] ?? '').split('/');
if (slug && !subjects[slug]) {
    console.error(`There is no subject "${slug}". The subjects are: ${Object.keys(subjects).join(', ')}`);
    process.exit(1);
}
if (slug && !number) {
    list(slug, subjects[slug]);
} else {
    const wanted = slug
        ? [[slug, number]]
        : readdirSync(reading).flatMap((s) => {
              const numbers = new Set(readdirSync(join(reading, s)).map((f) => f.split('.')[0]));
              return [...numbers].sort((a, b) => a - b).map((n) => [s, n]);
          });
    if (slug && !['bn', 'en'].some((v) => existsSync(join(reading, slug, `${number}.${v}.md`)))) {
        console.error(`Nothing is written yet: database/seeders/data/reading/${slug}/${number}.bn.md`);
        process.exit(1);
    }
    const failed = wanted.reduce((n, [s, c]) => n + checkChapter(s, c, subjects, Boolean(slug)), 0);
    if (!slug) console.log(failed ? `\n${failed} to fix.` : '\nNothing to fix.');
    process.exit(failed ? 1 : 0);
}
