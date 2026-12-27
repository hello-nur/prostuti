import { Link, router } from '@inertiajs/react';
import { useState } from 'react';
import { dateText, testTitle } from '@/components/format';
import { say, t } from '@/lib/lang';
import EmptyState from '@/components/EmptyState';
import SubjectArt from '@/components/SubjectArt';
import AppLayout from '@/layouts/AppLayout';

interface Score {
    answered: number;
    correct: number;
    accuracy: number;
}

interface Progress {
    stats: { tests: number; answered: number; correct: number; accuracy: number };
    subjects: (Score & { subject_id: ID; name_en: string; name_bn: string })[];
    weak: (Score & {
        chapter_id: ID;
        subject_id: ID;
        subject: string;
        subject_bn: string;
        number: number;
        name: string;
    })[];
    tests: { id: ID; title: string; percent: number; submitted_at: string }[];
}

interface SubjectMastery {
    subject_id: ID;
    slug: string;
    name_en: string;
    name_bn: string;
    chapters: number;
    strong: number;
    mastered: number;
}

interface Rules {
    strong_score: number;
    mastered_score: number;
    mastery_answers: number;
    mastery_days: number;
}

export default function Show({
    progress,
    weakAfter,
    mastery = [],
    rules,
}: {
    progress: Progress;
    weakAfter: number;
    mastery?: SubjectMastery[];
    rules?: Rules;
}) {
    const { stats } = progress;
    const scores = new Map(progress.subjects.map((s) => [s.subject_id, s]));

    return (
        <AppLayout title={t('Progress')}>
            <header className="flex flex-wrap items-start justify-between gap-3">
                <div className="min-w-0">
                    <h1 className="text-2xl font-bold">{t('Your progress')}</h1>
                    <p className="mt-1 text-mute">
                        {t('How far you have come in each subject, and what to practise next.')}
                    </p>
                </div>
                <Link href="/placement" className="btn-soft py-2">
                    {t('Take the placement test')}
                </Link>
            </header>

            <section className="mt-4 grid grid-cols-3 gap-3">
                <Stat label={t('Tests taken')} value={stats.tests} />
                <Stat label={t('Questions answered')} value={stats.answered} />
                <Stat label={t('Right answers')} value={stats.answered ? `${stats.accuracy}%` : '–'} />
            </section>

            {stats.answered === 0 && (
                <EmptyState
                    icon="chart"
                    text={t('Answer a few questions and your strong and weak areas will show here.')}
                    href="/dashboard#subjects"
                    action={t('Practise a chapter')}
                />
            )}

            {stats.answered > 0 && progress.weak.length > 0 && (
                <WeakChapters weak={progress.weak} weakAfter={weakAfter} />
            )}

            {mastery.length > 0 && (
                <section className="mt-6" aria-labelledby="subjects">
                    <h2 id="subjects" className="text-lg font-bold">
                        {t('Your subjects')}
                    </h2>
                    {rules && <Legend rules={rules} />}
                    <ul className="mt-3 grid gap-3 sm:grid-cols-2">
                        {mastery.map((m) => (
                            <li key={m.subject_id}>
                                <SubjectRow subject={m} score={scores.get(m.subject_id)} />
                            </li>
                        ))}
                    </ul>
                </section>
            )}

            {mastery.length === 0 && progress.subjects.length > 0 && (
                <section className="card mt-6 p-5">
                    <h2 className="font-semibold">{t('By subject')}</h2>
                    <ul className="mt-3 space-y-3">
                        {progress.subjects.map((s) => (
                            <li key={s.subject_id}>
                                <div className="flex justify-between text-sm">
                                    <span>{say(s.name_en, s.name_bn)}</span>
                                    <span className="text-mute">{t('{0}% of {1}', s.accuracy, s.answered)}</span>
                                </div>
                                <div className="mt-1 h-2 overflow-hidden rounded-full bg-line">
                                    <div className="h-full bg-pri" style={{ width: `${s.accuracy}%` }} />
                                </div>
                            </li>
                        ))}
                    </ul>
                </section>
            )}

            {progress.tests.length > 0 && <MockScores tests={progress.tests} />}
        </AppLayout>
    );
}

/** What Strong and Mastered mean, with the numbers admins set, said once for the whole list. */
function Legend({ rules }: { rules: Rules }) {
    return (
        <dl className="mt-2 grid gap-2 text-sm text-mute sm:grid-cols-2">
            <div className="flex items-start gap-2">
                <dt className="mt-1 size-3 shrink-0 rounded-full bg-ok" aria-hidden />
                <dd>
                    <b className="text-ink">{t('Mastered')}:</b>{' '}
                    {t(
                        '{0}% or more right over your last {1} answers, on at least {2} different days.',
                        rules.mastered_score,
                        rules.mastery_answers,
                        rules.mastery_days,
                    )}
                </dd>
            </div>
            <div className="flex items-start gap-2">
                <dt className="mt-1 size-3 shrink-0 rounded-full bg-ok/40" aria-hidden />
                <dd>
                    <b className="text-ink">{t('Strong')}:</b>{' '}
                    {t('{0}% or more right over your last {1} answers.', rules.strong_score, rules.mastery_answers)}
                </dd>
            </div>
        </dl>
    );
}

