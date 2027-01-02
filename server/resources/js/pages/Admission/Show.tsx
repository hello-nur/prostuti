import { Link, router, usePage } from '@inertiajs/react';
import { useState } from 'react';
import EmptyState from '@/components/EmptyState';
import Icon from '@/components/Icon';
import MedicalInfo, { noDateNote, pastNote } from '@/components/MedicalAdmission';
import SubjectArt from '@/components/SubjectArt';
import {
    type AdmissionExam,
    type AdmissionUnit,
    ExamSteps,
    FollowButton,
    StatusChip,
    Tabs,
    useTab,
} from '@/components/admission';
import AppLayout from '@/layouts/AppLayout';
import type { Chapter, ChapterMastery } from '@/types';

interface UnitSubject {
    id: ID;
    slug: string;
    name: string;
    icon: string | null;
    count: number;
    chapters: Chapter[];
}
interface PastSession {
    session: string;
    asked: number;
    chapters: number;
}
interface LikelyChapter {
    subject_id: ID;
    chapter_id: ID;
    asked: number;
    years: number;
}
interface PastYear {
    exam: string;
    /** The first year of the session, such as 2020 for 2020-21. */
    year: number;
    count: number;
}
interface OwnPaper {
    id: ID;
    title: string;
    year: number | null;
}
type Part = { subject_id: ID; count: number; chapter_ids: ID[] };
type Set = { mode: 'practice' | 'mock'; parts: Part[]; minutes?: number; negative_mark?: number };

const ring = 'outline-none focus-visible:ring-2 focus-visible:ring-pri/40';

