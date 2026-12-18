import { Form, Link, router, useForm, usePage } from '@inertiajs/react';
import { useState } from 'react';
import Pager from '@/components/Pager';
import AdminLayout from '@/layouts/AdminLayout';
import type { Level, Paginated, Scope, SharedProps, Subject } from '@/types';

interface RoleOption {
    id: number;
    slug: string;
    name_en: string;
    name_bn: string;
    keys: string[];
}

interface Held {
    id: number;
    role_id: number;
    scope: Scope;
}

interface Account {
    id: number;
    name: string;
    email: string | null;
    phone: string | null;
    blocked_at: string | null;
    last_login_at: string | null;
    two_factor: boolean;
    streak: number;
    best_streak: number;
    xp: number;
    roles: Held[] | null;
    student?: { level: string | null; track: string | null; district: string | null; institution: string | null };
}

interface Filters {
    search: string;
    role_id: number;
    level: string;
    track: string;
    district: string;
    blocked: boolean;
}

interface Can {
    assign: boolean;
    block: boolean;
    password: boolean;
    super: boolean;
    students: boolean;
    streak?: boolean;
}

const date = (iso: string | null) => (iso ? new Date(iso).toLocaleDateString('en-GB') : 'never');

/** "Everywhere", or the scope's limits in one line, such as "SSC science · Physics". */
function scopeText(scope: Scope, levels: Level[], subjects: Subject[]) {
    const tracks = levels.flatMap((l) => (l.tracks ?? []).map((t) => ({ ...t, name_en: `${l.name_en} ${t.name_en}` })));
    const parts = [
        ...(scope.levels ?? []).map((s) => levels.find((l) => l.slug === s)?.name_en ?? s),
        ...(scope.tracks ?? []).map((s) => tracks.find((t) => t.slug === s)?.name_en ?? s),
        ...(scope.subjects ?? []).map((s) => subjects.find((x) => x.slug === s)?.name_en ?? s),
        ...(scope.districts ?? []),
        ...(scope.schools ?? []),
    ];

    return parts.length ? parts.join(' · ') : 'Everywhere';
}

function Multi({
    label,
    value,
    options,
    onChange,
}: {
    label: string;
    value: string[];
    options: { value: string; label: string }[];
    onChange: (v: string[]) => void;
}) {
    return (
        <label className="block text-sm">
            <span className="label">{label}</span>
            <select
                multiple
                className="field h-28"
                value={value}
                onChange={(e) => onChange(Array.from(e.target.selectedOptions, (o) => o.value))}
            >
                {options.map((o) => (
                    <option key={o.value} value={o.value}>
                        {o.label}
                    </option>
                ))}
            </select>
        </label>
    );
}

/** Gives a role, optionally limited to some levels, groups, subjects, districts or schools. */
function GiveRole({
    account,
    roles,
    levels,
    subjects,
    districts,
    onDone,
}: {
    account: Account;
    roles: RoleOption[];
    levels: Level[];
    subjects: Subject[];
    districts: string[];
    onDone: () => void;
}) {
    const form = useForm({
        role_id: roles.find((r) => r.slug === 'reviewer')?.id ?? roles[0]?.id ?? 0,
        scope: { levels: [], tracks: [], subjects: [], districts: [], schools: [] } as Required<Scope>,
    });
    const [schools, setSchools] = useState('');
    const setScope = (key: keyof Scope, v: string[]) => form.setData('scope', { ...form.data.scope, [key]: v });
    const errors = form.errors as Record<string, string | undefined>;

    return (
        <form
            className="mt-3 space-y-3 rounded-lg border border-line p-3"
            onSubmit={(e) => {
                e.preventDefault();
                form.transform((d) => ({
                    ...d,
                    scope: {
                        ...d.scope,
                        schools: schools
                            .split(',')
                            .map((s) => s.trim())
                            .filter(Boolean),
                    },
                }));
                form.post(`/admin/users/${account.id}/roles`, { preserveScroll: true, onSuccess: onDone });
            }}
        >
            <label className="block text-sm">
                <span className="label">Role</span>
                <select
                    className="field"
                    value={form.data.role_id}
                    onChange={(e) => form.setData('role_id', Number(e.target.value))}
                >
                    {roles.map((r) => (
                        <option key={r.id} value={r.id}>
                            {r.name_en} · {r.name_bn}
                        </option>
                    ))}
                </select>
                {errors.role_id && <span className="mt-1 block text-bad">{errors.role_id}</span>}
            </label>
            <p className="text-xs text-mute">
                Leave the lists empty for everywhere. Pick some to limit this role, for example a reviewer for SSC
                Physics only. Hold Ctrl or ⌘ to pick several.
            </p>
            <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
                <Multi
                    label="Levels"
                    value={form.data.scope.levels}
                    options={levels.map((l) => ({ value: l.slug, label: l.name_en }))}
                    onChange={(v) => setScope('levels', v)}
                />
                <Multi
                    label="Groups"
                    value={form.data.scope.tracks}
                    options={levels.flatMap((l) =>
                        (l.tracks ?? []).map((t) => ({ value: t.slug, label: `${l.name_en} · ${t.name_en}` })),
                    )}
                    onChange={(v) => setScope('tracks', v)}
                />
                <Multi
                    label="Subjects"
                    value={form.data.scope.subjects}
                    options={subjects.map((s) => ({ value: s.slug, label: s.name_en }))}
                    onChange={(v) => setScope('subjects', v)}
                />
                <Multi
                    label="Districts"
                    value={form.data.scope.districts}
                    options={districts.map((d) => ({ value: d, label: d }))}
                    onChange={(v) => setScope('districts', v)}
                />
            </div>
            <label className="block text-sm">
                <span className="label">Schools (separate with commas)</span>
                <input className="field" value={schools} onChange={(e) => setSchools(e.target.value)} />
            </label>
            {Object.entries(errors)
                .filter(([k]) => k.startsWith('scope'))
                .map(([k, v]) => (
                    <p key={k} className="text-sm text-bad">
                        {v}
                    </p>
                ))}
            <button className="btn-pri" disabled={form.processing}>
                Give role
            </button>
        </form>
    );
}

