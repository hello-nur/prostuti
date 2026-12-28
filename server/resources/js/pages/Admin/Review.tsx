import { siteName } from '@/lib/brand';
import { Link, router } from '@inertiajs/react';
import Pager from '@/components/Pager';
import { useCallback, useEffect, useState } from 'react';
import DuplicateList from '@/components/DuplicateList';
import QuestionCard from '@/components/QuestionCard';
import AdminLayout from '@/layouts/AdminLayout';
import type { Subject, Paginated } from '@/types';
import type { AdminQuestion, Duplicate } from '@/types/admin';

type Queued = AdminQuestion & { duplicates: Duplicate[] };

const letters = ['A', 'B', 'C', 'D'];

export default function Review({
    questions: page,
    filters,
    subjects,
    credit,
}: {
    questions: Paginated<Queued>;
    filters: { subject_id: ID };
    subjects: Subject[];
    credit: boolean;
}) {
    const [at, setAt] = useState(0);
    const [editing, setEditing] = useState(false);
    const questions = page.data;
    const current = questions[Math.min(at, questions.length - 1)];

    const setStatus = useCallback(
        (status: 'published' | 'rejected') => {
            if (!current) return;
            router.put(
                '/admin/question-statuses',
                { status, ids: [current.id] },
                { preserveScroll: true, onSuccess: () => setEditing(false) },
            );
        },
        [current],
    );

    useEffect(() => {
        const onKey = (e: KeyboardEvent) => {
            const target = e.target as HTMLElement;
            if (editing || ['INPUT', 'TEXTAREA', 'SELECT'].includes(target.tagName)) {
                if (e.key === 'Escape') setEditing(false);
                return;
            }
            if (e.metaKey || e.ctrlKey || e.altKey) return;
            switch (e.key.toLowerCase()) {
                case 'a':
                    setStatus('published');
                    break;
                case 'r':
                    setStatus('rejected');
                    break;
                case 'e':
                    if (current?.type === 'mcq') setEditing(true);
                    break;
                case 'j':
                case 'arrowdown':
                    setAt((n) => Math.min(n + 1, questions.length - 1));
                    break;
                case 'k':
                case 'arrowup':
                    setAt((n) => Math.max(n - 1, 0));
                    break;
                default:
                    return;
            }
            e.preventDefault();
        };
        window.addEventListener('keydown', onKey);
        return () => window.removeEventListener('keydown', onKey);
    }, [editing, current, questions.length, setStatus]);

    return (
        <AdminLayout title="Review queue">
            <div className="flex flex-wrap items-end justify-between gap-3">
                <div>
                    <h1 className="text-2xl font-bold">Review queue · যাচাইয়ের সারি</h1>
                    <p className="mt-1 text-sm text-mute">
                        {page.total} waiting in your subjects, oldest first. Keys: <kbd>A</kbd> approve, <kbd>R</kbd>{' '}
                        reject, <kbd>E</kbd> edit, <kbd>J</kbd>/<kbd>K</kbd> next and previous, <kbd>Esc</kbd> cancel.
                    </p>
                </div>
                <div className="flex flex-wrap items-center gap-3">
                    <select
                        className="field w-auto"
                        aria-label="Subject"
                        value={filters.subject_id || ''}
                        onChange={(e) =>
                            router.get('/admin/review', e.target.value ? { subject_id: e.target.value } : {})
                        }
                    >
                        <option value="">All my subjects</option>
                        {subjects.map((s) => (
                            <option key={s.id} value={s.id}>
                                {s.name_en}
                            </option>
                        ))}
                    </select>
                    <label className="flex items-center gap-2 text-sm">
                        <input
                            type="checkbox"
                            checked={credit}
                            onChange={(e) =>
                                router.put(
                                    '/admin/reviewer-credit',
                                    { show: e.target.checked },
                                    { preserveScroll: true },
                                )
                            }
                        />
                        Show students “Checked by” my name
                    </label>
                </div>
            </div>

            {!current ? (
                <p className="card mt-6 p-6 text-center text-mute">Nothing is waiting. Thank you! · সব যাচাই শেষ।</p>
            ) : (
                <div className="mt-6 grid gap-4 lg:grid-cols-[280px_1fr]">
                    <ol className="card max-h-[70vh] divide-y divide-line overflow-y-auto text-sm">
                        {questions.map((q, i) => (
                            <li key={q.id}>
                                <button
                                    type="button"
                                    onClick={() => {
                                        setAt(i);
                                        setEditing(false);
                                    }}
                                    className={`block w-full truncate px-3 py-2 text-left ${q.id === current.id ? 'bg-pri-soft text-pri' : 'hover:bg-pri-soft/40'}`}
                                >
                                    {q.duplicates.length > 0 && <span className="text-warn">● </span>}
                                    {q.stem}
                                </button>
                            </li>
                        ))}
                    </ol>
                    <div className="space-y-3">
                        <div className="card p-4">
                            {editing ? (
                                <QuickEdit q={current} onDone={() => setEditing(false)} />
                            ) : (
                                <QuestionCard q={current}>
                                    <p className="mt-2 text-xs text-mute">
                                        Written by {current.creator?.name ?? siteName} ·{' '}
                                        {new Date(current.created_at).toLocaleDateString()}
                                    </p>
                                </QuestionCard>
                            )}
                        </div>
                        {!editing && (
                            <div className="flex flex-wrap gap-2">
                                <button type="button" className="btn-pri" onClick={() => setStatus('published')}>
                                    Approve (A)
                                </button>
                                {current.type === 'mcq' ? (
                                    <button type="button" className="btn-soft" onClick={() => setEditing(true)}>
                                        Edit (E)
                                    </button>
                                ) : (
                                    <Link href={`/admin/questions/${current.id}/edit`} className="btn-soft">
                                        Edit
                                    </Link>
                                )}
                                <button
                                    type="button"
                                    className="btn-soft text-bad"
                                    onClick={() => setStatus('rejected')}
                                >
                                    Reject (R)
                                </button>
                            </div>
                        )}
                        <DuplicateList questionId={current.id} duplicates={current.duplicates} canReview />
                    </div>
                </div>
            )}
            <Pager page={page} />
        </AdminLayout>
    );
}

