import { Form, Link, router, usePage } from '@inertiajs/react';
import { useState } from 'react';
import AdminLayout from '@/layouts/AdminLayout';
import { roleText, type Paginated, type Role, type SharedProps } from '@/types';

interface Member {
    id: number;
    name: string;
    email: string | null;
    phone: string | null;
    role: Role;
    two_factor: boolean;
    has_password: boolean;
    must_change_password: boolean;
    blocked_at: string | null;
    last_login_at: string | null;
    work: { written: number; published: number; in_review: number; rejected: number; reviewed: number };
}

const roleHelp: Record<Role, string> = {
    student: 'Uses the site (moves them back to the Students list)',
    teacher: 'Writes questions for review',
    reviewer: 'Publishes questions, handles reports, uses AI',
    exam_manager: 'Builds exams, publishes results and notices, and writes questions',
    content_manager: 'Reviewer, plus syllabus and imports',
    admin: 'Everything, including people, settings and the audit log',
};

/** What a contributor has done: their own questions by status, and other people's questions they reviewed. */
function Work({ work }: { work: Member['work'] }) {
    if (work.written === 0 && work.reviewed === 0) return <span className="text-mute">None yet</span>;
    const rate = work.written ? Math.round((work.published / work.written) * 100) : 0;

    return (
        <span className="block min-w-36 space-y-0.5">
            {work.written > 0 && (
                <span className="block">
                    <b>{work.written}</b> written · <span className="text-ok">{work.published} live</span>
                    {work.in_review > 0 && <span className="text-warn"> · {work.in_review} waiting</span>}
                    {work.rejected > 0 && <span className="text-bad"> · {work.rejected} rejected</span>}
                </span>
            )}
            {work.written > 0 && <span className="block text-mute">{rate}% accepted</span>}
            {work.reviewed > 0 && <span className="block text-mute">Reviewed {work.reviewed} by others</span>}
        </span>
    );
}

const date = (iso: string | null) => (iso ? new Date(iso).toLocaleString('en-GB') : 'never');

