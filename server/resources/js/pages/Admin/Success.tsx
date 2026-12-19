import { router, useForm } from '@inertiajs/react';
import { type MetricWeek, measures, weekLabel } from '@/components/SuccessMeasures';
import Experiments, { type ExperimentResult } from '@/components/Experiments';
import AdminLayout from '@/layouts/AdminLayout';

export default function Success({
    weeks,
    takaPerMillion,
    canEditCost,
    experiments,
}: {
    weeks: MetricWeek[];
    experiments: ExperimentResult[];
    takaPerMillion: number;
    canEditCost: boolean;
}) {
    const form = useForm({ taka_per_million: takaPerMillion });

    return (
        <AdminLayout title="Success measures">
            <h1 className="text-2xl font-bold">Success measures · সাফল্যের মাপকাঠি</h1>
            <p className="mt-1 text-sm text-mute">
                Worked out every night at 12:45 AM Bangladesh time for the day just ended. Weeks end on the latest
                worked-out day. A 7-day streak here means active on all seven days of the week.
            </p>
            <button
                type="button"
                className="btn-soft mt-4"
                onClick={() => router.post('/admin/metric-runs', {}, { preserveScroll: true })}
            >
                Work out again now · এখনই হিসাব করুন
            </button>
            <a href="/admin/success/export?period=weekly" className="btn-soft mt-4 ml-2">
                Weekly CSV · সাপ্তাহিক CSV
            </a>
            <a href="/admin/success/export?period=daily" className="btn-soft mt-4 ml-2">
                Daily CSV · দৈনিক CSV
            </a>

            {weeks.length === 0 ? (
                <p className="card mt-6 p-5 text-sm text-mute">
                    No measures yet. They appear after the first night, or press “Work out again now”.
                </p>
            ) : (
                <div className="card mt-6 overflow-x-auto">
                    <table className="w-full text-sm">
                        <thead>
                            <tr className="border-b border-line text-left">
                                <th className="min-w-56 p-3 font-medium">Measure · মাপকাঠি</th>
                                {weeks.map((w) => (
                                    <th key={w.to} className="p-3 text-right font-medium whitespace-nowrap">
                                        {weekLabel(w)}
                                        {w.days < 7 && <span className="block text-xs text-mute">{w.days} days</span>}
                                    </th>
                                ))}
                            </tr>
                        </thead>
                        <tbody>
                            {measures.map((m) => (
                                <tr key={m.key} className="border-b border-line last:border-0">
                                    <td className="p-3">
                                        {m.en}
                                        <span className="block text-xs text-mute">{m.bn}</span>
                                    </td>
                                    {weeks.map((w) => (
                                        <td key={w.to} className="p-3 text-right whitespace-nowrap tabular-nums">
                                            {m.show(w)}
                                        </td>
                                    ))}
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
            )}

            {canEditCost && (
                <form
                    className="card mt-6 flex flex-wrap items-end gap-3 p-5 text-sm"
                    onSubmit={(e) => {
                        e.preventDefault();
                        form.put('/admin/success', { preserveScroll: true });
                    }}
                >
                    <label className="block">
                        <span className="font-medium">Price of 1 million AI tokens (taka) · ১০ লাখ টোকেনের দাম</span>
                        <input
                            type="number"
                            min={0}
                            step="0.01"
                            className="field mt-1 w-40"
                            value={form.data.taka_per_million}
                            onChange={(e) => form.setData('taka_per_million', Number(e.target.value))}
                        />
                        {form.errors.taka_per_million && (
                            <span className="mt-1 block text-bad">{form.errors.taka_per_million}</span>
                        )}
                    </label>
                    <button type="submit" className="btn-pri" disabled={form.processing}>
                        Save
                    </button>
                    <p className="w-full text-xs text-mute">Used only for the cost estimate above.</p>
                </form>
            )}

            <Experiments results={experiments} canEdit={canEditCost} />
        </AdminLayout>
    );
}
