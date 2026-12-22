import { Link, router, useForm } from '@inertiajs/react';
import { useEffect, useMemo, useRef, useState } from 'react';
import AnswerByType, { type TypedResponse } from '@/components/AnswerByType';
import BookmarkButton from '@/components/BookmarkButton';
import ConceptCard from '@/components/ConceptCard';
import { confirmAction } from '@/components/confirm';
import { round } from '@/components/format';
import Icon from '@/components/Icon';
import MathText from '@/components/MathText';
import AppLayout from '@/layouts/AppLayout';
import { dhakaTime, type Attempt, type ConceptCard as Card } from '@/types';

interface ExamInfo {
    id: number;
    kind: 'mock' | 'live';
    ends_at: string | null;
    results_open: boolean;
    merit_open?: boolean;
}

interface Option {
    id: number;
    text: string;
    image?: string | null;
    is_correct?: boolean;
    match?: string | null;
}

interface Question {
    id: number;
    type: string;
    audio?: string | null;
    pairs?: string[] | null;
    response?: TypedResponse | null;
    position: number;
    stem: string;
    image: string | null;
    chapter: string;
    from_ai: boolean;
    bookmark_id: number | null;
    options: Option[];
    chosen: number | null;
    is_correct?: boolean | null;
    explanation?: string | null;
    checked_by?: string | null;
    topic_id?: number | null;
}

const letters = ['ক', 'খ', 'গ', 'ঘ'];
const typed = ['match', 'order', 'fill'];
const done = (q: Question) => !!q.chosen || !!q.response;
const optionText = (q: Question, text: string) =>
    q.type === 'truefalse' ? (text === 'True' ? 'True · সত্য' : 'False · মিথ্যা') : text;
const reasonText: Record<string, string> = {
    wrong_answer: 'The marked answer is wrong',
    no_correct_option: 'No option is correct',
    unclear: 'The question is unclear',
    typo: 'Spelling or typing mistake',
    out_of_syllabus: 'Not in the syllabus',
    other: 'Something else',
};

