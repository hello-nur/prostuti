import { Link, router } from '@inertiajs/react';
import { usePages } from '@/components/Pager';
import { useEffect, useMemo, useState } from 'react';
import { AIFailed, LeaveNote, progressOf } from '@/components/AIHelp';
import AnswerByType, { type TypedResponse } from '@/components/AnswerByType';
import { t } from '@/lib/lang';
import BookmarkButton from '@/components/BookmarkButton';
import ConceptCard from '@/components/ConceptCard';
import { confirmAction } from '@/components/confirm';
import { difficultyName, round, testTitle } from '@/components/format';
import Icon from '@/components/Icon';
import MathText from '@/components/MathText';
import {
    type ListedQuestion,
    MarkStrip,
    QuestionDrawer,
    QuestionListButton,
    QuestionSide,
    QuestionSteps,
} from '@/components/QuestionList';
import {
    Bubble,
    type BubbleState,
    optionColumns,
    optionLetters as letters,
    optionTone,
    QuestionSheetCard,
    QuestionStem,
    QuestionTop,
} from '@/components/QuestionParts';
import ReportDialog from '@/components/ReportDialog';
import ShareQuestion from '@/components/group/ShareQuestion';
import { ReportButton } from '@/components/StudyCardView';
import AppLayout from '@/layouts/AppLayout';
import { useAnswerOutbox } from '@/lib/answerOutbox';
import { place } from '@/lang/places';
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

interface Source {
    exam: string;
    board: string | null;
    institution: string | null;
    unit: string | null;
    year: number | null;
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
    /** Staff's label on the chapter: 1 important, 2 most important. */
    importance: 0 | 1 | 2;
    difficulty: number;
    /** The real exams this question came in. */
    sources?: Source[];
    /** The board papers that asked about the topic of an AI question, the newest first. */
    asked_in?: { exam: string; board: string; year: number; url: string }[];
    from_ai: boolean;
    /** From another collection, and no reviewer has approved it. */
    unchecked?: boolean;
    bookmark_id: number | null;
    options: Option[];
    chosen: number | null;
    is_correct?: boolean | null;
    explanation?: string | null;
    checked_by?: string | null;
    topic_id?: number | null;
}

/** Writing is how far the AI is with this set, while it makes it. */
interface Writing {
    ready: number;
    count: number;
    started: boolean;
    ahead: number;
    seconds_left: number;
    chapters: string[] | null;
}

const typed = ['match', 'order', 'fill'];
const done = (q: Question) => !!q.chosen || !!q.response;
const optionText = (q: Question, text: string) =>
    q.type === 'truefalse' ? (text === 'True' ? t('True') : t('False')) : text;
/** sourceName is where a question came, such as "SSC · Dhaka Board 2023" or "DU A unit 2022". */
const sourceName = (s: Source) => {
    if (s.board) {
        const exam = s.exam === 'SSC' || s.exam === 'HSC' ? t(s.exam) : s.exam;
        return `${exam} · ${t('{0} Board {1}', place(s.board), s.year)}`;
    }
    return [s.institution, s.unit, s.year].filter(Boolean).join(' ');
};
/** askedName is the newest board paper that asked a topic, and how many more did. */
const askedName = (papers: NonNullable<Question['asked_in']>) =>
    t('{0} Board {1}', place(papers[0].board), papers[0].year) + (papers.length > 1 ? ` +${papers.length - 1}` : '');
const listed = (q: Question): ListedQuestion => ({
    id: q.id,
    number: q.position + 1,
    stem: q.stem,
    mark: !done(q) ? 'open' : typeof q.is_correct === 'boolean' ? (q.is_correct ? 'right' : 'wrong') : 'answered',
    bookmark_id: q.bookmark_id,
});

