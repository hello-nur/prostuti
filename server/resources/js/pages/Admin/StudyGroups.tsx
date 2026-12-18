import { router, useForm } from '@inertiajs/react';
import AdminLayout from '@/layouts/AdminLayout';

interface Row {
    id: number;
    name: string;
    owner: string;
    owner_id: number;
    members: number;
    reports: number;
    weekly_goal: number;
    reasons: string | null;
}

export default function StudyGroups({
    groups,
    community,
}: {
    groups: Row[];
    community: { challenges_per_day: number; group_size: number; school_min_active: number };
}) {
    const form = useForm(community);

    return (
        <AdminLayout title="Study groups">
            <h1 className="text-2xl font-bold">Study groups and challenges · স্টাডি গ্রুপ ও চ্যালেঞ্জ</h1>
            <p className="mt-1 text-sm text-mute">
                Groups students reported come first. Removing a group cannot be undone.
            </p>

            <form
                className="card mt-6 grid gap-3 p-4 text-sm sm:grid-cols-3"
                onSubmit={(e) => {
                    e.preventDefault();
                    form.put('/admin/community', { preserveScroll: true });
                }}
            >
                <label className="block">
                    <span className="font-medium">Challenges a student may start a day</span>
                    <input
                        type="number"
                        className="field mt-1"
                        value={form.data.challenges_per_day}
                        onChange={(e) => form.setData('challenges_per_day', Number(e.target.value))}
                    />
                </label>
                <label className="block">
                    <span className="font-medium">Most members in a group</span>
                    <input
                        type="number"
                        className="field mt-1"
                        value={form.data.group_size}
                        onChange={(e) => form.setData('group_size', Number(e.target.value))}
                    />
                </label>
                <label className="block">
                    <span className="font-medium">Active students before a school is ranked</span>
                    <input
                        type="number"
                        className="field mt-1"
                        value={form.data.school_min_active}
                        onChange={(e) => form.setData('school_min_active', Number(e.target.value))}
                    />
                </label>
                <div className="self-end">
                    <button className="btn-pri" disabled={form.processing}>
                        Save limits
                    </button>
                </div>
                {Object.values(form.errors).length > 0 && (
                    <p className="text-bad sm:col-span-3">{Object.values(form.errors).join(' ')}</p>
                )}
            </form>

            <table className="card mt-6 w-full text-sm">
                <thead className="text-left text-mute">
                    <tr>
                        <th className="p-3">Group</th>
                        <th className="p-3">Started by</th>
                        <th className="p-3 text-right">Members</th>
                        <th className="p-3 text-right">Reports</th>
                        <th className="p-3" />
                    </tr>
                </thead>
                <tbody className="divide-y divide-line">
                    {groups.map((g) => (
                        <tr key={g.id} className={g.reports > 0 ? 'bg-bad-soft/40' : ''}>
                            <td className="p-3">
                                <b>{g.name}</b>
                                {g.reasons && <span className="block text-xs text-mute">{g.reasons}</span>}
                            </td>
                            <td className="p-3">{g.owner}</td>
                            <td className="p-3 text-right tabular-nums">{g.members}</td>
                            <td className="p-3 text-right tabular-nums">{g.reports}</td>
                            <td className="p-3 text-right">
                                <button
                                    className="btn-soft px-3 py-1.5 text-bad"
                                    onClick={() =>
                                        confirm(`Remove ${g.name}?`) &&
                                        router.delete(`/admin/study-groups/${g.id}`, { preserveScroll: true })
                                    }
                                >
                                    Remove
                                </button>
                            </td>
                        </tr>
                    ))}
                    {groups.length === 0 && (
                        <tr>
                            <td colSpan={5} className="p-6 text-center text-mute">
                                No study groups yet.
                            </td>
                        </tr>
                    )}
                </tbody>
            </table>
        </AdminLayout>
    );
}