export default function Show({
    attempt,
    exam,
    questions: saved,
    now,
    reasons,
    cards = [],
    fresh = [],
}: {
    cards?: Card[];
    fresh?: number[];
    attempt: Attempt;
    exam: ExamInfo | null;
    questions: Question[];
    now: string;
    reasons: string[];
}) {
    const finished = !!attempt.submitted_at;
    // Exam sittings work like mock tests: answers can change until submission and show only afterwards.
    const mock = attempt.mode === 'mock' || attempt.mode === 'exam' || attempt.mode === 'placement';
    // A running test hides the menus, so nothing pulls the student away. Practice and the Daily Dose keep them.
    const focus = mock && !finished;
    const [grid, setGrid] = useState(false);
    const waiting = finished && exam !== null && !exam.results_open;
    // Choices still on their way to the server, by question, so a tap shows at once.
    const [pending, setPending] = useState<Record<number, number>>({});
    const questions = saved.map((q) => (pending[q.id] ? { ...q, chosen: pending[q.id] } : q));
    const answered = questions.filter(done).length;
    const [saving, setSaving] = useState<number | null>(null);
    // Answers go out one at a time and in order: a new visit would cancel one still being saved, and lose it.
    const queue = useRef<((next: () => void) => void)[]>([]);
    const sending = useRef(false);
    const pump = () => {
        const job = queue.current.shift();
        sending.current = !!job;
        job?.(pump);
    };
    const enqueue = (job: (next: () => void) => void) => {
        queue.current.push(job);
        if (!sending.current) pump();
    };
    // For a visit that leaves the test: it waits for the answers before it.
    const afterAnswers = (visit: () => void) =>
        enqueue((next) => {
            visit();
            next();
        });
    const [reporting, setReporting] = useState<Question | null>(null);
    const [filter, setFilter] = useState<'all' | 'wrong'>('all');
    const [revising, setRevising] = useState<number | null>(null);
    const cardOf = (topic?: number | null) => cards.find((c) => c.topic_id === topic);
    // A topic the student has never practised opens with its card, above the topic's first question.
    const firstOfTopic = new Map<number, number>();
    questions.forEach((q) => {
        if (q.topic_id && fresh.includes(q.topic_id) && !firstOfTopic.has(q.topic_id))
            firstOfTopic.set(q.topic_id, q.id);
    });

    const choose = (q: Question, option: Option) => {
        if (finished || (!mock && done(q))) return;
        setPending((p) => ({ ...p, [q.id]: option.id }));
        enqueue((next) =>
            router.put(
                `/tests/${attempt.id}/answers/${q.id}`,
                { option_id: option.id },
                {
                    async: true,
                    preserveScroll: true,
                    preserveState: true,
                    onFinish: () => {
                        // Keep a newer choice for the same question, which is still waiting to be saved.
                        setPending((p) =>
                            p[q.id] === option.id
                                ? Object.fromEntries(Object.entries(p).filter(([id]) => Number(id) !== q.id))
                                : p,
                        );
                        next();
                    },
                },
            ),
        );
    };
    const respond = (q: Question, response: TypedResponse) => {
        if (finished || (!mock && done(q))) return;
        setSaving(q.id);
        enqueue((next) =>
            router.put(
                `/tests/${attempt.id}/answers/${q.id}`,
                { response: { ...response } },
                {
                    async: true,
                    preserveScroll: true,
                    preserveState: true,
                    onFinish: () => {
                        setSaving(null);
                        next();
                    },
                },
            ),
        );
    };

    const submit = async () => {
        const left = questions.length - answered;
        const penalty =
            attempt.negative_mark > 0
                ? ` A wrong answer takes off ${attempt.negative_mark} marks; a blank one takes off nothing.`
                : '';
        const sure = await confirmAction(
            left > 0
                ? {
                      title: `${left} ${left === 1 ? 'question is' : 'questions are'} not answered`,
                      text: `You answered ${answered} of ${questions.length}. Unanswered questions get no marks, and you cannot change your answers after you submit.${penalty} · ${left}টি প্রশ্নের উত্তর দেওয়া হয়নি। তবুও জমা দেবে?`,
                      confirm: 'Submit anyway',
                      cancel: 'Keep answering',
                  }
                : {
                      title: 'Submit your test?',
                      text: `You answered every question. You cannot change your answers after you submit.${penalty} · পরীক্ষা জমা দেবে?`,
                      confirm: 'Submit',
                      cancel: 'Check again',
                      icon: 'question',
                  },
        );
        if (sure) afterAnswers(() => router.post(`/tests/${attempt.id}/submission`));
    };

    const leave = async () => {
        const sure = await confirmAction({
            title: 'Leave the test?',
            text: attempt.deadline_at
                ? 'Your answers are saved, but the timer keeps running. You can go on from Home until time is up. · উত্তর সেভ থাকবে, কিন্তু সময় চলতে থাকবে।'
                : 'Your answers are saved. You can go on from Home. · উত্তর সেভ থাকবে।',
            confirm: 'Leave',
            cancel: 'Stay in the test',
        });
        if (sure) afterAnswers(() => router.visit(exam ? `/exams/${exam.id}` : '/dashboard'));
    };

    // Closing or reloading the tab during a test asks first.
    useEffect(() => {
        if (!focus) return;
        const ask = (e: BeforeUnloadEvent) => e.preventDefault();
        window.addEventListener('beforeunload', ask);
        return () => window.removeEventListener('beforeunload', ask);
    }, [focus]);

    const shown = finished && filter === 'wrong' ? questions.filter((q) => q.is_correct !== true) : questions;
    const preparing = attempt.ai_status === 'pending';

    // Exam managers see how often a student left an exam sitting's page, such as switching to another tab or app.
    const sitting = exam !== null && !finished;
    useEffect(() => {
        if (!sitting) return;
        const left = () => {
            if (document.visibilityState === 'hidden')
                router.post(
                    `/tests/${attempt.id}/exits`,
                    {},
                    { preserveScroll: true, preserveState: true, async: true },
                );
        };
        document.addEventListener('visibilitychange', left);
        return () => document.removeEventListener('visibilitychange', left);
    }, [sitting, attempt.id]);

    useEffect(() => {
        if (!preparing) return;
        const id = setInterval(() => router.reload({ only: ['attempt', 'questions'] }), 3000);
        return () => clearInterval(id);
    }, [preparing]);

    if (preparing || attempt.ai_status === 'failed') {
        return (
            <AppLayout title={attempt.title}>
                <section className="card mx-auto max-w-md p-6 text-center" aria-live="polite">
                    {preparing ? (
                        <>
                            <div className="mx-auto size-10 animate-spin rounded-full border-4 border-pri-soft border-t-pri" />
                            <h1 className="mt-4 font-semibold">Writing your questions…</h1>
                            <p className="mt-1 text-sm text-mute">
                                The AI writes them and a second check confirms every answer. This takes up to a minute.
                            </p>
                        </>
                    ) : (
                        <>
                            <h1 className="font-semibold text-bad">The AI could not write this set</h1>
                            <p className="mt-1 text-sm text-mute">
                                It did not count against your daily limit. Try again in a few minutes, or practise from
                                the question bank.
                            </p>
                            <div className="mt-4 flex justify-center gap-2">
                                <Link href="/ai-practice" className="btn-pri py-2">
                                    Try again
                                </Link>
                                <Link href="/tests/new" className="btn-soft py-2">
                                    Question bank
                                </Link>
                            </div>
                        </>
                    )}
                </section>
            </AppLayout>
        );
    }

    return (
        <AppLayout title={attempt.title} focus={focus}>
            <div
                className={`sticky z-30 -mx-4 mb-4 border-b border-line bg-bg/95 px-4 py-3 backdrop-blur print:static ${focus ? 'top-0' : 'top-[57px]'}`}
            >
                <div className="flex flex-wrap items-center gap-2 sm:gap-3">
                    <h1 className="w-full truncate font-semibold sm:w-auto sm:min-w-0 sm:flex-1">{attempt.title}</h1>
                    <span className="mr-auto text-sm text-mute sm:mr-0">
                        {answered}/{questions.length}
                        <span className={focus ? 'max-sm:sr-only' : ''}> answered</span>
                    </span>
                    {mock && !finished && attempt.deadline_at && (
                        <Timer deadline={attempt.deadline_at} now={now} onEnd={() => router.reload()} />
                    )}
                    {focus && (
                        <>
                            <button
                                type="button"
                                className="btn-soft px-3 py-2"
                                aria-expanded={grid}
                                aria-controls="question-grid"
                                aria-label="All questions"
                                title="All questions · সব প্রশ্ন"
                                onClick={() => setGrid(!grid)}
                            >
                                <Icon name="grid" />
                            </button>
                            <button
                                type="button"
                                className="btn-soft px-3 py-2"
                                aria-label="Leave the test"
                                title="Leave the test · বের হও"
                                onClick={() => void leave()}
                            >
                                <Icon name="logout" />
                            </button>
                            <button className="btn-pri py-2" onClick={submit}>
                                Submit
                            </button>
                        </>
                    )}
                    {finished && (
                        <button className="btn-soft py-2 print:hidden" onClick={() => window.print()}>
                            Print
                        </button>
                    )}
                    {!mock && !finished && answered === questions.length && (
                        <button
                            className="btn-pri py-2"
                            onClick={() => afterAnswers(() => router.post(`/tests/${attempt.id}/submission`))}
                        >
                            Finish
                        </button>
                    )}
                </div>
                {focus && grid && (
                    <div id="question-grid" className="mt-3">
                        <div className="grid max-h-[45dvh] grid-cols-6 gap-2 overflow-y-auto p-0.5 sm:grid-cols-10">
                            {questions.map((q) => (
                                <button
                                    key={q.id}
                                    type="button"
                                    onClick={() => {
                                        setGrid(false);
                                        document.getElementById(`q${q.position + 1}`)?.scrollIntoView();
                                    }}
                                    aria-label={`Question ${q.position + 1}, ${done(q) ? 'answered' : 'not answered'}`}
                                    className={`grid h-11 place-items-center rounded-lg border text-sm font-semibold ${
                                        done(q) ? 'border-pri bg-pri text-pri-ink' : 'border-line bg-card text-ink'
                                    }`}
                                >
                                    {q.position + 1}
                                </button>
                            ))}
                        </div>
                        <p className="mt-2 text-sm text-mute">
                            Filled numbers are answered. Tap a number to go there. · নম্বরে চাপ দিলে সেই প্রশ্নে যাবে।
                        </p>
                    </div>
                )}
            </div>

            {waiting && exam && <Waiting exam={exam} />}
            {finished && !waiting && <Result attempt={attempt} exam={exam} filter={filter} setFilter={setFilter} />}
            {!finished && !mock && <Progress attempt={attempt} />}
            {attempt.mode === 'placement' && finished && (
                <Link
                    href="/progress"
                    className="card mb-4 block p-4 text-center font-semibold text-ok hover:border-pri"
                >
                    Your chapter levels are set. See your map → · তোমার অধ্যায়ের মানচিত্র দেখো
                </Link>
            )}
            {attempt.mode === 'daily' && finished && (
                <Link
                    href="/dashboard"
                    className="card mb-4 block p-4 text-center font-semibold text-ok hover:border-pri"
                >
                    Daily Dose done! See your streak → · আজকের ডোজ শেষ!
                </Link>
            )}

            <ol className="space-y-4">
                {shown.map((q) => {
                    const revealed = q.options.some((o) => o.is_correct !== undefined);
                    const locked = finished || (!mock && done(q)) || saving === q.id;
                    const card = cardOf(q.topic_id);
                    const opensTopic = !finished && card && firstOfTopic.get(card.topic_id) === q.id;
                    return (
                        <li key={q.id} id={`q${q.position + 1}`} className="card scroll-mt-32 p-5">
                            {opensTopic && (
                                <div className="mb-4">
                                    <ConceptCard card={card} title="New topic: read this first · আগে পড়ে নাও" />
                                </div>
                            )}
                            {card && !opensTopic && (
                                <div className="mb-2 text-right">
                                    <button
                                        type="button"
                                        className="text-xs font-medium text-pri hover:underline"
                                        onClick={() => setRevising(revising === q.id ? null : q.id)}
                                    >
                                        📖 Revise · রিভাইস
                                    </button>
                                    {revising === q.id && (
                                        <div className="mt-2 text-left">
                                            <ConceptCard card={card} />
                                        </div>
                                    )}
                                </div>
                            )}
                            <div className="flex gap-3">
                                <span className="grid size-7 shrink-0 place-items-center rounded-full bg-pri-soft text-sm font-semibold text-pri">
                                    {q.position + 1}
                                </span>
                                <div className="min-w-0 flex-1">
                                    <p className="leading-relaxed">
                                        <MathText text={q.stem} />
                                    </p>
                                    {q.audio && (
                                        <audio controls preload="none" src={q.audio} className="mt-3 w-full max-w-md">
                                            <a href={q.audio}>Listen · শোনো</a>
                                        </audio>
                                    )}
                                    {q.image && (
                                        <img
                                            src={q.image}
                                            alt={`Picture for question ${q.position + 1}`}
                                            className="mt-3 max-h-72 rounded-lg border border-line"
                                        />
                                    )}
                                    <p className="mt-1 flex flex-wrap items-center gap-2 text-xs text-mute">
                                        {q.chapter}
                                        {q.from_ai && (
                                            <span
                                                className="chip bg-warn-soft text-warn"
                                                title="Written by AI and checked by a second AI. Teachers have not reviewed it yet."
                                            >
                                                AI-written
                                            </span>
                                        )}
                                    </p>
                                </div>
                                <BookmarkButton questionId={q.id} bookmarkId={q.bookmark_id} />
                            </div>
                            {typed.includes(q.type) ? (
                                <AnswerByType
                                    key={`${q.id}-${revealed}`}
                                    q={q}
                                    revealed={revealed}
                                    locked={locked}
                                    onAnswer={(r) => respond(q, r)}
                                />
                            ) : (
                                <div className="mt-4 grid gap-2 sm:grid-cols-2">
                                    {q.options.map((o, i) => {
                                        const picked = q.chosen === o.id;
                                        let tone = picked
                                            ? 'border-pri bg-pri-soft'
                                            : 'border-line bg-card hover:border-pri';
                                        if (revealed && o.is_correct) tone = 'border-ok bg-ok-soft';
                                        else if (revealed && picked) tone = 'border-bad bg-bad-soft';
                                        else if (revealed) tone = 'border-line bg-card opacity-80';
                                        return (
                                            <button
                                                key={o.id}
                                                disabled={locked}
                                                onClick={() => choose(q, o)}
                                                className={`flex items-start gap-3 rounded-xl border p-3 text-left text-sm transition disabled:cursor-default ${tone}`}
                                            >
                                                <span className="mt-px font-semibold text-mute">{letters[i]}</span>
                                                <span className="flex-1">
                                                    {o.image && (
                                                        <img
                                                            src={o.image}
                                                            alt={o.text || `Option ${letters[i]}`}
                                                            className="mb-1 max-h-40 rounded-lg"
                                                        />
                                                    )}
                                                    <MathText text={optionText(q, o.text)} />
                                                </span>
                                                {revealed && o.is_correct && <span className="text-ok">✓</span>}
                                                {revealed && picked && !o.is_correct && (
                                                    <span className="text-bad">✗</span>
                                                )}
                                            </button>
                                        );
                                    })}
                                </div>
                            )}
                            {revealed && (
                                <div className="mt-4 flex flex-wrap items-start justify-between gap-3">
                                    <p
                                        className={`text-sm ${done(q) ? (q.is_correct ? 'text-ok' : 'text-bad') : 'text-mute'}`}
                                    >
                                        {done(q) ? (q.is_correct ? 'Correct!' : 'Not correct.') : 'Not answered.'}
                                        {q.explanation && (
                                            <span className="mt-1 block text-ink">
                                                <MathText text={q.explanation} />
                                            </span>
                                        )}
                                        {q.checked_by && (
                                            <span className="mt-1 block text-xs text-mute">
                                                ✓ Checked by {q.checked_by} · যাচাই করেছেন {q.checked_by}
                                            </span>
                                        )}
                                    </p>
                                    <button
                                        className="text-xs text-mute hover:text-bad print:hidden"
                                        onClick={() => setReporting(q)}
                                    >
                                        Report a mistake
                                    </button>
                                </div>
                            )}
                        </li>
                    );
                })}
            </ol>

            {reporting && <ReportDialog question={reporting} reasons={reasons} onClose={() => setReporting(null)} />}
        </AppLayout>
    );
}

