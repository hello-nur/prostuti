import { Link, router } from '@inertiajs/react';
import { useEffect } from 'react';
import { AIFailed, AIWaiting } from '@/components/AIHelp';
import AppLayout from '@/layouts/AppLayout';
import type { AITask } from '@/types';
import { say, t } from '@/lib/lang';

interface Writing {
    id: number;
    task: number;
    essay: string;
    words: number;
    status: string;
    bands: { task: number; coherence: number; lexical: number; grammar: number; overall: number } | null;
    feedback_en: string | null;
    feedback_bn: string | null;
    question?: { stem: string };
}

export default function Result({
    writing: w,
    wait,
    problem,
}: {
    writing: Writing;
    wait: AITask | null;
    problem: string;
}) {
    useEffect(() => {
        if (w.status !== 'pending') return;
        const t = setTimeout(() => router.reload(), 3000);
        return () => clearTimeout(t);
    }, [w.status]);
    const rows = w.bands
        ? [
              [w.task === 1 ? 'Task Achievement' : 'Task Response', w.bands.task],
              ['Coherence and Cohesion', w.bands.coherence],
              ['Lexical Resource', w.bands.lexical],
              ['Grammatical Range and Accuracy', w.bands.grammar],
          ]
        : [];

    return (
        <AppLayout title={t('IELTS Writing result')}>
            <Link href="/ielts/writing" className="text-sm text-mute hover:text-ink">
                {t('← IELTS Writing')}
            </Link>
            <h1 className="mt-2 text-2xl font-bold">{t('Task {0} · {1} words', w.task, w.words)}</h1>
            {w.status === 'pending' && <AIWaiting title={t('Scoring your answer…')} wait={wait} />}
            {w.status === 'failed' && (
                <AIFailed
                    problem={problem}
                    text={t('The AI could not score this answer. Please try again in a minute.')}
                >
                    <Link href="/ielts/writing" className="btn-soft">
                        {t('Try again')}
                    </Link>
                </AIFailed>
            )}
            {w.bands && (
                <section className="card mt-6 p-5">
                    <p className="text-center">
                        <span className="text-sm text-mute">{t('Estimated overall band')}</span>
                        <span className="block text-5xl font-bold text-pri">{w.bands.overall}</span>
                    </p>
                    <dl className="mt-4 grid gap-2 sm:grid-cols-2">
                        {rows.map(([name, band]) => (
                            <div key={name} className="flex justify-between rounded-lg bg-bg p-3 text-sm">
                                <dt>{name}</dt>
                                <dd className="font-semibold">{band}</dd>
                            </div>
                        ))}
                    </dl>
                    {w.feedback_en && (
                        <p className="mt-4 text-sm whitespace-pre-line">{say(w.feedback_en, w.feedback_bn)}</p>
                    )}
                    <p className="mt-3 text-xs text-mute">
                        {t('Practice guidance from AI, not an official IELTS score.')}
                    </p>
                </section>
            )}
            <details className="card mt-4 p-4 text-sm">
                <summary className="cursor-pointer font-medium">{t('Your answer and the task')}</summary>
                <p className="mt-2 text-mute whitespace-pre-line">{w.question?.stem}</p>
                <p className="mt-3 whitespace-pre-line">{w.essay}</p>
            </details>
        </AppLayout>
    );
}
