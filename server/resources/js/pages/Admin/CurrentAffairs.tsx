import { useForm } from '@inertiajs/react';
import AdminLayout from '@/layouts/AdminLayout';
import type { Subject } from '@/types';

interface Topic {
    topic_id: number;
    name: string;
    month: string;
    subject: string;
    questions: number;
}

export default function CurrentAffairs({ subjects, topics }: { subjects: Subject[]; topics: Topic[] }) {
    const form = useForm({ subject_id: subjects[0]?.id ?? 0, month: new Date().toISOString().slice(0, 7) });

    return (
        <AdminLayout title="Current affairs">
            <h1 className="text-2xl font-bold">Current affairs · সাম্প্রতিক বিষয়াবলি</h1>
            <p className="mt-1 text-sm text-mute">
                Open a month in a job-exam subject, then add its questions in the question editor under that topic. Job
                students practise each month as a set of up to 100 questions.
            </p>

            <form
                className="card mt-6 flex flex-wrap items-end gap-3 p-4 text-sm"
                onSubmit={(e) => {
                    e.preventDefault();
                    form.post('/admin/current-affairs', { preserveScroll: true });
                }}
            >
                <label className="block">
                    <span className="font-medium">Subject</span>
                    <select
                        className="field mt-1"
                        value={form.data.subject_id}
                        onChange={(e) => form.setData('subject_id', Number(e.target.value))}
                    >
                        {subjects.map((s) => (
                            <option key={s.id} value={s.id}>
                                {s.name_en}
                            </option>
                        ))}
                    </select>
                </label>
                <label className="block">
                    <span className="font-medium">Month</span>
                    <input
                        type="month"
                        className="field mt-1"
                        value={form.data.month}
                        onChange={(e) => form.setData('month', e.target.value)}
                    />
                </label>
                <button className="btn-pri" disabled={form.processing}>
                    Open month
                </button>
                {(form.errors.month || form.errors.subject_id) && (
                    <span className="w-full text-bad">{form.errors.month || form.errors.subject_id}</span>
                )}
            </form>

            <table className="card mt-6 w-full text-sm">
                <thead className="text-left text-xs text-mute">
                    <tr>
                        <th className="p-3">Month</th>
                        <th className="p-3">Subject</th>
                        <th className="p-3 text-right">Published questions</th>
                    </tr>
                </thead>
                <tbody className="divide-y divide-line">
                    {topics.map((t) => (
                        <tr key={t.topic_id}>
                            <td className="p-3 font-medium">{t.name}</td>
                            <td className="p-3">{t.subject}</td>
                            <td className={`p-3 text-right ${t.questions < 100 ? 'text-warn' : 'text-ok'}`}>
                                {t.questions} / 100
                            </td>
                        </tr>
                    ))}
                    {topics.length === 0 && (
                        <tr>
                            <td colSpan={3} className="p-6 text-center text-mute">
                                No months open yet.
                            </td>
                        </tr>
                    )}
                </tbody>
            </table>
        </AdminLayout>
    );
}
