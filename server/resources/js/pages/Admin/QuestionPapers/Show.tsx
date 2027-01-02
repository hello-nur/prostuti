import { Link, router, useForm, usePage } from '@inertiajs/react';
import { usePages } from '@/components/Pager';
import { useState } from 'react';
import MathText from '@/components/MathText';
import AdminLayout from '@/layouts/AdminLayout';
import type { Chapter, Subject } from '@/types';

interface PaperSource {
    id: ID;
    paper_item: string | null;
    question?: {
        id: ID;
        stem: string;
        status: string;
        examiner_note: string | null;
        subject?: Subject;
        chapter?: Chapter;
    };
}

/** Prepared is a question typed up from the paper that is not in the question bank yet. */
interface Prepared {
    item: string;
    subject_name: string;
    chapter_name: string;
    stem: string;
    options: string[];
    correct: number;
    explanation: string;
    doubt: string;
}

interface Paper {
    id: ID;
    source_key: string;
    title_en: string;
    title_bn: string;
    source_url: string;
    source_hash: string;
    rights_basis: string;
    rights_reference: string;
    rights_status: string;
    rights_verified_at: string;
    duration_minutes: number | null;
    negative_mark: number;
    published_at: string | null;
    subject?: Subject;
    track?: { name_en: string };
    sources?: PaperSource[];
}

export default function Show({
    paper,
    canAddQuestions,
    canImport,
    canPublish,
    prepared,
    inBank,
}: {
    paper: Paper;
    prepared: Prepared[];
    /** Questions of the question bank that came in this exam and are not on the paper yet. */
    inBank: number;
    canAddQuestions: boolean;
    canImport: boolean;
    canPublish: boolean;
}) {
    const errors = usePage().props.errors as Record<string, string | undefined>;
    const sources = paper.sources ?? [];
    const { shown, pager } = usePages(sources, 25);
    const unapproved = sources.filter((s) => s.question && ['draft', 'review'].includes(s.question.status));
    const waiting = unapproved.filter((s) => !s.question!.examiner_note);
    const doubtful = unapproved.length - waiting.length;
    const ready = sources.filter((s) => s.question?.status === 'published' && s.paper_item).length;
    const authorized = paper.rights_status === 'authorized';
    const visible = authorized && !!paper.published_at && ready > 0;
    const url = `/admin/question-papers/${paper.id}`;

    return (
        <AdminLayout title={paper.title_en}>
            <Link href="/admin/question-papers" className="text-sm text-mute hover:text-ink">
                ← Past papers
            </Link>
            <div className="mt-2 flex flex-wrap items-start justify-between gap-3">
                <div className="min-w-0">
                    <h1 className="text-2xl font-bold">{paper.title_en}</h1>
                    <p className="mt-1 text-sm text-mute">
                        {paper.title_bn} ·{' '}
                        {paper.subject?.name_en ?? `Several subjects, ${paper.track?.name_en ?? 'every group'}`} ·{' '}
                        {paper.duration_minutes ? `${paper.duration_minutes} minutes` : 'a minute for each MCQ'}
                        {paper.negative_mark > 0 && ` · −${paper.negative_mark} for a wrong answer`}
                    </p>
                </div>
                <Link href={`${url}/edit`} className="btn-soft">
                    Edit paper
                </Link>
            </div>

            <section
                className={`card mt-4 flex flex-wrap items-center justify-between gap-3 p-4 ${visible ? 'border-ok' : 'border-warn'}`}
            >
                <div className="min-w-0 flex-1 text-sm">
                    <p className="font-semibold">
                        {visible ? 'Students can open this paper' : 'Students cannot open this paper yet'}
                    </p>
                    <p className="mt-1 text-mute">
                        {!authorized
                            ? `Its reuse rights are ${paper.rights_status}. Authorize them in Edit paper first.${inBank > 0 ? ` ${inBank} ${inBank === 1 ? 'question' : 'questions'} in the question bank came in this exam and will be put here by themselves then.` : ''}`
                            : prepared.length > 0
                              ? 'Send the prepared questions below to the review queue next.'
                              : sources.length === 0
                                ? 'Add its questions next.'
                                : `${ready} of ${sources.length} questions are approved. Students see only the approved ones.`}
                        {doubtful > 0 &&
                            ` ${doubtful} ${doubtful === 1 ? 'has' : 'have'} a note and must be opened and approved one by one.`}
                    </p>
                    {errors.paper && <p className="mt-1 text-bad">{errors.paper}</p>}
                </div>
                <div className="flex flex-wrap gap-2">
                    {canPublish && waiting.length > 0 && (
                        <button
                            type="button"
                            className="btn-soft"
                            onClick={() =>
                                confirm(
                                    `Approve ${waiting.length} questions without opening each one? Students can then practise them.`,
                                ) &&
                                router.put(
                                    '/admin/question-statuses',
                                    { status: 'published', ids: waiting.slice(0, 200).map((s) => s.question!.id) },
                                    { preserveScroll: true },
                                )
                            }
                        >
                            Approve {waiting.length} waiting
                        </button>
                    )}
                    {visible && (
                        <a href={`/papers/${paper.id}`} target="_blank" rel="noreferrer" className="btn-soft">
                            See as a student ↗
                        </a>
                    )}
                    {canPublish &&
                        (paper.published_at ? (
                            <button
                                type="button"
                                className="btn-soft text-bad"
                                onClick={() => router.delete(`${url}/publication`, { preserveScroll: true })}
                            >
                                Hide from students
                            </button>
                        ) : (
                            <button
                                type="button"
                                className="btn-pri"
                                disabled={!authorized || ready === 0}
                                onClick={() => router.post(`${url}/publication`, {}, { preserveScroll: true })}
                            >
                                Publish the paper
                            </button>
                        ))}
                </div>
            </section>

            {prepared.length > 0 && <PreparedQuestions questions={prepared} authorized={authorized} url={url} />}

            <section className="mt-6" data-list>
                <div className="flex flex-wrap items-center justify-between gap-3">
                    <h2 className="text-lg font-semibold">
                        Questions ({sources.length}
                        {inBank > 0 && `, ${inBank} waiting`}) · প্রশ্ন
                    </h2>
                    {canAddQuestions && (
                        <div className="flex flex-wrap gap-2">
                            {canImport && (
                                <Link href={`/admin/paper-imports/new?paper_id=${paper.id}`} className="btn-pri">
                                    Import the MCQs
                                </Link>
                            )}
                            <Link href={`/admin/questions/create?paper_id=${paper.id}`} className="btn-soft">
                                Write a question
                            </Link>
                        </div>
                    )}
                </div>
                {sources.length === 0 ? (
                    <p className="card mt-3 p-5 text-sm text-mute">
                        {canAddQuestions
                            ? 'No questions yet. Paste all the MCQs at once with Import, or write them one by one. Creative questions are written one by one.'
                            : 'No questions yet. They can be added once the reuse rights are authorized. Questions of a pack that came in this exam are put here by themselves then.'}
                    </p>
                ) : (
                    <ol className="card mt-3 divide-y divide-line">
                        {shown.map((source) => (
                            <Row key={source.id} url={`${url}/questions/${source.id}`} source={source} />
                        ))}
                    </ol>
                )}
                {pager}
                {canAddQuestions && <AddExisting url={`${url}/questions`} />}
            </section>

            <details className="card mt-6 p-4">
                <summary className="cursor-pointer font-semibold">Reuse rights and source</summary>
                <div className="mt-3 grid gap-4 sm:grid-cols-2">
                    <Detail label="Rights basis" value={paper.rights_basis.replaceAll('_', ' ')} />
                    <Detail label="Rights status" value={paper.rights_status} />
                    <Detail label="Evidence" value={paper.rights_reference} />
                    <Detail label="Checked at" value={paper.rights_verified_at || 'Not checked'} />
                    <Detail label="Record key" value={paper.source_key} />
                    <div className="sm:col-span-2">
                        <p className="text-xs font-semibold text-mute uppercase">Original paper</p>
                        <a
                            className="break-all text-pri hover:underline"
                            href={paper.source_url}
                            target="_blank"
                            rel="noreferrer"
                        >
                            {paper.source_url}
                        </a>
                        <p className="mt-1 font-mono text-xs break-all text-mute">SHA-256: {paper.source_hash}</p>
                    </div>
                </div>
            </details>
        </AdminLayout>
    );
}

