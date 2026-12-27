import { Link } from '@inertiajs/react';
import Pager from '@/components/Pager';
import { round } from '@/components/format';
import { say, t } from '@/lib/lang';
import Icon from '@/components/Icon';
import EmptyState from '@/components/EmptyState';
import AppLayout from '@/layouts/AppLayout';
import { dhakaTime, type Attempt, type Exam, type Paginated } from '@/types';

export type ExamState = 'upcoming' | 'live' | 'ended' | 'open';

interface Listed extends Exam {
    state: ExamState;
    sitting: Attempt | null;
    eligible: boolean;
}

export const stateChip: Record<ExamState, { text: string; tone: string }> = {
    live: { text: t('Live now'), tone: 'bg-bad-soft text-bad' },
    upcoming: { text: t('Upcoming'), tone: 'bg-warn-soft text-warn' },
    ended: { text: t('Ended'), tone: 'bg-line text-mute' },
    open: { text: t('Model test'), tone: 'bg-pri-soft text-pri' },
};

export default function Index({
    live,
    mocks,
    past,
}: {
    live: Listed[];
    mocks: Paginated<Listed>;
    past: Paginated<Listed>;
}) {
    const none = live.length + mocks.total + past.total === 0;

    return (
        <AppLayout title={t('Exams')}>
            <div className="flex flex-wrap items-end justify-between gap-3">
                <div>
                    <h1 className="text-2xl font-bold">{t('Exams')}</h1>
                    <p className="mt-1 text-sm text-mute">
                        {t(
                            'Live exams run once, at the same time for everyone. Model tests are open whenever you are ready.',
                        )}
                    </p>
                </div>
                <Link href="/leaderboard" className="btn-soft py-2">
                    <Icon name="trophy" className="size-4" /> {t("This week's leaderboard")}
                </Link>
            </div>

            {none && (
                <EmptyState
                    icon="calendar"
                    text={t('No exams for your group yet. New live exams are announced in Notices.')}
                    href="/tests/new"
                    action={t('Make your own mock test')}
                />
            )}

            <Section
                title={t('Live exams')}
                exams={live}
                empty={!none ? t('No live exam is scheduled right now.') : undefined}
            />
            <Section title={t('Model tests')} exams={mocks.data} page={mocks} />
            <Section title={t('Past live exams')} exams={past.data} page={past} />
        </AppLayout>
    );
}

function Section({
    title,
    exams,
    empty,
    page,
}: {
    title: string;
    exams: Listed[];
    empty?: string;
    page?: Paginated<Listed>;
}) {
    if (exams.length === 0 && !empty && !page?.total) return null;

    return (
        <section className="mt-8" data-list>
            <h2 className="mb-3 text-sm font-semibold text-mute">{title}</h2>
            {exams.length === 0 ? (
                <p className="text-sm text-mute">{empty}</p>
            ) : (
                <ul className="grid grid-cols-1 gap-3 sm:grid-cols-2">
                    {exams.map((e) => (
                        <li key={e.id}>
                            <ExamCard exam={e} />
                        </li>
                    ))}
                </ul>
            )}
            {page && <Pager page={page} />}
        </section>
    );
}

function ExamCard({ exam }: { exam: Listed }) {
    const chip = stateChip[exam.state];
    const sat = exam.sitting;

    return (
        <Link href={`/exams/${exam.id}`} className="card flex h-full flex-col gap-2 p-4 hover:border-pri">
            <div className="flex items-center gap-2">
                <span className={`chip ${chip.tone}`}>{chip.text}</span>
                {exam.track && (
                    <span className="truncate text-xs text-mute">
                        {exam.track.level?.name_en
                            ? `${say(exam.track.level.name_en, exam.track.level.name_bn)} · `
                            : ''}
                        {say(exam.track.name_en, exam.track.name_bn)}
                    </span>
                )}
                {!exam.eligible && <span className="chip bg-warn-soft text-warn">{t('Other group')}</span>}
            </div>
            <h3 className="font-semibold leading-snug">{exam.title}</h3>
            <p className="text-sm text-mute">
                {t(
                    '{0} questions · {1} minutes{2}',
                    exam.questions_count ?? 0,
                    exam.duration_minutes,
                    exam.negative_mark > 0 && ' ' + t('· −{0} per wrong answer', exam.negative_mark),
                )}
            </p>
            {exam.kind === 'live' && exam.starts_at && (
                <p className="text-sm">
                    <Icon name="calendar" className="mr-1 inline size-4 align-[-3px] text-mute" />
                    {dhakaTime(exam.starts_at)}
                    {exam.ends_at && ` – ${dhakaTime(exam.ends_at, false)}`}
                </p>
            )}
            <p className="mt-auto pt-1 text-sm font-medium text-pri">
                {!exam.eligible
                    ? t('View details →')
                    : sat
                      ? sat.submitted_at
                          ? exam.state === 'live'
                              ? t('Submitted · rank opens when it ends')
                              : t('Your score {0}/{1} · see rank', round(sat.score), sat.total)
                          : t('Continue your sitting →')
                      : exam.state === 'upcoming'
                        ? t('Details')
                        : exam.state === 'ended'
                          ? t('See ranks')
                          : t('Start →')}
            </p>
        </Link>
    );
}
