import { Link } from '@inertiajs/react';
import { dateText } from '@/components/format';
import EmptyState from '@/components/EmptyState';
import AppLayout from '@/layouts/AppLayout';

interface Score {
    answered: number;
    correct: number;
    accuracy: number;
}

interface Progress {
    stats: { tests: number; answered: number; correct: number; accuracy: number };
    subjects: (Score & { subject_id: number; name_en: string; name_bn: string })[];
    weak: (Score & { chapter_id: number; subject: string; number: number; name: string })[];
    tests: { id: number; title: string; percent: number; submitted_at: string }[];
}

interface SubjectMastery {
    subject_id: number;
    slug: string;
    name_en: string;
    name_bn: string;
    chapters: number;
    strong: number;
    mastered: number;
}

export default function Show({
    progress,
    weakAfter,
    mastery = [],
}: {
    progress: Progress;
    weakAfter: number;
    mastery?: SubjectMastery[];
}) {
    const { stats } = progress;

    return (
        <AppLayout title="Progress">
            <div className="flex flex-wrap items-center justify-between gap-3">
                <h1 className="text-2xl font-bold">Your progress</h1>
                <Link href="/placement" className="btn-soft py-2">
                    Take the placement test · প্লেসমেন্ট টেস্ট
                </Link>
            </div>

            <section className="mt-4 grid grid-cols-3 gap-3">
                <Stat label="Tests taken" value={stats.tests} />
                <Stat label="Questions answered" value={stats.answered} />
                <Stat label="Accuracy" value={stats.answered ? `${stats.accuracy}%` : '–'} />
            </section>

            {mastery.length > 0 && (
                <section className="card mt-6 p-5">
                    <h2 className="font-semibold">Chapters mastered · আয়ত্ত করা অধ্যায়</h2>
                    <p className="text-xs text-mute">
                        Mastered means 80% or more right, practised on at least two different days.
                    </p>
                    <ul className="mt-3 grid gap-3 sm:grid-cols-2">
                        {mastery.map((m) => (
                            <li key={m.subject_id}>
                                <Link
                                    href={`/subjects/${m.slug}`}
                                    className="flex justify-between text-sm hover:text-pri"
                                >
                                    <span>{m.name_en}</span>
                                    <span className="text-mute">
                                        ★ {m.mastered} · {m.strong} strong · of {m.chapters}
                                    </span>
                                </Link>
                                <Bar percent={m.chapters ? Math.round((m.mastered / m.chapters) * 100) : 0} />
                            </li>
                        ))}
                    </ul>
                </section>
            )}

            {stats.answered === 0 ? (
                <p className="card mt-6 p-6 text-center text-mute">
                    Answer a few questions and your strong and weak areas will show here.{' '}
                    <Link href="/tests/new" className="text-pri hover:underline">
                        Start a test
                    </Link>
                </p>
            ) : (
                <div className="mt-6 grid gap-6 lg:grid-cols-2">
                    <section className="card p-5">
                        <h2 className="font-semibold">By subject</h2>
                        <ul className="mt-3 space-y-3">
                            {progress.subjects.map((s) => (
                                <li key={s.subject_id}>
                                    <div className="flex justify-between text-sm">
                                        <span>{s.name_en}</span>
                                        <span className="text-mute">
                                            {s.accuracy}% of {s.answered}
                                        </span>
                                    </div>
                                    <Bar percent={s.accuracy} />
                                </li>
                            ))}
                        </ul>
                    </section>

                    <section className="card p-5">
                        <h2 className="font-semibold">Chapters to work on</h2>
                        <p className="text-xs text-mute">
                            Your lowest scores, from chapters with at least {weakAfter} answers.
                        </p>
                        {progress.weak.length === 0 ? (
                            <EmptyState
                                icon="chart"
                                text="Not enough answers yet to find your weak chapters."
                                bn="দুর্বল অধ্যায় বের করতে আরও কিছু প্রশ্নের উত্তর দাও।"
                                href="/dashboard#subjects"
                                action="Practise a chapter · অনুশীলন করো"
                                className="border-0"
                            />
                        ) : (
                            <ul className="mt-3 divide-y divide-line">
                                {progress.weak.map((c) => (
                                    <li
                                        key={c.chapter_id}
                                        className="flex items-center justify-between gap-3 py-2 text-sm"
                                    >
                                        <span className="min-w-0">
                                            <span className="block truncate">
                                                {c.number}. {c.name}
                                            </span>
                                            <span className="text-xs text-mute">{c.subject}</span>
                                        </span>
                                        <span
                                            className={`shrink-0 font-semibold ${c.accuracy < 50 ? 'text-bad' : 'text-warn'}`}
                                        >
                                            {c.accuracy}%
                                        </span>
                                    </li>
                                ))}
                            </ul>
                        )}
                    </section>

                    {progress.tests.length > 0 && (
                        <section className="card p-5 lg:col-span-2">
                            <h2 className="font-semibold">Mock test scores</h2>
                            <div
                                className="mt-4 flex h-40 items-end gap-2"
                                role="list"
                                aria-label="Recent mock test scores"
                            >
                                {progress.tests.map((t) => (
                                    <Link
                                        key={t.id}
                                        href={`/tests/${t.id}`}
                                        role="listitem"
                                        title={`${t.title}: ${t.percent}% on ${dateText(t.submitted_at)}`}
                                        className="flex h-full min-w-6 flex-1 flex-col justify-end"
                                    >
                                        <span className="mb-1 text-center text-[10px] text-mute">
                                            {Math.round(t.percent)}
                                        </span>
                                        <span
                                            className="rounded-t bg-pri hover:opacity-80"
                                            style={{ height: `${Math.max(2, t.percent)}%` }}
                                        />
                                    </Link>
                                ))}
                            </div>
                        </section>
                    )}
                </div>
            )}
        </AppLayout>
    );
}

function Bar({ percent }: { percent: number }) {
    const tone = percent >= 70 ? 'bg-ok' : percent >= 50 ? 'bg-warn' : 'bg-bad';
    return (
        <div className="mt-1 h-2 overflow-hidden rounded-full bg-line">
            <div className={`h-full ${tone}`} style={{ width: `${percent}%` }} />
        </div>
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
