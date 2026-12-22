import { router } from '@inertiajs/react';
import { useState } from 'react';
import EmptyState from '@/components/EmptyState';
import AppLayout from '@/layouts/AppLayout';

interface Topic {
    topic_id: number;
    name: string;
    month: string;
    subject_id: number;
    subject: string;
    questions: number;
}

export default function CurrentAffairs({ topics, setSize }: { topics: Topic[]; setSize: number }) {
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
        <AppLayout title="Current affairs">
            <h1 className="text-2xl font-bold">Current affairs · সাম্প্রতিক বিষয়াবলি</h1>
            <p className="mt-1 text-sm text-mute">
                Each month’s news for BCS, bank and other job exams, with a practice set of up to {setSize} questions.
            </p>
            {topics.length === 0 ? (
                <EmptyState
                    icon="megaphone"
                    text="No months yet for your group. Current affairs are for job exams."
                    bn="তোমার বিভাগের জন্য এখনো কিছু নেই। এটি চাকরির পরীক্ষার জন্য।"
                    href="/dashboard#subjects"
                    action="Practise a chapter · অনুশীলন করো"
                />
            ) : (
                <ul className="card mt-6 divide-y divide-line">
                    {topics.map((t) => (
                        <li key={t.topic_id} className="flex flex-wrap items-center gap-3 p-4">
                            <span className="min-w-0 flex-1">
                                <span className="block font-semibold">{t.name}</span>
                                <span className="text-sm text-mute">
                                    {t.subject} · {t.questions} questions
                                </span>
                            </span>
                            <button
                                className="btn-pri"
                                disabled={busy || t.questions === 0}
                                onClick={() => practise(t)}
                            >
                                Practise {Math.min(setSize, t.questions)} · অনুশীলন
                            </button>
                        </li>
                    ))}
                </ul>
            )}
        </AppLayout>
    );
}