function SubjectRow({ subject: m, score }: { subject: SubjectMastery; score?: Score }) {
    const part = (n: number) => (m.chapters ? (n / m.chapters) * 100 : 0);
    return (
        <Link
            href={`/subjects/${m.slug}`}
            className="card flex items-center gap-3 rounded-2xl p-3 transition hover:border-pri active:scale-[.99]"
        >
            <SubjectArt slug={m.slug} className="h-12 w-16" />
            <span className="min-w-0 flex-1">
                <span className="block truncate font-semibold">{say(m.name_en, m.name_bn)}</span>
                <span className="block text-sm">
                    {t('{0} of {1} chapters mastered', m.mastered, m.chapters)}
                    {m.strong > 0 && <span className="text-mute"> · {t('{0} strong', m.strong)}</span>}
                </span>
                <span
                    className="mt-1.5 flex h-2.5 overflow-hidden rounded-full bg-line"
                    role="img"
                    aria-label={t('{0} of {1} chapters mastered', m.mastered, m.chapters)}
                >
                    <span className="h-full bg-ok" style={{ width: `${part(m.mastered)}%` }} />
                    <span className="h-full bg-ok/40" style={{ width: `${part(m.strong)}%` }} />
                </span>
                <span className="mt-1 block text-xs text-mute">
                    {score && score.answered > 0
                        ? t('{0}% right · {1} answers', score.accuracy, score.answered)
                        : t('Not started yet')}
                </span>
            </span>
        </Link>
    );
}

/** The chapters with the lowest scores, each one tap from a practice set. */
function WeakChapters({ weak, weakAfter }: { weak: Progress['weak']; weakAfter: number }) {
    const [busy, setBusy] = useState<ID | null>(null);
    const practise = (c: Progress['weak'][number]) =>
        router.post(
            '/tests',
            { mode: 'practice', subject_ids: [c.subject_id], chapter_ids: [c.chapter_id], count: 10 },
            { onStart: () => setBusy(c.chapter_id), onFinish: () => setBusy(null) },
        );

    return (
        <section className="card mt-6 p-5" aria-labelledby="weak">
            <h2 id="weak" className="text-lg font-bold">
                {t('Practise these next')}
            </h2>
            <p className="text-sm text-mute">
                {t('Your lowest scores, from chapters with at least {0} answers.', weakAfter)}
            </p>
            <ul className="mt-3 divide-y divide-line">
                {weak.map((c) => (
                    <li key={c.chapter_id} className="flex items-center gap-3 py-2.5">
                        <span
                            className={`grid size-11 shrink-0 place-items-center rounded-xl text-sm font-bold ${
                                c.accuracy < 50 ? 'bg-bad/10 text-bad' : 'bg-warn-soft text-warn'
                            }`}
                        >
                            {Math.round(c.accuracy)}%
                        </span>
                        <span className="min-w-0 flex-1">
                            <span className="block truncate font-medium">
                                {c.number}. {c.name}
                            </span>
                            <span className="text-xs text-mute">{say(c.subject, c.subject_bn)}</span>
                        </span>
                        <button
                            type="button"
                            className="btn-pri min-h-11 shrink-0 px-4"
                            disabled={busy !== null}
                            onClick={() => practise(c)}
                        >
                            {busy === c.chapter_id ? t('Starting…') : t('Practise')}
                        </button>
                    </li>
                ))}
            </ul>
        </section>
    );
}

function MockScores({ tests }: { tests: Progress['tests'] }) {
    return (
        <section className="card mt-6 p-5">
            <h2 className="font-semibold">{t('Mock test scores')}</h2>
            <div className="mt-4 flex h-40 items-end gap-2" role="list" aria-label={t('Recent mock test scores')}>
                {tests.map((test) => (
                    <Link
                        key={test.id}
                        href={`/tests/${test.id}`}
                        role="listitem"
                        title={t('{0}: {1}% on {2}', testTitle(test.title), test.percent, dateText(test.submitted_at))}
                        className="flex h-full min-w-6 flex-1 flex-col justify-end"
                    >
                        <span className="mb-1 text-center text-[10px] text-mute">{Math.round(test.percent)}</span>
                        <span
                            className="rounded-t bg-pri hover:opacity-80"
                            style={{ height: `${Math.max(2, test.percent)}%` }}
                        />
                    </Link>
                ))}
            </div>
        </section>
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