export default function Show({
    unit,
    fits,
    subjects,
    mastery,
    sessions,
    likely,
    past,
    papers,
    exams,
    today,
    max,
}: {
    unit: AdmissionUnit;
    fits: boolean;
    subjects: UnitSubject[];
    mastery: Record<ID, ChapterMastery>;
    sessions: PastSession[];
    likely: LikelyChapter[];
    past: PastYear[];
    papers: OwnPaper[];
    exams: AdmissionExam[];
    today: string;
    max: number;
}) {
    const [tab, setTab] = useTab(['practice', 'papers', 'likely', 'mock', 'info'] as const);
    const medical = unit.slug === 'medical';
    const [busy, setBusy] = useState(false);
    const error = usePage<{ errors: Record<string, string> }>().props.errors.parts;
    const visit = {
        preserveScroll: true,
        preserveState: true,
        onStart: () => setBusy(true),
        onFinish: () => setBusy(false),
    };
    const start = (set: Set) => router.post(`/admission/${unit.slug}/attempts`, set, visit);
    // Real questions of one test, mixed from all its years when year is 0.
    const startPast = (exam: string, year: number) =>
        router.post(`/admission/${unit.slug}/past`, { exam, year }, visit);
    // A test in the pattern of one session, or of the likely one when session is empty.
    const startLike = (session: string) => router.post(`/admission/${unit.slug}/patterns`, { session }, visit);

    return (
        <AppLayout title={`${unit.short} ${unit.name}`}>
            <div lang="bn">
                <Link href="/admission" className={`text-sm font-medium text-pri hover:underline ${ring}`}>
                    ← সব ইউনিট
                </Link>
                <section className="card mt-3 p-5">
                    <div className="flex items-center gap-4">
                        <span className="grid size-16 shrink-0 place-items-center rounded-2xl bg-pri-soft font-display text-3xl font-bold text-pri">
                            {unit.unit ?? <Icon name="award" className="size-8" />}
                        </span>
                        <div className="min-w-0">
                            <h1 className="text-2xl leading-tight font-bold">
                                {unit.short} {unit.name}
                            </h1>
                            <p className="text-mute">{unit.university}</p>
                        </div>
                    </div>
                    {fits && <p className="mt-3 text-sm font-medium text-ok">✓ তোমার বিভাগের বিষয় থেকে প্রশ্ন হয়</p>}
                    {exams.map((e) => (
                        <div key={e.id} className="mt-4 space-y-3 border-t border-line pt-4">
                            <div className="flex flex-wrap items-center gap-2">
                                <h2 className="font-semibold">{e.title_bn}</h2>
                                <StatusChip exam={e} today={today} />
                                {e.dates_tentative && (
                                    <span className="chip bg-warn-soft text-warn">তারিখ বদলাতে পারে</span>
                                )}
                            </div>
                            <ExamSteps exam={e} today={today} />
                            <FollowButton exam={e} today={today} />
                        </div>
                    ))}
                    {exams.length === 0 && (
                        <p className="mt-4 border-t border-line pt-4 text-sm text-mute">
                            {medical
                                ? noDateNote
                                : 'এই ইউনিটের পরীক্ষার তারিখ এখনো নিশ্চিত করা যায়নি। ভর্তি ওয়েবসাইটে দেখে নাও।'}
                        </p>
                    )}
                    <p className="mt-4 text-sm text-mute">
                        <a
                            href={unit.link}
                            target="_blank"
                            rel="noopener noreferrer"
                            className="font-medium text-pri hover:underline"
                        >
                            ভর্তি ওয়েবসাইট ↗
                        </a>
                    </p>
                </section>

                <div className="mt-6">
                    <Tabs
                        label="প্রস্তুতির ধরন"
                        now={tab}
                        pick={setTab}
                        tabs={[
                            ['practice', 'অনুশীলন'],
                            ['papers', 'বিগত প্রশ্ন'],
                            ['likely', 'সম্ভাব্য'],
                            ['mock', 'মক টেস্ট'],
                            ...(medical ? [['info', 'তথ্য'] as ['info', string]] : []),
                        ]}
                    />
                </div>
                {error && (
                    <p role="alert" className="mt-4 rounded-xl bg-bad-soft p-3 text-sm text-bad">
                        {error}
                    </p>
                )}
                {tab === 'practice' && <Practice subjects={subjects} mastery={mastery} busy={busy} start={start} />}
                {tab === 'papers' && (
                    <Papers
                        unit={unit}
                        sessions={sessions}
                        papers={papers}
                        past={past}
                        note={medical ? pastNote : ''}
                        busy={busy}
                        start={startLike}
                        startPast={startPast}
                    />
                )}
                {tab === 'likely' && (
                    <Likely
                        unit={unit}
                        subjects={subjects}
                        sessions={sessions}
                        chapters={likely}
                        busy={busy}
                        start={start}
                        startLike={startLike}
                    />
                )}
                {tab === 'mock' && <Mock unit={unit} subjects={subjects} max={max} busy={busy} start={start} />}
                {tab === 'info' && medical && (
                    <MedicalInfo
                        parts={subjects
                            .filter((s) => unit.split[s.slug] > 0)
                            .map((s) => ({ name: s.name, count: unit.split[s.slug] }))}
                    />
                )}
            </div>
        </AppLayout>
    );
}

