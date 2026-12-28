import { Form, Link, router, useForm, usePage } from '@inertiajs/react';
import { type ReactNode, useEffect, useId, useRef, useState } from 'react';
import { createPortal } from 'react-dom';
import Swal from 'sweetalert2';
import 'sweetalert2/dist/sweetalert2.min.css';
import Pager from '@/components/Pager';
import AdminLayout from '@/layouts/AdminLayout';
import type { Level, Paginated, Role, Scope, SharedProps, Subject } from '@/types';

interface RoleOption {
    id: ID;
    slug: string;
    name_en: string;
    name_bn: string;
    keys: string[];
}

interface Held {
    id: ID;
    role_id: ID;
    scope: Scope;
}

interface Account {
    id: ID;
    name: string;
    email: string | null;
    phone: string | null;
    role: Role;
    blocked_at: string | null;
    last_login_at: string | null;
    two_factor: boolean;
    two_factor_policy: 'inherit' | 'required' | 'optional';
    streak: number;
    best_streak: number;
    xp: number;
    roles: Held[] | null;
    student?: { level: string | null; track: string | null; district: string | null; institution: string | null };
}

interface Filters {
    search: string;
    role_id: ID;
    level: string;
    track: string;
    district: string;
    blocked: boolean;
    per_page: number;
}

interface Can {
    assign: boolean;
    block: boolean;
    password: boolean;
    super: boolean;
    students: boolean;
    streak?: boolean;
    activity?: boolean;
}

const date = (iso: string | null) => (iso ? new Date(iso).toLocaleDateString('en-GB') : 'never');
const confirmAction = (title: string, text: string, confirmButtonText: string, confirmButtonClass = 'btn-bad') =>
    Swal.fire({
        title,
        text,
        icon: 'warning',
        showCancelButton: true,
        confirmButtonText,
        cancelButtonText: 'Cancel',
        reverseButtons: true,
        buttonsStyling: false,
        background: 'var(--color-card)',
        color: 'var(--color-ink)',
        customClass: {
            popup: 'card',
            title: 'text-ink',
            htmlContainer: 'text-mute',
            actions: 'gap-2',
            confirmButton: confirmButtonClass,
            cancelButton: 'btn-soft',
        },
    });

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
    const [expanded, setExpanded] = useState(false);
    const [search, setSearch] = useState('');
    const optionsId = useId();
    const query = search.trim().toLowerCase();
    const filteredOptions = options.filter((option) => option.label.toLowerCase().includes(query));
    const selectedOptions = value.map((selected) => ({
        value: selected,
        label: options.find((option) => option.value === selected)?.label ?? selected,
    }));
    const closeOptions = () => {
        setExpanded(false);
        setSearch('');
    };
    const toggleOption = (selected: string) => {
        onChange(value.includes(selected) ? value.filter((item) => item !== selected) : [...value, selected]);
    };

    return (
        <div className="block text-sm">
            <span className="label">{label}</span>
            {selectedOptions.length > 0 && (
                <div className="mb-2 flex flex-wrap gap-1.5">
                    {selectedOptions.map((option) => (
                        <span key={option.value} className="chip inline-flex items-center gap-1 bg-pri-soft text-pri">
                            {option.label}
                            <button
                                type="button"
                                className="rounded-full px-1 font-bold hover:bg-pri/10"
                                aria-label={`Remove ${option.label} from ${label}`}
                                onClick={() => toggleOption(option.value)}
                            >
                                ×
                            </button>
                        </span>
                    ))}
                </div>
            )}
            <button
                type="button"
                className="field flex items-center justify-between gap-2 text-left"
                aria-expanded={expanded}
                aria-controls={optionsId}
                onClick={() => (expanded ? closeOptions() : setExpanded(true))}
            >
                <span>{expanded ? 'Hide options' : value.length ? 'Select more' : 'Select options'}</span>
                <span aria-hidden="true">{expanded ? '−' : '+'}</span>
            </button>
            {expanded && (
                <div id={optionsId} className="mt-2 rounded-xl border border-line bg-card p-2">
                    {options.length > 6 && (
                        <input
                            className="field"
                            type="search"
                            value={search}
                            aria-label={`Search ${label}`}
                            placeholder={`Search ${label.toLowerCase()}`}
                            onChange={(event) => setSearch(event.target.value)}
                        />
                    )}
                    <div className="mt-2 max-h-40 overflow-y-auto">
                        {filteredOptions.length > 0 ? (
                            filteredOptions.map((option) => (
                                <label
                                    key={option.value}
                                    className="flex items-center gap-2 rounded-lg px-2 py-1.5 hover:bg-pri-soft/50"
                                >
                                    <input
                                        type="checkbox"
                                        className="accent-pri"
                                        checked={value.includes(option.value)}
                                        onChange={() => toggleOption(option.value)}
                                    />
                                    <span className="min-w-0 break-words">{option.label}</span>
                                </label>
                            ))
                        ) : (
                            <p className="px-2 py-3 text-center text-xs text-mute">No matching options.</p>
                        )}
                    </div>
                    <div className="mt-2 flex items-center justify-between border-t border-line pt-2">
                        <span className="text-xs text-mute">{value.length} selected</span>
                        <div className="flex gap-2">
                            {value.length > 0 && (
                                <button
                                    type="button"
                                    className="text-xs text-mute hover:text-ink"
                                    onClick={() => onChange([])}
                                >
                                    Clear all
                                </button>
                            )}
                            <button type="button" className="text-xs font-medium text-pri" onClick={closeOptions}>
                                Done
                            </button>
                        </div>
                    </div>
                </div>
            )}
        </div>
    );
}

