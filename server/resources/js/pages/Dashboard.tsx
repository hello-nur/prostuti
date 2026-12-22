import { Form, Link, router, usePage } from '@inertiajs/react';
import { useEffect, useState } from 'react';
import AppLayout from '@/layouts/AppLayout';
import { dateLocale, say, t } from '@/lib/lang';
import {
    dhakaTime,
    type Attempt,
    type Exam,
    type ExamDates,
    type SharedProps,
    type StreakState,
    type Subject,
    type Track,
    type XPState,
} from '@/types';
import { scoreText, testTitle } from '@/components/format';
import { daysTo, showDay, showTime } from '@/components/examDates';
import EmptyState from '@/components/EmptyState';
import Icon from '@/components/Icon';
import SubjectArt from '@/components/SubjectArt';

interface Dose {
    total: number;
    answered: number;
    started: boolean;
    finished: boolean;
    attempt_id: number | null;
}

interface Rules {
    xp_correct: number;
    xp_review: number;
    xp_daily: number;
    xp_mock: number;
    freeze_after: number;
}

interface GuideStep {
    key: string;
    en: string;
    bn: string;
    href: string;
    done: boolean;
    optional: boolean;
}

interface SubjectMastery {
    subject_id: number;
    chapters: number;
    strong: number;
    mastered: number;
}

interface Stats {
    tests: number;
    answered: number;
    correct: number;
    accuracy: number;
}

