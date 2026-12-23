import { Link, router } from '@inertiajs/react';
import { useEffect, useState } from 'react';
import { AIFailed, AIWaiting } from '@/components/AIHelp';
import MathText from '@/components/MathText';
import { say, t } from '@/lib/lang';
import AppLayout from '@/layouts/AppLayout';
import type { AITask } from '@/types';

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
    subject?: { name_en: string; name_bn: string };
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
                        title={t('Written by the AI just now; no teacher has checked it yet.')}
                    >
                        {t('AI-made, not yet checked')}
                    </span>
                ) : (
                    <span className="chip bg-ok-soft text-ok">{t('From the question bank')}</span>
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

export default function SnapShow({ snap, wait, problem }: { snap: Snap; wait: AITask | null; problem: string }) {
    const pending = snap.status === 'pending';
    useEffect(() => {
        if (!pending) return;
        const t = setTimeout(() => router.reload(), 3000);
        return () => clearTimeout(t);
    });

    return (
        <AppLayout title={t('Snap a question')}>
            <Link href="/snap" className="text-sm text-pri hover:underline">
                {t('← Snap another')}
            </Link>
            <div className="mt-3 grid gap-4 md:grid-cols-[220px_1fr]">
                <img
                    src={`/snap/${snap.id}/photo`}
                    alt={t('Your photo')}
                    className="max-h-72 rounded-lg border border-line"
                />
                <div>
                    {pending && <AIWaiting title={t('Reading your question…')} wait={wait} />}
                    {snap.status === 'failed' && (
                        <AIFailed
                            problem={problem}
                            text={
                                problem === 'photo'
                                    ? t(
                                          'We could not read a question in this photo. Try again with the page flat, in good light, and the question filling the picture.',
                                      )
                                    : t('Please try again in a minute.')
                            }
                        >
                            <Link href="/snap" className="btn-soft">
                                {t('Try again')}
                            </Link>
                        </AIFailed>
                    )}
                    {snap.status === 'done' && (
                        <article className="card p-4 text-sm">
                            {snap.chapter && (
                                <p className="text-xs text-mute">
                                    {t(
                                        '{0} · Chapter {1}: {2}',
                                        say(snap.subject?.name_en, snap.subject?.name_bn),
                                        snap.chapter.number,
                                        snap.chapter.name,
                                    )}
                                </p>
                            )}
                            <p className="mt-1 font-medium">
                                <MathText text={snap.read ?? ''} />
                            </p>
                            <h2 className="mt-4 font-semibold">{t('Step by step')}</h2>
                            <div className="mt-1 whitespace-pre-line">
                                <MathText text={snap.steps ?? ''} />
                            </div>
                            {snap.answer && (
                                <p className="mt-3 rounded-lg bg-ok-soft p-2">
                                    <b>{t('Answer')}:</b> <MathText text={snap.answer} />
                                </p>
                            )}
                        </article>
                    )}
                </div>
            </div>
            {snap.status === 'done' && (snap.similar?.length ?? 0) > 0 && (
                <>
                    <h2 className="mt-6 text-lg font-semibold">{t('Try three like it')}</h2>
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
