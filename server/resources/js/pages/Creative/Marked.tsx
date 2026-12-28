import { Link, router } from '@inertiajs/react';
import { useEffect } from 'react';
import { AIFailed, AIWaiting } from '@/components/AIHelp';
import { type CQAnswerPart, CQPartResult, type CQPartInfo } from '@/components/CQMarks';
import { t } from '@/lib/lang';
import MathText from '@/components/MathText';
import PastExamBadges from '@/components/PastExamBadges';
import AppLayout from '@/layouts/AppLayout';
import type { AITask, PastExam } from '@/types';

export default function Marked({
    answer,
    question,
    image,
    parts,
    total,
    max,
    wait = null,
    problem = '',
    past_exams,
}: {
    answer: { id: ID; status: string };
    question: { id: ID; type: string; stem: string; parts: CQPartInfo[] };
    image: string | null;
    parts: CQAnswerPart[];
    total: number;
    max: number;
    past_exams?: PastExam[] | null;
    wait?: AITask | null;
    problem?: string;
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

            {pending && <AIWaiting title={t('Marking your answer…')} wait={wait} />}
            {answer.status === 'failed' && (
                <AIFailed problem={problem} text={t('We could not mark this answer. Please try again in a minute.')}>
                    <Link href={`/creative/${question.id}/answer`} className="btn-soft">
                        {t('Try again')}
                    </Link>
                </AIFailed>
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
                {past_exams && (
                    <p className="mb-2 flex flex-wrap gap-2">
                        <PastExamBadges exams={past_exams} />
                    </p>
                )}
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