function CenteredDialog({
    title,
    subtitle,
    onClose,
    children,
}: {
    title: string;
    subtitle: string;
    onClose: () => void;
    children: ReactNode;
}) {
    const titleId = useId();

    return createPortal(
        <div
            className="fixed inset-0 z-[60] grid place-items-center bg-black/50 p-4"
            onMouseDown={(event) => {
                if (event.target === event.currentTarget) onClose();
            }}
        >
            <div
                className="card max-h-[90vh] w-full max-w-3xl overflow-y-auto p-5"
                role="dialog"
                aria-modal="true"
                aria-labelledby={titleId}
            >
                <div className="flex items-start justify-between gap-4">
                    <div>
                        <h2 id={titleId} className="text-lg font-semibold">
                            {title}
                        </h2>
                        <p className="mt-1 text-sm text-mute">{subtitle}</p>
                    </div>
                    <button type="button" className="btn-soft py-1.5" onClick={onClose}>
                        Close
                    </button>
                </div>
                {children}
            </div>
        </div>,
        document.body,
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
            className="mt-4 space-y-4"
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
                    onChange={(e) => form.setData('role_id', e.target.value)}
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

function RestoreStreak({ account, onDone }: { account: Account; onDone: () => void }) {
    const form = useForm({ current: Math.max(account.best_streak, 1) });

    return (
        <form
            className="mt-4 space-y-4"
            onSubmit={(event) => {
                event.preventDefault();
                form.post(`/admin/users/${account.id}/streak`, { preserveScroll: true, onSuccess: onDone });
            }}
        >
            <label className="block text-sm">
                <span className="label">Streak length in days</span>
                <input
                    className="field"
                    type="number"
                    min={1}
                    max={3650}
                    required
                    value={form.data.current}
                    onChange={(event) => form.setData('current', Number(event.target.value))}
                />
                {form.errors.current && <span className="mt-1 block text-bad">{form.errors.current}</span>}
            </label>
            <div className="flex justify-end gap-2">
                <button type="button" className="btn-soft" onClick={onDone}>
                    Cancel
                </button>
                <button className="btn-pri" disabled={form.processing}>
                    Restore streak
                </button>
            </div>
        </form>
    );
}

export default function Users({
    users,
    filters,
    per_page: perPage,
    login_as_full: loginAsFull,
    roles,
    levels,
    subjects,
    districts,
    can,
}: {
    users: Paginated<Account>;
    filters: Filters;
    /** The numbers of accounts a page can show, the usual one first. */
    per_page: number[];
    /** Whether logging in as someone lets the admin use everything, or only look. */
    login_as_full: boolean;
    roles: RoleOption[];
    levels: Level[];
    subjects: Subject[];
    districts: string[];
    can: Can;
}) {
    const page = usePage<SharedProps & { errors: Record<string, string> }>().props;
    const me = page.auth.user!;
    const refused = page.errors.blocked || page.errors.role_id || page.errors.two_factor_policy || page.errors.login_as;
    const [search, setSearch] = useState(filters.search ?? '');
    const [roleFor, setRoleFor] = useState<Account | null>(null);
    const [passwordFor, setPasswordFor] = useState<Account | null>(null);
    const [streakFor, setStreakFor] = useState<Account | null>(null);
    const [actionsFor, setActionsFor] = useState<ID | null>(null);
    const [actionAnchor, setActionAnchor] = useState<HTMLButtonElement | null>(null);
    const [actionPosition, setActionPosition] = useState({ top: 0, left: 0 });
    const actionMenuRef = useRef<HTMLDivElement>(null);
    const actionMenuId = useId();
    const dialogOpen = roleFor !== null || passwordFor !== null || streakFor !== null;
    const roleName = (id: ID) => roles.find((r) => r.id === id)?.name_en ?? 'Role';
    const canActOn = (u: Account) =>
        can.assign ||
        (u.id !== me.id && (can.password || can.block)) ||
        (can.streak && !!u.student) ||
        (can.activity && u.role === 'student') ||
        (can.super && u.role !== 'student');
    // The server refuses these too: another admin, a blocked account and your own.
    const canLogInAs = (u: Account) => can.super && u.id !== me.id && u.role !== 'admin' && !u.blocked_at;
    const closeActions = () => {
        setActionsFor(null);
        setActionAnchor(null);
    };
    useEffect(() => {
        if (actionsFor === null || !actionAnchor || !actionMenuRef.current) return;
        const anchor = actionAnchor.getBoundingClientRect();
        const menu = actionMenuRef.current.getBoundingClientRect();
        const left = Math.max(8, Math.min(anchor.right - menu.width, window.innerWidth - menu.width - 8));
        const top =
            anchor.bottom + menu.height + 8 <= window.innerHeight
                ? anchor.bottom + 4
                : Math.max(8, anchor.top - menu.height - 4);
        setActionPosition({ top, left });
    }, [actionsFor, actionAnchor]);
    useEffect(() => {
        if (actionsFor === null) return;
        const close = () => {
            setActionsFor(null);
            setActionAnchor(null);
        };
        const outside = (event: PointerEvent) => {
            if (!(event.target instanceof Node)) return;
            if (actionAnchor?.contains(event.target) || actionMenuRef.current?.contains(event.target)) return;
            close();
        };
        const onKeyDown = (event: KeyboardEvent) => {
            if (event.key === 'Escape') close();
        };
        document.addEventListener('pointerdown', outside);
        document.addEventListener('keydown', onKeyDown);
        window.addEventListener('scroll', close, true);
        window.addEventListener('resize', close);
        return () => {
            document.removeEventListener('pointerdown', outside);
            document.removeEventListener('keydown', onKeyDown);
            window.removeEventListener('scroll', close, true);
            window.removeEventListener('resize', close);
        };
    }, [actionsFor, actionAnchor]);
    useEffect(() => {
        if (!dialogOpen) return;
        const closeOnEscape = (event: KeyboardEvent) => {
            if (event.key === 'Escape') {
                setRoleFor(null);
                setPasswordFor(null);
                setStreakFor(null);
            }
        };
        document.addEventListener('keydown', closeOnEscape);
        return () => document.removeEventListener('keydown', closeOnEscape);
    }, [dialogOpen]);
    useEffect(() => {
        if (!roleFor) return;
        const closeOnEscape = (event: KeyboardEvent) => {
            if (event.key === 'Escape') setRoleFor(null);
        };
        document.addEventListener('keydown', closeOnEscape);
        return () => document.removeEventListener('keydown', closeOnEscape);
    }, [roleFor]);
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
                per_page: next.per_page === perPage[0] ? undefined : next.per_page,
            },
            { preserveState: true },
        );
    };
    const first = (users.current_page - 1) * filters.per_page + 1;
    const tracks = levels.flatMap((l) => (!filters.level || l.slug === filters.level ? (l.tracks ?? []) : []));

    return (
        <AdminLayout title="Users">
            <div className="flex flex-wrap items-center justify-between gap-3">
                <div>
                    <h1 className="text-2xl font-bold">Users · ব্যবহারকারী</h1>
                    <p className="mt-1 text-sm text-mute">
                        Students, teachers and staff in one list. Use each row's 3-dot Actions menu to manage roles,
                        access, passwords and two-factor settings. Staff 2FA controls are Superadmin-only and do not
                        apply to student accounts.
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
                    onChange={(e) => apply({ role_id: e.target.value })}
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
                            <th className="p-3">Actions</th>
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
                                            </li>
                                        ))}
                                    </ul>
                                </td>
                                <td className="p-3 text-xs text-mute">
                                    {u.student ? (
                                        <>
                                            <span className="block">
                                                {[u.student.level, u.student.track].filter(Boolean).join(' · ') || '–'}
                                            </span>
                                            <span className="block">
                                                🔥 {u.streak} days (best {u.best_streak}) · {u.xp} XP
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
                                    {canActOn(u) ? (
                                        <>
                                            <button
                                                type="button"
                                                className="btn-soft grid size-9 place-items-center p-0"
                                                aria-label={`Actions for ${u.name}`}
                                                aria-expanded={actionsFor === u.id}
                                                aria-controls={actionsFor === u.id ? actionMenuId : undefined}
                                                onClick={(e) => {
                                                    if (actionsFor === u.id) {
                                                        closeActions();
                                                        return;
                                                    }
                                                    const rect = e.currentTarget.getBoundingClientRect();
                                                    const width = 256;
                                                    setActionAnchor(e.currentTarget);
                                                    setActionPosition({
                                                        top: rect.bottom + 4,
                                                        left: Math.max(
                                                            8,
                                                            Math.min(rect.right - width, window.innerWidth - width - 8),
                                                        ),
                                                    });
                                                    setActionsFor(u.id);
                                                }}
                                            >
                                                <span aria-hidden="true" className="flex flex-col gap-0.5">
                                                    <span className="size-1 rounded-full bg-current" />
                                                    <span className="size-1 rounded-full bg-current" />
                                                    <span className="size-1 rounded-full bg-current" />
                                                </span>
                                            </button>
                                            {actionsFor === u.id &&
                                                createPortal(
                                                    <div
                                                        id={actionMenuId}
                                                        ref={actionMenuRef}
                                                        style={{
                                                            position: 'fixed',
                                                            top: actionPosition.top,
                                                            left: actionPosition.left,
                                                        }}
                                                        className="card z-50 max-h-[75vh] w-64 max-w-[calc(100vw-1rem)] space-y-3 overflow-y-auto p-3"
                                                    >
                                                        {canLogInAs(u) && (
                                                            <button
                                                                type="button"
                                                                className="block w-full border-b border-line pb-3 text-left text-sm font-semibold text-pri hover:underline"
                                                                onClick={async () => {
                                                                    closeActions();
                                                                    const result = await confirmAction(
                                                                        'Log in as this user?',
                                                                        `You will see the site as ${u.name} (${u.email ?? u.phone ?? 'no email or phone'}). ${loginAsFull ? 'You can use everything, and what you do counts as theirs: a test you take changes their XP, streak and results, and a post or chat message goes out in their name. Chats you open are marked as read.' : 'You can look but not change anything, and private chats are closed.'} Password and two-factor stay closed. Use "Return to my account" at the top to come back.`,
                                                                        'Log in',
                                                                        'btn-pri',
                                                                    );
                                                                    if (result.isConfirmed)
                                                                        router.post(`/admin/users/${u.id}/login`);
                                                                }}
                                                            >
                                                                Log in as this user
                                                            </button>
                                                        )}
                                                        {can.assign && (
                                                            <section className="space-y-2">
                                                                <p className="text-xs font-semibold uppercase tracking-wide text-mute">
                                                                    Roles
                                                                </p>
                                                                {(u.roles ?? []).map((h) => (
                                                                    <button
                                                                        key={h.id}
                                                                        type="button"
                                                                        className="block w-full text-left text-sm text-bad hover:underline"
                                                                        onClick={async () => {
                                                                            closeActions();
                                                                            const result = await confirmAction(
                                                                                'Remove this role?',
                                                                                `Take ${roleName(h.role_id)} away from ${u.name}?`,
                                                                                'Remove role',
                                                                            );
                                                                            if (result.isConfirmed) {
                                                                                router.delete(
                                                                                    `/admin/users/${u.id}/roles/${h.role_id}`,
                                                                                    { preserveScroll: true },
                                                                                );
                                                                            }
                                                                        }}
                                                                    >
                                                                        Remove {roleName(h.role_id)}
                                                                    </button>
                                                                ))}
                                                                <button
                                                                    type="button"
                                                                    className="text-sm text-pri hover:underline"
                                                                    onClick={() => {
                                                                        closeActions();
                                                                        setRoleFor(u);
                                                                    }}
                                                                >
                                                                    Give a role
                                                                </button>
                                                            </section>
                                                        )}
                                                        {can.activity && u.role === 'student' && (
                                                            <Link
                                                                href={`/admin/student-activity/${u.id}`}
                                                                className="block text-left text-sm text-pri hover:underline"
                                                            >
                                                                Activity and graphs
                                                            </Link>
                                                        )}
                                                        {can.streak && u.student && (
                                                            <button
                                                                type="button"
                                                                className="block text-left text-sm text-pri hover:underline"
                                                                onClick={() => {
                                                                    closeActions();
                                                                    setStreakFor(u);
                                                                }}
                                                            >
                                                                Restore streak
                                                            </button>
                                                        )}
                                                        {can.password && u.id !== me.id && (
                                                            <button
                                                                type="button"
                                                                className="block text-left text-sm"
                                                                onClick={() => {
                                                                    closeActions();
                                                                    setPasswordFor(u);
                                                                }}
                                                            >
                                                                Temporary password
                                                            </button>
                                                        )}
                                                        {can.block && u.id !== me.id && (
                                                            <button
                                                                type="button"
                                                                className="block text-left text-sm text-bad"
                                                                onClick={async () => {
                                                                    closeActions();
                                                                    const result = await confirmAction(
                                                                        u.blocked_at
                                                                            ? 'Unblock account?'
                                                                            : 'Block account?',
                                                                        u.blocked_at
                                                                            ? `Allow ${u.name} to sign in again?`
                                                                            : `Prevent ${u.name} from signing in?`,
                                                                        u.blocked_at
                                                                            ? 'Unblock account'
                                                                            : 'Block account',
                                                                        u.blocked_at ? 'btn-pri' : 'btn-bad',
                                                                    );
                                                                    if (!result.isConfirmed) return;
                                                                    if (u.blocked_at) {
                                                                        router.delete(`/admin/users/${u.id}/block`, {
                                                                            preserveScroll: true,
                                                                        });
                                                                    } else {
                                                                        router.post(
                                                                            `/admin/users/${u.id}/block`,
                                                                            {},
                                                                            { preserveScroll: true },
                                                                        );
                                                                    }
                                                                }}
                                                            >
                                                                {u.blocked_at ? 'Unblock account' : 'Block account'}
                                                            </button>
                                                        )}
                                                        {can.super && u.role !== 'student' && (
                                                            <section className="space-y-2 border-t border-line pt-3">
                                                                <label className="block text-sm">
                                                                    <span className="label">2FA policy</span>
                                                                    <select
                                                                        className="field"
                                                                        aria-label={`Two-factor policy for ${u.name}`}
                                                                        value={u.two_factor_policy}
                                                                        onChange={(e) => {
                                                                            closeActions();
                                                                            router.put(
                                                                                `/admin/users/${u.id}/two-factor`,
                                                                                { two_factor_policy: e.target.value },
                                                                                { preserveScroll: true },
                                                                            );
                                                                        }}
                                                                    >
                                                                        <option value="inherit">
                                                                            Use global default
                                                                        </option>
                                                                        <option value="required">Required</option>
                                                                        <option value="optional">Optional</option>
                                                                    </select>
                                                                </label>
                                                                {u.two_factor && u.id !== me.id && (
                                                                    <button
                                                                        type="button"
                                                                        className="block text-left text-sm text-bad"
                                                                        onClick={async () => {
                                                                            closeActions();
                                                                            const result = await confirmAction(
                                                                                'Reset two-factor authentication?',
                                                                                `${u.name} will need to set it up again if their policy requires it.`,
                                                                                'Reset 2FA',
                                                                            );
                                                                            if (result.isConfirmed) {
                                                                                router.put(
                                                                                    `/admin/users/${u.id}/two-factor`,
                                                                                    { reset_two_factor: true },
                                                                                    { preserveScroll: true },
                                                                                );
                                                                            }
                                                                        }}
                                                                    >
                                                                        Reset 2FA
                                                                    </button>
                                                                )}
                                                            </section>
                                                        )}
                                                        {can.super && u.role === 'student' && (
                                                            <p className="border-t border-line pt-3 text-xs text-mute">
                                                                Two-factor policy controls are for staff accounts.
                                                            </p>
                                                        )}
                                                        {!can.super && u.role !== 'student' && (
                                                            <p className="border-t border-line pt-3 text-xs text-mute">
                                                                Only Superadmins can change staff 2FA settings.
                                                            </p>
                                                        )}
                                                    </div>,
                                                    document.body,
                                                )}
                                        </>
                                    ) : (
                                        <span className="text-xs text-mute">
                                            {u.id === me.id ? 'This is you' : '–'}
                                        </span>
                                    )}
                                </td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>
            {/* The room below lets the page numbers scroll clear of the floating chat button. */}
            <div className="mt-4 mb-12 flex flex-wrap items-center justify-between gap-3 text-sm">
                <div className="flex flex-wrap items-center gap-3 text-mute">
                    <label className="flex items-center gap-2">
                        Per page
                        <select
                            className="field w-auto py-1.5"
                            value={filters.per_page}
                            onChange={(e) => apply({ per_page: Number(e.target.value) })}
                        >
                            {perPage.map((n) => (
                                <option key={n} value={n}>
                                    {n}
                                </option>
                            ))}
                        </select>
                    </label>
                    <span>
                        {users.data.length > 0
                            ? `Showing ${first} to ${first + users.data.length - 1} of ${users.total} accounts`
                            : 'No accounts found'}
                    </span>
                </div>
                <Pager page={users} className="" always />
            </div>
            {roleFor && (
                <CenteredDialog title="Give a role" subtitle={`For ${roleFor.name}`} onClose={() => setRoleFor(null)}>
                    <GiveRole
                        account={roleFor}
                        roles={roles}
                        levels={levels}
                        subjects={subjects}
                        districts={districts}
                        onDone={() => setRoleFor(null)}
                    />
                </CenteredDialog>
            )}
            {passwordFor && (
                <CenteredDialog
                    title="Temporary password"
                    subtitle={`For ${passwordFor.name}`}
                    onClose={() => setPasswordFor(null)}
                >
                    <Form
                        action={`/admin/users/${passwordFor.id}/password`}
                        method="post"
                        className="mt-4 space-y-4"
                        options={{ preserveScroll: true }}
                        onSuccess={() => setPasswordFor(null)}
                    >
                        {({ errors, processing }) => (
                            <>
                                <label className="block text-sm">
                                    <span className="label">Temporary password</span>
                                    <input
                                        name="password"
                                        type="password"
                                        autoComplete="new-password"
                                        minLength={10}
                                        required
                                        placeholder="At least 10 characters"
                                        className="field font-mono"
                                    />
                                </label>
                                {errors.password && <p className="text-sm text-bad">{errors.password}</p>}
                                <div className="flex justify-end gap-2">
                                    <button type="button" className="btn-soft" onClick={() => setPasswordFor(null)}>
                                        Cancel
                                    </button>
                                    <button className="btn-pri" disabled={processing}>
                                        Set password
                                    </button>
                                </div>
                            </>
                        )}
                    </Form>
                </CenteredDialog>
            )}
            {streakFor && (
                <CenteredDialog
                    title="Restore streak"
                    subtitle={`For ${streakFor.name}`}
                    onClose={() => setStreakFor(null)}
                >
                    <RestoreStreak account={streakFor} onDone={() => setStreakFor(null)} />
                </CenteredDialog>
            )}
        </AdminLayout>
    );
}