export default function Show({
    attempt,
    exam,
    questions: saved,
    now,
    reasons,
    cards = [],
    fresh = [],
    battle,
    writing = null,
    problem = '',
    groups = [],
}: {
    problem?: string;
    /** The study groups a finished question can be shared in. */
    groups?: { id: number; name: string }[];
    /** The battle this sheet was played in, if any. */
    battle: number | null;
    writing?: Writing | null;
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
    const mock = attempt.mode === 'mock' || attempt.mode === 'exam' || attempt.mode === 'placement' || battle !== null;
    // A running test hides the menus, so nothing pulls the student away. Practice and the Daily Dose keep them.
    const focus = mock && !finished;
    const [listOpen, setListOpen] = useState(false);
    const waiting = finished && exam !== null && !exam.results_open;
    // Answers still on their way to the server, by question, so a tap shows at once and a lost connection loses nothing.
    const { unsent, failing, leaving, send, retry, afterAnswers, stay } = useAnswerOutbox(attempt.id, finished);
    const questions = saved.map((q) => {
        const answer = unsent[q.id];
        if (!answer) return q;
        return 'option_id' in answer ? { ...q, chosen: answer.option_id } : { ...q, response: answer.response };
    });
    const answered = questions.filter(done).length;
    const [reporting, setReporting] = useState<Question | null>(null);
    const [sharing, setSharing] = useState<number | null>(null);
    const [filter, setFilter] = useState<'all' | 'wrong'>('all');
    const [revising, setRevising] = useState<number | null>(null);
    // Practice shows one question at a time and opens at the first one without an answer. A test comes in pages.
    const single = !mock && !finished;
    const [currentId, setCurrentId] = useState<number | null>(null);
    const [firstOpen] = useState(() => saved.find((q) => !done(q))?.id);
    const at = Math.max(
        0,
        questions.findIndex((q) => q.id === (currentId ?? firstOpen)),
    );
    const matching = finished && filter === 'wrong' ? questions.filter((q) => q.is_correct !== true) : questions;
    const { shown: onPage, showItem, pager } = usePages(matching, 20, filter);
    const shown = single ? questions : onPage;
    const list = questions.map(listed);
    const goTo = (id: number) => {
        setListOpen(false);
        setCurrentId(id);
        if (!single) {
            setFilter('all');
            showItem(
                questions.findIndex((q) => q.id === id),
                'all',
            );
        }
        // The question may only now be drawn, and an open list holds the page still until it closes.
        setTimeout(() => {
            const card = document.getElementById(`question-${id}`);
            if (single && card && card.getBoundingClientRect().top >= 0) return;
            card?.scrollIntoView();
        });
    };
    const cardOf = (topic?: number | null) => cards.find((c) => c.topic_id === topic);
    // A topic the student has never practised opens with its card, above the topic's first question.
    const firstOfTopic = new Map<number, number>();
    questions.forEach((q) => {
        if (q.topic_id && fresh.includes(q.topic_id) && !firstOfTopic.has(q.topic_id))
            firstOfTopic.set(q.topic_id, q.id);
    });

    const choose = (q: Question, option: Option) => {
        if (finished || (!mock && done(q))) return;
        send(q.id, { option_id: option.id });
    };
    const respond = (q: Question, response: TypedResponse) => {
        if (finished || (!mock && done(q))) return;
        send(q.id, { response });
    };

    const submit = async () => {
        const left = questions.length - answered;
        const penalty =
            attempt.negative_mark > 0
                ? t('A wrong answer takes off {0} marks; a blank one takes off nothing.', attempt.negative_mark)
                : '';
        const sure = await confirmAction(
            left > 0
                ? {
                      title: left === 1 ? t('1 question is not answered') : t('{0} questions are not answered', left),
                      text: t(
                          'You answered {0} of {1}. Unanswered questions get no marks, and you cannot change your answers after you submit. {2}',
                          answered,
                          questions.length,
                          penalty,
                      ),
                      confirm: t('Submit anyway'),
                      cancel: t('Keep answering'),
                  }
                : {
                      title: t('Submit your test?'),
                      text: t(
                          'You answered every question. You cannot change your answers after you submit. {0}',
                          penalty,
                      ),
                      confirm: t('Submit'),
                      cancel: t('Check again'),
                      icon: 'question',
                  },
        );
        if (sure) afterAnswers(() => router.post(`/tests/${attempt.id}/submission`));
    };

    const leave = async () => {
        const sure = await confirmAction({
            title: t('Leave the test?'),
            text: attempt.deadline_at
                ? t('Your answers are saved, but the timer keeps running. You can go on from Home until time is up.')
                : t('Your answers are saved. You can go on from Home.'),
            confirm: t('Leave'),
            cancel: t('Stay in the test'),
        });
        if (sure)
            afterAnswers(() => router.visit(exam ? `/exams/${exam.id}` : battle ? `/battles/${battle}` : '/dashboard'));
    };

    // Closing or reloading the tab during a test asks first.
    useEffect(() => {
        if (!focus) return;
        const ask = (e: BeforeUnloadEvent) => e.preventDefault();
        window.addEventListener('beforeunload', ask);
        return () => window.removeEventListener('beforeunload', ask);
    }, [focus]);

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

    // Browsers slow the timers of a tab in the background, so coming back to it asks at once.
    useEffect(() => {
        if (!preparing) return;
        const look = () =>
            router.reload({
                only: ['attempt', 'questions', 'writing', 'now', 'problem'],
            });
        const back = () => document.visibilityState === 'visible' && look();
        const id = setInterval(look, 2000);
        document.addEventListener('visibilitychange', back);
        return () => {
            clearInterval(id);
            document.removeEventListener('visibilitychange', back);
        };
    }, [preparing]);

    // Practice begins with the first questions while the AI writes the rest.
    if (attempt.ai_status === 'failed') {
        return (
            <AppLayout title={testTitle(attempt.title)}>
                <div className="mx-auto max-w-xl">
                    <AIFailed
                        problem={problem}
                        text={t(
                            'It could not write this set. Try again in a few minutes, or practise from the question bank.',
                        )}
                    >
                        <Link href={mock ? '/tests/new' : '/ai-practice'} className="btn-soft">
                            {t('Try again')}
                        </Link>
                    </AIFailed>
                </div>
            </AppLayout>
        );
    }
    if (preparing && questions.length === 0) {
        return (
            <AppLayout title={testTitle(attempt.title)}>
                <section className="card mx-auto max-w-md p-6 text-center" aria-live="polite">
                    {preparing ? (
                        <>
                            <h1 className="font-semibold">{t('Writing your questions…')}</h1>
                            {writing && <RequestedSet attempt={attempt} writing={writing} />}
                            {writing && <WritingProgress writing={writing} />}
                            <LeaveNote />
                            {mock && (
                                <p className="mt-1 text-sm text-mute">
                                    {t('The clock starts when the questions are ready and you open the test.')}
                                </p>
                            )}
                        </>
                    ) : null}
                </section>
            </AppLayout>
        );
    }

    const finish = () => afterAnswers(() => router.post(`/tests/${attempt.id}/submission`));
    const following = questions[at + 1] ?? questions.find((q) => !done(q) && q.id !== questions[at]?.id);
    const complete = !preparing && answered === questions.length;
    // The AI may bring fewer than the student asked for; the page says so instead of leaving them to count.
    const short = attempt.ai_status === 'ready' ? (attempt.settings?.count ?? 0) - questions.length : 0;
    const listProps = {
        questions: list,
        current: single ? questions[at]?.id : undefined,
        onPick: goTo,
        graded: !focus && !waiting,
    };

    return (
        <AppLayout title={testTitle(attempt.title)} focus={focus} wide={!focus}>
            <div className={focus ? '' : 'gap-6 lg:grid lg:grid-cols-[minmax(0,1fr)_20rem] print:block'}>
                <div className="min-w-0">
                    <div
                        className={`sticky z-20 -mx-4 mb-4 bg-bg/95 px-4 py-3 backdrop-blur print:static ${focus ? 'top-0' : 'top-16 lg:mx-0 lg:px-0'}`}
                    >
                        <div className="flex flex-wrap items-center gap-2 sm:gap-3">
                            <h1
                                className={`truncate text-lg font-semibold ${focus ? 'w-full sm:w-auto sm:min-w-0 sm:flex-1' : 'min-w-0 flex-1'}`}
                            >
                                {testTitle(attempt.title)}
                            </h1>
                            {focus && (
                                <span className="mr-auto text-sm text-mute sm:mr-0">
                                    {answered}/{questions.length}
                                    <span className="max-sm:sr-only"> {t('answered')}</span>
                                </span>
                            )}
                            {mock && !finished && attempt.deadline_at && (
                                <Timer
                                    deadline={attempt.deadline_at}
                                    now={now}
                                    onEnd={() => afterAnswers(() => router.reload())}
                                />
                            )}
                            <QuestionListButton
                                className={focus ? '' : 'order-last lg:hidden'}
                                onClick={() => setListOpen(true)}
                            />
                            {focus && (
                                <>
                                    <button
                                        type="button"
                                        className="btn-soft px-3 py-2"
                                        aria-label={t('Leave the test')}
                                        title={t('Leave the test')}
                                        onClick={() => void leave()}
                                    >
                                        <Icon name="logout" />
                                    </button>
                                    <button className="btn-pri py-2" onClick={submit}>
                                        {t('Submit')}
                                    </button>
                                </>
                            )}
                            {finished && (
                                <button className="btn-soft py-2 print:hidden" onClick={() => window.print()}>
                                    {t('Print')}
                                </button>
                            )}
                            {single && complete && (
                                <button className="btn-pri py-2" onClick={finish}>
                                    {t('Finish')}
                                </button>
                            )}
                        </div>
                        <div className="mt-2 flex items-center gap-3 print:hidden">
                            {single && (
                                <p className="shrink-0 text-sm text-mute" aria-live="polite">
                                    {t('Question {0} of {1}', at + 1, questions.length)}
                                </p>
                            )}
                            <MarkStrip questions={list} current={listProps.current} />
                        </div>
                        {(failing || (leaving && Object.keys(unsent).length > 0)) && (
                            <div
                                role="status"
                                className="mt-2 flex flex-wrap items-center gap-x-3 gap-y-1 rounded-2xl bg-warn-soft px-4 py-2 text-sm text-warn print:hidden"
                            >
                                <p className="min-w-0 flex-1">
                                    {leaving
                                        ? t('Saving your last answers first. Keep this page open.')
                                        : t(
                                              'Answers not saved yet: {0}. This device keeps them and sends them when the internet is back.',
                                              Object.keys(unsent).length,
                                          )}
                                </p>
                                <button type="button" className="min-h-11 font-semibold underline" onClick={retry}>
                                    {t('Try now')}
                                </button>
                                {leaving && (
                                    <button type="button" className="min-h-11 font-semibold underline" onClick={stay}>
                                        {t('Stay in the test')}
                                    </button>
                                )}
                            </div>
                        )}
                    </div>

                    {preparing && writing && (
                        <div className="card mb-4 p-4 print:hidden">
                            <p className="text-sm font-medium">{t('Start now. More questions are on their way.')}</p>
                            <WritingProgress writing={writing} />
                        </div>
                    )}
                    {short > 0 && !finished && (
                        <p className="card mb-4 p-4 text-sm print:hidden">
                            {t(
                                'You asked for {0} questions. The AI had {1} that passed its check.',
                                attempt.settings?.count,
                                questions.length,
                            )}{' '}
                            {(problem === 'limit' || problem === 'today') &&
                                t('Your AI limit ran out before the rest.')}
                        </p>
                    )}
                    {waiting && exam && <Waiting exam={exam} />}
                    {finished && !waiting && (
                        <Result attempt={attempt} exam={exam} filter={filter} setFilter={setFilter} />
                    )}
                    {battle && finished && (
                        <Link href={`/battles/${battle}`} className="btn-pri mt-3">
                            {t('Back to the battle')}
                        </Link>
                    )}
                    {attempt.mode === 'placement' && finished && (
                        <Link
                            href="/progress"
                            className="card mb-4 block p-4 text-center font-semibold text-ok hover:border-pri"
                        >
                            {t('Your chapter levels are set. See your map →')}
                        </Link>
                    )}
                    {attempt.mode === 'daily' && finished && (
                        <Link
                            href="/dashboard"
                            className="card mb-4 block p-4 text-center font-semibold text-ok hover:border-pri"
                        >
                            {t('Daily Dose done! See your streak →')}
                        </Link>
                    )}

                    <div data-list>
                        <ol className="space-y-4">
                            {shown.map((q) => {
                                const revealed = q.options.some((o) => o.is_correct !== undefined);
                                const locked = finished || (!mock && done(q));
                                const card = cardOf(q.topic_id);
                                const opensTopic = !finished && card && firstOfTopic.get(card.topic_id) === q.id;
                                return (
                                    <li
                                        key={q.id}
                                        id={`question-${q.id}`}
                                        className={`scroll-mt-40 ${single && q.id !== questions[at]?.id ? 'hidden print:block' : ''}`}
                                    >
                                        {opensTopic && (
                                            <div className="mb-4">
                                                <ConceptCard card={card} title={t('New topic: read this first')} />
                                            </div>
                                        )}
                                        <QuestionSheetCard>
                                            <QuestionTop
                                                number={q.position + 1}
                                                action={
                                                    <BookmarkButton
                                                        round
                                                        questionId={q.id}
                                                        bookmarkId={q.bookmark_id}
                                                    />
                                                }
                                            >
                                                {q.chapter}
                                                {q.sources?.map((s) => (
                                                    <span
                                                        key={sourceName(s)}
                                                        className="chip bg-sun text-sun-ink"
                                                        title={t('This question came in this exam.')}
                                                    >
                                                        {sourceName(s)}
                                                    </span>
                                                ))}
                                                {q.asked_in && (
                                                    <a
                                                        href={q.asked_in[0].url}
                                                        target="_blank"
                                                        rel="noreferrer nofollow"
                                                        className="chip bg-sun text-sun-ink"
                                                        title={t(
                                                            'A board paper asked about this topic. The question itself is new. Opens the page that shows the paper.',
                                                        )}
                                                    >
                                                        {t('Topic asked: {0}', askedName(q.asked_in))}
                                                    </a>
                                                )}
                                                {q.importance > 0 && (
                                                    <span className="chip bg-pri-soft text-pri">
                                                        {q.importance === 2
                                                            ? t('Most important chapter')
                                                            : t('Important chapter')}
                                                    </span>
                                                )}
                                                {q.difficulty > 0 && (
                                                    <span className="chip bg-line text-mute">
                                                        {t('Difficulty: {0}', difficultyName(q.difficulty))}
                                                    </span>
                                                )}
                                                {q.from_ai && (
                                                    <span
                                                        className="chip bg-warn-soft text-warn"
                                                        title={t(
                                                            'Written by AI and checked by a second AI. Teachers have not reviewed it yet.',
                                                        )}
                                                    >
                                                        {t('AI-written')}
                                                    </span>
                                                )}
                                                {q.unchecked && (
                                                    <span
                                                        className="chip bg-warn-soft text-warn"
                                                        title={t(
                                                            'From an open question collection. Teachers have not checked it yet, so report it if it looks wrong.',
                                                        )}
                                                    >
                                                        {t('Not teacher-checked')}
                                                    </span>
                                                )}
                                            </QuestionTop>
                                            <QuestionStem
                                                text={q.stem}
                                                image={q.image}
                                                alt={t('Picture for question {0}', q.position + 1)}
                                            />
                                            {q.audio && (
                                                <audio
                                                    controls
                                                    preload="none"
                                                    src={q.audio}
                                                    className="mt-3 w-full max-w-md"
                                                >
                                                    <a href={q.audio}>{t('Listen')}</a>
                                                </audio>
                                            )}
                                            {typed.includes(q.type) ? (
                                                <AnswerByType
                                                    key={`${q.id}-${revealed}`}
                                                    q={q}
                                                    revealed={revealed}
                                                    locked={locked}
                                                    onAnswer={(r) => respond(q, r)}
                                                />
                                            ) : (
                                                <div className={`mt-5 grid gap-2.5 ${optionColumns(q.options)}`}>
                                                    {q.options.map((o, i) => {
                                                        const picked = q.chosen === o.id;
                                                        let state: BubbleState = picked ? 'filled' : 'empty';
                                                        if (revealed && o.is_correct) state = 'right';
                                                        else if (revealed && picked) state = 'wrong';
                                                        return (
                                                            <button
                                                                key={o.id}
                                                                type="button"
                                                                disabled={locked}
                                                                data-state={state}
                                                                onClick={() => choose(q, o)}
                                                                className={`group flex items-center gap-3 rounded-2xl border-2 p-2.5 text-left transition outline-none enabled:hover:border-omr focus-visible:ring-2 focus-visible:ring-pri/40 disabled:cursor-default ${optionTone(state, revealed)}`}
                                                            >
                                                                <Bubble state={state}>{letters[i]}</Bubble>
                                                                <span className="min-w-0 flex-1 overflow-x-auto overflow-y-hidden py-0.5">
                                                                    {o.image && (
                                                                        <img
                                                                            src={o.image}
                                                                            alt={o.text || t('Option {0}', letters[i])}
                                                                            className="mb-1 max-h-40 rounded-lg bg-white"
                                                                        />
                                                                    )}
                                                                    <MathText text={optionText(q, o.text)} />
                                                                </span>
                                                            </button>
                                                        );
                                                    })}
                                                </div>
                                            )}
                                            {revealed && (
                                                <div
                                                    aria-live="polite"
                                                    className={`mt-4 rounded-2xl p-4 ${
                                                        !done(q) ? 'bg-bg' : q.is_correct ? 'bg-ok-soft' : 'bg-bad-soft'
                                                    }`}
                                                >
                                                    <p
                                                        className={`font-semibold ${
                                                            !done(q)
                                                                ? 'text-mute'
                                                                : q.is_correct
                                                                  ? 'text-ok'
                                                                  : 'text-bad'
                                                        }`}
                                                    >
                                                        {done(q)
                                                            ? q.is_correct
                                                                ? t('Correct!')
                                                                : t('Not correct.')
                                                            : t('Not answered.')}
                                                    </p>
                                                    {q.explanation && (
                                                        <div className="mt-1 overflow-x-auto overflow-y-hidden leading-relaxed">
                                                            <MathText text={q.explanation} />
                                                        </div>
                                                    )}
                                                    {q.checked_by && (
                                                        <p className="mt-2 text-xs text-mute">
                                                            {t('✓ Checked by {0}', q.checked_by)}
                                                        </p>
                                                    )}
                                                </div>
                                            )}
                                            {((card && !opensTopic) || revealed) && (
                                                <div className="mt-3 flex flex-wrap items-center gap-3 print:hidden">
                                                    {card && !opensTopic && (
                                                        <button
                                                            type="button"
                                                            aria-expanded={revising === q.id}
                                                            className="min-h-11 text-sm font-medium text-pri hover:underline"
                                                            onClick={() => setRevising(revising === q.id ? null : q.id)}
                                                        >
                                                            {t('📖 Revise')}
                                                        </button>
                                                    )}
                                                    {revealed && groups.length > 0 && (
                                                        <button
                                                            type="button"
                                                            className="min-h-11 text-sm font-medium text-pri hover:underline"
                                                            onClick={() => setSharing(q.id)}
                                                        >
                                                            {t('Share with a group')}
                                                        </button>
                                                    )}
                                                    {revealed && <ReportButton onClick={() => setReporting(q)} />}
                                                </div>
                                            )}
                                            {card && revising === q.id && <ConceptCard card={card} />}
                                        </QuestionSheetCard>
                                    </li>
                                );
                            })}
                        </ol>
                        {!single && pager}
                    </div>

                    {single && (
                        <QuestionSteps
                            onPrevious={at > 0 ? () => goTo(questions[at - 1].id) : undefined}
                            onNext={following ? () => goTo(following.id) : complete ? finish : undefined}
                            next={
                                questions[at + 1]
                                    ? t('Next question')
                                    : complete
                                      ? t('Finish')
                                      : t('Go to an unanswered question')
                            }
                        />
                    )}
                </div>
                {!focus && <QuestionSide {...listProps} />}
            </div>

            {listOpen && <QuestionDrawer {...listProps} onClose={() => setListOpen(false)} />}
            {reporting && (
                <ReportDialog
                    questionId={reporting.id}
                    number={reporting.position + 1}
                    reasons={reasons}
                    onClose={() => setReporting(null)}
                />
            )}
            {sharing && <ShareQuestion questionId={sharing} groups={groups} onClose={() => setSharing(null)} />}
        </AppLayout>
    );
}

/** RequestedSet repeats what the student asked for, so sets open in two tabs are not mixed up. */
function RequestedSet({ attempt, writing }: { attempt: Attempt; writing: Writing }) {
    const chapters = writing.chapters ?? [];
    const shown = chapters.slice(0, 3).join(', ');
    return (
        <p className="mt-1 text-sm">
            {testTitle(attempt.title)}
            {shown && ` · ${shown}`}
            {chapters.length > 3 && ` ${t('and {0} more', chapters.length - 3)}`}
            <br />
            {t('{0} questions', writing.count)}
            {!!attempt.settings?.difficulty && ` · ${difficultyName(attempt.settings.difficulty)}`}
        </p>
    );
}

function WritingProgress({ writing }: { writing: Writing }) {
    const share = Math.round((writing.ready / Math.max(1, writing.count)) * 100);
    return (
        <div className="mt-3" aria-live="polite">
            <div
                className="h-2 overflow-hidden rounded-full bg-pri-soft"
                role="progressbar"
                aria-label={t('Questions ready')}
                aria-valuemin={0}
                aria-valuemax={writing.count}
                aria-valuenow={writing.ready}
            >
                <div
                    className="h-full animate-pulse rounded-full bg-pri transition-[width] duration-700"
                    style={{ width: `${Math.max(4, share)}%` }}
                />
            </div>
            <p className="mt-2 text-sm">
                {t('{0} of {1} ready', writing.ready, writing.count)}
                {' · '}
                {progressOf(writing)}
            </p>
        </div>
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

function Waiting({ exam }: { exam: ExamInfo }) {
    return (
        <section className="card mb-6 p-5" aria-live="polite">
            <h2 className="font-semibold">{t('Answers submitted')}</h2>
            <p className="mt-1 text-sm text-mute">
                {t(
                    'This is a live exam, so your score and the right answers open for everyone at the same time{0}. Ranks follow when the merit list is published. You will find them here and on the exam page.',
                    exam.ends_at ? `: ${dhakaTime(exam.ends_at)}` : '',
                )}
            </p>
            <Link href={`/exams/${exam.id}`} className="btn-soft mt-4 inline-flex py-2">
                {t('Exam page')}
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
                    <p className="text-sm text-mute">{t('Your score')}</p>
                    <p className="text-4xl font-bold">
                        {round(attempt.score)}
                        <span className="text-lg font-normal text-mute">/{attempt.total}</span>
                    </p>
                </div>
                <div className="flex gap-4 text-sm">
                    <span className="text-ok">{t('✓ {0} correct', attempt.correct)}</span>
                    <span className="text-bad">{t('✗ {0} wrong', attempt.wrong)}</span>
                    <span className="text-mute">{t('– {0} skipped', skipped)}</span>
                </div>
                <div className="ml-auto flex gap-2">
                    <button
                        className={filter === 'all' ? 'btn-pri py-2' : 'btn-soft py-2'}
                        onClick={() => setFilter('all')}
                    >
                        {t('All')}
                    </button>
                    <button
                        className={filter === 'wrong' ? 'btn-pri py-2' : 'btn-soft py-2'}
                        onClick={() => setFilter('wrong')}
                    >
                        {t('Mistakes only')}
                    </button>
                </div>
            </div>
            <div className="mt-4 h-2 overflow-hidden rounded-full bg-line">
                <div className="h-full bg-pri" style={{ width: `${pct}%` }} />
            </div>
            {attempt.negative_mark > 0 && (
                <p className="mt-2 text-xs text-mute">
                    {t('Negative marking: {0} for each wrong answer.', attempt.negative_mark)}
                </p>
            )}
            <div className="mt-4 flex flex-wrap gap-2">
                {exam ? (
                    <Link href={`/exams/${exam.id}`} className="btn-pri py-2">
                        {t('See your rank')}
                    </Link>
                ) : attempt.paper_id ? (
                    <Link href={`/papers/${attempt.paper_id}`} className="btn-pri py-2">
                        {t('Back to the paper')}
                    </Link>
                ) : (
                    <Link href="/tests/new" className="btn-soft py-2">
                        {t('New mock test')}
                    </Link>
                )}
                <Link href="/dashboard" className="btn-soft py-2">
                    {t('Home')}
                </Link>
            </div>
        </section>
    );
}
