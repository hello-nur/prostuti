import { Form, Link, router, usePage } from '@inertiajs/react';
import { useEffect, useState } from 'react';
import AppLayout from '@/layouts/AppLayout';
import {
    dhakaTime,
    type Attempt,
    type Exam,
    type SharedProps,
    type StreakState,
    type Subject,
    type Track,
    type XPState,
} from '@/types';
import { scoreText } from '@/components/format';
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
    track: Track;
    subjects: Subject[];
    recent: Attempt[];
    stats: Stats;
}) {
    const user = usePage<SharedProps>().props.auth.user!;
    const ready = subjects.some((s) => (s.questions_count ?? 0) > 0);
    const levels = new Map(mastery.map((m) => [m.subject_id, m]));

    return (
        <AppLayout title="Home">
            <section>
                <p className="text-sm text-mute">
                    {track.level?.name_en} · {track.name_en}{' '}
                    <Link href="/profile/class" className="text-pri hover:underline">
                        change
                    </Link>
                </p>
                <h1 className="mt-1 text-2xl font-bold">Hello, {user.name.split(' ')[0]}!</h1>
            </section>

            {ready || dose.started ? (
                <DailyDose dose={dose} streak={streak} xp={xp} week={week} rules={rules} />
            ) : (
                <EmptyState
                    icon="book"
                    text="Questions for your group are being written. We will add them soon."
                    bn="তোমার বিভাগের প্রশ্ন তৈরি হচ্ছে। শিগগিরই পাবে।"
                    href="/profile/class"
                    action="See other groups · অন্য বিভাগ দেখো"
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
                        <span className="block text-sm text-mute">Continue where you left off · যেখানে থেমেছিলে</span>
                        <span className="block truncate font-semibold">{unfinished.title}</span>
                    </span>
                    <span className="shrink-0 text-sm font-medium text-pri">Continue →</span>
                </Link>
            )}
            {due > 0 && (
                <Link href="/mistakes" className="card mt-4 flex items-center gap-4 p-4 hover:border-pri">
                    <span className="grid size-11 shrink-0 place-items-center rounded-xl bg-bad-soft text-bad">
                        <Icon name="refresh" className="size-6" />
                    </span>
                    <span className="min-w-0 flex-1">
                        <span className="block font-semibold">
                            {due} mistake{due === 1 ? '' : 's'} to fix today
                        </span>
                        <span className="block text-sm text-mute">আজকের রিভিউ</span>
                    </span>
                    <span className="shrink-0 text-sm font-medium text-pri">Review →</span>
                </Link>
            )}

            {routine.length > 0 && <Countdown papers={routine} />}

            {live && <LiveExam exam={live} />}

            <h2 id="subjects" className="mt-8 mb-3 scroll-mt-20 text-lg font-semibold">
                Subjects · বিষয়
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
                        <span className="font-semibold leading-snug">{s.name_en}</span>
                        <span className="text-sm leading-snug text-mute">{s.name_bn}</span>
                        <SubjectBar level={levels.get(s.id)} questions={s.questions_count ?? 0} />
                    </Link>
                ))}
            </section>

            {stats.answered > 0 && (
                <section className="mt-8 grid grid-cols-3 gap-3">
                    <Stat label="Tests taken" value={stats.tests} />
                    <Stat label="Questions answered" value={stats.answered} />
                    <Stat label="Accuracy" value={`${stats.accuracy}%`} />
                </section>
            )}

            {recent.length > 0 && (
                <>
                    <div className="mt-8 mb-3 flex items-center justify-between">
                        <h2 className="font-semibold">Recent tests</h2>
                        <Link href="/tests" className="text-sm text-pri hover:underline">
                            See all
                        </Link>
                    </div>
                    <ul className="card divide-y divide-line">
                        {recent.map((a) => (
                            <li key={a.id}>
                                <Link
                                    href={`/tests/${a.id}`}
                                    className="flex items-center justify-between gap-3 p-4 hover:bg-pri-soft/40"
                                >
                                    <span className="min-w-0 truncate text-sm">{a.title}</span>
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
    if (questions === 0) return <span className="text-sm text-warn">Coming soon · শিগগিরই</span>;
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
            <span className="mt-1 block text-[13px] text-mute">
                {good} of {all} chapters strong
            </span>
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
                        Getting started · শুরুর ধাপ
                    </h2>
                    <p className="text-sm text-mute">
                        {steps.filter((s) => s.done).length} of {steps.length} done
                    </p>
                </div>
                <button
                    type="button"
                    aria-label="Close getting started"
                    title="Close"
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
                                    {s.en}
                                    {s.optional && !s.done && (
                                        <span className="ml-1.5 text-sm font-normal text-mute">
                                            (you can skip this)
                                        </span>
                                    )}
                                </span>
                                <span className="block text-sm text-mute">{s.bn}</span>
                            </span>
                            {!s.done && <Icon name="arrow" className="size-5 shrink-0 text-pri" />}
                            <span className="sr-only">{s.done ? 'done' : 'not done'}</span>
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
                    <h2 className="text-lg font-semibold">Daily Dose · আজকের ডোজ</h2>
                    <p className="text-sm text-mute">
                        {dose.finished
                            ? 'Done for today! Come back tomorrow to keep your streak.'
                            : dose.started
                              ? `${dose.answered} of ${dose.total} answered`
                              : `Start here: ${dose.total} short questions picked for you`}
                    </p>
                </div>
                {dose.finished && dose.attempt_id ? (
                    <Link href={`/tests/${dose.attempt_id}`} className="btn-soft w-full sm:w-auto">
                        See answers · উত্তর দেখো
                    </Link>
                ) : (
                    !dose.finished && (
                        <Form action="/today" method="post" className="w-full sm:w-auto">
                            {({ processing }) => (
                                <button className="btn-pri w-full" disabled={processing}>
                                    {dose.started ? 'Continue · চালিয়ে যাও' : 'Start · শুরু করো'}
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
            <ol aria-label="This week" className="mt-4 grid grid-cols-7 gap-1.5 text-center text-xs">
                {week.map((d) => (
                    <li
                        key={d.day}
                        className={`rounded-lg py-1.5 ${d.done ? 'bg-ok-soft text-ok' : 'bg-bg text-mute'}`}
                    >
                        {new Date(d.day + 'T00:00:00').toLocaleDateString('en-GB', { weekday: 'short' })}
                        <span className="mt-0.5 grid h-4 place-items-center">
                            {d.done ? <Icon name="check" className="size-4" /> : '–'}
                            <span className="sr-only">{d.done ? 'done' : 'not done'}</span>
                        </span>
                    </li>
                ))}
            </ol>
            <p className="mt-3 text-sm">
                <b>{streak.current}</b>-day streak · <b>{xp.total}</b> XP · <b>{streak.freezes}</b> streak freeze
                {streak.freezes === 1 ? '' : 's'}
            </p>
            <details className="mt-2 text-sm text-mute">
                <summary className="cursor-pointer text-pri">How streaks and XP work · স্ট্রিক ও XP কীভাবে বাড়ে</summary>
                <ul className="mt-2 list-disc space-y-1 pl-5">
                    <li>Finish the Daily Dose every day to grow your streak. Days follow Bangladesh time.</li>
                    <li>
                        Right answer +{rules.xp_correct} XP, a fixed mistake +{rules.xp_review}, Daily Dose +
                        {rules.xp_daily}, mock test +{rules.xp_mock}.
                    </li>
                    {rules.freeze_after > 0 && (
                        <li>
                            A {rules.freeze_after}-day run earns a streak freeze, which saves your streak on a day you
                            miss.
                        </li>
                    )}
                </ul>
            </details>
        </section>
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
                    {started ? 'Live now' : 'Next live exam'}
                </span>
                <span className="block truncate font-semibold">{exam.title}</span>
                {exam.starts_at && (
                    <span className="block text-sm text-mute">
                        {started && exam.ends_at ? `Closes ${dhakaTime(exam.ends_at)}` : dhakaTime(exam.starts_at)}
                    </span>
                )}
            </span>
            <span className="shrink-0 text-sm font-medium text-pri">{started ? 'Sit now →' : 'Details'}</span>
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
        new Date(iso).toLocaleString('en-GB', {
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
                    <span className="text-[10px]">days</span>
                </span>
                <span className="min-w-48 flex-1">
                    <span className="block text-xs text-mute">Next paper · পরবর্তী পরীক্ষা</span>
                    <span className="block font-semibold">
                        {next.paper_name_en} · {next.paper_name_bn}
                    </span>
                    <span className="block text-sm text-mute">
                        {when(next.starts_at)} · in {days} days {hours} hours
                    </span>
                </span>
                {papers.length > 1 && (
                    <button
                        className="btn-soft w-full shrink-0 sm:w-auto"
                        aria-expanded={open}
                        onClick={() => setOpen(!open)}
                    >
                        Full routine · পূর্ণ রুটিন
                    </button>
                )}
            </div>
            {open && (
                <ol className="mt-3 divide-y divide-line border-t border-line text-sm">
                    {papers.map((p) => (
                        <li key={p.id} className="flex justify-between gap-3 py-2">
                            <span>
                                {p.paper_name_en} · {p.paper_name_bn}
                            </span>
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
                    Official routine ↗
                </a>
            )}
        </section>
    );
}