export default function Dashboard({
    live,
    exam,
    today,
    track,
    subjects,
    recent,
    stats,
    streak,
    xp,
    due,
    dose,
    week,
    rules,
    unfinished,
    guide,
    mastery,
    routine = [],
}: {
    guide: GuideStep[] | null;
    mastery: SubjectMastery[];
    routine?: RoutinePaper[];
    dose: Dose;
    week: { day: string; done: boolean }[];
    rules: Rules;
    unfinished: Attempt | null;
    due: number;
    streak: StreakState;
    xp: XPState;
    live: Exam | null;
    exam: ExamDates | null;
    today: string;
    track: Track;
    subjects: Subject[];
    recent: Attempt[];
    stats: Stats;
}) {
    const user = usePage<SharedProps>().props.auth.user!;
    const ready = subjects.some((s) => (s.questions_count ?? 0) > 0);
    const levels = new Map(mastery.map((m) => [m.subject_id, m]));

    return (
        <AppLayout title={t('Home')}>
            <section>
                <p className="text-sm text-mute">
                    {say(track.level?.name_en, track.level?.name_bn)} · {say(track.name_en, track.name_bn)}{' '}
                    <Link href="/profile/class" className="text-pri hover:underline">
                        {t('change')}
                    </Link>
                </p>
                <h1 className="mt-1 text-2xl font-bold">{t('Hello, {0}!', user.name.split(' ')[0])}</h1>
            </section>

            {ready || dose.started ? (
                <DailyDose dose={dose} streak={streak} xp={xp} week={week} rules={rules} />
            ) : (
                <EmptyState
                    icon="book"
                    text={t('Questions for your group are being written. We will add them soon.')}
                    href="/profile/class"
                    action={t('See other groups')}
                />
            )}

            {guide && <GettingStarted steps={guide} />}

            {unfinished && (
                <Link
                    href={`/tests/${unfinished.id}`}
                    className="card mt-4 flex items-center gap-4 p-4 hover:border-pri"
                >
                    <span className="grid size-11 shrink-0 place-items-center rounded-xl bg-sky-soft text-sky">
                        <Icon name="timer" className="size-6" />
                    </span>
                    <span className="min-w-0 flex-1">
                        <span className="block text-sm text-mute">{t('Continue where you left off')}</span>
                        <span className="block truncate font-semibold">{testTitle(unfinished.title)}</span>
                    </span>
                    <span className="shrink-0 text-sm font-medium text-pri">{t('Continue →')}</span>
                </Link>
            )}
            {due > 0 && (
                <Link href="/mistakes" className="card mt-4 flex items-center gap-4 p-4 hover:border-pri">
                    <span className="grid size-11 shrink-0 place-items-center rounded-xl bg-bad-soft text-bad">
                        <Icon name="refresh" className="size-6" />
                    </span>
                    <span className="min-w-0 flex-1">
                        <span className="block font-semibold">
                            {t('{0} mistake{1} to fix today', due, due === 1 ? '' : 's')}
                        </span>
                    </span>
                    <span className="shrink-0 text-sm font-medium text-pri">{t('Review →')}</span>
                </Link>
            )}

            {exam && <NextExam exam={exam} today={today} />}

            {routine.length > 0 && <Countdown papers={routine} />}

            {live && <LiveExam exam={live} />}

            <h2 id="subjects" className="mt-8 mb-3 scroll-mt-20 text-lg font-semibold">
                {t('Subjects')}
            </h2>
            <section className="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-4">
                {subjects.map((s) => (
                    <Link
                        key={s.id}
                        href={`/subjects/${s.slug}`}
                        className="card group flex flex-col items-center gap-1.5 px-3 pt-3 pb-4 text-center transition hover:border-pri active:scale-[.98]"
                    >
                        <SubjectArt
                            slug={s.slug}
                            icon={s.icon}
                            className="aspect-4/3 w-full max-w-33 transition-transform duration-300 ease-out group-hover:-translate-y-0.5"
                        />
                        <span className="font-semibold leading-snug">{say(s.name_en, s.name_bn)}</span>
                        <SubjectBar level={levels.get(s.id)} questions={s.questions_count ?? 0} />
                    </Link>
                ))}
            </section>

            {stats.answered > 0 && (
                <section className="mt-8 grid grid-cols-3 gap-3">
                    <Stat label={t('Tests taken')} value={stats.tests} />
                    <Stat label={t('Questions answered')} value={stats.answered} />
                    <Stat label={t('Accuracy')} value={`${stats.accuracy}%`} />
                </section>
            )}

            {recent.length > 0 && (
                <>
                    <div className="mt-8 mb-3 flex items-center justify-between">
                        <h2 className="font-semibold">{t('Recent tests')}</h2>
                        <Link href="/tests" className="text-sm text-pri hover:underline">
                            {t('See all')}
                        </Link>
                    </div>
                    <ul className="card divide-y divide-line">
                        {recent.map((a) => (
                            <li key={a.id}>
                                <Link
                                    href={`/tests/${a.id}`}
                                    className="flex items-center justify-between gap-3 p-4 hover:bg-pri-soft/40"
                                >
                                    <span className="min-w-0 truncate text-sm">{testTitle(a.title)}</span>
                                    <span className="shrink-0 text-sm text-mute">{scoreText(a)}</span>
                                </Link>
                            </li>
                        ))}
                    </ul>
                </>
            )}
        </AppLayout>
    );
}

/** How far a student is with a subject: strong and mastered chapters out of all. */
function SubjectBar({ level, questions }: { level?: SubjectMastery; questions: number }) {
    if (questions === 0) return <span className="text-sm text-warn">{t('Coming soon')}</span>;
    const good = level ? level.strong + level.mastered : 0;
    const all = level?.chapters ?? 0;

    return (
        <span className="mt-auto block w-full pt-1">
            <span className="block h-1.5 overflow-hidden rounded-full bg-line" aria-hidden="true">
                <span
                    className="block h-full rounded-full bg-ok"
                    style={{ width: `${all ? Math.round((good / all) * 100) : 0}%` }}
                />
            </span>
            <span className="mt-1 block text-[13px] text-mute">{t('{0} of {1} chapters strong', good, all)}</span>
        </span>
    );
}

