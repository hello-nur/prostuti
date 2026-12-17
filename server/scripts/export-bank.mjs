// Exports the Android app's syllabus and built-in questions as JSON for the server seeders.
// Usage: node scripts/export-bank.mjs  (run from the server folder)
import { readFileSync, writeFileSync } from 'node:fs';
import vm from 'node:vm';

const web = new URL('../../web/', import.meta.url);
const ctx = { window: {} };
vm.createContext(ctx);
for (const file of ['catalog.js', 'questions.js']) {
    vm.runInContext(readFileSync(new URL(file, web), 'utf8'), ctx, { filename: file });
}

const { SUBJECTS, EXAMS, GROUPS } = ctx.window.CATALOG;
const out = new URL('../database/seeders/data/', import.meta.url);

const levels = [
    {
        slug: 'ssc',
        name_en: 'SSC',
        name_bn: 'এসএসসি',
        tracks: Object.entries(EXAMS.SSC.groups).map(([g, subs]) => ({
            slug: 'ssc-' + g,
            name_en: GROUPS[g].en,
            name_bn: GROUPS[g].bn,
            negative_mark: 0,
            subjects: subs,
        })),
    },
    {
        slug: 'hsc',
        name_en: 'HSC',
        name_bn: 'এইচএসসি',
        tracks: Object.entries(EXAMS.HSC.groups).map(([g, subs]) => ({
            slug: 'hsc-' + g,
            name_en: GROUPS[g].en,
            name_bn: GROUPS[g].bn,
            negative_mark: 0,
            subjects: subs,
        })),
    },
    {
        slug: 'admission',
        name_en: 'Admission',
        name_bn: 'ভর্তি পরীক্ষা',
        tracks: Object.entries(EXAMS.ADM.targets).map(([t, v]) => ({
            slug: t.replace(/_/g, '-'),
            name_en: v.en,
            name_bn: v.bn,
            negative_mark: v.neg,
            subjects: v.subs,
        })),
    },
    {
        slug: 'jobs',
        name_en: 'BCS and jobs',
        name_bn: 'বিসিএস ও চাকরি',
        tracks: Object.entries(EXAMS.JOB.targets).map(([t, v]) => ({
            slug: 'job-' + t,
            name_en: v.en,
            name_bn: v.bn,
            negative_mark: v.neg,
            subjects: v.subs,
        })),
    },
];

// School classes are not in the Android app yet. Their subjects start without chapters or questions: content managers
// add chapters in Admin -> Syllabus, and a class opens to students once it has published questions.
const schoolSubjects = {
    ban: ['Bangla', 'বাংলা', 'অ'],
    eng: ['English', 'ইংরেজি', 'Aa'],
    math: ['Mathematics', 'গণিত', '÷'],
    sci: ['Science', 'বিজ্ঞান', '⚗'],
    bgs: ['Bangladesh & Global Studies', 'বাংলাদেশ ও বিশ্বপরিচয়', '🌏'],
    ict: ['ICT', 'তথ্য ও যোগাযোগ প্রযুক্তি', '⌨'],
};
const bnClass = (n) => ['', '১ম', '২য়', '৩য়', '৪র্থ', '৫ম', '৬ষ্ঠ', '৭ম', '৮ম'][n] + ' শ্রেণি';
const classSubjects = (n) =>
    n <= 2
        ? ['ban', 'eng', 'math']
        : n <= 5
          ? ['ban', 'eng', 'math', 'sci', 'bgs']
          : ['ban', 'eng', 'math', 'sci', 'bgs', 'ict'];
const school = [];
const schoolLevel = (slug, en, bn, classes) => ({
    slug,
    name_en: en,
    name_bn: bn,
    tracks: classes.map((n) => {
        const subs = classSubjects(n).map((k) => {
            const [sen, sbn, icon] = schoolSubjects[k];
            school.push({
                slug: `c${n}_${k}`,
                name_en: `${sen} (Class ${n})`,
                name_bn: `${sbn} (${bnClass(n)})`,
                icon,
                chapters: [],
            });
            return `c${n}_${k}`;
        });
        return { slug: `class-${n}`, name_en: `Class ${n}`, name_bn: bnClass(n), negative_mark: 0, subjects: subs };
    }),
});
levels.push(schoolLevel('primary', 'Primary (Class 1–5)', 'প্রাথমিক (১ম–৫ম শ্রেণি)', [1, 2, 3, 4, 5]));
levels.push(schoolLevel('junior', 'Junior (Class 6–8)', 'নিম্ন মাধ্যমিক (৬ষ্ঠ–৮ম শ্রেণি)', [6, 7, 8]));

const subjects = Object.values(SUBJECTS)
    .map((s) => ({
        slug: s.id,
        name_en: s.en,
        name_bn: s.bn,
        icon: s.icon,
        chapters: s.ch,
    }))
    .concat(school);
const questions = ctx.window.QBANK.map(([subject, chapter, stem, options, correct, explanation]) => ({
    subject,
    chapter,
    stem,
    options,
    correct,
    explanation,
}));

for (const q of questions) {
    if (!SUBJECTS[q.subject] || !SUBJECTS[q.subject].ch[q.chapter])
        throw new Error('Unknown subject/chapter: ' + q.subject + ' ' + q.chapter);
    if (q.options.length !== 4 || q.correct < 0 || q.correct > 3) throw new Error('Bad options: ' + q.stem);
}

writeFileSync(new URL('catalog.json', out), JSON.stringify({ levels, subjects }, null, 1));
writeFileSync(new URL('questions.json', out), JSON.stringify(questions, null, 1));
console.log(
    `levels=${levels.length} tracks=${levels.reduce((n, l) => n + l.tracks.length, 0)} subjects=${subjects.length} chapters=${subjects.reduce((n, s) => n + s.chapters.length, 0)} questions=${questions.length}`,
);