function Timer({ deadline, now, onEnd }: { deadline: string; now: string; onEnd: () => void }) {
    const offset = useMemo(() => Date.parse(now) - Date.now(), [now]);
    const left = () => Math.max(0, Math.round((Date.parse(deadline) - (Date.now() + offset)) / 1000));
    const [seconds, setSeconds] = useState(left);

    useEffect(() => {
        const id = setInterval(() => {
            const s = left();
            setSeconds(s);
            if (s === 0) {
                clearInterval(id);
                onEnd();
            }
        }, 1000);
        return () => clearInterval(id);
    }, [deadline, offset]);

    const m = Math.floor(seconds / 60);
    const s = String(seconds % 60).padStart(2, '0');
    return (
        <span
            className={`chip px-3 py-1 font-mono text-sm ${seconds < 60 ? 'bg-bad-soft text-bad' : 'bg-warn-soft text-warn'}`}
            aria-live="polite"
        >
            ⏱ {m}:{s}
        </span>
    );
}

function Progress({ attempt }: { attempt: Attempt }) {
    const done = attempt.correct + attempt.wrong;
    return (
        <p className="mb-4 text-sm text-mute">
            Practice: the answer shows right after you choose.{' '}
            {done > 0 && `So far ${attempt.correct} of ${done} correct.`}
        </p>
    );
}

