import { Link, router, useForm } from '@inertiajs/react';
import AdminLayout from '@/layouts/AdminLayout';
import type { Chapter, Subject } from '@/types';
import type { AdminQuestion, Report } from '@/types/admin';
import { reasonText, statusTone } from '@/types/admin';

interface Props {
    question: AdminQuestion | null;
    reports?: Report[];
    subjects: Subject[];
    chapters: Chapter[];
    statuses: string[];
}

const letters = ['A', 'B', 'C', 'D'];

export default function Edit({ question, reports = [], subjects, chapters, statuses }: Props) {
    const correct = question ? question.options.findIndex((o) => o.is_correct) : 0;
    const form = useForm({
        subject_id: question?.subject_id ?? 0,
        chapter_id: question?.chapter_id ?? 0,
        stem: question?.stem ?? '',
        options: question ? question.options.map((o) => o.text) : ['', '', '', ''],
        correct: correct < 0 ? 0 : correct,
        explanation: question?.explanation ?? '',
        difficulty: question?.difficulty ?? 3,
        status: question?.status ?? (statuses.includes('published') ? 'published' : 'review'),
        source_note: question?.source_note ?? '',
    });
    const subjectChapters = chapters.filter((c) => c.subject_id === Number(form.data.subject_id));
    const err = form.errors as Record<string, string | undefined>;

    const save = (e: React.FormEvent) => {
        e.preventDefault();
        if (question) form.put(`/admin/questions/${question.id}`, { preserveScroll: true });
        else form.post('/admin/questions');
    };

    return (
        <AdminLayout title={question ? `Question #${question.id}` : 'New question'}>
            <div className="mb-4 flex flex-wrap items-center gap-3">
                <Link href="/admin/questions" className="text-sm text-mute hover:text-ink">
                    ← Questions
                </Link>
                <h1 className="text-2xl font-bold">{question ? `Question #${question.id}` : 'New question'}</h1>
                {question && <span className={`chip ${statusTone[question.status]}`}>{question.status}</span>}
            </div>

            <div className="grid gap-6 xl:grid-cols-[1fr_340px]">
                <form onSubmit={save} className="card space-y-5 p-5">
                    <div className="grid gap-4 sm:grid-cols-2">
                        <div>
                            <label className="label" htmlFor="subject">
                                Subject
                            </label>
                            <select
                                id="subject"
                                className="field"
                                value={form.data.subject_id || ''}
                                onChange={(e) =>
                                    form.setData({ ...form.data, subject_id: Number(e.target.value), chapter_id: 0 })
                                }
                            >
                                <option value="">Choose…</option>
                                {subjects.map((s) => (
                                    <option key={s.id} value={s.id}>
                                        {s.name_en} ({s.slug})
                                    </option>
                                ))}
                            </select>
                            {err.subject_id && <p className="mt-1 text-sm text-bad">{err.subject_id}</p>}
                        </div>
                        <div>
                            <label className="label" htmlFor="chapter">
                                Chapter
                            </label>
                            <select
                                id="chapter"
                                className="field"
                                value={form.data.chapter_id || ''}
                                onChange={(e) => form.setData('chapter_id', Number(e.target.value))}
                            >
                                <option value="">Choose…</option>
                                {subjectChapters.map((c) => (
                                    <option key={c.id} value={c.id}>
                                        {c.number}. {c.name}
                                    </option>
                                ))}
                            </select>
                            {err.chapter_id && <p className="mt-1 text-sm text-bad">{err.chapter_id}</p>}
                        </div>
                    </div>

                    <div>
                        <label className="label" htmlFor="stem">
                            Question
                        </label>
                        <textarea
                            id="stem"
                            rows={4}
                            className="field"
                            value={form.data.stem}
                            onChange={(e) => form.setData('stem', e.target.value)}
                        />
                        {err.stem && <p className="mt-1 text-sm text-bad">{err.stem}</p>}
                    </div>

                    <fieldset>
                        <legend className="label">Options (tick the correct one)</legend>
                        <div className="space-y-2">
                            {form.data.options.map((text, i) => (
                                <div key={i} className="flex items-center gap-2">
                                    <input
                                        type="radio"
                                        name="correct"
                                        aria-label={`Option ${letters[i]} is correct`}
                                        checked={form.data.correct === i}
                                        onChange={() => form.setData('correct', i)}
                                        className="size-4 accent-[var(--color-ok)]"
                                    />
                                    <span className="w-5 text-sm font-semibold text-mute">{letters[i]}</span>
                                    <input
                                        className={`field ${form.data.correct === i ? 'border-ok' : ''}`}
                                        value={text}
                                        onChange={(e) =>
                                            form.setData(
                                                'options',
                                                form.data.options.map((o, j) => (j === i ? e.target.value : o)),
                                            )
                                        }
                                    />
                                </div>
                            ))}
                        </div>
                        {(err.options ||
                            err['options.0'] ||
                            err['options.1'] ||
                            err['options.2'] ||
                            err['options.3']) && <p className="mt-1 text-sm text-bad">Fill in all four options.</p>}
                    </fieldset>

                    <div>
                        <label className="label" htmlFor="explanation">
                            Explanation <span className="font-normal text-mute">(shown after answering)</span>
                        </label>
                        <textarea
                            id="explanation"
                            rows={2}
                            className="field"
                            value={form.data.explanation}
                            onChange={(e) => form.setData('explanation', e.target.value)}
                        />
                    </div>

                    <div className="grid gap-4 sm:grid-cols-3">
                        <div>
                            <label className="label" htmlFor="difficulty">
                                Difficulty
                            </label>
                            <select
                                id="difficulty"
                                className="field"
                                value={form.data.difficulty}
                                onChange={(e) => form.setData('difficulty', Number(e.target.value))}
                            >
                                {[1, 2, 3, 4, 5].map((d) => (
                                    <option key={d} value={d}>
                                        {['', 'Very easy', 'Easy', 'Board standard', 'Hard', 'Admission level'][d]}
                                    </option>
                                ))}
                            </select>
                        </div>
                        <div>
                            <label className="label" htmlFor="status">
                                Status
                            </label>
                            <select
                                id="status"
                                className="field"
                                value={form.data.status}
                                onChange={(e) => form.setData('status', e.target.value)}
                            >
                                {statuses.map((s) => (
                                    <option key={s}>{s}</option>
                                ))}
                            </select>
                        </div>
                        <div>
                            <label className="label" htmlFor="source">
                                Source <span className="font-normal text-mute">(e.g. Dhaka Board 2024)</span>
                            </label>
                            <input
                                id="source"
                                className="field"
                                value={form.data.source_note}
                                onChange={(e) => form.setData('source_note', e.target.value)}
                            />
                        </div>
                    </div>

                    <div className="flex flex-wrap justify-between gap-2">
                        <button className="btn-pri" disabled={form.processing}>
                            {question ? 'Save changes' : 'Save question'}
                        </button>
                        {question && (
                            <button
                                type="button"
                                className="btn-soft text-bad"
                                onClick={() =>
                                    window.confirm('Delete this question for good?') &&
                                    router.delete(`/admin/questions/${question.id}`)
                                }
                            >
                                Delete
                            </button>
                        )}
                    </div>
                </form>

                {question && (
                    <aside className="space-y-4">
                        <div className="card p-4 text-sm">
                            <h2 className="font-semibold">Details</h2>
                            <dl className="mt-2 space-y-1 text-mute">
                                <div>Source: {question.origin}</div>
                                <div>Written by: {question.creator?.name ?? 'Prostuti'}</div>
                                <div>
                                    Answered {question.answered_count} times
                                    {question.answered_count > 0 &&
                                        `, ${Math.round((question.correct_count / question.answered_count) * 100)}% correct`}
                                </div>
                                {question.examiner_note && <div className="text-ok">{question.examiner_note}</div>}
                            </dl>
                        </div>
                        <div className="card p-4 text-sm">
                            <h2 className="font-semibold">Reports ({reports.length})</h2>
                            {reports.length === 0 && <p className="mt-2 text-mute">No reports.</p>}
                            <ul className="mt-2 space-y-2">
                                {reports.map((r) => (
                                    <li key={r.id} className="rounded-lg bg-bg p-2">
                                        <span className="font-medium">{reasonText[r.reason] ?? r.reason}</span>{' '}
                                        <span className="text-xs text-mute">({r.status})</span>
                                        {r.note && <p className="mt-1 text-mute">“{r.note}”</p>}
                                        <p className="text-xs text-mute">{r.user?.name ?? 'App user'}</p>
                                    </li>
                                ))}
                            </ul>
                        </div>
                    </aside>
                )}
            </div>
        </AdminLayout>
    );
}
