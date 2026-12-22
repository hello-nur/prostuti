import AppLayout from '@/layouts/AppLayout';
import { t } from '@/lib/lang';
import { type ChildSummary, SummaryCard } from '@/pages/Parent/Index';

export default function Summary({ child }: { child: ChildSummary }) {
    return (
        <AppLayout title={t("{0}'s week", child.name)}>
            <h1 className="text-2xl font-bold">{t('This week on Prostuti')}</h1>
            <p className="mt-1 text-sm text-mute">{t('A read-only summary for a parent. Keep this link private.')}</p>
            <div className="mt-6">
                <SummaryCard child={child} />
            </div>
        </AppLayout>
    );
}
