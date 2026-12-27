import { Link } from '@inertiajs/react';
import Icon from '@/components/Icon';
import PlanBody from '@/components/plan/PlanBody';
import type { PlanView } from '@/components/plan/types';
import AppLayout from '@/layouts/AppLayout';
import { t } from '@/lib/lang';

export default function ParentPlus({ view, child }: { view: PlanView; child: string }) {
    return (
        <AppLayout title={t('Prostuti Plus')} wide>
            <Link
                href="/parent"
                className="mb-3 inline-flex items-center gap-1.5 rounded text-sm font-semibold text-pri outline-none hover:underline focus-visible:ring-2 focus-visible:ring-pri/40"
            >
                <Icon name="arrow" className="size-4 rotate-180" />
                {t('My children')}
            </Link>
            <PlanBody
                view={view}
                title={t('Prostuti Plus for {0}', child)}
                text={t('Your child studies for free. Plus adds a day-by-day exam plan and higher limits.')}
                forChild={child}
            />
        </AppLayout>
    );
}
