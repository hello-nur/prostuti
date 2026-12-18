import { useForm } from '@inertiajs/react';
import AdminLayout from '@/layouts/AdminLayout';

interface Marking {
    per_day: number;
    monthly_tokens: number;
    rubric: string;
    subjects: Record<string, string> | null;
}

export default function CQMarking({
    marking,
    defaults,
    tokens_used,
    subjects,
}: {
    marking: Marking;
    defaults: Marking;
    tokens_used: number;
    subjects: { id: number; slug: string; name_en: string }[];
}) {
    const form = useForm<Marking>({
        ...marking,
        rubric: marking.rubric || defaults.rubric,
        subjects: marking.subjects ?? {},
    });
    const setSubject = (slug: string, text: string) =>
        form.setData('subjects', { ...form.data.subjects, [slug]: text });

    return (
        <AdminLayout title="Written answer marking">
            <h1 className="text-2xl font-bold">Written answer marking · লিখিত উত্তর মূল্যায়ন</h1>
            <p className="mt-1 text-sm text-mute">
                Students type or photograph their creative answers and the AI marks each part against the model answer
                and this rubric. Teachers can change a mark. This month marking used {tokens_used.toLocaleString()}{' '}
                tokens.
            </p>
            <form
                className="mt-6 grid gap-4 text-sm"
                onSubmit={(e) => {
                    e.preventDefault();
                    form.put('/admin/cq-marking', { preserveScroll: true });
                }}
            >
                <div className="card grid gap-4 p-4 sm:grid-cols-2">
                    <label className="block">
                        <span className="font-medium">Answers per student a day (0 = off)</span>
                        <input
                            type="number"
                            className="field mt-1"
                            value={form.data.per_day}
                            onChange={(e) => form.setData('per_day', Number(e.target.value))}
                        />
                        {form.errors.per_day && <span className="text-xs text-bad">{form.errors.per_day}</span>}
                    </label>
                    <label className="block">
                        <span className="font-medium">
                            Monthly token budget for marking (0 = only the overall AI budget)
                        </span>
                        <input
                            type="number"
                            className="field mt-1"
                            value={form.data.monthly_tokens}
                            onChange={(e) => form.setData('monthly_tokens', Number(e.target.value))}
                        />
                    </label>
                </div>
                <label className="card block p-4">
                    <span className="font-medium">Rubric (sent to the AI for every subject)</span>
                    <textarea
                        className="field mt-1 h-48 font-mono text-xs"
                        value={form.data.rubric}
                        onChange={(e) => form.setData('rubric', e.target.value)}
                    />
                    {form.errors.rubric && <span className="text-xs text-bad">{form.errors.rubric}</span>}
                </label>
                <div className="card grid gap-3 p-4">
                    <span className="font-medium">Extra wording for some subjects (optional)</span>
                    {subjects.map((s) => (
                        <label key={s.id} className="grid gap-1">
                            <span className="text-xs text-mute">{s.name_en}</span>
                            <input
                                className="field"
                                value={form.data.subjects?.[s.slug] ?? ''}
                                onChange={(e) => setSubject(s.slug, e.target.value)}
                            />
                        </label>
                    ))}
                </div>
                <div>
                    <button className="btn-pri" disabled={form.processing}>
                        Save
                    </button>
                </div>
            </form>
        </AdminLayout>
    );
}
