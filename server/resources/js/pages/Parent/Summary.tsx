import AppLayout from '@/layouts/AppLayout';
import { type ChildSummary, SummaryCard } from '@/pages/Parent/Index';

export default function Summary({ child }: { child: ChildSummary }) {
    return (
        <AppLayout title={`${child.name}'s week`}>
            <h1 className="text-2xl font-bold">This week on Prostuti · এ সপ্তাহে প্রস্তুতিতে</h1>
            <p className="mt-1 text-sm text-mute">
                A read-only summary for a parent. Keep this link private. · অভিভাবকের জন্য সারাংশ। লিংকটি গোপন রাখুন।
            </p>
            <div className="mt-6">
                <SummaryCard child={child} />
            </div>
        </AppLayout>
    );
}
