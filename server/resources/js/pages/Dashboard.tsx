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
import AvatarArt from '@/components/AvatarArt';
import Icon from '@/components/Icon';
import MenuArt, { hasMenuArt } from '@/components/MenuArt';
import { useInMenu, useQuickPages } from '@/components/SiteNav';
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

interface TopStudent {
    rank: number;
    user_id: number;
    name: string;
    xp: number;
    avatar_icon: string | null;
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
    top = [],
}: {
    top?: TopStudent[];
    guide: GuideStep[] | null;
    mastery: SubjectMastery[];
    routine?: RoutinePaper[];
    dose: Dose;
    week: { day: string; done: boolean; frozen?: boolean }[];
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

    const quick = useQuickPages(6);
    const canStart = ready || dose.started;
    const beside = !!unfinished || due > 0 || !!exam || !!live || routine.length > 0 || top.length > 0;

    return (
        <AppLayout title={t('Home')} wide>
            {canStart ? (
                <DailyDose
                    name={user.name}
                    track={track}
                    dose={dose}
                    streak={streak}
                    xp={xp}
                    week={week}
                    rules={rules}
                />
            ) : (
                <>
                    <Greeting name={user.name} track={track} />
                    <EmptyState
                        icon="book"
                        text={t('Questions for your group are being written. We will add them soon.')}
                        href="/profile/class"
                        action={t('See other groups')}
                    />
                </>
            )}

            {quick.length > 0 && (
                <nav
                    aria-label={t('Quick start')}
                    className="card mt-4 grid grid-cols-3 gap-y-3 rounded-3xl px-2 py-4 sm:mt-5 sm:grid-cols-6"
                >
                    {quick.map((i) => (
                        <Link
                            key={i.href}
                            href={i.href}
                            className="group flex flex-col items-center gap-1.5 rounded-xl py-1 text-center text-sm font-semibold leading-tight outline-none focus-visible:ring-2 focus-visible:ring-pri/40"
                        >
                            {hasMenuArt(i.href) && (
                                <MenuArt
                                    href={i.href}
                                    className="size-13 transition-transform duration-200 group-hover:-translate-y-0.5 sm:size-15"
                                />
                            )}
                            {i.label}
                        </Link>
                    ))}
                </nav>
            )}

            {guide && <GettingStarted steps={guide} />}

            <div className={`mt-6 grid gap-6 ${beside ? 'lg:grid-cols-[minmax(0,1fr)_340px] lg:items-start' : ''}`}>
                {beside && (
                    <aside className="space-y-3 lg:order-2">
                        <h2 className="text-xl font-bold">{t('To do today')}</h2>
                        {live && <LiveExam exam={live} />}
                        {unfinished && (
                            <Todo
                                href={`/tests/${unfinished.id}`}
                                icon="timer"
                                tone="bg-sky-soft text-sky"
                                title={testTitle(unfinished.title)}
                                hint={t('Continue where you left off')}
                            />
                        )}
                        {due > 0 && (
                            <Todo
                                href="/mistakes"
                                icon="refresh"
                                tone="bg-bad-soft text-bad"
                                title={t('{0} mistake{1} to fix today', due, due === 1 ? '' : 's')}
                                hint={t('Try the ones you got wrong again')}
                            />
                        )}
                        {exam && <NextExam exam={exam} today={today} />}
                        {routine.length > 0 && <Countdown papers={routine} />}
                        {top.length > 0 && <Podium top={top} />}
                    </aside>
                )}
                <section aria-labelledby="subjects">
                    <h2 id="subjects" className="mb-3 scroll-mt-20 text-xl font-bold">
                        {t('My subjects')}
                    </h2>
                    <div
                        className={`grid grid-cols-2 gap-3 sm:grid-cols-3 ${beside ? '' : 'lg:grid-cols-4 xl:grid-cols-5'}`}
                    >
                        {subjects.map((s) => (
                            <Link
                                key={s.id}
                                href={`/subjects/${s.slug}`}
                                className="card group flex flex-col items-center gap-1.5 rounded-3xl px-3 pt-3 pb-4 text-center transition hover:border-pri active:scale-[.98]"
                            >
                                <SubjectArt
                                    slug={s.slug}
                                    icon={s.icon}
                                    className="aspect-4/3 w-full max-w-30 transition-transform duration-300 ease-out group-hover:-translate-y-0.5"
                                />
                                <span className="font-semibold leading-snug">{say(s.name_en, s.name_bn)}</span>
                                <SubjectBar level={levels.get(s.id)} questions={s.questions_count ?? 0} />
                            </Link>
                        ))}
                    </div>
                </section>
            </div>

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
        <section className="card mt-4 p-5 sm:mt-5" aria-labelledby="getting-started">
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
            <ol className="mt-3 grid gap-1 lg:grid-cols-2">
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

/** Who is studying, and for what. */
function Greeting({ name, track }: { name: string; track: Track }) {
    return (
        <section className="mb-4">
            <GroupLine track={track} className="text-mute" link="text-pri" />
            <h1 className="mt-1 text-3xl font-bold">{t('Hello, {0}!', name.split(' ')[0])}</h1>
        </section>
    );
}

function GroupLine({ track, className, link }: { track: Track; className: string; link: string }) {
    return (
        <p className={`text-sm ${className}`}>
            {say(track.level?.name_en, track.level?.name_bn)} · {say(track.name_en, track.name_bn)}{' '}
            <Link href="/profile/class" className={`font-semibold hover:underline ${link}`}>
                {t('change')}
            </Link>
        </p>
    );
}

function Todo({
    href,
    icon,
    tone,
    title,
    hint,
}: {
    href: string;
    icon: 'timer' | 'refresh';
    tone: string;
    title: string;
    hint: string;
}) {
    return (
        <Link href={href} className="card flex items-center gap-3 p-4 hover:border-pri">
            <span className={`grid size-12 shrink-0 place-items-center rounded-2xl ${tone}`}>
                <Icon name={icon} className="size-6" />
            </span>
            <span className="min-w-0 flex-1">
                <span className="block font-semibold leading-snug">{title}</span>
                <span className="block text-sm text-mute">{hint}</span>
            </span>
            <Icon name="arrow" className="size-5 shrink-0 text-pri" />
        </Link>
    );
}

/** The three students of this week's league with the most XP, second and third beside the first. */
function Podium({ top }: { top: TopStudent[] }) {
    const board = useInMenu('/leaderboard');
    const steps = ['h-18 bg-sun', 'h-13 bg-[#c9d6e6]', 'h-10 bg-[#f0b48a]'];

    return (
        <section className="card rounded-3xl px-4 pt-4" aria-labelledby="week-best">
            <div className="mb-3 flex items-baseline justify-between gap-2">
                <h2 id="week-best" className="text-lg font-bold">
                    {t("This week's best")}
                </h2>
                {board && (
                    <Link href="/leaderboard" className="text-sm font-semibold text-pri hover:underline">
                        {t('See all')}
                    </Link>
                )}
            </div>
            <ol className="grid grid-cols-3 items-end gap-2">
                {top.map((s, i) => (
                    <li
                        key={s.user_id}
                        className={`flex min-w-0 flex-col items-center text-sm font-semibold ${['order-2', 'order-1', 'order-3'][i]}`}
                    >
                        {s.avatar_icon ? (
                            <AvatarArt icon={s.avatar_icon} className={i ? 'size-13' : 'size-16'} />
                        ) : (
                            <span
                                className={`grid place-items-center rounded-full bg-pri-soft text-xl font-bold text-pri ${i ? 'size-13' : 'size-16'}`}
                            >
                                {s.name.slice(0, 1).toUpperCase()}
                            </span>
                        )}
                        <span className="mt-1 w-full truncate text-center">{s.name.split(' ')[0]}</span>
                        <span className="text-xs font-normal text-mute">{t('{0} XP', s.xp)}</span>
                        <span
                            aria-label={t('No. {0}', s.rank)}
                            className={`mt-1.5 grid w-full place-items-center rounded-t-xl font-display text-2xl font-bold text-sun-ink ${steps[i]}`}
                        >
                            {i + 1}
                        </span>
                    </li>
                ))}
            </ol>
        </section>
    );
}

/** An answer sheet being filled in with a pencil. */
function SheetPicture() {
    const filled = [1, 0, 3, 2];
    return (
        <svg viewBox="20 0 200 190" aria-hidden="true" className="hidden w-44 shrink-0 md:block lg:w-48">
            <g transform="rotate(-7 110 95)">
                <rect x="42" y="12" width="122" height="164" rx="12" fill="#06382a" />
                <rect x="36" y="6" width="122" height="164" rx="12" fill="#fffdf6" />
                <path d="M48 6h98a12 12 0 0 1 12 12v14H36V18A12 12 0 0 1 48 6z" fill="#ffc542" />
                {[0, 1, 2, 3, 4].map((row) => (
                    <g key={row}>
                        <rect x="46" y={45 + row * 24} width="10" height="6" rx="3" fill="#1c2521" />
                        {[0, 1, 2, 3].map((col) => (
                            <circle
                                key={col}
                                cx={76 + col * 21}
                                cy={48 + row * 24}
                                r="7.5"
                                fill={filled[row] === col ? '#1c2521' : 'none'}
                                stroke={filled[row] === col ? '#1c2521' : '#d98873'}
                                strokeWidth="2"
                            />
                        ))}
                    </g>
                ))}
            </g>
            <g transform="rotate(38 168 110)">
                <rect x="158" y="38" width="20" height="100" fill="#ef6a4c" />
                <rect x="158" y="38" width="7" height="100" fill="#ff8a6e" />
                <rect x="158" y="26" width="20" height="14" rx="4" fill="#f4a9bd" />
                <path d="M158 138h20l-10 24z" fill="#ffe3b3" />
                <path d="M164.5 153h7l-3.5 9z" fill="#1c2521" />
            </g>
        </svg>
    );
}

/** The first thing to do today: the Daily Dose, with the streak drawn as answer bubbles that fill day by day. */
function DailyDose({
    name,
    track,
    dose,
    streak,
    xp,
    week,
    rules,
}: {
    name: string;
    track: Track;
    dose: Dose;
    streak: StreakState;
    xp: XPState;
    week: { day: string; done: boolean; frozen?: boolean }[];
    rules: Rules;
}) {
    const button =
        'inline-flex min-h-13 w-full items-center justify-center rounded-2xl bg-sun px-8 text-lg font-bold text-sun-ink outline-none transition hover:brightness-105 focus-visible:ring-4 focus-visible:ring-white/50 disabled:opacity-60 sm:w-auto';

    return (
        <section className="rounded-3xl bg-board p-5 text-white sm:p-7">
            <div className="flex flex-wrap items-center gap-6 md:flex-nowrap lg:gap-8">
                <div className="min-w-0 flex-1 basis-full md:basis-0">
                    <GroupLine track={track} className="text-board-mute" link="text-white underline" />
                    <h1 className="mt-1 text-3xl leading-tight font-bold text-balance lg:text-4xl lg:leading-tight">
                        {t('Hello, {0}!', name.split(' ')[0])}
                    </h1>
                    <h2 className="mt-1 text-xl font-semibold text-balance">
                        {dose.finished
                            ? t('Well done, today is complete!')
                            : dose.started
                              ? t('{0} of {1} done, {2} to go', dose.answered, dose.total, dose.total - dose.answered)
                              : t("Today's {0} questions are ready", dose.total)}
                    </h2>
                    <p className="mt-0.5 text-board-mute">
                        <span className="font-semibold">{t('Daily Dose')}</span> ·{' '}
                        {dose.finished
                            ? t('Come back tomorrow to keep your streak.')
                            : t('Short questions picked for you.')}
                    </p>
                    <div className="mt-4">
                        {dose.finished && dose.attempt_id ? (
                            <Link href={`/tests/${dose.attempt_id}`} className={button}>
                                {t('See answers')}
                            </Link>
                        ) : (
                            !dose.finished && (
                                <Form action="/today" method="post">
                                    {({ processing }) => (
                                        <button className={button} disabled={processing}>
                                            {dose.started ? t('Continue') : t('Start')}
                                        </button>
                                    )}
                                </Form>
                            )
                        )}
                    </div>
                </div>
                <SheetPicture />
                <div className="w-full min-w-0 rounded-2xl bg-black/20 p-4 md:w-80 md:shrink-0">
                    <p className="flex items-baseline gap-2">
                        <b className="font-display text-4xl leading-none text-sun">{streak.current}</b>
                        <span className="font-semibold">{t('day streak')}</span>
                        <span className="ml-auto text-sm text-board-mute">{t('{0} XP', xp.total)}</span>
                    </p>
                    <ol aria-label={t('This week')} className="mt-3 flex justify-between gap-1 text-xs text-board-mute">
                        {week.map((d, i) => (
                            <li key={d.day} className="flex min-w-0 flex-1 flex-col items-center gap-1">
                                <span
                                    className={`grid size-8 place-items-center rounded-full ${
                                        d.done
                                            ? 'bg-sun text-sun-ink'
                                            : d.frozen
                                              ? 'bg-sky-soft text-sky'
                                              : i === week.length - 1
                                                ? 'border-3 border-sun'
                                                : 'border-2 border-white/35'
                                    }`}
                                >
                                    {d.done && <Icon name="check" className="size-4.5" />}
                                    {!d.done && d.frozen && (
                                        <span aria-hidden className="text-base leading-none">
                                            ❄
                                        </span>
                                    )}
                                    <span className="sr-only">
                                        {d.done ? t('done') : d.frozen ? t('saved by a streak freeze') : t('not done')}
                                    </span>
                                </span>
                                {i === week.length - 1
                                    ? t('today')
                                    : new Date(d.day + 'T00:00:00').toLocaleDateString(dateLocale, {
                                          weekday: 'short',
                                      })}
                            </li>
                        ))}
                    </ol>
                    <details className="mt-3 text-sm text-board-mute">
                        <summary className="cursor-pointer font-semibold text-white">
                            {t('How streaks and XP work')}
                        </summary>
                        <ul className="mt-2 list-disc space-y-1 pl-5">
                            <li>{t('{0} streak freeze{1}', streak.freezes, streak.freezes === 1 ? '' : 's')}</li>
                            <li>
                                {t('Finish the Daily Dose every day to grow your streak. Days follow Bangladesh time.')}
                            </li>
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
                        <Link href="/help#daily-dose" className="mt-2 inline-block font-semibold text-white underline">
                            {t('More in Help')}
                        </Link>
                    </details>
                </div>
            </div>
        </section>
    );
}

/** How long is left to the next exam the student follows on the exam calendar. */
function NextExam({ exam, today }: { exam: ExamDates; today: string }) {
    const days = daysTo(exam.exam_on!, today);

    return (
        <Link href="/exam-calendar" className="card flex items-center gap-4 p-4 hover:border-pri">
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
            className={`card flex items-center gap-4 p-4 hover:border-pri ${started ? 'border-bad' : ''}`}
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
    source_name: string | null;
    source_link: string | null;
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
        <section className="card p-4">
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
            {(next.link || next.source_name) && (
                <p className="mt-2 flex flex-wrap gap-x-3 text-xs text-mute">
                    {next.link && (
                        <a href={next.link} target="_blank" rel="noreferrer" className="text-pri hover:underline">
                            {t('Official routine ↗')}
                        </a>
                    )}
                    {next.source_name && (
                        <span>
                            {t('Dates from:')}{' '}
                            {next.source_link ? (
                                <a
                                    href={next.source_link}
                                    target="_blank"
                                    rel="noreferrer"
                                    className="text-pri hover:underline"
                                >
                                    {next.source_name}
                                </a>
                            ) : (
                                next.source_name
                            )}
                        </span>
                    )}
                </p>
            )}
        </section>
    );
}
