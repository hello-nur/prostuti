import { Link, usePage } from '@inertiajs/react';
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
import Icon, { type IconName } from '@/components/Icon';
import SubjectArt from '@/components/SubjectArt';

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
    dose_started = false,
    routine = [],
}: {
    routine?: RoutinePaper[];
    dose_started?: boolean;
    due: number;
    streak: StreakState;
    xp: XPState;
    live: Exam | null;
    track: Track;
    subjects: Subject[];
    recent: Attempt[];
    stats: Stats;
}) {
    const { auth, studyAI } = usePage<SharedProps>().props;
    const user = auth.user!;
    const tools: { href: string; icon: IconName; title: string; text: string; ai?: boolean }[] = [
        { href: '/tests/new', icon: 'timer', title: 'Mock test', text: 'Timed, with negative marking' },
        { href: '/bank', icon: 'book', title: 'Board questions', text: 'Past SSC, HSC and admission MCQs' },
        { href: '/creative', icon: 'pen', title: 'Creative questions', text: 'CQ with model answers' },
        {
            href: '/ai-practice',
            icon: 'sparkles',
            title: 'AI practice',
            text: 'Fresh questions on one chapter',
            ai: true,
        },
        { href: '/tutor', icon: 'chat', title: 'AI tutor', text: 'Ask anything in your syllabus', ai: true },
        { href: '/progress', icon: 'chart', title: 'Progress', text: 'Strong and weak chapters' },
    ];
    const shown = tools.filter((t) => !t.ai || studyAI);

    return (
        <AppLayout title="Home">
            <section className="flex flex-wrap items-end justify-between gap-4">
                <div>
                    <p className="text-sm text-mute">
                        {track.level?.name_en} · {track.name_en}{' '}
                        <Link href="/profile/class" className="text-pri hover:underline">
                            change
                        </Link>
                    </p>
                    <h1 className="mt-1 text-2xl font-bold">Hello, {user.name.split(' ')[0]}!</h1>
                </div>
                <Link href="/tests/new" className="btn-pri">
                    Start a mock test
                </Link>
            </section>

            <Link href="/today" className="card mt-6 flex items-center gap-4 p-4 hover:border-pri">
                <span className="grid size-11 shrink-0 place-items-center rounded-xl bg-warn-soft text-xl">🔥</span>
                <span className="min-w-0 flex-1">
                    <span className="block font-semibold">
                        {streak.done_today
                            ? 'Daily Dose done for today'
                            : dose_started
                              ? 'Finish your Daily Dose'
                              : 'Your Daily Dose is ready'}{' '}
                        · আজকের ডোজ
                    </span>
                    <span className="block text-sm text-mute">
                        {streak.current}-day streak · {xp.total} XP
                    </span>
                </span>
                <span className="shrink-0 text-sm font-medium text-pri">
                    {streak.done_today ? 'See' : dose_started ? 'Continue →' : 'Start →'}
                </span>
            </Link>
            {due > 0 && (
                <Link href="/mistakes" className="mt-2 block text-sm text-pri hover:underline">
                    {due} mistake{due === 1 ? '' : 's'} due for review today · আজকের রিভিউ →
                </Link>
            )}

            {routine.length > 0 && <Countdown papers={routine} />}

            {live && <LiveExam exam={live} />}

            <section className="mt-6 grid grid-cols-3 gap-3">
                <Stat label="Tests taken" value={stats.tests} />
                <Stat label="Questions answered" value={stats.answered} />
                <Stat label="Accuracy" value={stats.answered ? `${stats.accuracy}%` : '–'} />
            </section>

            <h2 className="mt-8 mb-3 font-semibold">Study</h2>
            <section className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
                {shown.map((t) => (
                    <Link key={t.href} href={t.href} className="card flex items-center gap-3 p-4 hover:border-pri">
                        <span className="grid size-11 shrink-0 place-items-center rounded-xl bg-pri-soft text-pri">
                            <Icon name={t.icon} className="size-6" />
                        </span>
                        <span className="min-w-0">
                            <span className="block font-medium">{t.title}</span>
                            <span className="block truncate text-xs text-mute">{t.text}</span>
                        </span>
                    </Link>
                ))}
            </section>

            <h2 className="mt-8 mb-3 font-semibold">Subjects</h2>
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
                        <span className="text-xs leading-snug text-mute">
                            {s.name_bn} · {s.questions_count ?? 0} questions
                        </span>
                    </Link>
                ))}
            </section>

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