function QuickEdit({ q, onDone }: { q: AdminQuestion; onDone: () => void }) {
    const [stem, setStem] = useState(q.stem);
    const [options, setOptions] = useState((q.options ?? []).map((o) => o.text));
    const [correct, setCorrect] = useState(
        Math.max(
            0,
            (q.options ?? []).findIndex((o) => o.is_correct),
        ),
    );
    const [explanation, setExplanation] = useState(q.explanation ?? '');
    const [errors, setErrors] = useState<Record<string, string>>({});

    const save = () =>
        router.put(
            `/admin/questions/${q.id}`,
            {
                type: q.type,
                subject_id: q.subject_id,
                chapter_id: q.chapter_id,
                topic_id: q.topic_id,
                stem,
                options,
                correct,
                explanation,
                difficulty: q.difficulty_set ? q.difficulty : 0,
                status: 'review',
                source_note: q.source_note,
                sources: (q.sources ?? []).map((s) => ({
                    exam: s.exam,
                    board: s.board ?? '',
                    year: s.year ?? 0,
                    institution: s.institution ?? '',
                    unit: s.unit ?? '',
                })),
            },
            { preserveScroll: true, onSuccess: onDone, onError: setErrors },
        );

    return (
        <div className="space-y-2">
            <textarea className="field" rows={3} value={stem} onChange={(e) => setStem(e.target.value)} autoFocus />
            {options.map((o, i) => (
                <label key={i} className="flex items-center gap-2 text-sm">
                    <input type="radio" checked={correct === i} onChange={() => setCorrect(i)} />
                    <span className="w-4 font-semibold">{letters[i]}</span>
                    <input
                        className="field"
                        value={o}
                        onChange={(e) => setOptions(options.map((x, j) => (j === i ? e.target.value : x)))}
                    />
                </label>
            ))}
            <textarea
                className="field"
                rows={2}
                placeholder="Explanation"
                value={explanation}
                onChange={(e) => setExplanation(e.target.value)}
            />
            {Object.values(errors).map((e) => (
                <p key={e} className="text-sm text-bad">
                    {e}
                </p>
            ))}
            <div className="flex gap-2">
                <button type="button" className="btn-pri" onClick={save}>
                    Save
                </button>
                <button type="button" className="btn-soft" onClick={onDone}>
                    Cancel (Esc)
                </button>
            </div>
        </div>
    );
}
