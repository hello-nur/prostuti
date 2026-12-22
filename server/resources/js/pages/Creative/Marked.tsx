import { Link, router } from '@inertiajs/react';
import { useEffect } from 'react';
import { type CQAnswerPart, CQPartResult, type CQPartInfo } from '@/components/CQMarks';
import { t } from '@/lib/lang';
import MathText from '@/components/MathText';
import AppLayout from '@/layouts/AppLayout';

export default function Marked({
    answer,
    question,
    image,
    parts,
    total,
    max,
}: {
    answer: { id: number; status: string };
    question: { id: number; type: string; stem: string; parts: CQPartInfo[] };
    image: string | null;
    parts: CQAnswerPart[];
    total: number;
    max: number;
}) {
    const pending = answer.status === 'pending';
    useEffect(() => {
        if (!pending) return;
        const t = setTimeout(() => router.reload(), 3000);
        return () => clearTimeout(t);
    });
    const share = max ? total / max : 0;

    return (
        <AppLayout title={t('Your marked answer')}>
            <Link href={`/creative/${question.id}/answer`} className="text-sm text-pri hover:underline">
                {t('← Try again')}
            </Link>
            <h1 className="mt-2 text-2xl font-bold">{t('Your answer')}</h1>

            {pending && (
                <p className="card mt-4 p-4 text-sm">
                    <span className="mr-2 inline-block animate-spin">⏳</span>
                    {t('Marking your answer… this takes under a minute.')}
                </p>
            )}
            {answer.status === 'failed' && (
                <p className="card mt-4 p-4 text-sm">
                    {t(
                        "We could not mark this answer right now, and it does not count against today's limit. Please try again later.",
                    )}
                </p>
            )}
            {answer.status === 'marked' && (
                <div className="card mt-4 p-4">
                    <p className="text-3xl font-bold">
                        {total} <span className="text-lg text-mute">/ {max}</span>
                    </p>
                    <p className="mt-1 text-sm">
                        {share >= 0.8
                            ? t('Excellent work!')
                            : share >= 0.5
                              ? t('Good effort. Read what was missing below and you will get there.')
                              : t(
                                    'Every answer you write makes the next one better. Start with the part worth the fewest marks, compare it with the model answer, and try again.',
                                )}
                    </p>
                </div>
            )}

            <article className="card mt-4 p-5 text-sm">
                <MathText text={question.stem} />
                {image && (
                    <img
                        src={image}
                        alt={t('Picture for this question')}
                        className="mt-3 max-h-60 rounded-lg border border-line"
                    />
                )}
            </article>

            <ol className="mt-4 grid gap-3">
                {question.parts.map((p) => (
                    <CQPartResult
                        key={p.id}
                        info={p}
                        kind={question.type}
                        part={parts.find((x) => x.cq_part_id === p.id)}
                        answerId={answer.id}
                    />
                ))}
            </ol>
        </AppLayout>
    );
}