/** The checklist that walks a new student through the first visit. It goes away when done or closed. */
function GettingStarted({ steps }: { steps: GuideStep[] }) {
    const next = steps.find((s) => !s.done);

    return (
        <section className="card mt-4 p-5" aria-labelledby="getting-started">
            <div className="flex items-start justify-between gap-3">
                <div>
                    <h2 id="getting-started" className="text-lg font-semibold">
                        {t('Getting started')}
                    </h2>
                    <p className="text-sm text-mute">
                        {t('{0} of {1} done', steps.filter((s) => s.done).length, steps.length)}
                    </p>
                </div>
                <button
                    type="button"
                    aria-label={t('Close getting started')}
                    title={t('Close')}
                    onClick={() => router.delete('/getting-started', { preserveScroll: true })}
                    className="grid size-9 shrink-0 place-items-center rounded-full text-mute hover:bg-pri-soft hover:text-ink"
                >
                    <Icon name="close" />
                </button>
            </div>
            <ol className="mt-3 space-y-1">
                {steps.map((s, i) => {
                    const body = (
                        <>
                            <span
                                className={`grid size-8 shrink-0 place-items-center rounded-full text-sm font-bold ${
                                    s.done
                                        ? 'bg-ok text-white'
                                        : s === next
                                          ? 'bg-pri text-pri-ink'
                                          : 'bg-line text-mute'
                                }`}
                            >
                                {s.done ? <Icon name="check" className="size-4" /> : i + 1}
                            </span>
                            <span className="min-w-0 flex-1 text-left">
                                <span className={`block font-medium ${s.done ? 'text-mute line-through' : ''}`}>
                                    {say(s.en, s.bn)}
                                    {s.optional && !s.done && (
                                        <span className="ml-1.5 text-sm font-normal text-mute">
                                            {t('(you can skip this)')}
                                        </span>
                                    )}
                                </span>
                            </span>
                            {!s.done && <Icon name="arrow" className="size-5 shrink-0 text-pri" />}
                            <span className="sr-only">{s.done ? t('done') : t('not done')}</span>
                        </>
                    );
                    const row = 'flex w-full items-center gap-3 rounded-xl p-2';

                    return (
                        <li key={s.key}>
                            {s.done ? (
                                <div className={row}>{body}</div>
                            ) : s.key === 'dose' ? (
                                <Form action="/today" method="post">
                                    <button className={`${row} hover:bg-pri-soft/60`}>{body}</button>
                                </Form>
                            ) : (
                                <Link href={s.href} className={`${row} hover:bg-pri-soft/60`}>
                                    {body}
                                </Link>
                            )}
                        </li>
                    );
                })}
            </ol>
        </section>
    );
}