function Practice({
    subjects,
    mastery,
    busy,
    start,
}: {
    subjects: UnitSubject[];
    mastery: Record<ID, ChapterMastery>;
    busy: boolean;
    start: (set: Set) => void;
}) {
    const [open, setOpen] = useState<ID | null>(null);
    const [count, setCount] = useState(10);
    const practise = (s: UnitSubject, chapter?: Chapter) =>
        start({
            mode: 'practice',
            parts: [
                {
                    subject_id: s.id,
                    chapter_ids: chapter ? [chapter.id] : [],
                    count: Math.min(count, chapter?.questions_count ?? s.count),
                },
            ],
        });

    return (
        <section className="mt-5" aria-label="বিষয় ধরে অনুশীলন">
            <div className="flex flex-wrap items-center gap-2">
                <span className="text-sm text-mute" id="per-set">
                    একবারে কয়টি প্রশ্ন
                </span>
                <div role="group" aria-labelledby="per-set" className="flex gap-2">
                    {[10, 20, 30].map((n) => (
                        <button
                            key={n}
                            type="button"
                            aria-pressed={count === n}
                            onClick={() => setCount(n)}
                            className={`min-h-10 min-w-12 rounded-full border px-3 font-semibold ${ring} ${count === n ? 'border-pri bg-pri text-pri-ink' : 'border-line bg-card'}`}
                        >
                            {n}
                        </button>
                    ))}
                </div>
            </div>
            <ul className="mt-4 space-y-3">
                {subjects.map((s) => {
                    const strong = s.chapters.filter((c) => (mastery[c.id]?.level ?? 0) >= 3).length;
                    return (
                        <li key={s.id} className="card p-4">
                            <div className="flex items-center gap-3">
                                <SubjectArt slug={s.slug} icon={s.icon} className="h-13 w-17 shrink-0" />
                                <div className="min-w-0 flex-1">
                                    <h2 className="leading-snug font-semibold">{s.name}</h2>
                                    <p className="text-sm text-mute">
                                        {s.count === 0
                                            ? 'প্রশ্ন যোগ হচ্ছে'
                                            : `${s.count}টি প্রশ্ন · ${s.chapters.length} অধ্যায়ের ${strong}টি ভালো পারো`}
                                    </p>
                                </div>
                            </div>
                            <div className="mt-3 grid grid-cols-2 gap-2">
                                <button
                                    type="button"
                                    className="btn-pri py-2.5"
                                    disabled={busy || s.count === 0}
                                    onClick={() => practise(s)}
                                >
                                    পুরো বিষয়
                                </button>
                                <button
                                    type="button"
                                    className="btn-soft py-2.5"
                                    aria-expanded={open === s.id}
                                    disabled={s.count === 0}
                                    onClick={() => setOpen(open === s.id ? null : s.id)}
                                >
                                    অধ্যায় বাছাই
                                </button>
                            </div>
                            {open === s.id && (
                                <ul className="mt-3 divide-y divide-line border-t border-line">
                                    {s.chapters.map((c) => {
                                        const n = c.questions_count ?? 0;
                                        const m = mastery[c.id];
                                        return (
                                            <li key={c.id}>
                                                <button
                                                    type="button"
                                                    disabled={busy || n === 0}
                                                    onClick={() => practise(s, c)}
                                                    className={`flex min-h-13 w-full items-center gap-3 rounded-lg px-1 py-2 text-left hover:text-pri disabled:text-mute ${ring}`}
                                                >
                                                    <span className="w-7 shrink-0 text-center font-semibold text-mute">
                                                        {c.number}
                                                    </span>
                                                    <span className="min-w-0 flex-1">
                                                        <span className="block leading-snug font-medium">{c.name}</span>
                                                        <span className="block text-sm text-mute">
                                                            {n === 0 ? 'প্রশ্ন যোগ হচ্ছে' : `${n}টি প্রশ্ন`}
                                                            {!!m?.level && `, দক্ষতা ${Math.round(m.score)}%`}
                                                        </span>
                                                    </span>
                                                    {n > 0 && (
                                                        <Icon
                                                            name="chevron"
                                                            className="size-5 shrink-0 -rotate-90 text-mute"
                                                        />
                                                    )}
                                                </button>
                                            </li>
                                        );
                                    })}
                                </ul>
                            )}
                        </li>
                    );
                })}
            </ul>
        </section>
    );
}

