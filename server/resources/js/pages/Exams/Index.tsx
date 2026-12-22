import { Link } from '@inertiajs/react';
import { round } from '@/components/format';
import Icon from '@/components/Icon';
import EmptyState from '@/components/EmptyState';
import AppLayout from '@/layouts/AppLayout';
import { dhakaTime, type Attempt, type Exam } from '@/types';

export type ExamState = 'upcoming' | 'live' | 'ended' | 'open';

interface Listed extends Exam {
    state: ExamState;
    sitting: Attempt | null;
    eligible: boolean;
}

export const stateChip: Record<ExamState, { text: string; tone: string }> = {
    live: { text: 'Live now', tone: 'bg-bad-soft text-bad' },
    upcoming: { text: 'Upcoming', tone: 'bg-warn-soft text-warn' },
    ended: { text: 'Ended', tone: 'bg-line text-mute' },
    open: { text: 'Model test', tone: 'bg-pri-soft text-pri' },
};

export default function Index({ exams }: { exams: Listed[] }) {
    const live = exams.filter((e) => e.kind === 'live' && e.state !== 'ended');
    const models = exams.filter((e) => e.kind === 'mock');
    const past = exams.filter((e) => e.state === 'ended');

    return (
        <AppLayout title="Exams">
            <div className="flex flex-wrap items-end justify-between gap-3">
                <div>
                    <h1 className="text-2xl font-bold">Exams</h1>
                    <p className="mt-1 text-sm text-mute">
                        Live exams run once, at the same time for everyone. Model tests are open whenever you are ready.
                    </p>
                </div>
                <Link href="/leaderboard" className="btn-soft py-2">
                    <Icon name="trophy" className="size-4" /> This week's leaderboard
                </Link>
            </div>

            {exams.length === 0 && (
                <EmptyState
                    icon="calendar"
                    text="No exams for your group yet. New live exams are announced in Notices."
                    bn="তোমার বিভাগের জন্য এখনো পরীক্ষা নেই। নতুন পরীক্ষা নোটিশে জানানো হবে।"
                    href="/tests/new"
                    action="Make your own mock test · নিজে টেস্ট বানাও"
                />
            )}

            <Section
                title="Live exams"
                exams={live}
                empty={exams.length > 0 ? 'No live exam is scheduled right now.' : undefined}
            />
            <Section title="Model tests" exams={models} />
            <Section title="Past live exams" exams={past} />
        </AppLayout>
    );
}

function Section({ title, exams, empty }: { title: string; exams: Listed[]; empty?: string }) {
    if (exams.length === 0 && !empty) return null;

    return (
        <section className="mt-8">
            <h2 className="mb-3 text-sm font-semibold text-mute">{title}</h2>
            {exams.length === 0 ? (
                <p className="text-sm text-mute">{empty}</p>
            ) : (
                <ul className="grid gap-3 sm:grid-cols-2">
                    {exams.map((e) => (
                        <li key={e.id}>
                            <ExamCard exam={e} />
                        </li>
                    ))}
                </ul>
            )}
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
                        {exam.track.level?.name_en ? `${exam.track.level.name_en} · ` : ''}
                        {exam.track.name_en}
                    </span>
                )}
                {!exam.eligible && <span className="chip bg-warn-soft text-warn">Other group</span>}
            </div>
            <h3 className="font-semibold leading-snug">{exam.title}</h3>
            <p className="text-sm text-mute">
                {exam.questions_count ?? 0} questions · {exam.duration_minutes} minutes
                {exam.negative_mark > 0 && ` · −${exam.negative_mark} per wrong answer`}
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
                    ? 'View details →'
                    : sat
                      ? sat.submitted_at
                          ? exam.state === 'live'
                              ? 'Submitted · rank opens when it ends'
                              : `Your score ${round(sat.score)}/${sat.total} · see rank`
                          : 'Continue your sitting →'
                      : exam.state === 'upcoming'
                        ? 'Details'
                        : exam.state === 'ended'
                          ? 'See ranks'
                          : 'Start →'}
            </p>
        </Link>
    );
}
