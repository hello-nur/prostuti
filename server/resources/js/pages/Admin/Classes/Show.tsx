import { router, useForm, usePage } from '@inertiajs/react';
import AdminLayout from '@/layouts/AdminLayout';
import type { SharedProps } from '@/types';

interface Assignment {
    id: number;
    kind: string;
    title: string;
    due_at: string;
    count: number;
    minutes: number | null;
    chapter?: { name: string };
    subject?: { name_en: string };
}

interface Student {
    user_id: number;
    name: string;
    week_xp: number;
    practised: number;
    mastered: number;
    done: Record<string, boolean>;
}

interface Subject {
    id: number;
    name_en: string;
    chapters?: { id: number; number: number; name: string }[];
}

const kindNames: Record<string, string> = {
    practice: 'Practice set · অনুশীলন',
    mock: 'Mock test · মডেল টেস্ট',
    chapter: 'Chapter to Practised · অধ্যায়',
};

const when = (iso: string) =>
    new Date(iso).toLocaleString('en-GB', {
        timeZone: 'Asia/Dhaka',
        day: 'numeric',
        month: 'short',
        hour: 'numeric',
        minute: '2-digit',
    });

export default function ClassShow({
    classroom,
    assignments,
    students,
    subjects,
    kinds,
}: {
    classroom: { id: number; name: string; invite_code: string; teacher_id: number; teacher?: { name: string } };
    assignments: Assignment[];
    students: Student[];
    subjects: Subject[];
    kinds: string[];
}) {
    const me = usePage<SharedProps>().props.auth.user?.id;
    const mine = me === classroom.teacher_id;
    const form = useForm<{
        kind: string;
        title: string;
        subject_id: number | null;
        chapter_id: number | null;
        count: number;
        minutes: number | null;
        due_at: string;
    }>({
        kind: 'practice',
        title: '',
        subject_id: subjects[0]?.id ?? null,
        chapter_id: null,
        count: 20,
        minutes: 30,
        due_at: '',
    });
    const subject = subjects.find((s) => s.id === form.data.subject_id);

    return (
        <AdminLayout title={classroom.name}>
            <h1 className="text-2xl font-bold">{classroom.name}</h1>
            <p className="mt-1 text-sm text-mute">
                {classroom.teacher?.name} · invite code{' '}
                <b className="font-mono tracking-widest">{classroom.invite_code}</b> · students join it on the website
                or in the app under My classes.
            </p>

            {mine && (
                <form
                    className="card mt-6 grid gap-3 p-4 text-sm sm:grid-cols-3"
                    onSubmit={(e) => {
                        e.preventDefault();
                        form.post(`/admin/classes/${classroom.id}/assignments`, {
                            preserveScroll: true,
                            onSuccess: () => form.reset('title', 'due_at'),
                        });
                    }}
                >
                    <select
                        className="field"
                        aria-label="Kind"
                        value={form.data.kind}
                        onChange={(e) => form.setData('kind', e.target.value)}
                    >
                        {kinds.map((k) => (
                            <option key={k} value={k}>
                                {kindNames[k]}
                            </option>
                        ))}
                    </select>
                    <input
                        className="field sm:col-span-2"
                        placeholder="Title"
                        value={form.data.title}
                        onChange={(e) => form.setData('title', e.target.value)}
                    />
                    <select
                        className="field"
                        aria-label="Subject"
                        value={form.data.subject_id ?? ''}
                        onChange={(e) =>
                            form.setData((d) => ({ ...d, subject_id: Number(e.target.value), chapter_id: null }))
                        }
                    >
                        {subjects.map((s) => (
                            <option key={s.id} value={s.id}>
                                {s.name_en}
                            </option>
                        ))}
                    </select>
                    <select
                        className="field"
                        aria-label="Chapter"
                        value={form.data.chapter_id ?? ''}
                        onChange={(e) => form.setData('chapter_id', e.target.value ? Number(e.target.value) : null)}
                    >
                        <option value="">{form.data.kind === 'chapter' ? 'Pick a chapter' : 'Whole subject'}</option>
                        {subject?.chapters?.map((c) => (
                            <option key={c.id} value={c.id}>
                                {c.number}. {c.name}
                            </option>
                        ))}
                    </select>
                    <label className="flex items-center gap-2">
                        Due
                        <input
                            type="datetime-local"
                            className="field"
                            value={form.data.due_at}
                            onChange={(e) => form.setData('due_at', e.target.value)}
                        />
                    </label>
                    {form.data.kind !== 'chapter' && (
                        <label className="flex items-center gap-2">
                            Questions
                            <input
                                type="number"
                                className="field"
                                value={form.data.count}
                                onChange={(e) => form.setData('count', Number(e.target.value))}
                            />
                        </label>
                    )}
                    {form.data.kind === 'mock' && (
                        <label className="flex items-center gap-2">
                            Minutes
                            <input
                                type="number"
                                className="field"
                                value={form.data.minutes ?? ''}
                                onChange={(e) => form.setData('minutes', Number(e.target.value))}
                            />
                        </label>
                    )}
                    {Object.values(form.errors).length > 0 && (
                        <p className="text-bad sm:col-span-3">{Object.values(form.errors).join(' ')}</p>
                    )}
                    <div className="sm:col-span-3">
                        <button className="btn-pri" disabled={form.processing}>
                            Set assignment
                        </button>
                    </div>
                </form>
            )}

            <div className="card mt-6 overflow-x-auto">
                <table className="w-full text-sm">
                    <thead className="text-left text-mute">
                        <tr>
                            <th className="p-3">Student</th>
                            <th className="p-3 text-right">XP this week</th>
                            <th className="p-3 text-right">Chapters practised / mastered</th>
                            {assignments.map((a) => (
                                <th key={a.id} className="p-3 text-center" title={kindNames[a.kind]}>
                                    {a.title}
                                    <span className="block text-xs font-normal">due {when(a.due_at)}</span>
                                    {mine && (
                                        <button
                                            className="text-xs font-normal text-mute hover:text-bad"
                                            onClick={() =>
                                                confirm(`Remove ${a.title}?`) &&
                                                router.delete(`/admin/classes/${classroom.id}/assignments/${a.id}`, {
                                                    preserveScroll: true,
                                                })
                                            }
                                        >
                                            remove
                                        </button>
                                    )}
                                </th>
                            ))}
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-line">
                        {students.map((s) => (
                            <tr key={s.user_id}>
                                <td className="p-3">{s.name}</td>
                                <td className="p-3 text-right tabular-nums">{s.week_xp}</td>
                                <td className="p-3 text-right tabular-nums">
                                    {s.practised} / {s.mastered}
                                </td>
                                {assignments.map((a) => (
                                    <td key={a.id} className="p-3 text-center">
                                        {s.done[a.id] ? (
                                            <span className="text-ok">✓</span>
                                        ) : (
                                            <span className="text-mute">—</span>
                                        )}
                                    </td>
                                ))}
                            </tr>
                        ))}
                        {students.length === 0 && (
                            <tr>
                                <td colSpan={3 + assignments.length} className="p-6 text-center text-mute">
                                    No students yet. Share the invite code.
                                </td>
                            </tr>
                        )}
                    </tbody>
                </table>
            </div>

            {mine && (
                <button
                    className="btn-soft mt-6 text-bad"
                    onClick={() =>
                        confirm(`Close ${classroom.name}? Students and assignments are removed.`) &&
                        router.delete(`/admin/classes/${classroom.id}`)
                    }
                >
                    Close class
                </button>
            )}
        </AdminLayout>
    );
}