export default function Users({
    users,
    filters,
    roles,
    levels,
    subjects,
    districts,
    can,
}: {
    users: Paginated<Account>;
    filters: Filters;
    roles: RoleOption[];
    levels: Level[];
    subjects: Subject[];
    districts: string[];
    can: Can;
}) {
    const page = usePage<SharedProps & { errors: Record<string, string> }>().props;
    const me = page.auth.user!;
    const refused = page.errors.blocked || page.errors.role_id;
    const [search, setSearch] = useState(filters.search ?? '');
    const [open, setOpen] = useState<number | null>(null);
    const [passwordFor, setPasswordFor] = useState<number | null>(null);
    const roleName = (id: number) => roles.find((r) => r.id === id)?.name_en ?? 'Role';
    const apply = (change: Partial<Filters>) => {
        const next = { ...filters, search, ...change };
        router.get(
            '/admin/users',
            {
                search: next.search || undefined,
                role_id: next.role_id || undefined,
                level: next.level || undefined,
                track: next.track || undefined,
                district: next.district || undefined,
                blocked: next.blocked ? 1 : undefined,
            },
            { preserveState: true },
        );
    };
    const tracks = levels.flatMap((l) => (!filters.level || l.slug === filters.level ? (l.tracks ?? []) : []));

    return (
        <AdminLayout title="Users">
            <div className="flex flex-wrap items-center justify-between gap-3">
                <div>
                    <h1 className="text-2xl font-bold">Users · ব্যবহারকারী</h1>
                    <p className="mt-1 text-sm text-mute">
                        Students, teachers and staff in one list. Give roles with a scope, block accounts or set a
                        temporary password.
                    </p>
                </div>
                <div className="flex flex-wrap gap-2 text-sm">
                    {can.assign && (
                        <Link href="/admin/staff" className="btn-soft">
                            Add staff
                        </Link>
                    )}
                    {can.students && (
                        <Link href="/admin/students" className="btn-soft">
                            Student details
                        </Link>
                    )}
                </div>
            </div>

            {refused && <p className="card mt-4 p-3 text-sm text-bad">{refused}</p>}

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
                    aria-label="Filter by role"
                    value={filters.role_id || ''}
                    onChange={(e) => apply({ role_id: Number(e.target.value) })}
                >
                    <option value="">All roles</option>
                    {roles.map((r) => (
                        <option key={r.id} value={r.id}>
                            {r.name_en}
                        </option>
                    ))}
                </select>
                <select
                    className="field w-auto"
                    aria-label="Filter by level"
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
                    aria-label="Filter by group"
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
                    aria-label="Filter by district"
                    value={filters.district ?? ''}
                    onChange={(e) => apply({ district: e.target.value })}
                >
                    <option value="">All districts</option>
                    {districts.map((d) => (
                        <option key={d} value={d}>
                            {d}
                        </option>
                    ))}
                </select>
                <label className="flex items-center gap-2 text-sm">
                    <input
                        type="checkbox"
                        checked={!!filters.blocked}
                        onChange={(e) => apply({ blocked: e.target.checked })}
                    />
                    Blocked only
                </label>
            </div>

            <div className="card mt-4 overflow-x-auto">
                <table className="w-full text-left text-sm">
                    <thead className="text-mute">
                        <tr>
                            <th className="p-3">Name</th>
                            <th className="p-3">Roles and scope</th>
                            <th className="p-3">Study</th>
                            <th className="p-3">Access</th>
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-line">
                        {users.data.map((u) => (
                            <tr key={u.id} className={u.blocked_at ? 'align-top opacity-60' : 'align-top'}>
                                <td className="p-3">
                                    <span className="block font-medium">{u.name}</span>
                                    <span className="block text-xs text-mute">
                                        {[u.email, u.phone].filter(Boolean).join(' · ')}
                                    </span>
                                    <span className="block text-xs text-mute">
                                        Last sign-in: {date(u.last_login_at)} · 2FA {u.two_factor ? 'on' : 'off'}
                                    </span>
                                    {u.blocked_at && <span className="block text-xs text-bad">Blocked</span>}
                                </td>
                                <td className="p-3">
                                    <ul className="space-y-1">
                                        {(u.roles ?? []).map((h) => (
                                            <li key={h.id} className="flex flex-wrap items-center gap-2">
                                                <span className="rounded bg-pri/10 px-2 py-0.5 text-xs font-medium">
                                                    {roleName(h.role_id)}
                                                </span>
                                                <span className="text-xs text-mute">
                                                    {scopeText(h.scope, levels, subjects)}
                                                </span>
                                                {can.assign && (
                                                    <button
                                                        className="text-xs text-bad"
                                                        aria-label={`Take ${roleName(h.role_id)} away from ${u.name}`}
                                                        onClick={() => {
                                                            if (
                                                                window.confirm(
                                                                    `Take ${roleName(h.role_id)} away from ${u.name}?`,
                                                                )
                                                            )
                                                                router.delete(
                                                                    `/admin/users/${u.id}/roles/${h.role_id}`,
                                                                    {
                                                                        preserveScroll: true,
                                                                    },
                                                                );
                                                        }}
                                                    >
                                                        Remove
                                                    </button>
                                                )}
                                            </li>
                                        ))}
                                    </ul>
                                    {can.assign && (
                                        <button
                                            className="mt-1 text-xs text-pri"
                                            onClick={() => setOpen(open === u.id ? null : u.id)}
                                        >
                                            {open === u.id ? 'Close' : 'Give a role'}
                                        </button>
                                    )}
                                    {open === u.id && (
                                        <GiveRole
                                            account={u}
                                            roles={roles}
                                            levels={levels}
                                            subjects={subjects}
                                            districts={districts}
                                            onDone={() => setOpen(null)}
                                        />
                                    )}
                                </td>
                                <td className="p-3 text-xs text-mute">
                                    {u.student ? (
                                        <>
                                            <span className="block">
                                                {[u.student.level, u.student.track].filter(Boolean).join(' · ') || '–'}
                                            </span>
                                            <span className="block">
                                                🔥 {u.streak} days (best {u.best_streak}) · {u.xp} XP
                                                {can.streak && (
                                                    <button
                                                        className="ml-2 text-pri hover:underline"
                                                        onClick={() => {
                                                            const n = Number(
                                                                window.prompt(
                                                                    `Give ${u.name} a streak of how many days?`,
                                                                    String(Math.max(u.best_streak, 1)),
                                                                ),
                                                            );
                                                            if (n > 0)
                                                                router.post(
                                                                    `/admin/users/${u.id}/streak`,
                                                                    { current: n },
                                                                    { preserveScroll: true },
                                                                );
                                                        }}
                                                    >
                                                        Restore streak
                                                    </button>
                                                )}
                                            </span>
                                            <span className="block">
                                                {[u.student.district, u.student.institution]
                                                    .filter(Boolean)
                                                    .join(' · ')}
                                            </span>
                                        </>
                                    ) : (
                                        '–'
                                    )}
                                </td>
                                <td className="p-3">
                                    {u.id === me.id ? (
                                        <span className="text-xs text-mute">This is you</span>
                                    ) : (
                                        <div className="flex flex-wrap gap-2">
                                            {can.password && (
                                                <button
                                                    className="btn-soft py-1.5"
                                                    onClick={() => setPasswordFor(passwordFor === u.id ? null : u.id)}
                                                >
                                                    Temporary password
                                                </button>
                                            )}
                                            {can.block && (
                                                <button
                                                    className={
                                                        u.blocked_at ? 'btn-soft py-1.5' : 'btn-soft py-1.5 text-bad'
                                                    }
                                                    onClick={() =>
                                                        u.blocked_at
                                                            ? router.delete(`/admin/users/${u.id}/block`, {
                                                                  preserveScroll: true,
                                                              })
                                                            : router.post(
                                                                  `/admin/users/${u.id}/block`,
                                                                  {},
                                                                  { preserveScroll: true },
                                                              )
                                                    }
                                                >
                                                    {u.blocked_at ? 'Unblock' : 'Block'}
                                                </button>
                                            )}
                                        </div>
                                    )}
                                    {passwordFor === u.id && (
                                        <Form
                                            action={`/admin/users/${u.id}/password`}
                                            method="post"
                                            className="mt-2 flex flex-wrap items-start gap-2"
                                            options={{ preserveScroll: true }}
                                            onSuccess={() => setPasswordFor(null)}
                                        >
                                            {({ errors, processing }) => (
                                                <>
                                                    <div>
                                                        <input
                                                            name="password"
                                                            autoComplete="off"
                                                            aria-label={`Temporary password for ${u.name}`}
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
            <p className="mt-3 text-sm text-mute">{users.total} accounts</p>
            <Pager page={users} />
        </AdminLayout>
    );
}
