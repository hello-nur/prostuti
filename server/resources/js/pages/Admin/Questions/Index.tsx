import { Link, router, usePage } from '@inertiajs/react';
import Pager from '@/components/Pager';
import { useState } from 'react';
import PublishAll, { type Publish, type Publishable } from '@/components/PublishAll';
import QuestionCard from '@/components/QuestionCard';
import AdminLayout from '@/layouts/AdminLayout';
import type { ChapterChoice, Paginated, SharedProps, SubjectChoice } from '@/types';
import type { AdminQuestion } from '@/types/admin';

interface Filters {
    status: string;
    type: string;
    flag: string;
    subject_id: ID;
    chapter_id: ID;
    origin: string;
    pack_id?: ID;
    search: string;
    board: string;
    year: number;
    exam: string;
    difficulty: number;
    curriculum: string;
    /** The version, bn or en, that questions still lack. */
    missing: string;
}

interface Props {
    questions: Paginated<AdminQuestion>;
    filters: Filters;
    /** What publishing every match would do. It is null when the filter is not for drafts or questions in review. */
    publishable: Publishable | null;
    publishes: Publish[];
    subjects: SubjectChoice[];
    chapters: ChapterChoice[];
    statuses: string[];
    sources: {
        boards: string[] | null;
        years: number[] | null;
        exams: string[] | null;
    };
    curricula: string[] | null;
}

const statusName: Record<string, string> = {
    published: 'Students can see (published)',
    review: 'Waiting for a check (review)',
    draft: 'Not finished (draft)',
    hidden: 'Hidden after reports',
    rejected: 'Sent back (rejected)',
};

/** The filters that are in use. */
const used = (filters: Filters) =>
    Object.fromEntries(Object.entries(filters).filter(([, v]) => v !== '' && v !== 0 && v != null));

