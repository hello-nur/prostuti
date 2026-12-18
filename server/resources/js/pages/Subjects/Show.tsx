import { router } from '@inertiajs/react';
import { useState } from 'react';
import AppLayout from '@/layouts/AppLayout';
import ConceptCard from '@/components/ConceptCard';
import SubjectArt from '@/components/SubjectArt';
import type { Chapter, Subject, SubjectCard } from '@/types';

export default function Show({
    subject,
    chapters,
    cards = [],
}: {
    subject: Subject;
    chapters: Chapter[];
    cards?: SubjectCard[];
}) {
    const [revising, setRevising] = useState<number | null>(null);
    const [picked, setPicked] = useState<number[]>([]);
    const [count, setCount] = useState(10);
    const [busy, setBusy] = useState(false);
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
                <div className="flex items-center gap-2">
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
                                <span className="min-w-0 flex-1 text-sm">{c.name}</span>
                                <span className="shrink-0 text-xs text-mute">{c.questions_count ?? 0} Q</span>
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
