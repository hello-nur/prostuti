import { router } from '@inertiajs/react';
import { usePages } from '@/components/Pager';
import { useState } from 'react';
import EmptyState from '@/components/EmptyState';
import { pick, say, t } from '@/lib/lang';
import AppLayout from '@/layouts/AppLayout';

interface Topic {
    topic_id: ID;
    name: string;
    month: string;
    subject_id: ID;
    subject: string;
    subject_bn: string;
    questions: number;
}

export default function CurrentAffairs({ topics, setSize }: { topics: Topic[]; setSize: number }) {
    const { shown, pager } = usePages(topics, 12);
    const [busy, setBusy] = useState(false);

    function practise(t: Topic) {
        router.post(
            '/tests',
            {
                mode: 'practice',
                subject_ids: [t.subject_id],
                topic_ids: [t.topic_id],
                count: Math.min(setSize, t.questions),
            },
            { onStart: () => setBusy(true), onFinish: () => setBusy(false) },
        );
    }

    return (
        <AppLayout title={t('Current affairs')}>
            <h1 className="text-2xl font-bold">{t('Current affairs')}</h1>
            <p className="mt-1 text-sm text-mute">
                {t(
                    'Each month’s news for BCS, bank and other job exams, with a practice set of up to {0} questions.',
                    setSize,
                )}
            </p>
            {topics.length === 0 ? (
                <EmptyState
                    icon="megaphone"
                    text={t('No months yet for your group. Current affairs are for job exams.')}
                    href="/dashboard#subjects"
                    action={t('Practise a chapter')}
                />
            ) : (
                <ul className="card mt-6 divide-y divide-line">
                    {shown.map((topic) => (
                        <li key={topic.topic_id} className="flex flex-wrap items-center gap-3 p-4">
                            <span className="min-w-0 flex-1">
                                <span className="block font-semibold">{pick(topic.name)}</span>
                                <span className="text-sm text-mute">
                                    {t('{0} · {1} questions', say(topic.subject, topic.subject_bn), topic.questions)}
                                </span>
                            </span>
                            <button
                                className="btn-pri"
                                disabled={busy || topic.questions === 0}
                                onClick={() => practise(topic)}
                            >
                                {t('Practise {0}', Math.min(setSize, topic.questions))}
                            </button>
                        </li>
                    ))}
                </ul>
            )}
            {pager}
        </AppLayout>
    );
}
