import { Link, router, useForm, usePage } from '@inertiajs/react';
import { useEffect, useMemo, useRef, useState } from 'react';
import { batchTitle, callProblem, Spinner, StatusChip } from '@/components/AIBatchParts';
import { dateText } from '@/components/format';
import { usePages } from '@/components/Pager';
import AdminLayout from '@/layouts/AdminLayout';
import { refresh, useLive } from '@/lib/live';
import type { AIBatch } from '@/types';

interface Pool {
    subjects: string[];
    mcq: number;
    cq: number;
    ahead: number;
    most: number;
    publish: boolean;
    monthly_tokens: number;
    daily_tokens: number;
}

interface PoolChapter {
    id: number;
    number: number;
    name: string;
    mcq: number;
    mcq_waiting: number;
    cq: number;
    cq_waiting: number;
    seen: number;
    students: number;
    text: boolean;
    pages: boolean;
    book: '' | 'queued' | 'running' | 'done' | 'failed';
    book_error: string;
    mcq_goal: number;
    cq_goal: number;
}

interface SubjectPool {
    slug: string;
    name_en: string;
    name_bn: string;
    on: boolean;
    chapters: number;
    students: number;
    /** The AI can write for it: a chapter has a text or known textbook pages. */
    ready: boolean;
    missing_mcq: number;
    missing_cq: number;
    waiting: number;
}

/** What the AI does for a chapter, or how that ended: reading its pages, or writing one type of question. */
interface Work {
    chapter_id: number;
    subject: string;
    number: number;
    chapter: string;
    kind: 'book' | 'mcq' | 'cq';
    status: AIBatch['status'];
    /** Pages read or questions saved, of total. */
    done: number;
    total: number;
    error: string;
}

const goesOn = (w?: Work) => w?.status === 'queued' || w?.status === 'running';
const units = { book: 'pages', mcq: 'MCQ', cq: 'CQ' };

const taka = (v: number) => '৳' + (v >= 100 ? Math.round(v).toLocaleString() : v.toFixed(2));