export default function Staff({
    staff,
    filters,
    roles,
}: {
    staff: Paginated<Member>;
    filters: { search: string; role: string };
    roles: Role[];
}) {
    const me = usePage<SharedProps>().props.auth.user!;
    const [search, setSearch] = useState(filters.search ?? '');
    const [adding, setAdding] = useState(false);
    const [resetFor, setResetFor] = useState<number | null>(null);
    const staffRoles = roles.filter((r) => r !== 'student');
    const change = (m: Member, role: Role, blocked: boolean, resetTwoFactor = false) =>
        router.put(
            `/admin/staff/${m.id}`,
            { role, blocked, reset_two_factor: resetTwoFactor },
            { preserveScroll: true },
        );
    const find = (role: string) =>
        router.get('/admin/staff', { search: search || undefined, role: role || undefined }, { preserveState: true });

    return (
        <AdminLayout title="Staff">
            <div className="flex flex-wrap items-center justify-between gap-3">
                <div>
                    <h1 className="text-2xl font-bold">Staff</h1>
                    <p className="mt-1 text-sm text-mute">
                        Staff sign in at /staff/login with email and password, or with Google. Picking a role here gives
                        only that role, everywhere; to give several roles or limit one to a subject, use{' '}
                        <Link href="/admin/users">Users</Link>.
                    </p>
                </div>
                <button className="btn-pri" onClick={() => setAdding(!adding)}>
                    {adding ? 'Close' : 'Add staff'}
                </button>
            </div>

            {adding && (
                <Form
                    action="/admin/staff"
                    method="post"
                    className="card mt-4 grid gap-3 p-4 sm:grid-cols-2"
                    resetOnSuccess
                    onSuccess={() => setAdding(false)}
                >
                    {({ errors, processing }) => (
                        <>
                            <div>
                                <label className="label" htmlFor="new-name">
                                    Name
                                </label>
                                <input id="new-name" name="name" className="field" />
                                {errors.name && <p className="mt-1 text-sm text-bad">{errors.name}</p>}
                            </div>
                            <div>
                                <label className="label" htmlFor="new-email">
                                    Email
                                </label>
                                <input id="new-email" name="email" type="email" className="field" />
                                {errors.email && <p className="mt-1 text-sm text-bad">{errors.email}</p>}
                            </div>
                            <div>
                                <label className="label" htmlFor="new-role">
                                    Role
                                </label>
                                <select id="new-role" name="role" className="field" defaultValue="teacher">
                                    {staffRoles.map((r) => (
                                        <option key={r} value={r}>
                                            {roleText[r]}
                                        </option>
                                    ))}
                                </select>
                                {errors.role && <p className="mt-1 text-sm text-bad">{errors.role}</p>}
                            </div>
                            <div>
                                <label className="label" htmlFor="new-password">
                                    Temporary password
                                </label>
                                <input
                                    id="new-password"
                                    name="password"
                                    autoComplete="off"
                                    className="field font-mono"
                                    placeholder="At least 10 characters"
                                />
                                {errors.password && <p className="mt-1 text-sm text-bad">{errors.password}</p>}
                            </div>
                            <p className="text-sm text-mute sm:col-span-2">
                                Give them the temporary password in person or by phone. They must choose their own the
                                first time they sign in.
                            </p>
                            <div className="sm:col-span-2">
                                <button className="btn-pri" disabled={processing}>
                                    Create staff account
                                </button>
                            </div>
                        </>
                    )}
                </Form>
            )}

            <div className="mt-4 flex flex-wrap gap-2">
                <form
                    className="flex-1"
                    onSubmit={(e) => {
                        e.preventDefault();
                        find(filters.role);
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
                    aria-label="Filter by role"
                    value={filters.role ?? ''}
                    onChange={(e) => find(e.target.value)}
                >
                    <option value="">All roles</option>
                    {staffRoles.map((r) => (
                        <option key={r} value={r}>
                            {roleText[r]}
                        </option>
                    ))}
                </select>
            </div>
            <details className="mt-2 text-xs text-mute">
                <summary className="cursor-pointer">What each role can do</summary>
                <ul className="mt-1 space-y-0.5">
                    {roles.map((r) => (
                        <li key={r}>
                            <b>{roleText[r]}</b>: {roleHelp[r]}
                        </li>
                    ))}
                </ul>
            </details>

            <div className="card mt-4 overflow-x-auto">
                <table className="w-full text-left text-sm">
                    <thead className="text-mute">
                        <tr>
                            <th className="p-3">Name</th>
                            <th className="p-3">Sign-in</th>
                            <th className="p-3">Questions</th>
                            <th className="p-3">Role</th>
                            <th className="p-3">Access</th>
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-line">
                        {staff.data.map((m) => (
                            <tr key={m.id} className={m.blocked_at ? 'opacity-60' : ''}>
                                <td className="p-3">
                                    <span className="block font-medium">{m.name}</span>
                                    <span className="block text-xs text-mute">
                                        {[m.email, m.phone].filter(Boolean).join(' · ')}
                                    </span>
                                </td>
                                <td className="p-3 text-xs text-mute">
                                    <span className="block">
                                        {m.has_password ? 'Password' : 'Google only'} · 2FA{' '}
                                        {m.two_factor ? 'on' : 'off'}
                                    </span>
                                    {m.must_change_password && (
                                        <span className="block text-warn">Has a temporary password</span>
                                    )}
                                    <span className="block">Last: {date(m.last_login_at)}</span>
                                </td>
                                <td className="p-3 text-xs">
                                    <Work work={m.work} />
                                </td>
                                <td className="p-3">
                                    <select
                                        className="field w-auto py-1.5"
                                        aria-label={`Role for ${m.name}`}
                                        value={m.role}
                                        disabled={m.id === me.id}
                                        onChange={(e) => change(m, e.target.value as Role, !!m.blocked_at)}
                                    >
                                        {roles.map((r) => (
                                            <option key={r} value={r}>
                                                {roleText[r]}
                                            </option>
                                        ))}
                                    </select>
                                </td>
                                <td className="p-3">
                                    {m.id === me.id ? (
                                        <span className="text-xs text-mute">This is you</span>
                                    ) : (
                                        <div className="flex flex-wrap gap-2">
                                            <button
                                                className="btn-soft py-1.5"
                                                onClick={() => setResetFor(resetFor === m.id ? null : m.id)}
                                            >
                                                Temporary password
                                            </button>
                                            {m.two_factor && (
                                                <button
                                                    className="btn-soft py-1.5"
                                                    title="For staff who lost their phone and recovery codes"
                                                    onClick={() => {
                                                        if (
                                                            window.confirm(
                                                                `Turn off two-factor for ${m.name}? They will need to set it up again.`,
                                                            )
                                                        )
                                                            change(m, m.role, !!m.blocked_at, true);
                                                    }}
                                                >
                                                    Reset 2FA
                                                </button>
                                            )}
                                            <button
                                                className={
                                                    m.blocked_at ? 'btn-soft py-1.5' : 'btn-soft py-1.5 text-bad'
                                                }
                                                onClick={() => change(m, m.role, !m.blocked_at)}
                                            >
                                                {m.blocked_at ? 'Unblock' : 'Block'}
                                            </button>
                                        </div>
                                    )}
                                    {resetFor === m.id && (
                                        <Form
                                            action={`/admin/staff/${m.id}/password`}
                                            method="post"
                                            className="mt-2 flex flex-wrap items-start gap-2"
                                            options={{ preserveScroll: true }}
                                            onSuccess={() => setResetFor(null)}
                                        >
                                            {({ errors, processing }) => (
                                                <>
                                                    <div>
                                                        <input
                                                            name="password"
                                                            autoComplete="off"
                                                            aria-label={`Temporary password for ${m.name}`}
                                                            placeholder="At least 10 characters"
                                                            className="field py-1.5 font-mono"
                                                        />
                                                        {errors.password && (
                                                            <p className="mt-1 text-xs text-bad">{errors.password}</p>
                                                        )}
                                                    </div>
                                                    <button className="btn-pri py-1.5" disabled={processing}>
                                                        Set
                                                    </button>
                                                </>
                                            )}
                                        </Form>
                                    )}
                                </td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>
            <div className="mt-4 flex justify-between text-sm">
                {staff.prev_page_url ? <Link href={staff.prev_page_url}>← Previous</Link> : <span />}
                <span className="text-mute">{staff.total} staff</span>
                {staff.next_page_url ? <Link href={staff.next_page_url}>Next →</Link> : <span />}
            </div>
        </AdminLayout>
    );
}
