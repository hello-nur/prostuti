import { Link } from '@inertiajs/react';
import Icon from '@/components/Icon';
import PlanBody from '@/components/plan/PlanBody';
import type { PlanView } from '@/components/plan/types';
import AppLayout from '@/layouts/AppLayout';
import { t } from '@/lib/lang';

interface Helpers {
    xp: number;
    /** How many of the week's best helpers win. */
    top: number;
    /** The fewest best answers to win with. */
    min: number;
    days: number;
    /** This student's best answers since Saturday. */
    mine: number;
}

function HelperCard({ helpers }: { helpers: Helpers }) {
    const done = Math.min(helpers.mine / helpers.min, 1);

    return (
        <section className="card mt-8 p-5 sm:p-6" aria-labelledby="helpers">
            <div className="sm:flex sm:items-center sm:gap-6">
                <span className="grid size-14 shrink-0 place-items-center rounded-2xl bg-grape-soft text-grape">
                    <Icon name="award" className="size-8" />
                </span>
                <div className="mt-3 min-w-0 flex-1 sm:mt-0">
                    <h2 id="helpers" className="font-display text-xl font-bold">
                        {t('Win {0} free days by helping', helpers.days)}
                    </h2>
                    <p className="mt-1 text-mute">
                        {t(
                            'Answer friends in your study groups. Each answer picked as the best gives {0} XP. Every Saturday the top {1} helpers with {2} or more best answers get Plus free.',
                            helpers.xp,
                            helpers.top,
                            helpers.min,
                        )}
                    </p>
                    <div className="mt-3 flex items-center gap-3">
                        <span className="h-2.5 flex-1 overflow-hidden rounded-full bg-line">
                            <span className="block h-full rounded-full bg-grape" style={{ width: `${done * 100}%` }} />
                        </span>
                        <span className="text-sm font-semibold tabular-nums">
                            {t('{0} of {1} this week', helpers.mine, helpers.min)}
                        </span>
                    </div>
                </div>
                <Link href="/groups" className="btn-soft mt-4 w-full sm:mt-0 sm:w-auto">
                    {t('Study groups')}
                </Link>
            </div>
        </section>
    );
}

export default function Plus({ view, examPlan, helpers }: { view: PlanView; examPlan: boolean; helpers?: Helpers }) {
    const has = view.features.some((f) => f.key === 'exam_plan');

    return (
        <AppLayout title={t('Prostuti Plus')} wide>
            <PlanBody
                view={view}
                title={has ? t('Know what to study today, every day until the exam') : t('More room to study together')}
                text={
                    has
                        ? t('Plus turns your own answers into a day-by-day plan. Everything that is free stays free.')
                        : t('Plus raises the daily limits. Everything that is free stays free.')
                }
            >
                {examPlan && (view.until || !has) && (
                    <Link
                        href="/exam-plan"
                        className="card mt-4 flex items-center gap-4 p-4 outline-none hover:border-pri focus-visible:ring-2 focus-visible:ring-pri/40"
                    >
                        <span className="grid size-12 place-items-center rounded-2xl bg-pri-soft text-pri">
                            <Icon name="calendar" className="size-6" />
                        </span>
                        <span className="flex-1 font-semibold">{t('Open my exam plan')}</span>
                        <Icon name="arrow" className="size-5 text-pri" />
                    </Link>
                )}
                {helpers && <HelperCard helpers={helpers} />}
            </PlanBody>
        </AppLayout>
    );
}
