import { Link } from '@inertiajs/react';
import { dateText } from '@/components/format';
import { say, t } from '@/lib/lang';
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
        <AppLayout title={t('Progress')}>
            <div className="flex flex-wrap items-center justify-between gap-3">
                <h1 className="text-2xl font-bold">{t('Your progress')}</h1>
                <Link href="/placement" className="btn-soft py-2">
                    {t('Take the placement test')}
                </Link>
            </div>

            <section className="mt-4 grid grid-cols-3 gap-3">
                <Stat label={t('Tests taken')} value={stats.tests} />
                <Stat label={t('Questions answered')} value={stats.answered} />
                <Stat label={t('Accuracy')} value={stats.answered ? `${stats.accuracy}%` : '–'} />
            </section>

            {mastery.length > 0 && (
                <section className="card mt-6 p-5">
                    <h2 className="font-semibold">{t('Chapters mastered')}</h2>
                    <p className="text-xs text-mute">
                        {t('Mastered means 80% or more right, practised on at least two different days.')}
                    </p>
                    <ul className="mt-3 grid gap-3 sm:grid-cols-2">
                        {mastery.map((m) => (
                            <li key={m.subject_id}>
                                <Link
                                    href={`/subjects/${m.slug}`}
                                    className="flex justify-between text-sm hover:text-pri"
                                >
                                    <span>{say(m.name_en, m.name_bn)}</span>
                                    <span className="text-mute">
                                        {t('★ {0} · {1} strong · of {2}', m.mastered, m.strong, m.chapters)}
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
                    {t('Answer a few questions and your strong and weak areas will show here.')}{' '}
                    <Link href="/tests/new" className="text-pri hover:underline">
                        {t('Start a test')}
                    </Link>
                </p>
            ) : (
                <div className="mt-6 grid gap-6 lg:grid-cols-2">
                    <section className="card p-5">
                        <h2 className="font-semibold">{t('By subject')}</h2>
                        <ul className="mt-3 space-y-3">
                            {progress.subjects.map((s) => (
                                <li key={s.subject_id}>
                                    <div className="flex justify-between text-sm">
                                        <span>{say(s.name_en, s.name_bn)}</span>
                                        <span className="text-mute">{t('{0}% of {1}', s.accuracy, s.answered)}</span>
                                    </div>
                                    <Bar percent={s.accuracy} />
                                </li>
                            ))}
                        </ul>
                    </section>

                    <section className="card p-5">
                        <h2 className="font-semibold">{t('Chapters to work on')}</h2>
                        <p className="text-xs text-mute">
                            {t('Your lowest scores, from chapters with at least {0} answers.', weakAfter)}
                        </p>
                        {progress.weak.length === 0 ? (
                            <EmptyState
                                icon="chart"
                                text={t('Not enough answers yet to find your weak chapters.')}
                                href="/dashboard#subjects"
                                action={t('Practise a chapter')}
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
                            <h2 className="font-semibold">{t('Mock test scores')}</h2>
                            <div
                                className="mt-4 flex h-40 items-end gap-2"
                                role="list"
                                aria-label={t('Recent mock test scores')}
                            >
                                {progress.tests.map((test) => (
                                    <Link
                                        key={test.id}
                                        href={`/tests/${test.id}`}
                                        role="listitem"
                                        title={t(
                                            '{0}: {1}% on {2}',
                                            test.title,
                                            test.percent,
                                            dateText(test.submitted_at),
                                        )}
                                        className="flex h-full min-w-6 flex-1 flex-col justify-end"
                                    >
                                        <span className="mb-1 text-center text-[10px] text-mute">
                                            {Math.round(test.percent)}
                                        </span>
                                        <span
                                            className="rounded-t bg-pri hover:opacity-80"
                                            style={{ height: `${Math.max(2, test.percent)}%` }}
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