function Waiting({ exam }: { exam: ExamInfo }) {
    return (
        <section className="card mb-6 p-5" aria-live="polite">
            <h2 className="font-semibold">Answers submitted</h2>
            <p className="mt-1 text-sm text-mute">
                This is a live exam, so your score and the right answers open for everyone at the same time
                {exam.ends_at ? `: ${dhakaTime(exam.ends_at)}` : ''}. Ranks follow when the merit list is published. You
                will find them here and on the exam page.
            </p>
            <Link href={`/exams/${exam.id}`} className="btn-soft mt-4 inline-flex py-2">
                Exam page
            </Link>
        </section>
    );
}

function Result({
    attempt,
    exam,
    filter,
    setFilter,
}: {
    attempt: Attempt;
    exam: ExamInfo | null;
    filter: 'all' | 'wrong';
    setFilter: (f: 'all' | 'wrong') => void;
}) {
    const skipped = attempt.total - attempt.correct - attempt.wrong;
    const pct = attempt.total ? Math.round((Math.max(0, attempt.score) / attempt.total) * 100) : 0;
    return (
        <section className="card mb-6 p-5">
            <div className="flex flex-wrap items-center gap-6">
                <div>
                    <p className="text-sm text-mute">Your score</p>
                    <p className="text-4xl font-bold">
                        {round(attempt.score)}
                        <span className="text-lg font-normal text-mute">/{attempt.total}</span>
                    </p>
                </div>
                <div className="flex gap-4 text-sm">
                    <span className="text-ok">✓ {attempt.correct} correct</span>
                    <span className="text-bad">✗ {attempt.wrong} wrong</span>
                    <span className="text-mute">– {skipped} skipped</span>
                </div>
                <div className="ml-auto flex gap-2">
                    <button
                        className={filter === 'all' ? 'btn-pri py-2' : 'btn-soft py-2'}
                        onClick={() => setFilter('all')}
                    >
                        All
                    </button>
                    <button
                        className={filter === 'wrong' ? 'btn-pri py-2' : 'btn-soft py-2'}
                        onClick={() => setFilter('wrong')}
                    >
                        Mistakes only
                    </button>
                </div>
            </div>
            <div className="mt-4 h-2 overflow-hidden rounded-full bg-line">
                <div className="h-full bg-pri" style={{ width: `${pct}%` }} />
            </div>
            {attempt.negative_mark > 0 && (
                <p className="mt-2 text-xs text-mute">
                    Negative marking: {attempt.negative_mark} for each wrong answer.
                </p>
            )}
            <div className="mt-4 flex flex-wrap gap-2">
                {exam ? (
                    <Link href={`/exams/${exam.id}`} className="btn-pri py-2">
                        See your rank
                    </Link>
                ) : (
                    <Link href="/tests/new" className="btn-soft py-2">
                        New mock test
                    </Link>
                )}
                <Link href="/dashboard" className="btn-soft py-2">
                    Home
                </Link>
            </div>
        </section>
    );
}

