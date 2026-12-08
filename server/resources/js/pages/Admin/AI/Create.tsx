import { Link, router, useForm } from '@inertiajs/react';
import { useEffect } from 'react';
import { dateText } from '@/components/format';
import AdminLayout from '@/layouts/AdminLayout';
import type { Chapter, Subject } from '@/types';

interface AIRequest {
    id: number;
    purpose: string;
    provider: string;
    model: string;
    ok: boolean;
    millis: number;
    error: string | null;
    created_at: string;
}

export default function Create({
    subjects,
    chapters,
    recent,
    configured,
}: {
    subjects: Subject[];
    chapters: Chapter[];
    recent: AIRequest[];
    configured: boolean;
}) {
    const form = useForm({ subject_id: 0, chapter_id: 0, count: 10, difficulty: 3, language: 'en' });
    const subjectChapters = chapters.filter((c) => c.subject_id === Number(form.data.subject_id));

    useEffect(() => {
        const id = setInterval(() => router.reload({ only: ['recent'] }), 15000);
        return () => clearInterval(id);
    }, []);

    return (
        <AdminLayout title="AI questions">
            <h1 className="text-2xl font-bold">Write questions with AI</h1>
            <p className="mt-1 max-w-2xl text-sm text-mute">
                The AI writes new questions for a chapter, avoiding ones already in the bank. A second AI solves each
                one on its own; only questions where both agree go to the{' '}
                <Link href="/admin/questions?status=review" className="text-pri hover:underline">
                    review queue
                </Link>
                . You still check and publish them.
            </p>
            {!configured && (
                <p className="card mt-4 border-warn bg-warn-soft p-4 text-sm text-warn">
                    No AI key is set on the server. Add GROQ_API_KEY or GEMINI_API_KEY to the server's .env file and
                    restart it.
                </p>
            )}

            <form
                className="card mt-4 grid gap-4 p-4 md:grid-cols-5"
                onSubmit={(e) => {
                    e.preventDefault();
                    form.post('/admin/ai', { preserveScroll: true });
                }}
            >
                <select
                    className="field md:col-span-2"
                    aria-label="Subject"
                    value={form.data.subject_id || ''}
                    onChange={(e) => form.setData({ ...form.data, subject_id: Number(e.target.value), chapter_id: 0 })}
                >
                    <option value="">Subject…</option>
                    {subjects.map((s) => (
                        <option key={s.id} value={s.id}>
                            {s.name_en} ({s.slug})
                        </option>
                    ))}
                </select>
                <select
                    className="field md:col-span-3"
                    aria-label="Chapter"
                    value={form.data.chapter_id || ''}
                    onChange={(e) => form.setData('chapter_id', Number(e.target.value))}
                >
                    <option value="">Chapter…</option>
                    {subjectChapters.map((c) => (
                        <option key={c.id} value={c.id}>
                            {c.number}. {c.name}
                        </option>
                    ))}
                </select>
                <label className="text-sm">
                    How many
                    <select
                        className="field mt-1"
                        value={form.data.count}
                        onChange={(e) => form.setData('count', Number(e.target.value))}
                    >
                        {[5, 10, 15, 20, 30].map((n) => (
                            <option key={n}>{n}</option>
                        ))}
                    </select>
                </label>
                <label className="text-sm">
                    Difficulty
                    <select
                        className="field mt-1"
                        value={form.data.difficulty}
                        onChange={(e) => form.setData('difficulty', Number(e.target.value))}
                    >
                        <option value={2}>Easy</option>
                        <option value={3}>Board standard</option>
                        <option value={5}>Admission level</option>
                    </select>
                </label>
                <label className="text-sm">
                    Language
                    <select
                        className="field mt-1"
                        value={form.data.language}
                        onChange={(e) => form.setData('language', e.target.value)}
                    >
                        <option value="en">English</option>
                        <option value="bn">বাংলা</option>
                    </select>
                </label>
                <div className="flex items-end md:col-span-2">
                    <button
                        className="btn-pri w-full"
                        disabled={form.processing || !form.data.chapter_id || !configured}
                    >
                        Write questions
                    </button>
                </div>
                {form.errors.chapter_id && <p className="text-sm text-bad md:col-span-5">{form.errors.chapter_id}</p>}
            </form>

            <h2 className="mt-8 mb-2 font-semibold">Recent AI calls</h2>
            <div className="card overflow-x-auto">
                <table className="w-full text-left text-sm">
                    <thead className="text-mute">
                        <tr>
                            <th className="p-3">Time</th>
                            <th className="p-3">Job</th>
                            <th className="p-3">Model</th>
                            <th className="p-3">Seconds</th>
                            <th className="p-3">Result</th>
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-line">
                        {recent.map((r) => (
                            <tr key={r.id}>
                                <td className="p-3 whitespace-nowrap">{dateText(r.created_at)}</td>
                                <td className="p-3">{r.purpose}</td>
                                <td className="p-3">
                                    {r.provider} {r.model}
                                </td>
                                <td className="p-3">{(r.millis / 1000).toFixed(1)}</td>
                                <td className={`p-3 ${r.ok ? 'text-ok' : 'text-bad'}`}>{r.ok ? 'OK' : r.error}</td>
                            </tr>
                        ))}
                        {recent.length === 0 && (
                            <tr>
                                <td colSpan={5} className="p-4 text-center text-mute">
                                    No AI calls yet.
                                </td>
                            </tr>
                        )}
                    </tbody>
                </table>
            </div>
        </AdminLayout>
    );
}