function Papers({
    unit,
    sessions,
    papers,
    past,
    note,
    busy,
    start,
    startPast,
}: {
    unit: AdmissionUnit;
    sessions: PastSession[];
    papers: OwnPaper[];
    past: PastYear[];
    note: string;
    busy: boolean;
    start: (session: string) => void;
    startPast: (exam: string, year: number) => void;
}) {
    if (sessions.length === 0 && papers.length === 0 && past.length === 0)
        return <EmptyState icon="list" text="এই ইউনিটের বিগত বছরের হিসাব এখনো যোগ হয়নি। অনুশীলন বা মক টেস্ট দাও।" />;

    return (
        <section className="mt-5" aria-label="বিগত প্রশ্ন">
            {papers.length > 0 && (
                <>
                    <h2 className="mb-3 text-lg font-semibold">আসল প্রশ্নপত্র</h2>
                    <ul className="mb-7 space-y-2">
                        {papers.map((p) => (
                            <li key={p.id}>
                                <Link
                                    href={`/papers/${p.id}`}
                                    className={`card flex items-center gap-3 p-4 hover:border-pri/60 ${ring}`}
                                >
                                    <Icon name="list" className="size-6 shrink-0 text-pri" />
                                    <span className="min-w-0 flex-1 font-semibold">{p.title}</span>
                                    <Icon name="chevron" className="size-5 shrink-0 -rotate-90 text-mute" />
                                </Link>
                            </li>
                        ))}
                    </ul>
                </>
            )}
            {past.length > 0 && <PastQuestions past={past} note={note} busy={busy} start={startPast} />}
            {sessions.length > 0 && (
                <>
                    <h2 className="text-lg font-semibold">বিগত বছরের ধাঁচে পরীক্ষা</h2>
                    <p className="mt-1 mb-3 text-sm text-mute">
                        ওই বছর যে অধ্যায় থেকে যত প্রশ্ন এসেছিল, প্রায় সেই ভাগে প্রস্তুতির নিজের প্রশ্ন। এগুলো আসল প্রশ্নপত্র নয়। কোনো
                        অধ্যায়ে প্রশ্ন কম থাকলে একই বিষয়ের অন্য অধ্যায় থেকে আসে।
                    </p>
                    <ul className="grid gap-2 sm:grid-cols-2">
                        {sessions.map((s) => (
                            <li key={s.session}>
                                <button
                                    type="button"
                                    disabled={busy}
                                    onClick={() => start(s.session)}
                                    className={`card flex h-full w-full items-center gap-3 p-4 text-left hover:border-pri/60 disabled:opacity-60 ${ring}`}
                                >
                                    <span className="min-w-0 flex-1">
                                        <span className="block font-semibold">শিক্ষাবর্ষ {s.session}</span>
                                        <span className="block text-sm text-mute">
                                            {unit.questions}টি প্রশ্ন · {unit.minutes} মিনিট
                                            {s.chapters > 0 && ` · ${s.chapters}টি অধ্যায়ের হিসাব`}
                                        </span>
                                    </span>
                                    <Icon name="chevron" className="size-5 shrink-0 -rotate-90 text-mute" />
                                </button>
                            </li>
                        ))}
                    </ul>
                </>
            )}
        </section>
    );
}

/** The real questions the site has of each test, a button for every session. */
function PastQuestions({
    past,
    note,
    busy,
    start,
}: {
    past: PastYear[];
    note: string;
    busy: boolean;
    start: (exam: string, year: number) => void;
}) {
    const exams = [...new Set(past.map((p) => p.exam))];
    const [exam, setExam] = useState(exams[0]);
    const [all, setAll] = useState(false);
    const years = past.filter((p) => p.exam === exam);
    const total = years.reduce((n, p) => n + p.count, 0);
    const shown = all ? years : years.slice(0, 8);

    return (
        <div className="mb-7">
            <h2 className="text-lg font-semibold">আসল পরীক্ষার প্রশ্ন</h2>
            <p className="mt-1 text-sm text-mute">সত্যিকার পরীক্ষায় আসা প্রশ্ন, উত্তর ও ব্যাখ্যাসহ। {note}</p>
            {exams.length > 1 && (
                <div role="group" aria-label="কোন পরীক্ষা" className="mt-3 flex flex-wrap gap-2">
                    {exams.map((e) => (
                        <button
                            key={e}
                            type="button"
                            aria-pressed={e === exam}
                            onClick={() => {
                                setExam(e);
                                setAll(false);
                            }}
                            className={`min-h-10 rounded-full border px-4 text-sm font-semibold ${ring} ${e === exam ? 'border-pri bg-pri text-pri-ink' : 'border-line bg-card'}`}
                        >
                            {e}
                        </button>
                    ))}
                </div>
            )}
            <button type="button" className="btn-pri mt-3 w-full py-3" disabled={busy} onClick={() => start(exam, 0)}>
                {exam}: সব বছর মিলিয়ে {Math.min(30, total)}টি প্রশ্ন
            </button>
            <ul className="mt-3 grid grid-cols-2 gap-2 sm:grid-cols-4">
                {shown.map((p) => (
                    <li key={p.year}>
                        <button
                            type="button"
                            disabled={busy}
                            onClick={() => start(p.exam, p.year)}
                            className={`card w-full px-3 py-2.5 text-left hover:border-pri/60 disabled:opacity-60 ${ring}`}
                        >
                            <span className="block font-semibold">
                                {p.year}-{String(p.year + 1).slice(2)}
                            </span>
                            <span className="block text-sm text-mute">{p.count}টি প্রশ্ন</span>
                        </button>
                    </li>
                ))}
            </ul>
            {years.length > shown.length && (
                <button
                    type="button"
                    onClick={() => setAll(true)}
                    className={`mt-2 min-h-10 text-sm font-medium text-pri hover:underline ${ring}`}
                >
                    আরও {years.length - shown.length}টি পুরোনো বছর দেখাও
                </button>
            )}
        </div>
    );
}

