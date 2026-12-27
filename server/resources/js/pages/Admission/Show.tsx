import { Link, router, usePage } from '@inertiajs/react';
import { useState } from 'react';
import EmptyState from '@/components/EmptyState';
import Icon from '@/components/Icon';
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
interface PaperLink {
    id: ID;
    session: string | null;
    title: string | null;
    questions: number | null;
    source_name: string;
    link: string;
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
    links,
    papers,
    exams,
    today,
    max,
}: {
    unit: AdmissionUnit;
    fits: boolean;
    subjects: UnitSubject[];
    mastery: Record<ID, ChapterMastery>;
    links: PaperLink[];
    papers: OwnPaper[];
    exams: AdmissionExam[];
    today: string;
    max: number;
}) {
    const [tab, setTab] = useTab(['practice', 'papers', 'mock'] as const);
    const [busy, setBusy] = useState(false);
    const error = usePage<{ errors: Record<string, string> }>().props.errors.parts;
    const start = (set: Set) =>
        router.post(`/admission/${unit.slug}/attempts`, set, {
            preserveScroll: true,
            preserveState: true,
            onStart: () => setBusy(true),
            onFinish: () => setBusy(false),
        });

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
                            এই ইউনিটের পরীক্ষার তারিখ এখনো নিশ্চিত করা যায়নি। ভর্তি ওয়েবসাইটে দেখে নাও।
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
                        {unit.source_link && (
                            <>
                                {' '}
                                · বিষয়ের তালিকা{' '}
                                <a
                                    href={unit.source_link}
                                    target="_blank"
                                    rel="noopener noreferrer"
                                    className="font-medium text-pri hover:underline"
                                >
                                    আগের প্রশ্নপত্র
                                </a>{' '}
                                থেকে, সূত্র {unit.source_name}। এবারের নিয়ম বিজ্ঞপ্তিতে মিলিয়ে নাও।
                            </>
                        )}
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
                            ['mock', 'মক টেস্ট'],
                        ]}
                    />
                </div>
                {error && (
                    <p role="alert" className="mt-4 rounded-xl bg-bad-soft p-3 text-sm text-bad">
                        {error}
                    </p>
                )}
                {tab === 'practice' && <Practice subjects={subjects} mastery={mastery} busy={busy} start={start} />}
                {tab === 'papers' && <Papers links={links} papers={papers} />}
                {tab === 'mock' && <Mock unit={unit} subjects={subjects} max={max} busy={busy} start={start} />}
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

function Papers({ links, papers }: { links: PaperLink[]; papers: OwnPaper[] }) {
    const sessions = new Map<string, PaperLink[]>();
    for (const l of links) sessions.set(l.session ?? '', [...(sessions.get(l.session ?? '') ?? []), l]);

    if (links.length === 0 && papers.length === 0)
        return <EmptyState icon="list" text="এই ইউনিটের বিগত প্রশ্ন এখনো পাওয়া যায়নি। পেলে এখানে যোগ হবে।" />;

    return (
        <section className="mt-5" aria-label="বিগত প্রশ্ন">
            {papers.length > 0 && (
                <>
                    <h2 className="mb-3 text-lg font-semibold">প্রস্তুতিতেই পড়ো ও পরীক্ষা দাও</h2>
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
            {links.length > 0 && (
                <>
                    <h2 className="text-lg font-semibold">অন্য ওয়েবসাইটে সমাধানসহ</h2>
                    <p className="mt-1 mb-3 text-sm text-mute">
                        প্রশ্নগুলো নিচে নাম দেওয়া ওয়েবসাইটের। চাপলে সেখানেই নতুন পাতায় খুলবে। উত্তরে সন্দেহ হলে বই মিলিয়ে নাও।
                    </p>
                    <ul className="grid gap-2 sm:grid-cols-2">
                        {[...sessions].flatMap(([session, list]) =>
                            list.map((l) => (
                                <li key={l.id}>
                                    <a
                                        href={l.link}
                                        target="_blank"
                                        rel="noopener noreferrer"
                                        className={`card flex h-full items-center gap-3 p-4 hover:border-pri/60 ${ring}`}
                                    >
                                        <span className="min-w-0 flex-1">
                                            <span className="block font-semibold">
                                                {session ? `শিক্ষাবর্ষ ${session}` : l.title}
                                                {session && l.title && `, ${l.title}`}
                                            </span>
                                            <span className="block text-sm text-mute">
                                                {l.questions ? `${l.questions}টি প্রশ্ন · ` : ''}সূত্র: {l.source_name}
                                            </span>
                                        </span>
                                        <Icon name="external" className="size-5 shrink-0 text-mute" />
                                    </a>
                                </li>
                            )),
                        )}
                    </ul>
                </>
            )}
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
    const [counts, setCounts] = useState(() => share(unit.questions, ready));
    const [chapters, setChapters] = useState<Record<ID, ID[]>>({});
    const [open, setOpen] = useState<ID | null>(null);
    const [minutes, setMinutes] = useState(unit.minutes);
    const [negative, setNegative] = useState(unit.negative_mark);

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

    return (
        <section className="mt-5" aria-label="নিজের মক টেস্ট">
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
        </section>
    );
}