/** The first thing to do today: the Daily Dose, with the streak and the week it builds. */
function DailyDose({
    dose,
    streak,
    xp,
    week,
    rules,
}: {
    dose: Dose;
    streak: StreakState;
    xp: XPState;
    week: { day: string; done: boolean }[];
    rules: Rules;
}) {
    return (
        <section className="card mt-6 p-5">
            <div className="flex flex-wrap items-center gap-4">
                <span className="grid size-14 shrink-0 place-items-center rounded-2xl bg-warn-soft text-2xl">🔥</span>
                <div className="min-w-48 flex-1">
                    <h2 className="text-lg font-semibold">{t('Daily Dose')}</h2>
                    <p className="text-sm text-mute">
                        {dose.finished
                            ? t('Done for today! Come back tomorrow to keep your streak.')
                            : dose.started
                              ? t('{0} of {1} answered', dose.answered, dose.total)
                              : t('Start here: {0} short questions picked for you', dose.total)}
                    </p>
                </div>
                {dose.finished && dose.attempt_id ? (
                    <Link href={`/tests/${dose.attempt_id}`} className="btn-soft w-full sm:w-auto">
                        {t('See answers')}
                    </Link>
                ) : (
                    !dose.finished && (
                        <Form action="/today" method="post" className="w-full sm:w-auto">
                            {({ processing }) => (
                                <button className="btn-pri w-full" disabled={processing}>
                                    {dose.started ? t('Continue') : t('Start')}
                                </button>
                            )}
                        </Form>
                    )
                )}
            </div>
            {dose.started && !dose.finished && (
                <div className="mt-4 h-2 rounded-full bg-line">
                    <div
                        className="h-2 rounded-full bg-pri"
                        style={{ width: `${Math.round((dose.answered / Math.max(dose.total, 1)) * 100)}%` }}
                    />
                </div>
            )}
            <ol aria-label={t('This week')} className="mt-4 grid grid-cols-7 gap-1.5 text-center text-xs">
                {week.map((d) => (
                    <li
                        key={d.day}
                        className={`rounded-lg py-1.5 ${d.done ? 'bg-ok-soft text-ok' : 'bg-bg text-mute'}`}
                    >
                        {new Date(d.day + 'T00:00:00').toLocaleDateString(dateLocale, { weekday: 'short' })}
                        <span className="mt-0.5 grid h-4 place-items-center">
                            {d.done ? <Icon name="check" className="size-4" /> : '–'}
                            <span className="sr-only">{d.done ? t('done') : t('not done')}</span>
                        </span>
                    </li>
                ))}
            </ol>
            <p className="mt-3 text-sm">
                {t(
                    '{0}-day streak · {1} XP · {2} streak freeze{3}',
                    streak.current,
                    xp.total,
                    streak.freezes,
                    streak.freezes === 1 ? '' : 's',
                )}
            </p>
            <details className="mt-2 text-sm text-mute">
                <summary className="cursor-pointer text-pri">{t('How streaks and XP work')}</summary>
                <ul className="mt-2 list-disc space-y-1 pl-5">
                    <li>{t('Finish the Daily Dose every day to grow your streak. Days follow Bangladesh time.')}</li>
                    <li>
                        {t(
                            'Right answer +{0} XP, a fixed mistake +{1}, Daily Dose +{2}, mock test +{3}.',
                            rules.xp_correct,
                            rules.xp_review,
                            rules.xp_daily,
                            rules.xp_mock,
                        )}
                    </li>
                    {rules.freeze_after > 0 && (
                        <li>
                            {t(
                                'A {0}-day run earns a streak freeze, which saves your streak on a day you miss.',
                                rules.freeze_after,
                            )}
                        </li>
                    )}
                </ul>
            </details>
        </section>
    );
}

/** How long is left to the next exam the student follows on the exam calendar. */
function NextExam({ exam, today }: { exam: ExamDates; today: string }) {
    const days = daysTo(exam.exam_on!, today);

    return (
        <Link href="/exam-calendar" className="card mt-4 flex items-center gap-4 p-4 hover:border-pri">
            <span className="grid size-14 shrink-0 place-items-center rounded-xl bg-grape-soft text-center leading-tight text-grape">
                <span>
                    <b className="block text-xl tabular-nums">{days}</b>
                    <span className="block text-[11px]">{days === 1 ? t('day') : t('days')}</span>
                </span>
            </span>
            <span className="min-w-0 flex-1">
                <span className="block text-sm text-mute">{t('Your next exam')}</span>
                <span className="block font-semibold">{say(exam.title_en, exam.title_bn)}</span>
                <span className="block text-sm text-mute">
                    {showDay(exam.exam_on!, { weekday: 'short', day: 'numeric', month: 'short' })}
                    {exam.exam_time && `, ${showTime(exam.exam_time)}`}
                </span>
            </span>
            <Icon name="arrow" className="size-5 shrink-0 text-pri" />
        </Link>
    );
}