function Likely({
    unit,
    subjects,
    sessions,
    chapters,
    busy,
    start,
    startLike,
}: {
    unit: AdmissionUnit;
    subjects: UnitSubject[];
    sessions: PastSession[];
    chapters: LikelyChapter[];
    busy: boolean;
    start: (set: Set) => void;
    startLike: (session: string) => void;
}) {
    if (sessions.length === 0)
        return <EmptyState icon="list" text="এই ইউনিটের বিগত বছরের হিসাব এখনো যোগ হয়নি। অনুশীলন বা মক টেস্ট দাও।" />;

    return (
        <section className="mt-5" aria-label="সম্ভাব্য প্রশ্ন">
            <h2 className="text-lg font-semibold">এবার যেসব অধ্যায় বেশি আসতে পারে</h2>
            <p className="mt-1 text-sm text-mute">
                গত {sessions.length}টি শিক্ষাবর্ষের প্রশ্ন গুনে করা অনুমান, নতুন বছরের গুরুত্ব বেশি। এগুলো ফাঁস হওয়া বা নিশ্চিত প্রশ্ন নয়, তাই
                পুরো সিলেবাস পড়ো।
            </p>
            <button type="button" className="btn-pri mt-4 w-full py-3" disabled={busy} onClick={() => startLike('')}>
                সম্ভাব্য প্রশ্নে পরীক্ষা দাও: {unit.questions}টি প্রশ্ন, {unit.minutes} মিনিট
            </button>
            <ol className="card mt-4 divide-y divide-line px-3">
                {chapters.map((l) => {
                    const subject = subjects.find((s) => s.id === l.subject_id);
                    const chapter = subject?.chapters.find((c) => c.id === l.chapter_id);
                    if (!subject || !chapter) return null;
                    const n = chapter.questions_count ?? 0;
                    return (
                        <li key={l.chapter_id}>
                            <button
                                type="button"
                                disabled={busy || n === 0}
                                onClick={() =>
                                    start({
                                        mode: 'practice',
                                        parts: [
                                            {
                                                subject_id: subject.id,
                                                chapter_ids: [chapter.id],
                                                count: Math.min(10, n),
                                            },
                                        ],
                                    })
                                }
                                className={`flex min-h-14 w-full items-center gap-3 rounded-lg px-1 py-2.5 text-left hover:text-pri disabled:text-mute ${ring}`}
                            >
                                <span className="min-w-0 flex-1">
                                    <span className="block leading-snug font-medium">{chapter.name}</span>
                                    <span className="block text-sm text-mute">
                                        {subject.name} · {l.years} বছরে প্রায় {l.asked}টি প্রশ্ন এসেছে
                                        {n === 0 && ' · প্রশ্ন যোগ হচ্ছে'}
                                    </span>
                                </span>
                                {n > 0 && <span className="shrink-0 text-sm font-semibold text-pri">অনুশীলন</span>}
                            </button>
                        </li>
                    );
                })}
            </ol>
        </section>
    );
}

