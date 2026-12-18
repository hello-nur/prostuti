import { useForm } from '@inertiajs/react';
import AdminLayout from '@/layouts/AdminLayout';

interface Tier {
    en: string;
    bn: string;
}

interface Leagues {
    size: number;
    promote: number;
    demote: number;
    tiers: Tier[];
}

export default function LeaguesPage({
    leagues,
    defaults,
    counts,
}: {
    leagues: Leagues;
    defaults: Leagues;
    counts: { tier: number; leagues: number; students: number }[];
}) {
    const form = useForm<Leagues>({ ...leagues, tiers: leagues.tiers.length ? leagues.tiers : defaults.tiers });
    const setTier = (i: number, k: keyof Tier, v: string) =>
        form.setData(
            'tiers',
            form.data.tiers.map((t, j) => (j === i ? { ...t, [k]: v } : t)),
        );

    return (
        <AdminLayout title="Leagues">
            <h1 className="text-2xl font-bold">Weekly leagues · সাপ্তাহিক লিগ</h1>
            <p className="mt-1 text-sm text-mute">
                Students of one group and tier race for XP from Saturday to Friday. Early each Saturday the top move up
                a tier, the bottom move down quietly, and new leagues are built. Class 1–5 students are never in
                leagues.
            </p>

            <form
                className="card mt-6 grid gap-4 p-4 text-sm sm:grid-cols-3"
                onSubmit={(e) => {
                    e.preventDefault();
                    form.put('/admin/leagues', { preserveScroll: true });
                }}
            >
                {(
                    [
                        ['size', 'Students per league · লিগে শিক্ষার্থী'],
                        ['promote', 'Move up each week · উপরে ওঠে'],
                        ['demote', 'Move down each week · নিচে নামে'],
                    ] as const
                ).map(([k, label]) => (
                    <label key={k} className="block">
                        <span className="font-medium">{label}</span>
                        <input
                            type="number"
                            className="field mt-1"
                            value={form.data[k]}
                            onChange={(e) => form.setData(k, Number(e.target.value))}
                        />
                        <span className="text-xs text-mute">Default {defaults[k]}</span>
                    </label>
                ))}
                <div className="sm:col-span-3">
                    <span className="font-medium">Tiers, lowest first · স্তর</span>
                    <ol className="mt-2 grid gap-2">
                        {form.data.tiers.map((t, i) => (
                            <li key={i} className="flex items-center gap-2">
                                <span className="w-5 text-mute">{i + 1}</span>
                                <input
                                    className="field"
                                    aria-label={`Tier ${i + 1} in English`}
                                    value={t.en}
                                    onChange={(e) => setTier(i, 'en', e.target.value)}
                                />
                                <input
                                    className="field"
                                    aria-label={`Tier ${i + 1} in Bangla`}
                                    value={t.bn}
                                    onChange={(e) => setTier(i, 'bn', e.target.value)}
                                />
                                <button
                                    type="button"
                                    className="btn-soft px-3 py-1.5 text-bad"
                                    onClick={() =>
                                        form.setData(
                                            'tiers',
                                            form.data.tiers.filter((_, j) => j !== i),
                                        )
                                    }
                                >
                                    Remove
                                </button>
                                <span className="w-32 text-xs text-mute">
                                    {counts.find((c) => c.tier === i)?.students ?? 0} students this week
                                </span>
                            </li>
                        ))}
                    </ol>
                    <button
                        type="button"
                        className="btn-soft mt-2 px-3 py-1.5"
                        onClick={() => form.setData('tiers', [...form.data.tiers, { en: '', bn: '' }])}
                    >
                        Add a tier
                    </button>
                </div>
                {Object.values(form.errors).length > 0 && (
                    <ul className="text-bad sm:col-span-3">
                        {Object.entries(form.errors).map(([k, v]) => (
                            <li key={k}>{v}</li>
                        ))}
                    </ul>
                )}
                <div className="sm:col-span-3">
                    <button className="btn-pri" disabled={form.processing}>
                        Save leagues
                    </button>
                </div>
            </form>
        </AdminLayout>
    );
}