/** PreparedQuestions shows staff the questions that wait for the paper's reuse rights, with their answers. */
function PreparedQuestions({
    questions,
    authorized,
    url,
}: {
    questions: Prepared[];
    authorized: boolean;
    url: string;
}) {
    const [onlyDoubtful, setOnlyDoubtful] = useState(false);
    const [sending, setSending] = useState(false);
    const doubtful = questions.filter((q) => q.doubt);
    const { shown, pager } = usePages(onlyDoubtful ? doubtful : questions, 10);

    return (
        <section className="mt-6" data-list>
            <div className="flex flex-wrap items-center justify-between gap-3">
                <div>
                    <h2 className="text-lg font-semibold">Prepared questions ({questions.length}) · তৈরি প্রশ্ন</h2>
                    <p className="mt-1 text-sm text-mute">
                        Only staff see these.{' '}
                        {authorized
                            ? 'Send them to the review queue, then approve them.'
                            : 'They can join the question bank once the reuse rights are authorized.'}
                    </p>
                </div>
                <button
                    type="button"
                    className="btn-pri"
                    disabled={!authorized || sending}
                    onClick={() =>
                        router.put(
                            `${url}/draft`,
                            {},
                            {
                                preserveScroll: true,
                                onStart: () => setSending(true),
                                onFinish: () => setSending(false),
                            },
                        )
                    }
                >
                    Send {questions.length} to review
                </button>
            </div>
            {doubtful.length > 0 && (
                <label className="mt-3 flex items-center gap-2 text-sm">
                    <input type="checkbox" checked={onlyDoubtful} onChange={(e) => setOnlyDoubtful(e.target.checked)} />
                    Show only the {doubtful.length} with an answer to check
                </label>
            )}
            <ol className="card mt-3 divide-y divide-line">
                {shown.map((q) => (
                    <li key={q.item} className="p-4 text-sm">
                        <p className="text-xs text-mute">
                            <span className="chip mr-2 bg-pri-soft text-pri">{q.item}</span>
                            {q.subject_name} · {q.chapter_name}
                        </p>
                        <p className="mt-2 font-medium">
                            <MathText text={q.stem} />
                        </p>
                        <ol className="mt-2 grid gap-1 sm:grid-cols-2">
                            {q.options.map((option, i) => (
                                <li
                                    key={i}
                                    className={`rounded px-2 py-1 ${i === q.correct ? 'bg-ok-soft font-semibold text-ok' : ''}`}
                                >
                                    {'ABCD'[i]}. <MathText text={option} />
                                    {i === q.correct && ' ✓'}
                                </li>
                            ))}
                        </ol>
                        <p className="mt-2 text-mute">
                            <MathText text={q.explanation} />
                        </p>
                        {q.doubt && (
                            <p className="mt-2 rounded bg-warn-soft px-2 py-1 text-warn">
                                Check this answer: {q.doubt}
                            </p>
                        )}
                    </li>
                ))}
            </ol>
            {pager}
        </section>
    );
}