// Subjects that belong to the same part of the real exam share that part's questions.
const examPart: Record<string, string> = {
    hsc_ban1: 'ban',
    job_ban: 'ban',
    job_eng: 'eng',
    job_bd: 'gk_bd',
    job_int: 'gk_int',
};

/** Splits a number evenly, the smallest first, none getting more than it has. */
function split(total: number, sizes: { key: string; count: number }[]): Record<string, number> {
    const parts: Record<string, number> = {};
    let left = total;
    [...sizes]
        .sort((a, b) => a.count - b.count)
        .forEach((s, i) => {
            parts[s.key] = Math.min(s.count, Math.ceil(left / (sizes.length - i)));
            left -= parts[s.key];
        });
    return parts;
}

/** The circular's number of questions for each subject, or an even share when it does not say. */
function opening(unit: AdmissionUnit, ready: UnitSubject[]): Record<ID, number> {
    if (Object.keys(unit.split).length === 0) return share(unit.questions, ready);
    return Object.fromEntries(ready.map((s) => [s.id, Math.min(unit.split[s.slug] ?? 0, s.count)]));
}

/** Shares a number of questions evenly among the parts of the exam, and each part's among its subjects. */
function share(total: number, subjects: UnitSubject[]): Record<ID, number> {
    const parts = new Map<string, UnitSubject[]>();
    subjects.forEach((s) => {
        const part = examPart[s.slug] ?? s.slug;
        parts.set(part, [...(parts.get(part) ?? []), s]);
    });
    const each = split(
        total,
        [...parts].map(([key, list]) => ({ key, count: list.reduce((n, s) => n + s.count, 0) })),
    );
    return Object.assign(
        {},
        ...[...parts].map(([part, list]) =>
            split(
                each[part],
                list.map((s) => ({ key: s.id, count: s.count })),
            ),
        ),
    );
}

