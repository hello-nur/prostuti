import { Form } from '@inertiajs/react';
import { usePages } from '@/components/Pager';
import MathText from '@/components/MathText';
import PastExamBadges from '@/components/PastExamBadges';
import { dateLocale, say, t } from '@/lib/lang';
import EmptyState from '@/components/EmptyState';
import AppLayout from '@/layouts/AppLayout';
import type { StudyCard } from '@/types';

type DueCard = StudyCard & { step: number };

export default function Mistakes({
    due,
    upcoming,
    active,
    done,
    steps,
}: {
    due: DueCard[];
    upcoming: { day: string; count: number }[];
    active: number;
    done: number;
    steps: number[];
}) {
    const { shown, pager } = usePages(due, 20);

    return (
        <AppLayout title={t('My mistakes')}>
            <div className="flex flex-wrap items-end justify-between gap-3">
                <div>
                    <h1 className="text-2xl font-bold">{t('My mistakes')}</h1>
                    <p className="mt-1 text-sm text-mute">
                        {t(
                            'A question you get wrong comes back after {0} days. Get it right each time and it is learnt.',
                            steps.join(', '),
                        )}
                    </p>
                </div>
                {due.length > 0 && (
                    <Form action="/mistakes" method="post">
                        {({ processing }) => (
                            <button className="btn-pri" disabled={processing}>
                                {t('Review {0} now', Math.min(due.length, 20))}
                            </button>
                        )}
                    </Form>
                )}
            </div>

            <section className="mt-6 grid grid-cols-3 gap-3">
                <div className="card p-4">
                    <p className="text-2xl font-bold">{due.length}</p>
                    <p className="text-xs text-mute">{t('due today')}</p>
                </div>
                <div className="card p-4">
                    <p className="text-2xl font-bold">{active}</p>
                    <p className="text-xs text-mute">{t('still to learn')}</p>
                </div>
                <div className="card p-4">
                    <p className="text-2xl font-bold">{done}</p>
                    <p className="text-xs text-mute">{t('learnt')}</p>
                </div>
            </section>

            <section data-list>
                <h2 className="mt-8 mb-3 font-semibold">{t('Due today')}</h2>
                {due.length === 0 ? (
                    <EmptyState
                        icon="check"
                        text={t('Nothing is due today. Questions you get wrong come back here.')}
                        href="/dashboard#subjects"
                        action={t('Practise a chapter')}
                        className=""
                    />
                ) : (
                    <ol className="card divide-y divide-line">
                        {shown.map((q) => (
                            <li key={q.id} className="flex items-start gap-3 p-3 text-sm">
                                <span className="min-w-0 flex-1">
                                    <MathText text={q.stem} />
                                    <span className="mt-1 block text-xs text-mute">
                                        {say(q.subject, q.subject_bn)} · {q.chapter}{' '}
                                        <PastExamBadges exams={q.past_exams} />
                                    </span>
                                </span>
                                <span className="shrink-0 rounded-full bg-line px-2 py-0.5 text-xs">
                                    {t('step {0} of {1}', q.step, steps.length)}
                                </span>
                            </li>
                        ))}
                    </ol>
                )}
                {pager}
            </section>

            {upcoming.length > 0 && (
                <>
                    <h2 className="mt-8 mb-3 font-semibold">{t('Coming back this week')}</h2>
                    <ul className="flex flex-wrap gap-2 text-sm">
                        {upcoming.map((u) => (
                            <li key={u.day} className="card px-3 py-2">
                                {new Date(u.day + 'T00:00:00').toLocaleDateString(dateLocale, {
                                    weekday: 'short',
                                    day: 'numeric',
                                    month: 'short',
                                })}
                                : <b>{u.count}</b>
                            </li>
                        ))}
                    </ul>
                </>
            )}
        </AppLayout>
    );
}
