import { router } from '@inertiajs/react';
import Pager from '@/components/Pager';
import AdminLayout from '@/layouts/AdminLayout';
import type { Paginated } from '@/types';

interface Application {
    id: number;
    status: string;
    note: string | null;
    user?: { name: string; email: string | null; phone: string | null };
    school?: { name_en: string; district: string };
    subject?: { name_en: string };
}

export default function Teachers({
    applications,
    overview,
}: {
    applications: Paginated<Application>;
    overview: Paginated<{
        teacher: string;
        classes: number;
        students: number;
        assignments: number;
    }>;
}) {
    const decide = (a: Application, approve: boolean) =>
        router.put(`/admin/teachers/${a.id}`, { approve }, { preserveScroll: true });

    return (
        <AdminLayout title="Teachers">
            <h1 className="text-2xl font-bold">Teachers · শিক্ষক</h1>
            <p className="mt-1 text-sm text-mute">
                Approving gives the Teacher role, limited to the teacher&apos;s school. Check the school before you
                approve.
            </p>
            <section data-list>
                <ul className="card mt-6 divide-y divide-line text-sm">
                    {applications.data.map((a) => (
                        <li key={a.id} className="flex flex-wrap items-center gap-3 p-3">
                            <span className="min-w-0 flex-1">
                                <b>{a.user?.name}</b> · {a.user?.email ?? a.user?.phone}
                                <span className="block text-xs text-mute">
                                    {a.school?.name_en}, {a.school?.district} · {a.subject?.name_en ?? 'any subject'}
                                    {a.note && ` · “${a.note}”`}
                                </span>
                            </span>
                            <span className="text-xs text-mute">{a.status}</span>
                            {a.status !== 'approved' && (
                                <button className="btn-pri px-3 py-1.5" onClick={() => decide(a, true)}>
                                    Approve
                                </button>
                            )}
                            {a.status === 'pending' && (
                                <button className="btn-soft px-3 py-1.5" onClick={() => decide(a, false)}>
                                    Reject
                                </button>
                            )}
                        </li>
                    ))}
                    {applications.data.length === 0 && (
                        <li className="p-6 text-center text-mute">No applications yet.</li>
                    )}
                </ul>
                <Pager page={applications} />
            </section>

            <section data-list>
                <h2 className="mt-8 text-lg font-semibold">Classes overview</h2>
                <table className="card mt-2 w-full text-sm">
                    <thead className="text-left text-mute">
                        <tr>
                            <th className="p-3">Teacher</th>
                            <th className="p-3 text-right">Classes</th>
                            <th className="p-3 text-right">Students</th>
                            <th className="p-3 text-right">Assignments</th>
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-line">
                        {overview.data.map((o) => (
                            <tr key={o.teacher}>
                                <td className="p-3">{o.teacher}</td>
                                <td className="p-3 text-right">{o.classes}</td>
                                <td className="p-3 text-right">{o.students}</td>
                                <td className="p-3 text-right">{o.assignments}</td>
                            </tr>
                        ))}
                    </tbody>
                </table>
                <Pager page={overview} />
            </section>
        </AdminLayout>
    );
}
