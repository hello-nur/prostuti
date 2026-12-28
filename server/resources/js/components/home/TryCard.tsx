import { Link } from '@inertiajs/react';
import { useCallback, useEffect, useRef, useState } from 'react';
import Icon from '@/components/Icon';
import MathText from '@/components/MathText';
import PastExamBadges from '@/components/PastExamBadges';
import { say, t } from '@/lib/lang';
import type { PastExam } from '@/types';
import type { HomeClass, Name } from './ClassPicker';
import Tiger, { type Mood, Paws } from './Tiger';

export interface TryQuestion {
    id: ID;
    subject: Name;
    stem: string;
    options: { id: ID; text: string }[];
    correct: number;
    explanation: string;
    from_ai: boolean;
    sources?: PastExam[];
}

export interface TrialRules {
    on: boolean;
    rounds: number;
    questions: number;
    sprint_questions: number;
    sprint_seconds: number;
}

export interface TrialState {
    left: number;
    answered: number;
    right: number;
}

type Mode = 'quick' | 'sprint';
type Phase = 'play' | 'loading' | 'failed' | 'done';

const letters = ['ক', 'খ', 'গ', 'ঘ', 'ঙ'];

function xsrf() {
    const hit = document.cookie.match(/(?:^|;\s*)XSRF-TOKEN=([^;]+)/);

    return hit ? decodeURIComponent(hit[1]) : '';
}

