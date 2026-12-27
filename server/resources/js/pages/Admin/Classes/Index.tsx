import { Link } from '@inertiajs/react';
import Pager from '@/components/Pager';
import AdminLayout from '@/layouts/AdminLayout';
import type { Paginated } from '@/types';

interface Classroom {
    id: number;
    name: string;
    invite_code: string;
    members_count?: number;
    teacher?: { name: string };
}

export default function ClassesIndex({ classes }: { classes: Paginated<Classroom> }) {
    return (
        <AdminLayout title="Classes">
            <h1 className="text-2xl font-bold">Classes · ক্লাস</h1>
            <p className="mt-1 text-sm text-mute">
                Every class teachers opened. To run a class of your own, open the{' '}
                <Link href="/teacher" className="font-semibold text-pri hover:underline">
                    teacher panel
                </Link>
                .
            </p>
            <ul className="card mt-4 divide-y divide-line text-sm">
                {classes.data.map((c) => (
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
                {classes.data.length === 0 && <li className="p-6 text-center text-mute">No classes yet.</li>}
            </ul>
            <Pager page={classes} />
        </AdminLayout>
    );
}
