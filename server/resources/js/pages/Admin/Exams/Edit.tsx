import { Link, router, useForm } from '@inertiajs/react';
import { useState } from 'react';
import ExamDetails from '@/components/ExamDetails';
import MathText from '@/components/MathText';
import AdminLayout from '@/layouts/AdminLayout';
import type { Chapter, Exam, Subject, Track } from '@/types';

interface Item {
    id: number;
    position: number;
    question_id: number;
    stem: string;
    subject: string;
    chapter: string;
    difficulty: number;
    status: string;
}

export default function Edit({
    exam,
    starts_at,
    ends_at,
    questions,
    tracks,
    subjects,
    chapters,
    sittings,
    search,
    found,
    results,
    ended,
}: {
    exam: Exam;
    starts_at: string;
    ends_at: string;
    questions: Item[];
    tracks: Track[];
    subjects: Subject[];
    chapters: Chapter[];
    sittings: number;
    search: string;
    found: Item[];
    results: Sitting[] | null;
    ended: boolean;
}) {
    const base = `/admin/exams/${exam.id}`;
    const remove = (item: Item) => router.delete(`${base}/questions/${item.question_id}`, { preserveScroll: true });
    const move = (item: Item, position: number) =>
        router.put(`${base}/questions/${item.question_id}`, { position }, { preserveScroll: true });
    const destroy = () => {
        if (window.confirm(`Delete “${exam.title}”? This cannot be undone.`)) router.delete(base);
    };

    return (
        <AdminLayout title={exam.title}>
            <Link href="/admin/exams" className="text-sm text-mute hover:text-ink">
                ← Exams
            </Link>
            <div className="mt-2 flex flex-wrap items-center gap-3">
                <h1 className="min-w-0 flex-1 text-2xl font-bold">{exam.title}</h1>
                <span className={`chip ${exam.status === 'published' ? 'bg-ok-soft text-ok' : 'bg-line text-mute'}`}>
                    {exam.status === 'published' ? 'Published' : 'Draft'}
                </span>
                {sittings > 0 && <span className="text-sm text-mute">{sittings} students have sat it</span>}
            </div>

            <div className="mt-4 grid gap-6 xl:grid-cols-[minmax(0,1fr)_380px]">
                <div className="min-w-0 space-y-6">
                    <section>
                        <h2 className="mb-2 font-semibold">
                            Questions <span className="font-normal text-mute">({questions.length})</span>
                        </h2>
                        {sittings > 0 && (
                            <p className="mb-2 rounded-xl bg-warn-soft p-3 text-sm text-warn">
                                Students have already sat this exam. Changing questions now only affects new sittings.
                            </p>
                        )}
                        {questions.length === 0 ? (
                            <p className="card p-5 text-sm text-mute">
                                No questions yet. Pick some at random from chapters, or search for exact ones.
                            </p>
                        ) : (
                            <ol className="card divide-y divide-line">
                                {questions.map((q, i) => (
                                    <li key={q.id} className="flex gap-3 p-3">
                                        <span className="w-6 shrink-0 pt-0.5 text-right text-sm font-semibold text-mute">
                                            {i + 1}
                                        </span>
                                        <div className="min-w-0 flex-1">
                                            <p className="line-clamp-2 text-sm">
                                                <MathText text={q.stem} />
                                            </p>
                                            <p className="mt-0.5 text-xs text-mute">
                                                #{q.question_id} · {q.subject} · {q.chapter} · difficulty {q.difficulty}
                                                {q.status !== 'published' && (
                                                    <span className="text-bad"> · no longer published</span>
                                                )}
                                            </p>
                                        </div>
                                        <div className="flex shrink-0 items-start gap-1">
                                            <button
                                                className="btn-soft px-2 py-1"
                                                aria-label={`Move question ${i + 1} up`}
                                                disabled={i === 0}
                                                onClick={() => move(q, i - 1)}
                                            >
                                                ↑
                                            </button>
                                            <button
                                                className="btn-soft px-2 py-1"
                                                aria-label={`Move question ${i + 1} down`}
                                                disabled={i === questions.length - 1}
                                                onClick={() => move(q, i + 1)}
                                            >
                                                ↓
                                            </button>
                                            <button
                                                className="btn-soft px-2 py-1 text-bad"
                                                aria-label={`Remove question ${i + 1}`}
                                                onClick={() => remove(q)}
                                            >
                                                ✕
                                            </button>
                                        </div>
                                    </li>
                                ))}
                            </ol>
                        )}
                    </section>

                    <Results exam={exam} results={results ?? []} ended={ended} />

                    <section>
                        <h2 className="mb-2 font-semibold">Settings</h2>
                        <ExamDetails
                            initial={{
                                title: exam.title,
                                description: exam.description ?? '',
                                kind: exam.kind,
                                track_id: exam.track_id ?? '',
                                duration_minutes: exam.duration_minutes,
                                negative_mark: exam.negative_mark,
                                starts_at,
                                ends_at,
                                shuffle_questions: !!exam.shuffle_questions,
                                shuffle_options: !!exam.shuffle_options,
                                entry_minutes: exam.entry_minutes ?? 0,
                                one_device: !!exam.one_device,
                                status: exam.status,
                            }}
                            tracks={tracks}
                            action={base}
                            method="put"
                            submit="Save exam"
                        />
                        {sittings === 0 && (
                            <button className="mt-3 text-sm text-bad hover:underline" onClick={destroy}>
                                Delete this exam
                            </button>
                        )}
                    </section>
                </div>

                <aside className="space-y-6">
                    <RandomPicker base={base} subjects={subjects} chapters={chapters} />
                    <Search base={base} search={search} found={found} />
                </aside>
            </div>
        </AdminLayout>
    );
}

