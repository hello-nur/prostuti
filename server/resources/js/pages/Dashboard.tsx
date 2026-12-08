import { Link, usePage } from '@inertiajs/react';
import AppLayout from '@/layouts/AppLayout';
import type { Attempt, SharedProps, Subject, Track } from '@/types';
import { scoreText } from '@/components/format';

interface Stats {
    tests: number;
    answered: number;
    correct: number;
    accuracy: number;
}

export default function Dashboard({
    track,
    subjects,
    recent,
    stats,
}: {
    track: Track;
    subjects: Subject[];
    recent: Attempt[];
    stats: Stats;
}) {
    const user = usePage<SharedProps>().props.auth.user!;

    return (
        <AppLayout title="Home">
            <section className="flex flex-wrap items-end justify-between gap-4">
                <div>
                    <p className="text-sm text-mute">
                        {track.level?.name_en} · {track.name_en}{' '}
                        <Link href="/profile" className="text-pri hover:underline">
                            change
                        </Link>
                    </p>
                    <h1 className="mt-1 text-2xl font-bold">Hello, {user.name.split(' ')[0]}!</h1>
                </div>
                <Link href="/tests/new" className="btn-pri">
                    Start a mock test
                </Link>
            </section>

            <section className="mt-6 grid grid-cols-3 gap-3">
                <Stat label="Tests taken" value={stats.tests} />
                <Stat label="Questions answered" value={stats.answered} />
                <Stat label="Accuracy" value={stats.answered ? `${stats.accuracy}%` : '–'} />
            </section>

            <h2 className="mt-8 mb-3 font-semibold">Subjects</h2>
            <section className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
                {subjects.map((s) => (
                    <Link
                        key={s.id}
                        href={`/subjects/${s.slug}`}
                        className="card flex items-center gap-3 p-4 hover:border-pri"
                    >
                        <span className="grid size-11 shrink-0 place-items-center rounded-xl bg-pri-soft text-lg text-pri">
                            {s.icon}
                        </span>
                        <span className="min-w-0">
                            <span className="block truncate font-medium">{s.name_en}</span>
                            <span className="block truncate text-xs text-mute">
                                {s.name_bn} · {s.questions_count ?? 0} questions
                            </span>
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

function Stat({ label, value }: { label: string; value: string | number }) {
    return (
        <div className="card p-4">
            <p className="text-2xl font-bold">{value}</p>
            <p className="text-xs text-mute">{label}</p>
        </div>
    );
}
