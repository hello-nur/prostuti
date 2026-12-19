import { router } from '@inertiajs/react';
import { useState } from 'react';
import AppLayout from '@/layouts/AppLayout';
import ConceptCard from '@/components/ConceptCard';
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
    const [revising, setRevising] = useState<number | null>(null);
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
    const available = chapters.filter((c) => (c.questions_count ?? 0) > 0);

    function practise(chapterIds: number[]) {
        router.post(
            '/tests',
            { mode: 'practice', subject_ids: [subject.id], chapter_ids: chapterIds, count },
            { onStart: () => setBusy(true), onFinish: () => setBusy(false) },
        );
    }

    return (
        <AppLayout title={subject.name_en}>
            <div className="flex flex-wrap items-end justify-between gap-4">
                <div className="flex items-center gap-3">
                    <SubjectArt slug={subject.slug} icon={subject.icon} className="h-18 w-24" />
                    <div>
                        <h1 className="text-2xl font-bold">{subject.name_en}</h1>
                        <p className="text-mute">{subject.name_bn}</p>
                    </div>
                </div>
                <div className="flex flex-wrap items-center gap-2">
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
                    <label className="text-sm text-mute" htmlFor="count">
                        Questions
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
                        className="btn-pri"
                        disabled={busy || available.length === 0}
                        onClick={() => practise(picked)}
                    >
                        {picked.length
                            ? `Practise ${picked.length} chapter${picked.length > 1 ? 's' : ''}`
                            : 'Practise whole subject'}
                    </button>
                </div>
            </div>

            <section className="mt-6" aria-labelledby="map">
                <h2 id="map" className="font-semibold">
                    Your chapter map · অধ্যায়ের মানচিত্র
                </h2>
                <ol className="mt-3 grid grid-cols-6 gap-2 sm:grid-cols-10">
                    {chapters.map((c) => {
                        const level = mastery[c.id]?.level ?? 0;
                        return (
                            <li key={c.id}>
                                <button
                                    type="button"
                                    title={`${c.number}. ${c.name}: ${levels[level]?.[0] ?? ''}`}
                                    aria-label={`Chapter ${c.number}, ${levels[level]?.[0] ?? ''}`}
                                    disabled={(c.questions_count ?? 0) === 0 || busy}
                                    onClick={() => practise([c.id])}
                                    className={`grid aspect-square w-full place-items-center rounded-lg border text-sm font-semibold ${levelStyle[level]}`}
                                >
                                    {level === 4 ? '★' : c.number}
                                </button>
                            </li>
                        );
                    })}
                </ol>
                <ul className="mt-2 flex flex-wrap gap-3 text-xs text-mute">
                    {levels.map((l, i) => (
                        <li key={l[0]} className="flex items-center gap-1">
                            <span className={`inline-block size-3 rounded border ${levelStyle[i]}`} />
                            {l[0]} · {l[1]}
                        </li>
                    ))}
                </ul>
            </section>

            <p className="mt-6 mb-2 text-sm text-mute">
                Tick chapters to practise them together, or tap a chapter to start right away.
            </p>
            <ul className="card divide-y divide-line">
                {chapters.map((c) => {
                    const empty = (c.questions_count ?? 0) === 0;
                    const chapterCards = cards.filter((k) => k.chapter_id === c.id);
                    return (
                        <li key={c.id} className="p-3">
                            <div className="flex items-center gap-3">
                                <input
                                    type="checkbox"
                                    aria-label={`Select ${c.name}`}
                                    disabled={empty}
                                    checked={picked.includes(c.id)}
                                    onChange={(e) =>
                                        setPicked(
                                            e.target.checked ? [...picked, c.id] : picked.filter((x) => x !== c.id),
                                        )
                                    }
                                    className="size-4 accent-[var(--color-pri)]"
                                />
                                <span className="w-7 shrink-0 text-sm text-mute">{c.number}</span>
                                <span className="min-w-0 flex-1 text-sm">
                                    {c.name}
                                    {mastery[c.id] && (
                                        <span
                                            className={`ml-2 rounded-full border px-2 py-0.5 text-xs ${levelStyle[mastery[c.id].level]}`}
                                        >
                                            {levels[mastery[c.id].level]?.[0]} · {Math.round(mastery[c.id].score)}%
                                        </span>
                                    )}
                                </span>
                                <span className="shrink-0 text-xs text-mute">{c.questions_count ?? 0} Q</span>
                                {c.sheet_updated_at && (
                                    <a
                                        href={`/sheets/${c.id}`}
                                        target="_blank"
                                        rel="noreferrer"
                                        className="shrink-0 text-xs text-pri hover:underline"
                                        title="Formula and summary sheet (PDF) · সূত্র শিট"
                                    >
                                        📄 Sheet
                                    </a>
                                )}
                                <button
                                    className="btn-soft shrink-0 px-3 py-1.5"
                                    disabled={empty || busy}
                                    onClick={() => practise([c.id])}
                                >
                                    Practise
                                </button>
                            </div>
                            {chapterCards.length > 0 && (
                                <div className="mt-2 ml-14">
                                    <button
                                        type="button"
                                        className="text-xs font-medium text-pri hover:underline"
                                        aria-expanded={revising === c.id}
                                        onClick={() => setRevising(revising === c.id ? null : c.id)}
                                    >
                                        📖 Revise {chapterCards.length} concept card{chapterCards.length > 1 ? 's' : ''}{' '}
                                        · রিভাইস
                                    </button>
                                    {revising === c.id && (
                                        <div className="mt-2 space-y-3">
                                            {chapterCards.map((k) => (
                                                <ConceptCard key={k.id} card={k} title={k.topic} />
                                            ))}
                                        </div>
                                    )}
                                </div>
                            )}
                        </li>
                    );
                })}
            </ul>
        </AppLayout>
    );
}