function ReportDialog({ question, reasons, onClose }: { question: Question; reasons: string[]; onClose: () => void }) {
    const form = useForm({ question_id: question.id, reason: 'wrong_answer', note: '' });

    return (
        <div
            className="fixed inset-0 z-50 grid place-items-center bg-black/40 p-4"
            role="dialog"
            aria-modal="true"
            aria-labelledby="report-title"
        >
            <form
                className="card w-full max-w-md space-y-4 p-5"
                onSubmit={(e) => {
                    e.preventDefault();
                    form.post('/reports', { preserveScroll: true, onSuccess: onClose });
                }}
            >
                <h2 id="report-title" className="font-semibold">
                    Report question {question.position + 1}
                </h2>
                <select
                    className="field"
                    value={form.data.reason}
                    onChange={(e) => form.setData('reason', e.target.value)}
                >
                    {reasons.map((r) => (
                        <option key={r} value={r}>
                            {reasonText[r] ?? r}
                        </option>
                    ))}
                </select>
                <textarea
                    className="field"
                    rows={3}
                    placeholder="What is wrong? (optional)"
                    value={form.data.note}
                    onChange={(e) => form.setData('note', e.target.value)}
                />
                <div className="flex justify-end gap-2">
                    <button type="button" className="btn-soft" onClick={onClose}>
                        Cancel
                    </button>
                    <button className="btn-bad" disabled={form.processing}>
                        Send report
                    </button>
                </div>
            </form>
        </div>
    );
}
