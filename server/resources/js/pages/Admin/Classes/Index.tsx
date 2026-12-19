import { Link, useForm } from '@inertiajs/react';
import AdminLayout from '@/layouts/AdminLayout';

interface Classroom {
    id: number;
    name: string;
    invite_code: string;
    members_count?: number;
    teacher?: { name: string };
}

export default function ClassesIndex({ classes }: { classes: Classroom[] }) {
    const form = useForm({ name: '' });

    return (
        <AdminLayout title="Classes">
            <h1 className="text-2xl font-bold">Classes · ক্লাস</h1>
            <p className="mt-1 text-sm text-mute">
                Open a class, give students its invite code, then set practice, mock tests or chapters with due dates.
            </p>
            <form
                className="card mt-6 flex gap-2 p-4 text-sm"
                onSubmit={(e) => {
                    e.preventDefault();
                    form.post('/admin/classes', { onSuccess: () => form.reset() });
                }}
            >
                <input
                    className="field"
                    placeholder="Class name, such as Class 9 Science B"
                    value={form.data.name}
                    onChange={(e) => form.setData('name', e.target.value)}
                />
                <button className="btn-pri" disabled={form.processing}>
                    Open class
                </button>
            </form>
            {form.errors.name && <p className="mt-1 text-sm text-bad">{form.errors.name}</p>}
            <ul className="card mt-4 divide-y divide-line text-sm">
                {classes.map((c) => (
                    <li key={c.id}>
                        <Link
                            href={`/admin/classes/${c.id}`}
                            className="flex items-center gap-3 p-3 hover:bg-pri-soft/50"
                        >
                            <span className="flex-1">
                                <b>{c.name}</b>
                                <span className="block text-xs text-mute">
                                    {c.teacher?.name} · {c.members_count ?? 0} students
                                </span>
                            </span>
                            <span className="font-mono tracking-widest">{c.invite_code}</span>
                        </Link>
                    </li>
                ))}
                {classes.length === 0 && <li className="p-6 text-center text-mute">No classes yet.</li>}
            </ul>
        </AdminLayout>
    );
}