const statusTone: Record<string, string> = {
    published: 'bg-ok-soft text-ok',
    review: 'bg-warn-soft text-warn',
    draft: 'bg-warn-soft text-warn',
};

/** Row is one question with its place on the paper, which staff can change. */
function Row({ url, source }: { url: string; source: PaperSource }) {
    const [editing, setEditing] = useState(false);
    const form = useForm({ item: source.paper_item ?? '' });
    const q = source.question;

    return (
        <li className="flex flex-wrap items-start gap-3 p-3 text-sm">
            {editing ? (
                <form
                    className="flex w-full items-start gap-2 sm:w-auto"
                    onSubmit={(e) => {
                        e.preventDefault();
                        form.put(url, { preserveScroll: true, onSuccess: () => setEditing(false) });
                    }}
                >
                    <span>
                        <input
                            className="field w-28 py-1.5"
                            aria-label="Place on the paper"
                            maxLength={40}
                            value={form.data.item}
                            onChange={(e) => form.setData('item', e.target.value)}
                            required
                        />
                        {form.errors.item && <span className="block text-bad">{form.errors.item}</span>}
                    </span>
                    <button className="btn-pri px-3 py-1.5" disabled={form.processing}>
                        Save
                    </button>
                </form>
            ) : (
                <button
                    type="button"
                    className="chip shrink-0 bg-pri-soft text-pri hover:underline"
                    title="Change its place on the paper"
                    onClick={() => setEditing(true)}
                >
                    {source.paper_item || 'No place'}
                </button>
            )}
            <div className="min-w-0 basis-full sm:flex-1 sm:basis-0">
                <p className="line-clamp-2">{q ? <MathText text={q.stem} /> : 'Question was deleted'}</p>
                {q && (
                    <p className="mt-1 text-xs text-mute">
                        {q.subject?.name_en} · {q.chapter?.name}{' '}
                        <span className={`chip ml-1 ${statusTone[q.status] ?? 'bg-line text-mute'}`}>{q.status}</span>
                    </p>
                )}
            </div>
            {q && (
                <Link href={`/admin/questions/${q.id}/edit`} className="text-pri hover:underline">
                    Edit
                </Link>
            )}
            <button
                type="button"
                className="text-bad hover:underline"
                onClick={() =>
                    confirm('Take this question off the paper? It stays in the question bank.') &&
                    router.delete(url, { preserveScroll: true })
                }
            >
                Take off
            </button>
        </li>
    );
}

/** AddExisting puts a question that is already in the bank on the paper, by its number. */
function AddExisting({ url }: { url: string }) {
    const form = useForm({ question_id: '', item: '' });

    return (
        <form
            className="card mt-3 flex flex-wrap items-end gap-3 p-4 text-sm"
            onSubmit={(e) => {
                e.preventDefault();
                form.post(url, { preserveScroll: true, onSuccess: () => form.reset() });
            }}
        >
            <label>
                <span className="font-medium">Question already in the bank, by the code after # on its card</span>
                <input
                    className="field mt-1"
                    value={form.data.question_id}
                    onChange={(e) => form.setData('question_id', e.target.value)}
                    required
                />
            </label>
            <label>
                <span className="font-medium">Place on the paper</span>
                <input
                    className="field mt-1"
                    placeholder="MCQ 12 or CQ 3"
                    maxLength={40}
                    value={form.data.item}
                    onChange={(e) => form.setData('item', e.target.value)}
                    required
                />
            </label>
            <button className="btn-soft" disabled={form.processing}>
                Add to the paper
            </button>
            {(form.errors.question_id || form.errors.item) && (
                <p className="basis-full text-bad">{form.errors.question_id ?? form.errors.item}</p>
            )}
        </form>
    );
}

function Detail({ label, value }: { label: string; value: string }) {
    return (
        <div>
            <p className="text-xs font-semibold text-mute uppercase">{label}</p>
            <p className="mt-1 text-sm whitespace-pre-wrap">{value}</p>
        </div>
    );
}