export default function QuestionPools({
    pool,
    subjects,
    chapters,
    opened,
    cost,
    tokens_used,
    taka_per_million,
    configured,
    reads_books,
    work,
    batches,
}: {
    pool: Pool;
    subjects: SubjectPool[];
    /** The chapters of the opened subject. */
    chapters: PoolChapter[];
    opened: string;
    cost: { mcq: number; cq: number; measured: boolean };
    tokens_used: number;
    taka_per_million: number;
    configured: boolean;
    reads_books: boolean;
    work: Work[];
    batches: AIBatch[];
}) {
    const form = useForm<Pool>(pool);
    const { errors } = usePage().props;
    const problem = errors.book ?? errors.type;
    const now = work.filter(goesOn);
    useLive(now.length > 0, ['work', 'batches']);
    // The stock and the costs take longer to count, so they are loaded again only when the work got further.
    const got = work.map((w) => [w.chapter_id, w.kind, w.status, w.done].join()).join(';');
    const counted = useRef({ got, subjects });
    useEffect(() => {
        const last = counted.current;
        counted.current = { got, subjects };
        // Pressing a button brings the whole page, with the stock in it.
        if (last.got !== got && last.subjects === subjects) refresh(['subjects', 'chapters', 'cost', 'tokens_used']);
    }, [got, subjects]);
    const [open, setOpen] = useState(opened);
    const [search, setSearch] = useState('');
    const priceOf = (s: SubjectPool) =>
        ((s.missing_mcq * cost.mcq + s.missing_cq * cost.cq) / 1_000_000) * taka_per_million;
    const total = useMemo(
        () => subjects.filter((s) => form.data.subjects.includes(s.slug)).reduce((n, s) => n + priceOf(s), 0),
        [subjects, form.data.subjects, cost, taka_per_million],
    );
    const everything = subjects.reduce((n, s) => n + priceOf(s), 0);
    const shown = subjects.filter((s) =>
        `${s.name_en} ${s.name_bn} ${s.slug}`.toLowerCase().includes(search.trim().toLowerCase()),
    );
    const list = usePages(shown, 25, search);
    const table = usePages(chapters, 20, opened);
    const show = (slug: string) => {
        setOpen(open === slug ? '' : slug);
        if (open !== slug && opened !== slug)
            router.reload({ data: { subject: slug }, only: ['chapters', 'opened'], preserveErrors: true });
    };
    const ready = subjects.filter((s) => s.ready).map((s) => s.slug);
    const allReady = ready.every((slug) => form.data.subjects.includes(slug));
    const toggle = (slug: string) =>
        form.setData(
            'subjects',
            form.data.subjects.includes(slug)
                ? form.data.subjects.filter((x) => x !== slug)
                : [...form.data.subjects, slug],
        );
    const number = (
        key: 'mcq' | 'cq' | 'ahead' | 'most' | 'monthly_tokens' | 'daily_tokens',
        label: string,
        hint: string,
    ) => (
        <label className="block">
            <span className="font-medium">{label}</span>
            <input
                type="number"
                min={0}
                className="field mt-1"
                value={form.data[key]}
                onChange={(e) => form.setData(key, Number(e.target.value))}
            />
            <span className="mt-1 block text-xs text-mute">{hint}</span>
            {form.errors[key] && <span className="text-xs text-bad">{form.errors[key]}</span>}
        </label>
    );
    const workOf = (chapter: number, kind: Work['kind']) =>
        work.find((w) => w.chapter_id === chapter && w.kind === kind);
    const write = (chapter: number, type: 'mcq' | 'cq') =>
        router.post(`/admin/question-pools/${chapter}`, { type }, { preserveScroll: true });

    const read = (chapter: number) =>
        router.post(`/admin/question-pools/${chapter}/book`, {}, { preserveScroll: true });

    return (
        <AdminLayout title="Question pools">
            <h1 className="text-2xl font-bold">Question pools · প্রশ্নভান্ডার</h1>
            <p className="mt-1 max-w-3xl text-sm text-mute">
                For the subjects you switch on, the AI writes new questions for each chapter in Bangla, a second AI
                checks them, and they are saved. Students' sets come from these saved questions, so practice itself
                costs nothing. A chapter grows when its keenest student is running out.
            </p>
            {!configured && (
                <p className="card mt-4 border-warn bg-warn-soft p-4 text-sm text-warn">
                    No AI key is set. Add a Groq or Gemini key in{' '}
                    <Link href="/admin/ai-services" className="underline">
                        AI services
                    </Link>
                    .
                </p>
            )}

            {configured && !reads_books && (
                <p className="card mt-4 border-warn bg-warn-soft p-4 text-sm text-warn">
                    Reading textbook pages needs a Gemini key. Without one, only chapters with a chapter text are
                    filled.
                </p>
            )}

            {problem && (
                <p className="card mt-4 border-bad bg-bad-soft p-4 text-sm text-bad" role="alert">
                    {problem}
                </p>
            )}

            {now.length > 0 && <WorkingNow work={now} />}

            <form
                className="mt-6 grid grid-cols-1 gap-4 text-sm"
                onSubmit={(e) => {
                    e.preventDefault();
                    form.put('/admin/question-pools', { preserveScroll: true });
                }}
            >
                <div className="card grid gap-4 p-4 sm:grid-cols-2 lg:grid-cols-3">
                    {number('mcq', 'Multiple-choice questions a chapter', 'How many each chapter starts with.')}
                    {number(
                        'cq',
                        'Creative questions a chapter',
                        'Each has four parts with model answers. Not written for maths yet.',
                    )}
                    {number('ahead', 'Keep ahead', 'Unseen questions the keenest student should still have.')}
                    {number('most', 'Most a chapter can hold', 'A chapter stops growing here.')}
                    {number(
                        'monthly_tokens',
                        'Monthly token limit (0 = only the overall AI budget)',
                        `Used this month: ${tokens_used.toLocaleString()} tokens, about ${taka((tokens_used / 1_000_000) * taka_per_million)}.`,
                    )}
                    {number(
                        'daily_tokens',
                        'Daily token limit (0 = none)',
                        'Groq’s free plan gives 200,000 tokens a day for the best model. What pools leave is for students’ tutor and AI sets.',
                    )}
                    <label className="flex items-start gap-2 self-start pt-6">
                        <input
                            type="checkbox"
                            className="mt-0.5 size-4 accent-[var(--color-pri)]"
                            checked={form.data.publish}
                            onChange={(e) => form.setData('publish', e.target.checked)}
                        />
                        <span>
                            <span className="font-medium">Show to students after the AI check</span>
                            <span className="mt-1 block text-xs text-mute">
                                Off: questions wait in the review queue until a person publishes them.
                            </span>
                        </span>
                    </label>
                </div>

                <div className="card p-4">
                    <div className="flex flex-wrap items-center justify-between gap-3">
                        <div>
                            <p className="font-medium">
                                Filling the {form.data.subjects.length} ticked{' '}
                                {form.data.subjects.length === 1 ? 'subject' : 'subjects'}: about {taka(total)}
                            </p>
                            <p className="text-xs text-mute">
                                Filling every subject: about {taka(everything)}. Counted at {cost.mcq.toLocaleString()}{' '}
                                tokens a multiple-choice question and {cost.cq.toLocaleString()} a creative one,{' '}
                                {cost.measured ? 'measured on this site' : 'from our trial'}, and{' '}
                                {taka(taka_per_million)} a million tokens. Uses the saved targets. A chapter is written
                                from its chapter text, or else from its pages in the textbook, which the AI reads once.
                            </p>
                        </div>
                        <button className="btn-pri" disabled={form.processing}>
                            Save
                        </button>
                    </div>
                    {ready.length > 0 && (
                        <p className="mt-3">
                            <button
                                type="button"
                                className="text-pri hover:underline"
                                onClick={() =>
                                    form.setData(
                                        'subjects',
                                        allReady
                                            ? form.data.subjects.filter((x) => !ready.includes(x))
                                            : [...new Set([...form.data.subjects, ...ready])],
                                    )
                                }
                            >
                                {allReady
                                    ? 'Untick every subject with a textbook'
                                    : `Tick every subject with a textbook (${ready.length})`}
                            </button>{' '}
                            <span className="text-xs text-mute">
                                Chapters that have students and too few questions for one set are written first.
                            </span>
                        </p>
                    )}
                    <input
                        type="search"
                        className="field mt-4"
                        placeholder="Find a subject"
                        aria-label="Find a subject"
                        value={search}
                        onChange={(e) => setSearch(e.target.value)}
                    />
                    <ul className="mt-2 divide-y divide-line">
                        {list.shown.map((s) => (
                            <li key={s.slug} className="py-2">
                                <div className="flex flex-wrap items-center gap-3">
                                    <label className="flex min-w-0 basis-full items-center gap-2 sm:flex-1 sm:basis-0">
                                        <input
                                            type="checkbox"
                                            className="size-4 accent-[var(--color-pri)]"
                                            checked={form.data.subjects.includes(s.slug)}
                                            onChange={() => toggle(s.slug)}
                                        />
                                        <span className="truncate font-medium">
                                            {s.name_en} · {s.name_bn}{' '}
                                            <span className="text-xs text-mute">({s.slug})</span>
                                        </span>
                                    </label>
                                    <span className="text-xs text-mute">
                                        {s.students > 0 && `${s.students} students · `}
                                        {s.missing_mcq + s.missing_cq === 0
                                            ? 'Full'
                                            : `${s.missing_mcq} + ${s.missing_cq} CQ to write, ${taka(priceOf(s))}`}
                                        {s.waiting > 0 && ` · ${s.waiting} to review`}
                                    </span>
                                    <button
                                        type="button"
                                        className="text-pri hover:underline"
                                        aria-expanded={open === s.slug}
                                        onClick={() => show(s.slug)}
                                    >
                                        {open === s.slug ? 'Hide' : `${s.chapters} chapters`}
                                    </button>
                                </div>
                                {open === s.slug && opened !== s.slug && (
                                    <p className="mt-2 text-mute" role="status">
                                        Loading chapters…
                                    </p>
                                )}
                                {open === s.slug && opened === s.slug && (
                                    <div className="mt-2 overflow-x-auto">
                                        <table className="w-full text-left">
                                            <thead className="text-xs text-mute">
                                                <tr>
                                                    <th className="p-2">Chapter</th>
                                                    <th className="p-2">MCQ</th>
                                                    <th className="p-2">CQ</th>
                                                    <th className="p-2">Keenest student has met</th>
                                                    <th className="p-2">Written from</th>
                                                    <th className="p-2" />
                                                </tr>
                                            </thead>
                                            <tbody className="divide-y divide-line">
                                                {table.shown.map((c) => (
                                                    <tr key={c.id}>
                                                        <td className="p-2">
                                                            {c.number}. {c.name}
                                                        </td>
                                                        <td className="p-2 whitespace-nowrap">
                                                            <Stock
                                                                have={c.mcq}
                                                                goal={c.mcq_goal}
                                                                wait={c.mcq_waiting}
                                                            />
                                                        </td>
                                                        <td className="p-2 whitespace-nowrap">
                                                            <Stock have={c.cq} goal={c.cq_goal} wait={c.cq_waiting} />
                                                        </td>
                                                        <td className="p-2">{c.seen}</td>
                                                        <td className="p-2">
                                                            <Source
                                                                chapter={c}
                                                                work={workOf(c.id, 'book')}
                                                                canRead={reads_books}
                                                                read={read}
                                                            />
                                                        </td>
                                                        <td className="p-2 text-right">
                                                            <button
                                                                type="button"
                                                                className="whitespace-nowrap text-pri hover:underline disabled:text-mute"
                                                                disabled={!configured || goesOn(workOf(c.id, 'mcq'))}
                                                                onClick={() => write(c.id, 'mcq')}
                                                            >
                                                                Write 12 MCQ
                                                            </button>
                                                            {' · '}
                                                            <button
                                                                type="button"
                                                                className="whitespace-nowrap text-pri hover:underline disabled:text-mute"
                                                                disabled={!configured || goesOn(workOf(c.id, 'cq'))}
                                                                onClick={() => write(c.id, 'cq')}
                                                            >
                                                                2 CQ
                                                            </button>
                                                            <Writing work={workOf(c.id, 'mcq')} />
                                                            <Writing work={workOf(c.id, 'cq')} />
                                                        </td>
                                                    </tr>
                                                ))}
                                            </tbody>
                                        </table>
                                        {table.pager}
                                    </div>
                                )}
                            </li>
                        ))}
                    </ul>
                    {list.pager}
                </div>
            </form>

            {batches.length > 0 && (
                <>
                    <h2 className="mt-8 mb-2 font-semibold">Latest automatic writing</h2>
                    <ul className="card divide-y divide-line text-sm">
                        {batches.map((b) => (
                            <li key={b.id} className="flex flex-wrap items-center gap-3 p-3">
                                <span className="text-mute">{dateText(b.created_at)}</span>
                                <Link href={`/admin/ai/${b.id}`} className="min-w-0 flex-1 text-pri hover:underline">
                                    {batchTitle(b)}
                                </Link>
                                <span>
                                    {b.saved} of {b.count} {b.type === 'cq' ? 'CQ' : 'MCQ'}
                                </span>
                                <StatusChip batch={b} />
                            </li>
                        ))}
                    </ul>
                </>
            )}
        </AdminLayout>
    );
}