/** Real questions a visitor answers without an account: a normal round, or one against the clock. */
export default function TryCard({
    chosen,
    first,
    rules,
    start,
    signedIn,
    className = '',
}: {
    chosen: HomeClass;
    first: { slug: string; questions: TryQuestion[] };
    rules: TrialRules;
    start: TrialState;
    signedIn: boolean;
    className?: string;
}) {
    const [mode, setMode] = useState<Mode>('quick');
    const [phase, setPhase] = useState<Phase>(first.questions.length ? 'play' : 'done');
    const [questions, setQuestions] = useState(first.questions);
    const [picks, setPicks] = useState<number[]>([]);
    const [index, setIndex] = useState(0);
    const [state, setState] = useState(start);
    const [seconds, setSeconds] = useState(rules.sprint_seconds);
    const [shared, setShared] = useState(false);
    const shown = useRef(first.slug);
    const request = useRef<AbortController>(null);
    const saving = useRef<Promise<void>>(Promise.resolve());

    const q = questions[index];
    const picked = picks[index];
    const answered = picked !== undefined;
    const right = picks.filter((p, i) => p === questions[i]?.correct).length;
    const played = picks.length > 0;

    const load = useCallback(
        async (slug: string, next: Mode) => {
            request.current?.abort();
            const abort = new AbortController();
            request.current = abort;
            setPhase('loading');
            setMode(next);
            setPicks([]);
            setIndex(0);
            setShared(false);
            try {
                await saving.current;
                const res = await fetch(`/try?class=${slug}&mode=${next}`, {
                    headers: { Accept: 'application/json' },
                    signal: abort.signal,
                });
                if (!res.ok) throw new Error(String(res.status));
                const data = (await res.json()) as { questions: TryQuestion[]; state: TrialState };
                if (abort.signal.aborted) return;
                setQuestions(data.questions);
                setState(data.state);
                setSeconds(rules.sprint_seconds);
                setPhase(data.questions.length ? 'play' : 'done');
            } catch {
                if (!abort.signal.aborted) setPhase('failed');
            }
        },
        [rules.sprint_seconds],
    );

    useEffect(() => {
        if (shown.current === chosen.slug) return;
        shown.current = chosen.slug;
        void load(chosen.slug, 'quick');
    }, [chosen.slug, load]);

    useEffect(() => () => request.current?.abort(), []);

    const finish = useCallback(
        (all: number[]) => {
            setPhase('done');
            if (!all.length) return;
            const answers = all.map((p, i) => ({
                question_id: questions[i].id,
                option_id: questions[i].options[p].id,
            }));
            saving.current = fetch('/try', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json', Accept: 'application/json', 'X-XSRF-TOKEN': xsrf() },
                body: JSON.stringify({ answers }),
            })
                .then(async (res) => {
                    if (res.ok) setState(((await res.json()) as { state: TrialState }).state);
                })
                .catch(() => undefined);
        },
        [questions],
    );

    // The clock of a sprint runs from its first question to its last answer.
    const running = mode === 'sprint' && phase === 'play';
    useEffect(() => {
        if (!running) return;
        const end = Date.now() + rules.sprint_seconds * 1000;
        const timer = setInterval(() => setSeconds(Math.max(0, Math.ceil((end - Date.now()) / 1000))), 200);

        return () => clearInterval(timer);
    }, [running, rules.sprint_seconds]);
    useEffect(() => {
        if (running && seconds === 0) finish(picks);
    }, [running, seconds, finish, picks]);

    // A sprint goes on by itself after each answer.
    useEffect(() => {
        if (!running || picks.length <= index) return;
        const timer = setTimeout(
            () => (picks.length === questions.length ? finish(picks) : setIndex(picks.length)),
            450,
        );

        return () => clearTimeout(timer);
    }, [running, picks, index, questions.length, finish]);

    const next = () => (index === questions.length - 1 ? finish(picks) : setIndex(index + 1));

    const share = async () => {
        const text = t(
            'I got {0} out of {1} on Prostuti without even making an account. Can you beat me?',
            right,
            questions.length,
        );
        const url = window.location.origin;
        try {
            if (navigator.share) {
                await navigator.share({ text, url });
            } else {
                await navigator.clipboard.writeText(`${text} ${url}`);
                setShared(true);
            }
        } catch {
            // The visitor closed the share sheet.
        }
    };

    let mood: Mood = 'idle';
    if (phase === 'done' && played) mood = right * 2 >= questions.length ? 'proud' : 'oops';
    else if (phase === 'play' && answered) mood = picked === q.correct ? 'happy' : 'oops';
    else if (phase === 'play') mood = 'think';

    const account = signedIn ? '/dashboard' : '/register';
    const missed = questions.filter((item, i) => picks[i] !== undefined && picks[i] !== item.correct);

    return (
        <div className={`relative ${className}`}>
            <Tiger mood={mood} className="mx-auto -mb-3.5 block w-36 sm:-mb-4 sm:w-48" />
            <section
                aria-label={t('Try Prostuti without an account')}
                className="relative rounded-[28px] bg-paper p-5 text-paper-ink shadow-[0_28px_60px_-28px_rgb(44_30_0/.65)] sm:p-7"
            >
                <Paws className="absolute -top-3.5 left-1/2 w-36 -translate-x-1/2 sm:-top-4 sm:w-48" />

                <header className="flex items-center gap-3 text-sm font-semibold">
                    <span className="min-w-0 flex-1 truncate">
                        {phase === 'play' ? say(q.subject.en, q.subject.bn) : say(chosen.name.en, chosen.name.bn)}
                    </span>
                    {mode === 'sprint' && phase === 'play' ? (
                        <span
                            role="timer"
                            className={`flex items-center gap-1.5 font-display text-2xl leading-none font-extrabold tabular-nums ${seconds <= 10 ? 'text-omr-ink' : ''}`}
                        >
                            <Icon name="timer" className="size-5" />
                            {seconds}
                        </span>
                    ) : (
                        <span
                            className="flex gap-1.5"
                            aria-label={t('{0} of {1} answered', picks.length, questions.length)}
                        >
                            {questions.map((item, i) => (
                                <span
                                    key={item.id}
                                    className={`size-3 rounded-full border-[1.5px] transition-colors duration-300 ${
                                        picks[i] === undefined
                                            ? i === index && phase === 'play'
                                                ? 'border-graphite'
                                                : 'border-paper-ink/30'
                                            : picks[i] === item.correct
                                              ? 'border-[#178a50] bg-[#178a50]'
                                              : 'border-omr-ink bg-omr-ink'
                                    }`}
                                />
                            ))}
                        </span>
                    )}
                </header>
                {mode === 'sprint' && phase === 'play' && (
                    <span className="mt-3 block h-1.5 overflow-hidden rounded-full bg-paper-ink/10">
                        <span
                            className="block h-full origin-left bg-omr-ink transition-transform duration-200 ease-linear"
                            style={{ transform: `scaleX(${seconds / rules.sprint_seconds})` }}
                        />
                    </span>
                )}

                {phase === 'loading' && (
                    <div aria-live="polite" className="mt-6 space-y-3 motion-safe:animate-pulse">
                        <span className="sr-only">{t('Getting your questions…')}</span>
                        <span className="block h-6 w-4/5 rounded-lg bg-paper-ink/10" />
                        {[0, 1, 2, 3].map((i) => (
                            <span key={i} className="block h-12 rounded-2xl bg-paper-ink/[.06]" />
                        ))}
                    </div>
                )}

                {phase === 'failed' && (
                    <div className="py-8 text-center">
                        <p className="font-semibold">{t('The questions did not load. Check your internet.')}</p>
                        <button
                            type="button"
                            onClick={() => load(chosen.slug, mode)}
                            className="btn mt-4 bg-paper-ink text-paper hover:bg-graphite"
                        >
                            <Icon name="refresh" className="size-4" />
                            {t('Try again')}
                        </button>
                    </div>
                )}

                {phase === 'play' && (
                    <div key={q.id} className="animate-rise">
                        {q.sources && (
                            <p className="mt-4 flex flex-wrap gap-2">
                                <PastExamBadges exams={q.sources} />
                            </p>
                        )}
                        <p className="mt-4 text-lg leading-snug font-semibold text-pretty sm:text-xl">
                            <MathText text={q.stem} />
                        </p>
                        <div role="group" aria-label={t('Answers')} className="mt-4 grid gap-2">
                            {q.options.map((option, i) => {
                                const isRight = answered && i === q.correct;
                                const isWrong = answered && i === picked && i !== q.correct;

                                return (
                                    <button
                                        key={option.id}
                                        type="button"
                                        disabled={answered}
                                        aria-pressed={i === picked}
                                        onClick={() => setPicks([...picks, i])}
                                        className={`flex min-h-12 items-center gap-3 rounded-2xl border-2 px-3 py-2 text-left font-medium transition focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-graphite enabled:active:scale-[.985] ${
                                            isRight
                                                ? 'border-[#178a50] bg-[#e2f5ea]'
                                                : isWrong
                                                  ? 'border-omr-ink bg-[#fbe7e0]'
                                                  : `border-paper-ink/12 ${answered ? 'opacity-55' : 'hover:border-paper-ink/45'}`
                                        }`}
                                    >
                                        <span
                                            className={`relative grid size-7 shrink-0 place-items-center overflow-hidden rounded-full border-2 text-sm leading-none ${
                                                i === picked ? 'border-graphite text-white' : 'border-paper-ink/45'
                                            }`}
                                        >
                                            {i === picked && (
                                                <span className="absolute inset-0 animate-pencil bg-graphite" />
                                            )}
                                            <span className="relative">{letters[i]}</span>
                                        </span>
                                        <span className="min-w-0 flex-1">
                                            <MathText text={option.text} />
                                        </span>
                                        {isRight && <Icon name="check" className="size-5 shrink-0 text-[#178a50]" />}
                                        {isWrong && <Icon name="close" className="size-5 shrink-0 text-omr-ink" />}
                                    </button>
                                );
                            })}
                        </div>
                        {mode === 'quick' && (
                            <div aria-live="polite">
                                {answered && (
                                    <div className="mt-4 animate-rise">
                                        <p className="text-[15px] leading-relaxed">
                                            <strong
                                                className={picked === q.correct ? 'text-[#0f6b3d]' : 'text-omr-ink'}
                                            >
                                                {picked === q.correct
                                                    ? t('Correct!')
                                                    : t('The right answer is {0}.', letters[q.correct])}
                                            </strong>{' '}
                                            <MathText text={q.explanation} className="text-paper-mute" />
                                        </p>
                                        <div className="mt-4 flex items-center justify-between gap-3">
                                            <span className="text-xs text-paper-mute">
                                                {q.from_ai ? t('AI-written') : ''}
                                            </span>
                                            <button
                                                type="button"
                                                onClick={next}
                                                className="btn bg-paper-ink px-5 py-3 text-base text-paper hover:bg-graphite"
                                            >
                                                {index === questions.length - 1
                                                    ? t('See my score')
                                                    : t('Next question')}
                                                <Icon name="arrow" className="size-4" />
                                            </button>
                                        </div>
                                    </div>
                                )}
                            </div>
                        )}
                    </div>
                )}

                {phase === 'done' && (
                    <div aria-live="polite" className="animate-rise pt-4 text-center">
                        {played ? (
                            <>
                                <p className="font-display text-7xl leading-none font-extrabold tabular-nums">
                                    {right}
                                    <span className="text-4xl text-paper-mute">/{questions.length}</span>
                                </p>
                                <p className="mt-2 font-display text-2xl font-bold">
                                    {right === questions.length
                                        ? t('All right! The tiger is impressed.')
                                        : right * 2 >= questions.length
                                          ? t('Nicely done!')
                                          : t('A good start. The next round will go better.')}
                                </p>
                                {missed.length > 0 && mode === 'sprint' && (
                                    <details className="mt-4 rounded-2xl bg-paper-ink/5 px-4 py-3 text-left text-sm">
                                        <summary className="font-semibold">{t('See the ones you missed')}</summary>
                                        <ul className="mt-2 space-y-2">
                                            {missed.map((item) => (
                                                <li key={item.id}>
                                                    <MathText text={item.stem} />{' '}
                                                    <strong className="text-[#0f6b3d]">
                                                        <MathText text={item.options[item.correct].text} />
                                                    </strong>
                                                </li>
                                            ))}
                                        </ul>
                                    </details>
                                )}
                            </>
                        ) : (
                            <p className="py-3 font-display text-2xl font-bold">
                                {state.left === 0
                                    ? t('You finished today’s free rounds!')
                                    : t('No questions for this class right now.')}
                            </p>
                        )}

                        <div className="mt-5 rounded-2xl bg-sun p-4 text-sun-ink">
                            <p className="font-semibold text-pretty">
                                {signedIn
                                    ? t('Your account has every chapter, with no limit.')
                                    : state.right > 0
                                      ? t(
                                            'Make a free account today and your {0} right answers are saved in it.',
                                            state.right,
                                        )
                                      : t('Make a free account and practise as much as you like.')}
                            </p>
                            <Link
                                href={account}
                                className="btn mt-3 w-full bg-sun-ink py-3 text-base text-sun hover:brightness-125"
                            >
                                {signedIn ? t('Go to my dashboard') : t('Open my free account')}
                                <Icon name="arrow" className="size-4" />
                            </Link>
                        </div>

                        <div className="mt-3 flex flex-wrap justify-center gap-2">
                            {state.left > 0 && (
                                <>
                                    <button
                                        type="button"
                                        onClick={() => load(chosen.slug, 'sprint')}
                                        className="btn border-2 border-paper-ink/15 hover:border-paper-ink/45"
                                    >
                                        <Icon name="timer" className="size-4" />
                                        {t('{0}-second challenge', rules.sprint_seconds)}
                                    </button>
                                    <button
                                        type="button"
                                        onClick={() => load(chosen.slug, 'quick')}
                                        className="btn border-2 border-paper-ink/15 hover:border-paper-ink/45"
                                    >
                                        <Icon name="refresh" className="size-4" />
                                        {t('{0} more questions', rules.questions)}
                                    </button>
                                </>
                            )}
                            {played && (
                                <button
                                    type="button"
                                    onClick={share}
                                    className="btn border-2 border-paper-ink/15 hover:border-paper-ink/45"
                                >
                                    <Icon name={shared ? 'check' : 'external'} className="size-4" />
                                    {shared ? t('Copied') : t('Challenge a friend')}
                                </button>
                            )}
                        </div>
                        <p className="mt-3 text-sm text-paper-mute">
                            {state.left > 0
                                ? t('{0} free rounds left today', state.left)
                                : t('New free rounds open tomorrow.')}
                        </p>
                    </div>
                )}
            </section>
        </div>
    );
}
