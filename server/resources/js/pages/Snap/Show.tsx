import { Link, router } from '@inertiajs/react';
import { useEffect, useState } from 'react';
import MathText from '@/components/MathText';
import AppLayout from '@/layouts/AppLayout';

interface Item {
    question_id?: number;
    stem: string;
    options: string[];
    answer: number;
    explanation?: string;
    unreviewed: boolean;
}

interface Snap {
    id: number;
    status: string;
    read: string | null;
    steps: string | null;
    answer: string | null;
    similar: Item[] | null;
    subject?: { name_en: string };
    chapter?: { number: number; name: string };
}

const letters = ['ক', 'খ', 'গ', 'ঘ'];

function Practice({ item, n }: { item: Item; n: number }) {
    const [picked, setPicked] = useState<number | null>(null);

    return (
        <li className="card p-4 text-sm">
            <p className="flex flex-wrap items-center gap-2">
                <b>{n}.</b>
                <MathText text={item.stem} />
                {item.unreviewed ? (
                    <span
                        className="chip bg-warn-soft text-warn"
                        title="Written by the AI just now; no teacher has checked it yet."
                    >
                        AI-made, not yet checked · যাচাই করা হয়নি
                    </span>
                ) : (
                    <span className="chip bg-ok-soft text-ok">From the question bank · প্রশ্ন ব্যাংক</span>
                )}
            </p>
            <ol className="mt-2 grid gap-2 sm:grid-cols-2">
                {item.options.map((o, i) => {
                    const done = picked !== null;
                    const tone =
                        done && i === item.answer
                            ? 'border-ok bg-ok-soft'
                            : done && i === picked
                              ? 'border-bad bg-bad/10'
                              : 'border-line';
                    return (
                        <li key={i}>
                            <button
                                type="button"
                                disabled={done}
                                onClick={() => setPicked(i)}
                                className={`w-full rounded-lg border px-3 py-2 text-left ${tone}`}
                            >
                                <span className="mr-2 font-semibold text-mute">{letters[i]}</span>
                                <MathText text={o} />
                            </button>
                        </li>
                    );
                })}
            </ol>
            {picked !== null && item.explanation && (
                <p className="mt-2 text-mute">
                    💡 <MathText text={item.explanation} />
                </p>
            )}
        </li>
    );
}

export default function SnapShow({ snap }: { snap: Snap }) {
    const pending = snap.status === 'pending';
    useEffect(() => {
        if (!pending) return;
        const t = setTimeout(() => router.reload(), 3000);
        return () => clearTimeout(t);
    });

    return (
        <AppLayout title="Snap a question">
            <Link href="/snap" className="text-sm text-pri hover:underline">
                ← Snap another
            </Link>
            <div className="mt-3 grid gap-4 md:grid-cols-[220px_1fr]">
                <img
                    src={`/snap/${snap.id}/photo`}
                    alt="Your photo"
                    className="max-h-72 rounded-lg border border-line"
                />
                <div>
                    {pending && (
                        <p className="card p-4 text-sm">
                            <span className="mr-2 inline-block animate-spin">⏳</span>Reading your question… · তোমার প্রশ্ন
                            পড়া হচ্ছে…
                        </p>
                    )}
                    {snap.status === 'failed' && (
                        <p className="card p-4 text-sm">
                            We could not read a question in this photo. Try again with the page flat, in good light, and
                            the question filling the picture. It does not count against today's limit.
                        </p>
                    )}
                    {snap.status === 'done' && (
                        <article className="card p-4 text-sm">
                            {snap.chapter && (
                                <p className="text-xs text-mute">
                                    {snap.subject?.name_en} · Chapter {snap.chapter.number}: {snap.chapter.name}
                                </p>
                            )}
                            <p className="mt-1 font-medium">
                                <MathText text={snap.read ?? ''} />
                            </p>
                            <h2 className="mt-4 font-semibold">Step by step · ধাপে ধাপে</h2>
                            <div className="mt-1 whitespace-pre-line">
                                <MathText text={snap.steps ?? ''} />
                            </div>
                            {snap.answer && (
                                <p className="mt-3 rounded-lg bg-ok-soft p-2">
                                    <b>Answer · উত্তর:</b> <MathText text={snap.answer} />
                                </p>
                            )}
                        </article>
                    )}
                </div>
            </div>
            {snap.status === 'done' && (snap.similar?.length ?? 0) > 0 && (
                <>
                    <h2 className="mt-6 text-lg font-semibold">Try three like it · একই রকম তিনটি</h2>
                    <ol className="mt-2 grid gap-3">
                        {snap.similar?.map((it, i) => (
                            <Practice key={i} item={it} n={i + 1} />
                        ))}
                    </ol>
                </>
            )}
        </AppLayout>
    );
}
