import { Link, router } from '@inertiajs/react';
import { useState } from 'react';
import AdminLayout from '@/layouts/AdminLayout';
import type { Paginated, Role } from '@/types';

interface User {
    id: number;
    name: string;
    email: string;
    role: Role;
    track: string | null;
    district: string | null;
    blocked_at: string | null;
    created_at: string;
}

const roleHelp: Record<string, string> = {
    student: 'Uses the site',
    teacher: 'Writes questions for review',
    reviewer: 'Publishes questions, handles reports, uses AI',
    admin: 'Everything, including users and syllabus',
};

export default function Users({
    users,
    filters,
    roles,
}: {
    users: Paginated<User>;
    filters: { search: string; role: string };
    roles: Role[];
}) {
    const [search, setSearch] = useState(filters.search ?? '');
    const change = (u: User, role: Role, blocked: boolean) =>
        router.put(`/admin/users/${u.id}`, { role, blocked }, { preserveScroll: true });

    return (
        <AdminLayout title="Users">
            <h1 className="text-2xl font-bold">Users</h1>
            <div className="mt-4 flex flex-wrap gap-2">
                <form
                    className="flex-1"
                    onSubmit={(e) => {
                        e.preventDefault();
                        router.get(
                            '/admin/users',
                            { search, role: filters.role || undefined },
                            { preserveState: true },
                        );
                    }}
                >
                    <input
                        className="field"
                        placeholder="Search name or email…"
                        value={search}
                        onChange={(e) => setSearch(e.target.value)}
                    />
                </form>
                <select
                    className="field w-auto"
                    aria-label="Role"
                    value={filters.role ?? ''}
                    onChange={(e) =>
                        router.get(
                            '/admin/users',
                            { search: search || undefined, role: e.target.value || undefined },
                            { preserveState: true },
                        )
                    }
                >
                    <option value="">All roles</option>
                    {roles.map((r) => (
                        <option key={r}>{r}</option>
                    ))}
                </select>
            </div>
            <p className="mt-2 text-xs text-mute">
                {Object.entries(roleHelp)
                    .map(([r, h]) => `${r}: ${h}`)
                    .join(' · ')}
            </p>

            <div className="card mt-4 overflow-x-auto">
                <table className="w-full text-left text-sm">
                    <thead className="text-mute">
                        <tr>
                            <th className="p-3">Name</th>
                            <th className="p-3">Preparing for</th>
                            <th className="p-3">Role</th>
                            <th className="p-3">Access</th>
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-line">
                        {users.data.map((u) => (
                            <tr key={u.id} className={u.blocked_at ? 'opacity-60' : ''}>
                                <td className="p-3">
                                    <span className="block font-medium">{u.name}</span>
                                    <span className="text-xs text-mute">{u.email}</span>
                                </td>
                                <td className="p-3 text-mute">
                                    {u.track ?? '–'}
                                    {u.district && ` · ${u.district}`}
                                </td>
                                <td className="p-3">
                                    <select
                                        className="field w-auto py-1.5"
                                        value={u.role}
                                        onChange={(e) => change(u, e.target.value as Role, !!u.blocked_at)}
                                    >
                                        {roles.map((r) => (
                                            <option key={r}>{r}</option>
                                        ))}
                                    </select>
                                </td>
                                <td className="p-3">
                                    <button
                                        className={u.blocked_at ? 'btn-soft py-1.5' : 'btn-soft py-1.5 text-bad'}
                                        onClick={() => change(u, u.role, !u.blocked_at)}
                                    >
                                        {u.blocked_at ? 'Unblock' : 'Block'}
                                    </button>
                                </td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>
            <div className="mt-4 flex justify-between text-sm">
                {users.prev_page_url ? <Link href={users.prev_page_url}>← Previous</Link> : <span />}
                <span className="text-mute">{users.total} users</span>
                {users.next_page_url ? <Link href={users.next_page_url}>Next →</Link> : <span />}
            </div>
        </AdminLayout>
    );
}
