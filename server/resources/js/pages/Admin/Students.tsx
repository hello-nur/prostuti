import { Link, router } from '@inertiajs/react';
import { useState } from 'react';
import AdminLayout from '@/layouts/AdminLayout';
import { roleText, type Level, type Paginated, type Role } from '@/types';

interface Student {
    id: number;
    name: string;
    email: string | null;
    phone: string | null;
    role: Role;
    blocked_at: string | null;
    last_login_at: string | null;
    created_at: string;
    student?: {
        level: string | null;
        track: string | null;
        class_no: number | null;
        institution: string | null;
        district: string | null;
        guardian_phone: string | null;
    };
}

interface Filters {
    search: string;
    level: string;
    track: string;
    district: string;
    blocked: boolean;
}

const date = (iso: string | null) => (iso ? new Date(iso).toLocaleDateString('en-GB') : 'never');

export default function Students({
    students,
    filters,
    levels,
    districts,
    roles,
}: {
    students: Paginated<Student>;
    filters: Filters;
    levels: Level[];
    districts: string[];
    roles: Role[];
}) {
    const [search, setSearch] = useState(filters.search ?? '');
    const apply = (change: Partial<Filters>) => {
        const next = { ...filters, search, ...change };
        router.get(
            '/admin/students',
            {
                search: next.search || undefined,
                level: next.level || undefined,
                track: next.track || undefined,
                district: next.district || undefined,
                blocked: next.blocked ? 1 : undefined,
            },
            { preserveState: true },
        );
    };
    const change = (s: Student, role: Role, blocked: boolean) => {
        if (
            role !== 'student' &&
            !window.confirm(`Make ${s.name} ${roleText[role]}? They will move to the Staff list.`)
        )
            return;
        router.put(`/admin/students/${s.id}`, { role, blocked }, { preserveScroll: true });
    };
    const tracks = levels.flatMap((l) => (!filters.level || l.slug === filters.level ? (l.tracks ?? []) : []));
    const trackName = (slug: string | null | undefined) =>
        levels.flatMap((l) => l.tracks ?? []).find((t) => t.slug === slug)?.name_en ?? '–';

    return (
        <AdminLayout title="Students">
            <h1 className="text-2xl font-bold">Students</h1>
            <p className="mt-1 text-sm text-mute">
                Everyone who signed up to study. Staff are on the Staff page. To give roles limited to a subject or
                district, use <Link href="/admin/users">Users</Link>.
            </p>
            <div className="mt-4 flex flex-wrap gap-2">
                <form
                    className="min-w-48 flex-1"
                    onSubmit={(e) => {
                        e.preventDefault();
                        apply({});
                    }}
                >
                    <input
                        className="field"
                        placeholder="Search name, email or phone…"
                        value={search}
                        onChange={(e) => setSearch(e.target.value)}
                    />
                </form>
                <select
                    className="field w-auto"
                    aria-label="Level"
                    value={filters.level ?? ''}
                    onChange={(e) => apply({ level: e.target.value, track: '' })}
                >
                    <option value="">All levels</option>
                    {levels.map((l) => (
                        <option key={l.slug} value={l.slug}>
                            {l.name_en}
                        </option>
                    ))}
                </select>
                <select
                    className="field w-auto"
                    aria-label="Group"
                    value={filters.track ?? ''}
                    onChange={(e) => apply({ track: e.target.value })}
                >
                    <option value="">All groups</option>
                    {tracks.map((t) => (
                        <option key={t.slug} value={t.slug}>
                            {t.name_en}
                        </option>
                    ))}
                </select>
                <select
                    className="field w-auto"
                    aria-label="District"
                    value={filters.district ?? ''}
                    onChange={(e) => apply({ district: e.target.value })}
                >
                    <option value="">All districts</option>
                    {districts.map((d) => (
                        <option key={d}>{d}</option>
                    ))}
                </select>
                <label className="flex items-center gap-2 text-sm">
                    <input
                        type="checkbox"
                        checked={!!filters.blocked}
                        onChange={(e) => apply({ blocked: e.target.checked })}
                        className="accent-[var(--color-pri)]"
                    />
                    Blocked only
                </label>
            </div>

            <div className="card mt-4 overflow-x-auto">
                <table className="w-full text-left text-sm">
                    <thead className="text-mute">
                        <tr>
                            <th className="p-3">Name</th>
                            <th className="p-3">Preparing for</th>
                            <th className="p-3">School and district</th>
                            <th className="p-3">Last sign-in</th>
                            <th className="p-3">Role</th>
                            <th className="p-3">Access</th>
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-line">
                        {students.data.map((s) => (
                            <tr key={s.id} className={s.blocked_at ? 'opacity-60' : ''}>
                                <td className="p-3">
                                    <span className="block font-medium">{s.name}</span>
                                    <span className="block text-xs text-mute">
                                        {[s.email, s.phone].filter(Boolean).join(' · ')}
                                    </span>
                                    {s.student?.guardian_phone && (
                                        <span className="block text-xs text-mute">
                                            Guardian {s.student.guardian_phone}
                                        </span>
                                    )}
                                </td>
                                <td className="p-3 text-mute">
                                    {s.student ? trackName(s.student.track) : 'Has not picked yet'}
                                    {s.student?.class_no && ` · Class ${s.student.class_no}`}
                                </td>
                                <td className="p-3 text-mute">
                                    {[s.student?.institution, s.student?.district].filter(Boolean).join(' · ') || '–'}
                                </td>
                                <td className="p-3 text-mute">{date(s.last_login_at)}</td>
                                <td className="p-3">
                                    <select
                                        className="field w-auto py-1.5"
                                        aria-label={`Role for ${s.name}`}
                                        value={s.role}
                                        onChange={(e) => change(s, e.target.value as Role, !!s.blocked_at)}
                                    >
                                        {roles.map((r) => (
                                            <option key={r} value={r}>
                                                {roleText[r]}
                                            </option>
                                        ))}
                                    </select>
                                </td>
                                <td className="p-3">
                                    <button
                                        className={s.blocked_at ? 'btn-soft py-1.5' : 'btn-soft py-1.5 text-bad'}
                                        onClick={() => change(s, s.role, !s.blocked_at)}
                                    >
                                        {s.blocked_at ? 'Unblock' : 'Block'}
                                    </button>
                                </td>
                            </tr>
                        ))}
                        {students.data.length === 0 && (
                            <tr>
                                <td colSpan={6} className="p-6 text-center text-mute">
                                    No students match.
                                </td>
                            </tr>
                        )}
                    </tbody>
                </table>
            </div>
            <div className="mt-4 flex justify-between text-sm">
                {students.prev_page_url ? <Link href={students.prev_page_url}>← Previous</Link> : <span />}
                <span className="text-mute">{students.total} students</span>
                {students.next_page_url ? <Link href={students.next_page_url}>Next →</Link> : <span />}
            </div>
        </AdminLayout>
    );
}
