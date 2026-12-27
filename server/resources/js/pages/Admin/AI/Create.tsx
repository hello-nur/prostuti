import { Link, router, useForm } from '@inertiajs/react';
import { Fragment, useEffect, useRef, useState } from 'react';
import {
    batchFocus,
    batchSeconds,
    batchTitle,
    CallTable,
    focusNames,
    isWorking,
    Spinner,
    StatusChip,
} from '@/components/AIBatchParts';
import { dateText } from '@/components/format';
import AdminLayout from '@/layouts/AdminLayout';
import type { AIBatch, AIBatchStatus, ChapterChoice, Paginated, SubjectChoice } from '@/types';

interface ClassChoice {
    slug: string;
    name: string;
    level: string;
    /** The slugs of its subjects. */
    subjects: string[];
}

interface AskedYear {
    chapter_id: ID;
    year: number;
    topics: number;
}

const everything = 'all';

export default function Create({
    classes,
    subjects,
    chapters,
    batches,
    asked,
    year,
    configured,
}: {
    classes: ClassChoice[];
    subjects: SubjectChoice[];
    chapters: ChapterChoice[];
    batches: Paginated<AIBatch>;
    /** How many topics the saved board papers of each year asked, by chapter. */
    asked: AskedYear[];
    /** The current year. */
    year: number;
    configured: boolean;
}) {
    const form = useForm({
        subject_id: '',
        chapter_id: '',
        count: 10,
        difficulty: 3,
        language: 'en',
        focus: 'mixed',
        year_from: 0,
        year_to: 0,
    });
    const [className, setClassName] = useState('');
    const chosen = classes.find((c) => c.slug === className);
    const classSubjects = chosen
        ? chosen.subjects.flatMap((slug) => subjects.filter((s) => s.slug === slug))
        : className === everything
          ? subjects
          : [];
    const levels = [...new Set(classes.map((c) => c.level))];
    const { focus, year_from: from, year_to: to } = form.data;
    const topics = asked
        .filter((a) => a.chapter_id === form.data.chapter_id && (!from || (a.year >= from && a.year <= to)))
        .reduce((n, a) => n + a.topics, 0);
    const subjectChapters = chapters.filter((c) => c.subject_id === form.data.subject_id);
    const [expanded, setExpanded] = useState<ID | null>(null);
    const working = batches.data.filter(isWorking).length;
    const finished = useFinishedBatches(batches.data);

    useEffect(() => {
        if (working === 0) return;
        const id = setInterval(() => router.reload({ only: ['batches', 'alerts'] }), 5000);
        return () => clearInterval(id);
    }, [working]);

    return (
        <AdminLayout title="AI questions">
            <div className="flex flex-wrap items-start justify-between gap-3">
                <div>
                    <h1 className="text-2xl font-bold">Write questions with AI</h1>
                    <p className="mt-1 max-w-2xl text-sm text-mute">
                        The AI writes new questions for a chapter, avoiding ones already in the bank. A second AI solves
                        each one on its own; only questions where both agree go to the{' '}
                        <Link href="/admin/questions?status=review" className="text-pri hover:underline">
                            review queue
                        </Link>
                        . You still check and publish them.
                    </p>
                </div>
                <Link href="/admin/saved" className="btn-soft py-2">
                    ★ Saved questions
                </Link>
            </div>
            {!configured && (
                <p className="card mt-4 border-warn bg-warn-soft p-4 text-sm text-warn">
                    No AI key is set on the server. Add GROQ_API_KEY or GEMINI_API_KEY to the server's .env file and
                    restart it.
                </p>
            )}

            <form
                className="card mt-4 grid gap-4 p-4 md:grid-cols-5"
                onSubmit={(e) => {
                    e.preventDefault();
                    form.post('/admin/ai', { preserveScroll: true });
                }}
            >
                <label className="text-sm md:col-span-5">
                    Class or exam
                    <select
                        className="field mt-1"
                        value={className}
                        onChange={(e) => {
                            setClassName(e.target.value);
                            form.setData({ ...form.data, subject_id: '', chapter_id: '' });
                        }}
                    >
                        <option value="">Choose a class or exam first…</option>
                        {levels.map((level) => (
                            <optgroup key={level} label={level}>
                                {classes
                                    .filter((c) => c.level === level)
                                    .map((c) => (
                                        <option key={c.slug} value={c.slug}>
                                            {c.name === level || c.name.startsWith('Class ')
                                                ? c.name
                                                : `${level} · ${c.name}`}
                                        </option>
                                    ))}
                            </optgroup>
                        ))}
                        <option value={everything}>All subjects</option>
                    </select>
                </label>
                <select
                    className="field md:col-span-2"
                    aria-label="Subject"
                    disabled={!className}
                    value={form.data.subject_id || ''}
                    onChange={(e) =>
                        form.setData({
                            ...form.data,
                            subject_id: e.target.value,
                            chapter_id: '',
                        })
                    }
                >
                    <option value="">Subject…</option>
                    {classSubjects.map((s) => (
                        <option key={s.id} value={s.id}>
                            {s.name_en}
                            {!chosen && ` (${s.slug})`}
                        </option>
                    ))}
                </select>
                <select
                    className="field md:col-span-3"
                    aria-label="Chapter"
                    disabled={!form.data.subject_id}
                    value={form.data.chapter_id || ''}
                    onChange={(e) => form.setData('chapter_id', e.target.value)}
                >
                    <option value="">Chapter…</option>
                    {subjectChapters.map((c) => (
                        <option key={c.id} value={c.id}>
                            {c.number}. {c.name}
                        </option>
                    ))}
                </select>
                <label className="text-sm md:col-span-3">
                    Kind of questions
                    <select
                        className="field mt-1"
                        value={focus}
                        onChange={(e) =>
                            form.setData({
                                ...form.data,
                                focus: e.target.value,
                                ...(e.target.value === 'mixed' && { year_from: 0, year_to: 0 }),
                            })
                        }
                    >
                        {Object.entries(focusNames).map(([value, name]) => (
                            <option key={value} value={value}>
                                {name}
                            </option>
                        ))}
                    </select>
                </label>
                {focus !== 'mixed' && (
                    <label className="text-sm md:col-span-2">
                        Exam years to follow
                        <select
                            className="field mt-1"
                            value={`${from}-${to}`}
                            onChange={(e) => {
                                const [first, last] = e.target.value.split('-').map(Number);
                                form.setData({ ...form.data, year_from: first, year_to: last });
                            }}
                        >
                            <option value="0-0">Any year</option>
                            <option value={`${year}-${year}`}>Current year ({year})</option>
                            <option value={`${year - 2}-${year}`}>Last 3 years</option>
                            <option value={`${year - 4}-${year}`}>Last 5 years</option>
                            {Array.from({ length: 10 }, (_, i) => year - 1 - i).map((y) => (
                                <option key={y} value={`${y}-${y}`}>
                                    {y}
                                </option>
                            ))}
                        </select>
                    </label>
                )}
                {focus !== 'mixed' && form.data.chapter_id && (
                    <p className="text-sm text-mute md:col-span-5">
                        {topics > 0
                            ? 'The AI writes new questions on the topics that saved board papers of these years asked in this chapter.'
                            : 'No board papers are saved for this chapter and these years, so the AI chooses the topics from what it knows about the exam. Check them with more care.'}
                    </p>
                )}
                <label className="text-sm">
                    How many
                    <select
                        className="field mt-1"
                        value={form.data.count}
                        onChange={(e) => form.setData('count', Number(e.target.value))}
                    >
                        {[5, 10, 15, 20, 30].map((n) => (
                            <option key={n}>{n}</option>
                        ))}
                    </select>
                </label>
                <label className="text-sm">
                    Difficulty
                    <select
                        className="field mt-1"
                        value={form.data.difficulty}
                        onChange={(e) => form.setData('difficulty', Number(e.target.value))}
                    >
                        <option value={2}>Easy</option>
                        <option value={3}>Board standard</option>
                        <option value={5}>Admission level</option>
                    </select>
                </label>
                <label className="text-sm">
                    Language
                    <select
                        className="field mt-1"
                        value={form.data.language}
                        onChange={(e) => form.setData('language', e.target.value)}
                    >
                        <option value="en">English</option>
                        <option value="bn">বাংলা</option>
                    </select>
                </label>
                <div className="flex items-end md:col-span-2">
                    <button
                        className="btn-pri inline-flex w-full items-center justify-center gap-2"
                        disabled={form.processing || !form.data.chapter_id || !configured}
                    >
                        {form.processing && <Spinner className="size-4" />}
                        {form.processing ? 'Sending…' : 'Write questions'}
                    </button>
                </div>
                {form.errors.year_from && <p className="text-sm text-bad md:col-span-5">{form.errors.year_from}</p>}
                {form.errors.chapter_id && <p className="text-sm text-bad md:col-span-5">{form.errors.chapter_id}</p>}
                {working > 0 && (
                    <p className="flex items-center gap-2 text-sm text-pri md:col-span-5">
                        <Spinner />
                        {working === 1 ? 'The AI is writing 1 request' : `The AI is writing ${working} requests`}. You
                        can send more meanwhile; the bell tells you when each one is ready.
                    </p>
                )}
            </form>

            <h2 className="mt-8 mb-2 font-semibold">Requests</h2>
            <div className="card overflow-x-auto">
                <table className="w-full text-left text-sm">
                    <thead className="text-mute">
                        <tr>
                            <th className="p-3 max-sm:hidden">Asked</th>
                            <th className="p-3">Chapter</th>
                            <th className="p-3">Questions</th>
                            <th className="p-3">Status</th>
                            <th className="p-3 max-sm:hidden">Time</th>
                            <th className="p-3" />
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-line">
                        {batches.data.map((b) => (
                            <Fragment key={b.id}>
                                <tr
                                    className={`cursor-pointer ${expanded === b.id ? 'bg-pri-soft/30' : 'hover:bg-pri-soft/60'}`}
                                    onClick={() => setExpanded(expanded === b.id ? null : b.id)}
                                    aria-expanded={expanded === b.id}
                                >
                                    <td className="p-3 whitespace-nowrap max-sm:hidden">{dateText(b.created_at)}</td>
                                    <td className="p-3">
                                        {batchTitle(b)}
                                        {b.focus !== 'mixed' && (
                                            <span className="block text-xs text-mute">{batchFocus(b)}</span>
                                        )}
                                    </td>
                                    <td className="p-3 whitespace-nowrap">
                                        {b.saved} of {b.count}
                                    </td>
                                    <td className="p-3">
                                        <StatusChip batch={b} />
                                        {b.error && (
                                            <p className="mt-1 line-clamp-3 min-w-40 text-xs break-words text-mute">
                                                {b.error}
                                            </p>
                                        )}
                                    </td>
                                    <td className="p-3 max-sm:hidden">{batchSeconds(b)}</td>
                                    <td className="p-3 text-right whitespace-nowrap">
                                        <Link
                                            href={`/admin/ai/${b.id}`}
                                            className="text-pri hover:underline"
                                            onClick={(e) => e.stopPropagation()}
                                        >
                                            Open →
                                        </Link>
                                    </td>
                                </tr>
                                {expanded === b.id && (
                                    <tr>
                                        <td colSpan={6} className="bg-bg/40 p-3">
                                            <CallTable calls={b.requests ?? []} />
                                        </td>
                                    </tr>
                                )}
                            </Fragment>
                        ))}
                        {batches.data.length === 0 && (
                            <tr>
                                <td colSpan={6} className="p-4 text-center text-mute">
                                    No requests yet. Pick a chapter above and press Write questions.
                                </td>
                            </tr>
                        )}
                    </tbody>
                </table>
            </div>

            {batches.last_page > 1 && (
                <div className="mt-4 flex items-center justify-between text-sm">
                    {batches.prev_page_url ? (
                        <Link href={batches.prev_page_url} preserveScroll className="text-pri hover:underline">
                            ← Newer
                        </Link>
                    ) : (
                        <span />
                    )}
                    <span className="text-mute">
                        Page {batches.current_page} of {batches.last_page} · {batches.total} requests
                    </span>
                    {batches.next_page_url ? (
                        <Link href={batches.next_page_url} preserveScroll className="text-pri hover:underline">
                            Older →
                        </Link>
                    ) : (
                        <span />
                    )}
                </div>
            )}

            {finished.length > 0 && (
                <div className="fixed right-4 bottom-[calc(var(--floor)+4.25rem)] z-50 flex w-80 flex-col gap-2">
                    {finished.map((b) => (
                        <Link
                            key={b.id}
                            href={`/admin/ai/${b.id}`}
                            className={`rounded-xl px-4 py-3 text-sm font-medium shadow-lg ${
                                b.status === 'failed' ? 'bg-bad text-white' : 'bg-ink text-bg'
                            }`}
                        >
                            {b.status === 'failed'
                                ? `AI request failed: ${batchTitle(b)}`
                                : `AI wrote ${b.saved} of ${b.count} questions: ${batchTitle(b)}`}
                            <span className="mt-1 block text-xs opacity-80">View details →</span>
                        </Link>
                    ))}
                </div>
            )}
        </AdminLayout>
    );
}

// useFinishedBatches returns the batches that finished while this page was open, each shown once for a few seconds...
function useFinishedBatches(batches: AIBatch[]): AIBatch[] {
    const seen = useRef<Map<ID, AIBatchStatus> | null>(null);
    const [finished, setFinished] = useState<AIBatch[]>([]);

    useEffect(() => {
        const before = seen.current;
        seen.current = new Map(batches.map((b) => [b.id, b.status]));
        if (!before) return;

        const fresh = batches.filter((b) => {
            const was = before.get(b.id);
            return (was === 'queued' || was === 'running' || was === undefined) && !isWorking(b);
        });
        if (fresh.length === 0) return;

        setFinished((shown) => [...fresh, ...shown.filter((s) => !fresh.some((f) => f.id === s.id))]);
    }, [batches]);

    useEffect(() => {
        if (finished.length === 0) return;
        const timer = setTimeout(() => setFinished([]), 8000);
        return () => clearTimeout(timer);
    }, [finished]);

    return finished;
}