export default function Index({
    questions,
    filters,
    publishable,
    publishes,
    subjects,
    chapters,
    statuses,
    sources,
    curricula,
}: Props) {
    const user = usePage<SharedProps>().props.auth.user!;
    const [selected, setSelected] = useState<ID[]>([]);
    const [search, setSearch] = useState(filters.search ?? '');

    const apply = (changes: Partial<Filters>) => {
        router.get('/admin/questions', used({ ...filters, ...changes }), {
            preserveState: true,
            replace: true,
        });
        setSelected([]);
    };
    const setStatus = (status: string) =>
        router.put(
            '/admin/question-statuses',
            { status, ids: selected },
            { preserveScroll: true, onSuccess: () => setSelected([]) },
        );
    const subjectChapters = chapters.filter((c) => c.subject_id === filters.subject_id);
    const moreUsed = [
        filters.type,
        filters.flag,
        filters.origin,
        filters.pack_id,
        filters.difficulty,
        filters.curriculum,
        filters.missing,
        filters.exam,
        filters.board,
        filters.year,
    ].filter(Boolean).length;
    const reviewQueue = filters.status === 'review';

    return (
        <AdminLayout title={reviewQueue ? 'Review queue' : 'All questions'}>
            <div className="flex flex-wrap items-center justify-between gap-3">
                <h1 className="text-2xl font-bold">
                    {reviewQueue ? 'Review queue · যাচাইয়ের সারি' : 'All questions · সব প্রশ্ন'}
                </h1>
                <Link href="/admin/questions/create" className="btn-pri">
                    Add question
                </Link>
            </div>
            {reviewQueue && (
                <p className="mt-1 text-sm text-mute">
                    Check each question and its answer. Publish the correct ones; edit or reject the rest. Students only
                    see published questions.
                </p>
            )}

            <div className="card mt-4 p-4">
                <div className="grid gap-3 md:grid-cols-3">
                    <form
                        role="search"
                        className="md:col-span-3"
                        onSubmit={(e) => {
                            e.preventDefault();
                            apply({ search });
                        }}
                    >
                        <input
                            type="search"
                            className="field"
                            aria-label="Search the words of a question"
                            placeholder="Search the words of a question, then press Enter"
                            value={search}
                            onChange={(e) => setSearch(e.target.value)}
                        />
                    </form>
                    <select
                        className="field"
                        value={filters.subject_id || ''}
                        onChange={(e) => apply({ subject_id: e.target.value, chapter_id: '' })}
                        aria-label="Subject"
                    >
                        <option value="">All subjects</option>
                        {subjects.map((s) => (
                            <option key={s.id} value={s.id}>
                                {s.name_en} ({s.slug})
                            </option>
                        ))}
                    </select>
                    <select
                        className="field"
                        value={filters.chapter_id || ''}
                        disabled={!filters.subject_id}
                        onChange={(e) => apply({ chapter_id: e.target.value })}
                        aria-label="Chapter"
                    >
                        <option value="">All chapters</option>
                        {subjectChapters.map((c) => (
                            <option key={c.id} value={c.id}>
                                {c.number}. {c.name}
                            </option>
                        ))}
                    </select>
                    <select
                        className="field"
                        value={filters.status ?? ''}
                        onChange={(e) => apply({ status: e.target.value })}
                        aria-label="Status"
                    >
                        <option value="">Any status</option>
                        {statuses.map((s) => (
                            <option key={s} value={s}>
                                {statusName[s] ?? s}
                            </option>
                        ))}
                    </select>
                </div>
                <details className="mt-3" open={moreUsed > 0}>
                    <summary className="inline-flex min-h-9 items-center rounded-lg text-sm font-semibold text-pri">
                        More filters{moreUsed > 0 && ` (${moreUsed} on)`}
                    </summary>
                    <div className="mt-2 grid gap-3 md:grid-cols-3">
                        <select
                            className="field"
                            value={filters.type ?? ''}
                            onChange={(e) => apply({ type: e.target.value })}
                            aria-label="Type"
                        >
                            <option value="">All types</option>
                            <option value="mcq">MCQ only</option>
                            <option value="cq">Creative (CQ) only</option>
                            <option value="structured">Structured (O/A Level) only</option>
                        </select>
                        <select
                            className="field"
                            value={filters.flag ?? ''}
                            onChange={(e) => apply({ flag: e.target.value })}
                            aria-label="Answer statistics"
                        >
                            <option value="">Any answer rate</option>
                            <option value="too_easy">Almost everyone right</option>
                            <option value="too_hard">Almost everyone wrong</option>
                            <option value="strong_wrong">Strong students get it wrong</option>
                        </select>
                        <select
                            className="field"
                            value={filters.origin ?? ''}
                            onChange={(e) => apply({ origin: e.target.value })}
                            aria-label="Source"
                        >
                            <option value="">All sources</option>
                            {['manual', 'ai', 'import', 'bank', 'board'].map((o) => (
                                <option key={o}>{o}</option>
                            ))}
                        </select>
                        <select
                            className="field"
                            value={filters.difficulty || ''}
                            onChange={(e) => apply({ difficulty: Number(e.target.value) })}
                            aria-label="Difficulty"
                        >
                            <option value="">Any difficulty</option>
                            {[1, 2, 3, 4, 5].map((d) => (
                                <option key={d} value={d}>
                                    Difficulty {d}
                                </option>
                            ))}
                        </select>
                        <select
                            className="field"
                            value={filters.curriculum ?? ''}
                            onChange={(e) => apply({ curriculum: e.target.value })}
                            aria-label="Curriculum"
                        >
                            <option value="">Any curriculum</option>
                            {(curricula ?? []).map((c) => (
                                <option key={c} value={c}>
                                    Curriculum {c}
                                </option>
                            ))}
                        </select>
                        <select
                            className="field"
                            value={filters.missing ?? ''}
                            onChange={(e) => apply({ missing: e.target.value })}
                            aria-label="Version"
                        >
                            <option value="">Any version</option>
                            <option value="bn">No Bangla version yet</option>
                            <option value="en">No English version yet</option>
                        </select>
                        <select
                            className="field"
                            value={filters.exam ?? ''}
                            onChange={(e) => apply({ exam: e.target.value })}
                            aria-label="Past exam"
                        >
                            <option value="">Any past exam</option>
                            {(sources.exams ?? []).map((x) => (
                                <option key={x}>{x}</option>
                            ))}
                        </select>
                        <select
                            className="field"
                            value={filters.board ?? ''}
                            onChange={(e) => apply({ board: e.target.value })}
                            aria-label="Board"
                        >
                            <option value="">Any board</option>
                            {(sources.boards ?? []).map((b) => (
                                <option key={b}>{b}</option>
                            ))}
                        </select>
                        <select
                            className="field"
                            value={filters.year || ''}
                            onChange={(e) => apply({ year: Number(e.target.value) })}
                            aria-label="Year"
                        >
                            <option value="">Any year</option>
                            {(sources.years ?? []).map((y) => (
                                <option key={y} value={y}>
                                    {y}
                                </option>
                            ))}
                        </select>
                    </div>
                </details>
                {Object.values(filters).some(Boolean) && (
                    <Link href="/admin/questions" className="mt-2 inline-block text-sm font-semibold text-pri">
                        Clear all filters
                    </Link>
                )}
            </div>

            {user.can_review && questions.data.length > 0 && (
                <div className="mt-4 flex flex-wrap items-center gap-2 text-sm">
                    <label className="flex items-center gap-2">
                        <input
                            type="checkbox"
                            checked={selected.length === questions.data.length}
                            onChange={(e) => setSelected(e.target.checked ? questions.data.map((q) => q.id) : [])}
                            className="accent-[var(--color-pri)]"
                        />
                        Select all on this page
                    </label>
                    {selected.length > 0 && (
                        <>
                            <span className="text-mute">{selected.length} selected:</span>
                            <button className="btn-pri py-1.5" onClick={() => setStatus('published')}>
                                Publish
                            </button>
                            <button className="btn-soft py-1.5" onClick={() => setStatus('hidden')}>
                                Hide
                            </button>
                            <button className="btn-soft py-1.5 text-bad" onClick={() => setStatus('rejected')}>
                                Reject
                            </button>
                        </>
                    )}
                </div>
            )}

            <PublishAll
                key={JSON.stringify(filters)}
                publishable={publishable}
                publishes={publishes}
                filters={used(filters)}
            />

            <section data-list>
                <p className="mt-4 text-sm text-mute">{questions.total} questions</p>
                <Pager page={questions} keepState className="mt-3" />
                <ul className="mt-3 space-y-3">
                    {questions.data.map((q) => (
                        <li key={q.id} className="card flex gap-3 p-4">
                            {user.can_review && (
                                <input
                                    type="checkbox"
                                    aria-label={`Select question ${q.id}`}
                                    checked={selected.includes(q.id)}
                                    onChange={(e) =>
                                        setSelected(
                                            e.target.checked ? [...selected, q.id] : selected.filter((x) => x !== q.id),
                                        )
                                    }
                                    className="mt-1 size-4 accent-[var(--color-pri)]"
                                />
                            )}
                            <QuestionCard q={q}>
                                <div className="mt-3 flex flex-wrap gap-2">
                                    <Link href={`/admin/questions/${q.id}/edit`} className="btn-soft py-1.5">
                                        Edit
                                    </Link>
                                    {user.can_review && q.status !== 'published' && (
                                        <button
                                            className="btn-pri py-1.5"
                                            onClick={() =>
                                                router.put(
                                                    '/admin/question-statuses',
                                                    { status: 'published', ids: [q.id] },
                                                    { preserveScroll: true },
                                                )
                                            }
                                        >
                                            Publish
                                        </button>
                                    )}
                                    {user.can_review && q.status === 'review' && (
                                        <button
                                            className="btn-soft py-1.5 text-bad"
                                            onClick={() =>
                                                router.put(
                                                    '/admin/question-statuses',
                                                    { status: 'rejected', ids: [q.id] },
                                                    { preserveScroll: true },
                                                )
                                            }
                                        >
                                            Reject
                                        </button>
                                    )}
                                </div>
                            </QuestionCard>
                        </li>
                    ))}
                </ul>
                {questions.data.length === 0 && (
                    <p className="card mt-2 p-6 text-center text-mute">No questions match. Try fewer filters.</p>
                )}

                <Pager page={questions} keepState />
            </section>
        </AdminLayout>
    );
}
