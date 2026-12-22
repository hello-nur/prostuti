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
    snap_per_day,
    ielts_per_day = 2,
    speaking_per_day = 1,
    speaking_seconds = 150,
    transcribe_model = 'whisper-large-v3-turbo',
}: {
    marking: Marking;
    defaults: Marking;
    tokens_used: number;
    subjects: { id: number; slug: string; name_en: string }[];
    snap_per_day: number;
    ielts_per_day?: number;
    speaking_per_day?: number;
    speaking_seconds?: number;
    transcribe_model?: string;
}) {
    const form = useForm<
        Marking & {
            snap_per_day: number;
            ielts_per_day: number;
            speaking_per_day: number;
            speaking_seconds: number;
            transcribe_model: string;
        }
    >({
        ...marking,
        rubric: marking.rubric || defaults.rubric,
        subjects: marking.subjects ?? {},
        snap_per_day,
        ielts_per_day,
        speaking_per_day,
        speaking_seconds,
        transcribe_model,
    });
    const setSubject = (slug: string, text: string) =>
        form.setData('subjects', { ...form.data.subjects, [slug]: text });

    return (
        <AdminLayout title="Written answer marking">
            <h1 className="text-2xl font-bold">Photo AI: written answers and snaps · ছবি থেকে এআই</h1>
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
                    <label className="block">
                        <span className="font-medium">"Snap a question" photos per student a day (0 = off)</span>
                        <input
                            type="number"
                            className="field mt-1"
                            value={form.data.snap_per_day}
                            onChange={(e) => form.setData('snap_per_day', Number(e.target.value))}
                        />
                    </label>
                    <label className="block">
                        <span className="font-medium">IELTS Writing answers scored per student a day (0 = off)</span>
                        <input
                            type="number"
                            className="field mt-1"
                            value={form.data.ielts_per_day}
                            onChange={(e) => form.setData('ielts_per_day', Number(e.target.value))}
                        />
                    </label>
                    <label className="block">
                        <span className="font-medium">
                            IELTS Speaking tests per student a day (0 = off) · দিনে স্পিকিং টেস্ট
                        </span>
                        <input
                            type="number"
                            className="field mt-1"
                            value={form.data.speaking_per_day}
                            onChange={(e) => form.setData('speaking_per_day', Number(e.target.value))}
                        />
                        {form.errors.speaking_per_day && (
                            <span className="text-xs text-bad">{form.errors.speaking_per_day}</span>
                        )}
                    </label>
                    <label className="block">
                        <span className="font-medium">Longest Speaking recording, in seconds (30–180)</span>
                        <input
                            type="number"
                            className="field mt-1"
                            value={form.data.speaking_seconds}
                            onChange={(e) => form.setData('speaking_seconds', Number(e.target.value))}
                        />
                        {form.errors.speaking_seconds && (
                            <span className="text-xs text-bad">{form.errors.speaking_seconds}</span>
                        )}
                    </label>
                    <label className="block">
                        <span className="font-medium">Speech-to-text model (Groq)</span>
                        <input
                            className="field mt-1"
                            value={form.data.transcribe_model}
                            onChange={(e) => form.setData('transcribe_model', e.target.value)}
                        />
                        <span className="text-xs text-mute">
                            Recordings are deleted after scoring unless the student keeps them.
                        </span>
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
