import { router, usePage } from '@inertiajs/react';
import { useState } from 'react';
import AppLayout from '@/layouts/AppLayout';
import ConceptCard from '@/components/ConceptCard';
import EmptyState from '@/components/EmptyState';
import Icon from '@/components/Icon';
import SubjectArt from '@/components/SubjectArt';
import type { Chapter, ChapterMastery, Subject, SubjectCard } from '@/types';

// The subjects kept for offline practice; /offline.html reads the same list.
const OFFLINE_KEY = 'prostuti.offline';

function savedOffline(): { slug: string; name: string; name_bn: string; at: number }[] {
    try {
        return JSON.parse(localStorage.getItem(OFFLINE_KEY) ?? '[]') as {
            slug: string;
            name: string;
            name_bn: string;
            at: number;
        }[];
    } catch {
        return [];
    }
}

// Colours of the mastery levels, from not started to mastered.
const levelStyle = [
    'border-line bg-card text-mute',
    'border-line bg-line text-ink',
    'border-warn bg-warn-soft text-ink',
    'border-pri bg-pri-soft text-pri',
    'border-ok bg-ok text-white',
];

const action =
    'flex flex-col items-center gap-1 rounded-xl bg-pri-soft px-2 py-2.5 text-center text-sm leading-tight font-semibold text-pri outline-none transition hover:bg-pri hover:text-pri-ink focus-visible:ring-2 focus-visible:ring-pri/40 disabled:pointer-events-none disabled:bg-line/60 disabled:text-mute sm:flex-row sm:justify-center sm:gap-2 sm:text-left';