function Mock({
    unit,
    subjects,
    max,
    busy,
    start,
}: {
    unit: AdmissionUnit;
    subjects: UnitSubject[];
    max: number;
    busy: boolean;
    start: (set: Set) => void;
}) {
    const ready = subjects.filter((s) => s.count > 0);
    const [counts, setCounts] = useState(() => opening(unit, ready));
    const [chapters, setChapters] = useState<Record<ID, ID[]>>({});
    const [open, setOpen] = useState<ID | null>(null);
    const [minutes, setMinutes] = useState(unit.minutes);
    // The builder waits behind a button where the real test is one tap away.
    const [own, setOwn] = useState(Object.keys(unit.split).length === 0);
    const [negative, setNegative] = useState(unit.negative_mark);

    // The test as the circular sets it, when it says how many questions each subject has.
    const full = opening(unit, ready);
    const official = Object.keys(unit.split).length > 0 ? ready.filter((s) => full[s.id] > 0) : [];

    // What a subject can give: all of it, or only the chosen chapters.
    const has = (s: UnitSubject, ids = chapters[s.id] ?? []) =>
        ids.length ? s.chapters.reduce((n, c) => n + (ids.includes(c.id) ? (c.questions_count ?? 0) : 0), 0) : s.count;
    const picked = ready.filter((s) => (counts[s.id] ?? 0) > 0);
    const total = picked.reduce((n, s) => n + counts[s.id], 0);
    const room = max - total;
    const set = (s: UnitSubject, n: number, limit = has(s)) =>
        setCounts((now) => {
            const others = ready.reduce((sum, x) => sum + (x.id === s.id ? 0 : (now[x.id] ?? 0)), 0);
            return { ...now, [s.id]: Math.max(0, Math.min(Math.floor(n) || 0, limit, max - others)) };
        });
    const toggleChapter = (s: UnitSubject, id: ID) => {
        const was = chapters[s.id] ?? [];
        const ids = was.includes(id) ? was.filter((x) => x !== id) : [...was, id];
        setChapters({ ...chapters, [s.id]: ids });
        set(s, counts[s.id], has(s, ids));
    };
    const marks = [...new Set([0, 0.25, 0.5, 1, unit.negative_mark])].sort((a, b) => a - b);

    if (ready.length === 0) return <EmptyState icon="timer" text="এই ইউনিটের বিষয়গুলোর প্রশ্ন যোগ হচ্ছে।" />;

    const builder = () => (
        <>
            {official.length > 0 && <h2 className="text-lg font-semibold">নিজের মতো মক টেস্ট</h2>}
            <p className="text-sm text-mute">
                বিষয়ে টিক দাও, প্রতিটিতে কয়টি প্রশ্ন চাও বলো। সর্বোচ্চ {max}টি প্রশ্ন, প্রস্তুতির প্রশ্নভান্ডার থেকে।
            </p>
            <ul className="mt-4 space-y-2">
                {ready.map((s) => {
                    const n = counts[s.id] ?? 0;
                    const ids = chapters[s.id] ?? [];
                    const limit = Math.min(has(s), n + room);
                    return (
                        <li key={s.id} className={`card p-4 ${n > 0 ? 'border-pri' : ''}`}>
                            <div className="flex flex-wrap items-center gap-3">
                                <label className="flex min-w-0 flex-1 basis-44 cursor-pointer items-center gap-3">
                                    <input
                                        type="checkbox"
                                        className="size-5 shrink-0 accent-[var(--color-pri)]"
                                        checked={n > 0}
                                        disabled={n === 0 && room === 0}
                                        onChange={() => set(s, n > 0 ? 0 : 10)}
                                    />
                                    <span className="min-w-0">
                                        <span className="block leading-snug font-semibold">{s.name}</span>
                                        <span className="block text-sm text-mute">{has(s)}টি প্রশ্ন আছে</span>
                                    </span>
                                </label>
                                <div className="flex items-center gap-1.5">
                                    <button
                                        type="button"
                                        aria-label={`${s.name}: 5টি কমাও`}
                                        className={`grid size-11 place-items-center rounded-full bg-pri-soft text-xl font-bold text-pri disabled:opacity-40 ${ring}`}
                                        disabled={n === 0}
                                        onClick={() => set(s, n - 5)}
                                    >
                                        −
                                    </button>
                                    <input
                                        type="number"
                                        inputMode="numeric"
                                        aria-label={`${s.name}: প্রশ্নের সংখ্যা`}
                                        className="field w-18 text-center font-semibold"
                                        min={0}
                                        max={limit}
                                        value={n}
                                        onChange={(e) => set(s, Number(e.target.value))}
                                    />
                                    <button
                                        type="button"
                                        aria-label={`${s.name}: 5টি বাড়াও`}
                                        className={`grid size-11 place-items-center rounded-full bg-pri-soft text-xl font-bold text-pri disabled:opacity-40 ${ring}`}
                                        disabled={n >= limit}
                                        onClick={() => set(s, n + 5)}
                                    >
                                        +
                                    </button>
                                </div>
                            </div>
                            {n > 0 && (
                                <button
                                    type="button"
                                    aria-expanded={open === s.id}
                                    onClick={() => setOpen(open === s.id ? null : s.id)}
                                    className={`mt-2 min-h-10 text-sm font-medium text-pri hover:underline ${ring}`}
                                >
                                    {ids.length ? `${ids.length}টি অধ্যায় থেকে` : 'সব অধ্যায় থেকে'} (বদলাও)
                                </button>
                            )}
                            {n > 0 && open === s.id && (
                                <ul className="mt-1 grid gap-x-4 sm:grid-cols-2">
                                    {s.chapters
                                        .filter((c) => (c.questions_count ?? 0) > 0)
                                        .map((c) => (
                                            <li key={c.id}>
                                                <label className="flex min-h-11 cursor-pointer items-center gap-2.5 text-sm">
                                                    <input
                                                        type="checkbox"
                                                        className="size-4.5 shrink-0 accent-[var(--color-pri)]"
                                                        checked={ids.includes(c.id)}
                                                        onChange={() => toggleChapter(s, c.id)}
                                                    />
                                                    <span>
                                                        {c.name}{' '}
                                                        <span className="text-mute">({c.questions_count})</span>
                                                    </span>
                                                </label>
                                            </li>
                                        ))}
                                </ul>
                            )}
                        </li>
                    );
                })}
            </ul>

            <div className="card mt-4 grid gap-5 p-4 sm:grid-cols-2">
                <label className="block">
                    <span className="font-semibold">সময় (মিনিট)</span>
                    <input
                        type="number"
                        inputMode="numeric"
                        className="field mt-2"
                        min={5}
                        max={180}
                        value={minutes || ''}
                        onChange={(e) => setMinutes(Number(e.target.value))}
                        onBlur={() => setMinutes(Math.max(5, Math.min(180, Math.round(minutes) || 5)))}
                    />
                    <span className="mt-1 block text-sm text-mute">5 থেকে 180 মিনিট</span>
                </label>
                <fieldset>
                    <legend className="font-semibold">প্রতি ভুলে কত নম্বর কাটা</legend>
                    <div className="mt-2 flex flex-wrap gap-2">
                        {marks.map((m) => (
                            <button
                                key={m}
                                type="button"
                                aria-pressed={negative === m}
                                onClick={() => setNegative(m)}
                                className={`min-h-11 rounded-full border px-4 font-semibold ${ring} ${negative === m ? 'border-pri bg-pri text-pri-ink' : 'border-line bg-card'}`}
                            >
                                {m === 0 ? 'কাটা যাবে না' : m}
                            </button>
                        ))}
                    </div>
                </fieldset>
                <p className="text-sm text-mute sm:col-span-2">
                    শুরুর সংখ্যা, সময় ও নম্বর কাটার নিয়ম অনুশীলনের জন্য ধরা। আসল পরীক্ষার নিয়ম বিজ্ঞপ্তিতে দেখে নাও।
                </p>
            </div>

            <div data-bottom-bar className="sticky bottom-[calc(var(--tabbar)+0.75rem)] z-20 mt-4 lg:bottom-4">
                <button
                    type="button"
                    className="btn-pri w-full py-3 text-base shadow-lg"
                    disabled={busy || total === 0 || minutes < 5 || minutes > 180}
                    onClick={() =>
                        start({
                            mode: 'mock',
                            minutes,
                            negative_mark: negative,
                            parts: picked.map((s) => ({
                                subject_id: s.id,
                                count: counts[s.id],
                                chapter_ids: chapters[s.id] ?? [],
                            })),
                        })
                    }
                >
                    {total === 0 ? 'অন্তত একটি বিষয় বেছে নাও' : `মক টেস্ট শুরু করো: ${total}টি প্রশ্ন, ${minutes} মিনিট`}
                </button>
            </div>
        </>
    );

    return (
        <section className="mt-5" aria-label="নিজের মক টেস্ট">
            {official.length > 0 && (
                <div className="card mb-7 border-pri p-5">
                    <h2 className="text-lg font-semibold">আসল পরীক্ষার মতো পূর্ণ মক টেস্ট</h2>
                    <p className="mt-1 text-sm text-mute">
                        {official.map((s) => `${s.name} ${full[s.id]}`).join(', ')}। প্রতিটি ভুলে {unit.negative_mark} কাটা
                        যাবে।
                    </p>
                    <button
                        type="button"
                        className="btn-pri mt-4 w-full py-3"
                        disabled={busy}
                        onClick={() =>
                            start({
                                mode: 'mock',
                                minutes: unit.minutes,
                                negative_mark: unit.negative_mark,
                                parts: official.map((s) => ({
                                    subject_id: s.id,
                                    count: full[s.id],
                                    chapter_ids: [],
                                })),
                            })
                        }
                    >
                        পরীক্ষা শুরু করো: {official.reduce((n, s) => n + full[s.id], 0)}টি প্রশ্ন, {unit.minutes} মিনিট
                    </button>
                </div>
            )}
            {own ? (
                builder()
            ) : (
                <button type="button" className="btn-soft w-full py-3" onClick={() => setOwn(true)}>
                    নিজের মতো মক টেস্ট বানাও
                </button>
            )}
        </section>
    );
}