interface Sitting {
    user_id: number;
    name: string;
    contact: string | null;
    started_at: string;
    submitted_at: string | null;
    score: number;
    correct: number;
    wrong: number;
    exits: number;
}

/** Every sitting with its score and how often the student left the exam screen, and the merit list button. */
function Results({ exam, results, ended }: { exam: Exam; results: Sitting[]; ended: boolean }) {
    const publish = useForm({});
    const live = exam.kind === 'live';

    return (
        <section>
            <div className="mb-2 flex flex-wrap items-center gap-3">
                <h2 className="flex-1 font-semibold">Results ({results.length})</h2>
                {live && exam.merit_published_at && (
                    <span className="chip bg-ok-soft text-ok">
                        Merit list published {new Date(exam.merit_published_at).toLocaleString('en-GB')}
                    </span>
                )}
                {live && !exam.merit_published_at && (
                    <button
                        className="btn-pri py-1.5"
                        disabled={!ended || publish.processing}
                        title={ended ? '' : 'Available when the exam closes'}
                        onClick={() => {
                            if (
                                window.confirm(
                                    'Publish the merit list? Students see their ranks, and it cannot change.',
                                )
                            )
                                publish.post(`/admin/exams/${exam.id}/merit`, { preserveScroll: true });
                        }}
                    >
                        Publish merit list
                    </button>
                )}
            </div>
            {publish.errors && 'merit' in publish.errors && (
                <p className="mb-2 text-sm text-bad">{(publish.errors as Record<string, string>).merit}</p>
            )}
            {live && !exam.merit_published_at && (
                <p className="mb-2 text-xs text-mute">
                    Students see their answers when the exam closes, but no ranks until you publish the merit list.
                    Publishing freezes it.
                </p>
            )}
            {results.length === 0 ? (
                <p className="card p-4 text-sm text-mute">Nobody has sat it yet.</p>
            ) : (
                <div className="card overflow-x-auto">
                    <table className="w-full text-sm">
                        <thead className="text-left text-xs text-mute">
                            <tr>
                                <th className="p-2">Student</th>
                                <th className="p-2 text-right">Score</th>
                                <th className="p-2 text-right">Right / wrong</th>
                                <th className="p-2 text-right">Left the screen</th>
                                <th className="p-2">Finished</th>
                            </tr>
                        </thead>
                        <tbody>
                            {results.map((s) => (
                                <tr key={s.user_id} className="border-t border-line">
                                    <td className="p-2">
                                        {s.name}
                                        <span className="block text-xs text-mute">{s.contact}</span>
                                    </td>
                                    <td className="p-2 text-right">{s.score}</td>
                                    <td className="p-2 text-right">
                                        {s.correct} / {s.wrong}
                                    </td>
                                    <td className={`p-2 text-right ${s.exits >= 3 ? 'font-semibold text-bad' : ''}`}>
                                        {s.exits}
                                    </td>
                                    <td className="p-2 text-xs text-mute">
                                        {s.submitted_at ? new Date(s.submitted_at).toLocaleString('en-GB') : 'Not yet'}
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
            )}
        </section>
    );
}

function RandomPicker({ base, subjects, chapters }: { base: string; subjects: Subject[]; chapters: Chapter[] }) {
    const form = useForm<{ subject_ids: number[]; chapter_ids: number[]; difficulty: number; count: number }>({
        subject_ids: subjects.length ? [subjects[0].id] : [],
        chapter_ids: [],
        difficulty: 0,
        count: 10,
    });
    const { data, setData, errors, processing } = form;
    const shown = chapters.filter((c) => data.subject_ids.includes(c.subject_id));
    const toggle = (list: number[], id: number) => (list.includes(id) ? list.filter((x) => x !== id) : [...list, id]);

    return (
        <form
            className="card space-y-3 p-4"
            onSubmit={(e) => {
                e.preventDefault();
                form.post(`${base}/questions`, { preserveScroll: true });
            }}
        >
            <h2 className="font-semibold">Pick at random</h2>
            <p className="text-xs text-mute">Only published MCQs that are not in the exam already.</p>
            <div>
                <p className="label">Subjects</p>
                <div className="flex max-h-40 flex-wrap gap-1.5 overflow-y-auto">
                    {subjects.map((s) => (
                        <button
                            type="button"
                            key={s.id}
                            aria-pressed={data.subject_ids.includes(s.id)}
                            onClick={() => {
                                const next = toggle(data.subject_ids, s.id);
                                setData((d) => ({
                                    ...d,
                                    subject_ids: next,
                                    chapter_ids: d.chapter_ids.filter((c) =>
                                        chapters.some((ch) => ch.id === c && next.includes(ch.subject_id)),
                                    ),
                                }));
                            }}
                            className={`chip border ${data.subject_ids.includes(s.id) ? 'border-pri bg-pri-soft text-pri' : 'border-line text-mute'}`}
                        >
                            {s.name_en}
                        </button>
                    ))}
                </div>
                {errors.subject_ids && <p className="mt-1 text-sm text-bad">{errors.subject_ids}</p>}
            </div>
            {shown.length > 0 && (
                <div>
                    <p className="label">Chapters (none means all)</p>
                    <div className="max-h-48 space-y-1 overflow-y-auto rounded-lg border border-line p-2">
                        {shown.map((c) => (
                            <label key={c.id} className="flex items-center gap-2 text-sm">
                                <input
                                    type="checkbox"
                                    checked={data.chapter_ids.includes(c.id)}
                                    onChange={() => setData('chapter_ids', toggle(data.chapter_ids, c.id))}
                                />
                                <span className="min-w-0 flex-1 truncate">
                                    {c.number}. {c.name}
                                </span>
                                <span className="text-xs text-mute">{c.questions_count ?? 0}</span>
                            </label>
                        ))}
                    </div>
                </div>
            )}
            <div className="grid grid-cols-2 gap-2">
                <label className="text-sm">
                    <span className="label">Difficulty</span>
                    <select
                        className="field"
                        value={data.difficulty}
                        onChange={(e) => setData('difficulty', Number(e.target.value))}
                    >
                        <option value={0}>Any</option>
                        {[1, 2, 3, 4, 5].map((d) => (
                            <option key={d} value={d}>
                                {d}
                            </option>
                        ))}
                    </select>
                </label>
                <label className="text-sm">
                    <span className="label">How many</span>
                    <input
                        type="number"
                        min={1}
                        max={200}
                        className="field"
                        value={data.count}
                        onChange={(e) => setData('count', Number(e.target.value))}
                    />
                </label>
            </div>
            {errors.count && <p className="text-sm text-bad">{errors.count}</p>}
            <button className="btn-pri w-full" disabled={processing || data.subject_ids.length === 0}>
                Add {data.count} questions
            </button>
        </form>
    );
}

function Search({ base, search, found }: { base: string; search: string; found: Item[] }) {
    const [text, setText] = useState(search);
    const add = (q: Item) =>
        router.post(
            `${base}/questions`,
            { question_ids: [q.question_id] },
            { preserveScroll: true, preserveState: true },
        );

    return (
        <section className="card space-y-3 p-4">
            <h2 className="font-semibold">Add exact questions</h2>
            <form
                onSubmit={(e) => {
                    e.preventDefault();
                    router.get(
                        `${base}/edit`,
                        { search: text || undefined },
                        { preserveScroll: true, preserveState: true },
                    );
                }}
            >
                <input
                    className="field"
                    placeholder="Search text or #number…"
                    aria-label="Search questions"
                    value={text}
                    onChange={(e) => setText(e.target.value)}
                />
            </form>
            {search && found.length === 0 && <p className="text-sm text-mute">Nothing new matches “{search}”.</p>}
            <ul className="max-h-96 divide-y divide-line overflow-y-auto">
                {found.map((q) => (
                    <li key={q.question_id} className="flex gap-2 py-2">
                        <div className="min-w-0 flex-1">
                            <p className="line-clamp-2 text-sm">
                                <MathText text={q.stem} />
                            </p>
                            <p className="text-xs text-mute">
                                #{q.question_id} · {q.subject} · {q.chapter}
                            </p>
                        </div>
                        <button className="btn-soft shrink-0 px-2.5 py-1" onClick={() => add(q)}>
                            Add
                        </button>
                    </li>
                ))}
            </ul>
        </section>
    );
}