function Stock({ have, goal, wait }: { have: number; goal: number; wait: number }) {
    return (
        <>
            <span className={have >= goal ? 'text-ok' : 'text-warn'}>{have}</span> / {goal}
            {wait > 0 && <span className="text-xs text-mute"> (+{wait} to review)</span>}
        </>
    );
}

/** Everything the AI is working on, with how far it is. */
function WorkingNow({ work }: { work: Work[] }) {
    const nameOf = (w: Work) => `${w.subject} · ${w.number}. ${w.chapter}`;

    return (
        <section className="card mt-4 p-4 text-sm" aria-label="The AI is working on">
            <h2 className="font-semibold">The AI is working on</h2>
            <ul className="mt-2 grid gap-3">
                {work.map((w) => (
                    <li key={w.chapter_id + w.kind}>
                        <div className="flex flex-wrap justify-between gap-x-3">
                            <span className="font-medium">{nameOf(w)}</span>
                            <Progress work={w} />
                        </div>
                        <div
                            className="mt-1 h-1.5 overflow-hidden rounded-full bg-line"
                            role="progressbar"
                            aria-label={nameOf(w)}
                            aria-valuemin={0}
                            aria-valuemax={w.total}
                            aria-valuenow={w.done}
                        >
                            <div
                                className="h-full rounded-full bg-pri transition-[width]"
                                style={{ width: `${w.total > 0 ? Math.min(100, (w.done / w.total) * 100) : 0}%` }}
                            />
                        </div>
                    </li>
                ))}
            </ul>
        </section>
    );
}