function LiveExam({ exam }: { exam: Exam }) {
    const started = !!exam.starts_at && Date.parse(exam.starts_at) <= Date.now();

    return (
        <Link
            href={`/exams/${exam.id}`}
            className={`card mt-6 flex items-center gap-4 p-4 hover:border-pri ${started ? 'border-bad' : ''}`}
        >
            <span
                className={`grid size-11 shrink-0 place-items-center rounded-xl ${started ? 'bg-bad-soft text-bad' : 'bg-warn-soft text-warn'}`}
            >
                <Icon name="calendar" className="size-6" />
            </span>
            <span className="min-w-0 flex-1">
                <span className={`text-xs font-semibold ${started ? 'text-bad' : 'text-warn'}`}>
                    {started ? t('Live now') : t('Next live exam')}
                </span>
                <span className="block truncate font-semibold">{exam.title}</span>
                {exam.starts_at && (
                    <span className="block text-sm text-mute">
                        {started && exam.ends_at ? t('Closes {0}', dhakaTime(exam.ends_at)) : dhakaTime(exam.starts_at)}
                    </span>
                )}
            </span>
            <span className="shrink-0 text-sm font-medium text-pri">{started ? t('Sit now →') : t('Details')}</span>
        </Link>
    );
}

function Stat({ label, value }: { label: string; value: string | number }) {
    return (
        <div className="card p-4">
            <p className="text-2xl font-bold">{value}</p>
            <p className="text-xs text-mute">{label}</p>
        </div>
    );
}

interface RoutinePaper {
    id: number;
    paper_name_en: string;
    paper_name_bn: string;
    starts_at: string;
    link: string | null;
}

function Countdown({ papers }: { papers: RoutinePaper[] }) {
    const [open, setOpen] = useState(false);
    const [now, setNow] = useState(() => Date.now());
    useEffect(() => {
        const t = setInterval(() => setNow(Date.now()), 60_000);
        return () => clearInterval(t);
    }, []);
    const next = papers[0];
    const left = Math.max(0, Date.parse(next.starts_at) - now);
    const days = Math.floor(left / 86_400_000);
    const hours = Math.floor((left % 86_400_000) / 3_600_000);
    const when = (iso: string) =>
        new Date(iso).toLocaleString(dateLocale, {
            timeZone: 'Asia/Dhaka',
            weekday: 'short',
            day: 'numeric',
            month: 'short',
            hour: 'numeric',
            minute: '2-digit',
        });

    return (
        <section className="card mt-4 p-4">
            <div className="flex flex-wrap items-center gap-4">
                <span className="grid size-14 shrink-0 place-items-center rounded-xl bg-pri-soft text-center leading-tight text-pri">
                    <b className="text-xl">{days}</b>
                    <span className="text-[10px]">{t('days')}</span>
                </span>
                <span className="min-w-48 flex-1">
                    <span className="block text-xs text-mute">{t('Next paper')}</span>
                    <span className="block font-semibold">{say(next.paper_name_en, next.paper_name_bn)}</span>
                    <span className="block text-sm text-mute">
                        {t('{0} · in {1} days {2} hours', when(next.starts_at), days, hours)}
                    </span>
                </span>
                {papers.length > 1 && (
                    <button
                        className="btn-soft w-full shrink-0 sm:w-auto"
                        aria-expanded={open}
                        onClick={() => setOpen(!open)}
                    >
                        {t('Full routine')}
                    </button>
                )}
            </div>
            {open && (
                <ol className="mt-3 divide-y divide-line border-t border-line text-sm">
                    {papers.map((p) => (
                        <li key={p.id} className="flex justify-between gap-3 py-2">
                            <span>{say(p.paper_name_en, p.paper_name_bn)}</span>
                            <span className="shrink-0 text-mute">{when(p.starts_at)}</span>
                        </li>
                    ))}
                </ol>
            )}
            {next.link && (
                <a
                    href={next.link}
                    target="_blank"
                    rel="noreferrer"
                    className="mt-2 inline-block text-xs text-pri hover:underline"
                >
                    {t('Official routine ↗')}
                </a>
            )}
        </section>
    );
}
