import { router, useForm } from '@inertiajs/react';

export interface ExperimentGroup {
    students: number;
    weekly_active: number;
    answers: number;
    correct: number;
    active_share: number | null;
    answers_per_active: number | null;
    accuracy: number | null;
}

export interface Experiment {
    id: number;
    key: string;
    name: string;
    notes: string | null;
    percent: number;
    active: boolean;
}

export interface ExperimentResult {
    experiment: Experiment;
    with: ExperimentGroup;
    without: ExperimentGroup;
}

const fixed = (v: number | null, digits = 1, unit = '') => (v === null ? '—' : v.toFixed(digits) + unit);

const rows: { en: string; bn: string; show: (g: ExperimentGroup) => string }[] = [
    { en: 'Students', bn: 'শিক্ষার্থী', show: (g) => String(g.students) },
    { en: 'Active in the last 7 days', bn: 'গত ৭ দিনে সক্রিয়', show: (g) => fixed(g.active_share, 1, '%') },
    { en: 'Answers per active student', bn: 'সক্রিয় শিক্ষার্থীপ্রতি উত্তর', show: (g) => fixed(g.answers_per_active) },
    { en: 'Answers right', bn: 'সঠিক উত্তর', show: (g) => fixed(g.accuracy, 1, '%') },
];

function Switch({ result, canEdit }: { result: ExperimentResult; canEdit: boolean }) {
    const e = result.experiment;
    const form = useForm({ key: e.key, name: e.name, notes: e.notes ?? '', percent: e.percent, active: e.active });

    return (
        <section className="card p-4 text-sm">
            <div className="flex flex-wrap items-baseline gap-2">
                <b className="text-base">{e.name}</b>
                <code className="text-xs text-mute">{e.key}</code>
                <span className={`ml-auto text-xs ${e.active ? 'text-ok' : 'text-mute'}`}>
                    {e.active ? `On for ${e.percent}% of students` : 'Off for everyone'}
                </span>
            </div>
            {e.notes && <p className="mt-1 text-mute">{e.notes}</p>}
            <table className="mt-3 w-full">
                <thead className="text-left text-mute">
                    <tr>
                        <th className="py-1 font-medium">Last 7 days · গত ৭ দিন</th>
                        <th className="py-1 text-right font-medium">Sees it</th>
                        <th className="py-1 text-right font-medium">Does not</th>
                    </tr>
                </thead>
                <tbody>
                    {rows.map((r) => (
                        <tr key={r.en} className="border-t border-line">
                            <td className="py-1.5">
                                {r.en} <span className="text-xs text-mute">· {r.bn}</span>
                            </td>
                            <td className="py-1.5 text-right tabular-nums">{r.show(result.with)}</td>
                            <td className="py-1.5 text-right tabular-nums">{r.show(result.without)}</td>
                        </tr>
                    ))}
                </tbody>
            </table>
            {canEdit && (
                <form
                    className="mt-3 flex flex-wrap items-end gap-3 border-t border-line pt-3"
                    onSubmit={(ev) => {
                        ev.preventDefault();
                        form.put(`/admin/experiments/${e.id}`, { preserveScroll: true });
                    }}
                >
                    <label className="block">
                        <span className="text-xs text-mute">Share of students (%)</span>
                        <input
                            type="number"
                            min={0}
                            max={100}
                            className="field mt-1 w-24"
                            value={form.data.percent}
                            onChange={(ev) => form.setData('percent', Number(ev.target.value))}
                        />
                    </label>
                    <label className="flex items-center gap-2 pb-2">
                        <input
                            type="checkbox"
                            checked={form.data.active}
                            onChange={(ev) => form.setData('active', ev.target.checked)}
                        />
                        Running
                    </label>
                    <button className="btn-soft" disabled={form.processing}>
                        Save
                    </button>
                    <button
                        type="button"
                        className="ml-auto text-xs text-mute hover:text-bad"
                        onClick={() =>
                            confirm(`Remove the ${e.name} switch? Everyone goes back to the usual feature.`) &&
                            router.delete(`/admin/experiments/${e.id}`, { preserveScroll: true })
                        }
                    >
                        Remove
                    </button>
                    {Object.values(form.errors).length > 0 && (
                        <p className="w-full text-bad">{Object.values(form.errors).join(' ')}</p>
                    )}
                </form>
            )}
        </section>
    );
}

export default function Experiments({ results, canEdit }: { results: ExperimentResult[]; canEdit: boolean }) {
    const add = useForm({ key: '', name: '', notes: '', percent: 10, active: true });

    return (
        <>
            <h2 className="mt-8 text-lg font-semibold">A/B switches · এ/বি পরীক্ষা</h2>
            <p className="text-sm text-mute">
                A switch shows a feature to a share of students, always the same students for the same key. Raising the
                share keeps everyone who already had it. Compare the two groups before turning a feature on for
                everyone.
            </p>
            <div className="mt-3 grid gap-3 lg:grid-cols-2">
                {results.map((r) => (
                    <Switch key={r.experiment.id} result={r} canEdit={canEdit} />
                ))}
                {results.length === 0 && <p className="card p-5 text-sm text-mute">No switches yet.</p>}
            </div>
            {canEdit && (
                <form
                    className="card mt-3 grid gap-3 p-4 text-sm sm:grid-cols-[1fr_1fr_8rem_auto]"
                    onSubmit={(e) => {
                        e.preventDefault();
                        add.post('/admin/experiments', { preserveScroll: true, onSuccess: () => add.reset() });
                    }}
                >
                    <label className="block">
                        <span className="font-medium">Key the code checks</span>
                        <input
                            className="field mt-1 font-mono"
                            placeholder="new_home_page"
                            value={add.data.key}
                            onChange={(e) => add.setData('key', e.target.value)}
                        />
                    </label>
                    <label className="block">
                        <span className="font-medium">Name</span>
                        <input
                            className="field mt-1"
                            value={add.data.name}
                            onChange={(e) => add.setData('name', e.target.value)}
                        />
                    </label>
                    <label className="block">
                        <span className="font-medium">Share (%)</span>
                        <input
                            type="number"
                            min={0}
                            max={100}
                            className="field mt-1"
                            value={add.data.percent}
                            onChange={(e) => add.setData('percent', Number(e.target.value))}
                        />
                    </label>
                    <div className="self-end">
                        <button className="btn-pri" disabled={add.processing}>
                            Add switch
                        </button>
                    </div>
                    {Object.values(add.errors).length > 0 && (
                        <p className="text-bad sm:col-span-4">{Object.values(add.errors).join(' ')}</p>
                    )}
                </form>
            )}
        </>
    );
}