function Progress({ work: w }: { work: Work }) {
    return (
        <span className="inline-flex items-center gap-1.5 text-pri">
            <Spinner />
            {w.status === 'queued'
                ? `Waiting to ${w.kind === 'book' ? 'read' : 'write'} ${w.total - w.done} ${units[w.kind]}`
                : `${w.kind === 'book' ? 'Read' : 'Wrote'} ${w.done} of ${w.total} ${units[w.kind]} so far`}
        </span>
    );
}

/** How writing one type of question for a chapter goes, or how it ended today. */
function Writing({ work: w }: { work?: Work }) {
    if (!w) return null;
    if (goesOn(w))
        return (
            <span className="mt-1 block text-xs">
                <Progress work={w} />
            </span>
        );
    const short = w.done < w.total;

    return (
        <span
            className={`mt-1 ml-auto block max-w-52 text-xs ${short ? 'text-warn' : 'text-ok'}`}
            title={w.error || undefined}
        >
            Wrote {w.done} of {w.total} {units[w.kind]}
            {short && w.error && `: ${callProblem(w.error)}`}
        </span>
    );
}

/** What the chapter's questions are written from, and a button to read its textbook pages. */
function Source({
    chapter: c,
    work,
    canRead,
    read,
}: {
    chapter: PoolChapter;
    work?: Work;
    canRead: boolean;
    read: (chapter: number) => void;
}) {
    if (c.text) return 'Chapter text';
    if (!c.pages) return 'No text or book pages yet, not filled';
    if (work && goesOn(work)) return <Progress work={work} />;
    const status = work?.status ?? c.book;
    const button = (label: string) => (
        <button
            type="button"
            className="text-pri hover:underline disabled:text-mute"
            disabled={!canRead}
            onClick={() => read(c.id)}
        >
            {label}
        </button>
    );
    if (status === 'done') return <>Textbook, read · {button('Read again')}</>;
    // A reading that is not among today's work any more was cut off.
    if (status !== '')
        return (
            <>
                <span className="text-bad">Reading failed</span> · {button('Try again')}
                <span className="block max-w-xs text-xs text-mute">{work?.error || c.book_error}</span>
            </>
        );
    return <>Textbook, not read yet · {button('Read now')}</>;
}
