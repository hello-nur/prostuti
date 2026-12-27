import { Link, router } from '@inertiajs/react';
import { usePages } from '@/components/Pager';
import { useState } from 'react';
import QuestionCard from '@/components/QuestionCard';
import AdminLayout from '@/layouts/AdminLayout';
import type { AdminQuestion } from '@/types/admin';

interface Sample {
    id: number;
    question_id: number;
    month: string;
    verdict: string;
    note: string | null;
    checked_at: string | null;
    question: AdminQuestion;
    track?: { name_en: string } | null;
    first_reviewer?: { name: string } | null;
    second_reviewer?: { name: string } | null;
}

export default function Quality({
    pending,
    disagreements,
    counts,
    canDraw,
}: {
    pending: Sample[];
    disagreements: Sample[];
    counts: { verdict: string; n: number }[];
    canDraw: boolean;
}) {
    const count = (v: string) => counts.find((c) => c.verdict === v)?.n ?? 0;

    const { shown, pager } = usePages(disagreements, 10);

    return (
        <AdminLayout title="Second check">
            <div className="flex flex-wrap items-end justify-between gap-3">
                <div>
                    <h1 className="text-2xl font-bold">Second check · দ্বিতীয় যাচাই</h1>
                    <p className="mt-1 max-w-2xl text-sm text-mute">
                        Each month a share of every group's published questions comes back for a second reviewer. Check
                        the ones another reviewer approved. This month: {count('pending')} waiting, {count('agree')}{' '}
                        agreed, {count('disagree')} disagreed.
                    </p>
                </div>
                {canDraw && (
                    <button type="button" className="btn-soft" onClick={() => router.post('/admin/quality')}>
                        Draw this month's sample now
                    </button>
                )}
            </div>

            <h2 className="mt-6 mb-2 font-semibold">Waiting for you ({pending.length})</h2>
            {pending.length === 0 && <p className="card p-4 text-sm text-mute">Nothing to check right now.</p>}
            <div className="space-y-3">
                {pending.map((s) => (
                    <Check key={s.id} sample={s} />
                ))}
            </div>

            <section data-list>
                <h2 className="mt-8 mb-2 font-semibold">Disagreements ({disagreements.length})</h2>
                {disagreements.length === 0 && <p className="card p-4 text-sm text-mute">No disagreements.</p>}
                <ul className="space-y-3">
                    {shown.map((s) => (
                        <li key={s.id} className="card p-4">
                            <QuestionCard q={s.question}>
                                <p className="mt-2 text-sm">
                                    <span className="font-semibold text-bad">{s.second_reviewer?.name}:</span> {s.note}
                                </p>
                                <p className="text-xs text-mute">
                                    Approved by {s.first_reviewer?.name ?? 'unknown'} · {s.track?.name_en} ·{' '}
                                    <Link href={`/admin/questions/${s.question_id}/edit`} className="text-pri">
                                        Open the question
                                    </Link>
                                </p>
                            </QuestionCard>
                        </li>
                    ))}
                </ul>
                {pager}
            </section>
        </AdminLayout>
    );
}

function Check({ sample }: { sample: Sample }) {
    const [note, setNote] = useState('');
    const [errors, setErrors] = useState<Record<string, string>>({});
    const send = (verdict: 'agree' | 'disagree') =>
        router.put(`/admin/quality/${sample.id}`, { verdict, note }, { preserveScroll: true, onError: setErrors });

    return (
        <div className="card p-4">
            <QuestionCard q={sample.question}>
                <p className="mt-1 text-xs text-mute">
                    Approved by {sample.first_reviewer?.name ?? 'unknown'} · {sample.track?.name_en}
                </p>
            </QuestionCard>
            <div className="mt-3 flex flex-wrap items-start gap-2">
                <button type="button" className="btn-pri" onClick={() => send('agree')}>
                    Agree · ঠিক আছে
                </button>
                <input
                    className="field max-w-md flex-1"
                    placeholder="What is wrong? (needed to disagree)"
                    value={note}
                    onChange={(e) => setNote(e.target.value)}
                />
                <button type="button" className="btn-soft text-bad" onClick={() => send('disagree')}>
                    Disagree
                </button>
            </div>
            {Object.values(errors).map((e) => (
                <p key={e} className="mt-1 text-sm text-bad">
                    {e}
                </p>
            ))}
        </div>
    );
}