export default function Show({
    subject,
    chapters,
    cards = [],
    mastery = {},
    levels = [],
}: {
    subject: Subject;
    chapters: Chapter[];
    cards?: SubjectCard[];
    mastery?: Record<number, ChapterMastery>;
    levels?: [string, string][];
}) {
    const [reading, setReading] = useState<number | null>(null);
    const [several, setSeveral] = useState(false);
    const [picked, setPicked] = useState<number[]>([]);
    const [count, setCount] = useState(10);
    const [busy, setBusy] = useState(false);
    const [offline, setOffline] = useState<'idle' | 'saving' | 'saved' | 'failed'>(() =>
        savedOffline().some((x) => x.slug === subject.slug) ? 'saved' : 'idle',
    );

    async function keepOffline() {
        setOffline('saving');
        try {
            const res = await fetch(`/api/v1/packs/${subject.slug}`);
            if (!res.ok) throw new Error(String(res.status));
            const list = savedOffline().filter((x) => x.slug !== subject.slug);
            list.push({ slug: subject.slug, name: subject.name_en, name_bn: subject.name_bn, at: Date.now() });
            localStorage.setItem(OFFLINE_KEY, JSON.stringify(list));
            setOffline('saved');
        } catch {
            setOffline('failed');
        }
    }
    const errors = usePage<{ errors: Record<string, string> }>().props.errors;
    const available = chapters.filter((c) => (c.questions_count ?? 0) > 0);
    const levelOf = (c: Chapter) => mastery[c.id]?.level ?? 0;
    const strong = chapters.filter((c) => levelOf(c) >= 3).length;
    // The first chapter that is not strong yet is where to go on.
    const next = available.find((c) => levelOf(c) < 3);

    const start = (data: Record<string, string | number | number[]>) =>
        router.post(
            '/tests',
            { subject_ids: [subject.id], ...data },
            { preserveScroll: true, onStart: () => setBusy(true), onFinish: () => setBusy(false) },
        );
    const practise = (chapterIds: number[]) => start({ mode: 'practice', chapter_ids: chapterIds, count });
    // A chapter test is timed, one minute a question, and shows the answers at the end.
    const test = (c: Chapter) => {
        const n = Math.max(5, Math.min(count, c.questions_count ?? 0));
        start({ mode: 'mock', chapter_ids: [c.id], count: n, minutes: n });
    };

    return (
        <AppLayout title={subject.name_en}>
            <section className="card p-5">
                <div className="flex items-center gap-4">
                    <SubjectArt slug={subject.slug} icon={subject.icon} className="h-18 w-24 shrink-0" />
                    <div className="min-w-0 flex-1">
                        <h1 className="text-2xl font-bold">{subject.name_en}</h1>
                        <p className="text-mute">{subject.name_bn}</p>
                    </div>
                </div>
                <div className="mt-4 h-2.5 overflow-hidden rounded-full bg-line" aria-hidden="true">
                    <div
                        className="h-full rounded-full bg-ok"
                        style={{ width: `${chapters.length ? Math.round((strong / chapters.length) * 100) : 0}%` }}
                    />
                </div>
                <p className="mt-1.5 text-sm text-mute">
                    {strong} of {chapters.length} chapters strong · {chapters.length}টির মধ্যে {strong}টি অধ্যায়ে ভালো
                </p>
                {next && (
                    <button
                        type="button"
                        className="btn-pri mt-4 w-full py-3 text-base sm:w-auto"
                        disabled={busy}
                        onClick={() => practise([next.id])}
                    >
                        {levelOf(next) === 0 ? 'Start' : 'Go on'}: {next.number}. {next.name}
                    </button>
                )}
                <div className="mt-4 flex flex-wrap items-center gap-2 border-t border-line pt-4">
                    <label className="text-sm text-mute" htmlFor="count">
                        Questions at a time · কয়টি প্রশ্ন
                    </label>
                    <select
                        id="count"
                        className="field w-auto"
                        value={count}
                        onChange={(e) => setCount(Number(e.target.value))}
                    >
                        {[5, 10, 20, 30].map((n) => (
                            <option key={n}>{n}</option>
                        ))}
                    </select>
                    <button
                        type="button"
                        className="btn-soft"
                        disabled={busy || available.length === 0}
                        onClick={() => practise([])}
                    >
                        Practise whole subject · পুরো বিষয়
                    </button>
                    <button
                        type="button"
                        className="btn-soft"
                        disabled={offline === 'saving'}
                        onClick={() => void keepOffline()}
                        title="Keep this subject's questions on this device to practise without internet"
                    >
                        {offline === 'saved'
                            ? '✓ Saved for offline · অফলাইনে আছে'
                            : offline === 'saving'
                              ? 'Saving…'
                              : offline === 'failed'
                                ? 'Could not save, try again'
                                : '⬇ Download for offline · অফলাইনে রাখো'}
                    </button>
                    {offline === 'saved' && (
                        <a href="/offline.html" className="text-sm text-pri hover:underline">
                            Practise offline
                        </a>
                    )}
                </div>
                {errors.subject_ids && <p className="mt-3 text-sm text-bad">{errors.subject_ids}</p>}
            </section>

            {chapters.length === 0 ? (
                <EmptyState
                    text="The chapters of this subject are being added."
                    bn="এই বিষয়ের অধ্যায়গুলো যোগ করা হচ্ছে।"
                    href="/dashboard"
                    action="Other subjects · অন্য বিষয়"
                />
            ) : (
                <>
                    <div className="mt-8 mb-3 flex flex-wrap items-center justify-between gap-2">
                        <h2 className="text-lg font-semibold">Chapters · অধ্যায়</h2>
                        {available.length > 1 && (
                            <button
                                type="button"
                                className="btn-soft"
                                aria-expanded={several}
                                onClick={() => {
                                    setSeveral(!several);
                                    setPicked([]);
                                }}
                            >
                                {several ? 'Cancel · বাতিল' : 'Practise several together · একসাথে কয়েকটি'}
                            </button>
                        )}
                    </div>
                    <ul className="space-y-3">
                        {chapters.map((c) => {
                            const empty = (c.questions_count ?? 0) === 0;
                            const own = cards.filter((k) => k.chapter_id === c.id);
                            const readable = own.length > 0 || !!c.sheet_updated_at;
                            const level = levelOf(c);
                            const score = Math.round(mastery[c.id]?.score ?? 0);

                            return (
                                <li key={c.id} className="card p-4">
                                    <div className="flex items-center gap-3">
                                        {several && (
                                            <input
                                                type="checkbox"
                                                aria-label={`Select ${c.name}`}
                                                disabled={empty}
                                                checked={picked.includes(c.id)}
                                                onChange={(e) =>
                                                    setPicked(
                                                        e.target.checked
                                                            ? [...picked, c.id]
                                                            : picked.filter((x) => x !== c.id),
                                                    )
                                                }
                                                className="size-5 shrink-0 accent-[var(--color-pri)]"
                                            />
                                        )}
                                        <span
                                            className={`grid size-11 shrink-0 place-items-center rounded-xl border font-bold ${levelStyle[level]}`}
                                        >
                                            {level === 4 ? '★' : c.number}
                                        </span>
                                        <div className="min-w-0 flex-1">
                                            <h3 className="font-semibold leading-snug">{c.name}</h3>
                                            <p className="text-sm text-mute">
                                                {empty
                                                    ? 'Questions coming soon · প্রশ্ন আসছে'
                                                    : `${levels[level]?.[0] ?? 'Not started'} · ${levels[level]?.[1] ?? ''} · ${c.questions_count} questions`}
                                            </p>
                                        </div>
                                        {level > 0 && (
                                            <span className="shrink-0 text-sm font-semibold text-mute">{score}%</span>
                                        )}
                                    </div>
                                    {level > 0 && (
                                        <div
                                            className="mt-3 h-1.5 overflow-hidden rounded-full bg-line"
                                            aria-hidden="true"
                                        >
                                            <div
                                                className={`h-full rounded-full ${level >= 3 ? 'bg-ok' : 'bg-warn'}`}
                                                style={{ width: `${score}%` }}
                                            />
                                        </div>
                                    )}
                                    {!several && (
                                        <div className="mt-3 grid grid-cols-3 gap-2">
                                            <button
                                                type="button"
                                                className={action}
                                                disabled={!readable}
                                                aria-expanded={reading === c.id}
                                                onClick={() => setReading(reading === c.id ? null : c.id)}
                                            >
                                                <Icon name="book" className="size-5" />
                                                <span>
                                                    Read<span className="block text-[13px] font-normal">পড়ো</span>
                                                </span>
                                            </button>
                                            <button
                                                type="button"
                                                className={action}
                                                disabled={empty || busy}
                                                onClick={() => practise([c.id])}
                                            >
                                                <Icon name="pen" className="size-5" />
                                                <span>
                                                    Practise
                                                    <span className="block text-[13px] font-normal">অনুশীলন</span>
                                                </span>
                                            </button>
                                            <button
                                                type="button"
                                                className={action}
                                                disabled={empty || busy}
                                                onClick={() => test(c)}
                                            >
                                                <Icon name="timer" className="size-5" />
                                                <span>
                                                    Test<span className="block text-[13px] font-normal">পরীক্ষা</span>
                                                </span>
                                            </button>
                                        </div>
                                    )}
                                    {!several && !readable && !empty && (
                                        <p className="mt-2 text-[13px] text-mute">
                                            Notes for this chapter are coming soon. · নোট শিগগিরই আসছে।
                                        </p>
                                    )}
                                    {!several && reading === c.id && (
                                        <div className="mt-4 space-y-3 border-t border-line pt-4">
                                            {c.sheet_updated_at && (
                                                <a
                                                    href={`/sheets/${c.id}`}
                                                    target="_blank"
                                                    rel="noreferrer"
                                                    className="btn-soft w-full"
                                                >
                                                    📄 Formula and summary sheet (PDF) · সূত্র শিট
                                                </a>
                                            )}
                                            {own.map((k) => (
                                                <ConceptCard key={k.id} card={k} title={k.topic} />
                                            ))}
                                        </div>
                                    )}
                                </li>
                            );
                        })}
                    </ul>
                    {several && (
                        <div className="sticky bottom-[calc(var(--tabbar)+0.75rem)] z-20 mt-4 lg:bottom-4">
                            <button
                                type="button"
                                className="btn-pri w-full py-3 text-base shadow-lg"
                                disabled={busy || picked.length === 0}
                                onClick={() => practise(picked)}
                            >
                                {picked.length === 0
                                    ? 'Tick the chapters you want · অধ্যায় বেছে নাও'
                                    : `Practise ${picked.length} chapter${picked.length > 1 ? 's' : ''} · অনুশীলন`}
                            </button>
                        </div>
                    )}
                </>
            )}
        </AppLayout>
    );
}
