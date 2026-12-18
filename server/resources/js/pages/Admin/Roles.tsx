import { router, useForm } from '@inertiajs/react';
import { useState } from 'react';
import AdminLayout from '@/layouts/AdminLayout';
import type { PermissionGroup, PermissionInfo } from '@/types';

interface RoleRow {
    id: number;
    slug: string;
    name_en: string;
    name_bn: string;
    is_system: boolean;
    keys: string[];
    users: number;
}

type RoleForm = { name_en: string; name_bn: string; permissions: string[] };

/** Tick boxes for every permission, grouped by area, with the Bangla label under the English one. */
function PermissionBoxes({
    groups,
    permissions,
    value,
    onChange,
    disabled,
}: {
    groups: PermissionGroup[];
    permissions: PermissionInfo[];
    value: string[];
    onChange: (keys: string[]) => void;
    disabled: boolean;
}) {
    const toggle = (key: string) => onChange(value.includes(key) ? value.filter((k) => k !== key) : [...value, key]);

    return (
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
            {groups.map((g) => (
                <fieldset key={g.key} className="space-y-1.5">
                    <legend className="text-sm font-semibold">
                        {g.en} <span className="font-normal text-mute">· {g.bn}</span>
                    </legend>
                    {permissions
                        .filter((p) => p.group === g.key)
                        .map((p) => (
                            <label key={p.key} className="flex items-start gap-2 text-sm">
                                <input
                                    type="checkbox"
                                    className="mt-1"
                                    checked={value.includes(p.key)}
                                    disabled={disabled}
                                    onChange={() => toggle(p.key)}
                                />
                                <span>
                                    <span className="block">{p.en}</span>
                                    <span className="block text-xs text-mute">
                                        {p.bn} · <code>{p.key}</code>
                                    </span>
                                </span>
                            </label>
                        ))}
                </fieldset>
            ))}
        </div>
    );
}

function RoleEditor({
    role,
    groups,
    permissions,
    canEdit,
    onDone,
}: {
    role: RoleRow | null;
    groups: PermissionGroup[];
    permissions: PermissionInfo[];
    canEdit: boolean;
    onDone: () => void;
}) {
    const form = useForm<RoleForm>({
        name_en: role?.name_en ?? '',
        name_bn: role?.name_bn ?? '',
        permissions: role?.keys ?? ['dashboard.view'],
    });
    const isSuper = role?.slug === 'super_admin';
    const submit = (e: React.FormEvent) => {
        e.preventDefault();
        const options = { preserveScroll: true, onSuccess: onDone };
        if (role) form.put(`/admin/roles/${role.id}`, options);
        else form.post('/admin/roles', options);
    };

    return (
        <form onSubmit={submit} className="space-y-4 border-t border-line p-4">
            <div className="grid gap-3 sm:grid-cols-2">
                <div>
                    <label className="label" htmlFor={`en-${role?.id ?? 'new'}`}>
                        Name in English
                    </label>
                    <input
                        id={`en-${role?.id ?? 'new'}`}
                        className="field"
                        value={form.data.name_en}
                        disabled={!canEdit}
                        onChange={(e) => form.setData('name_en', e.target.value)}
                    />
                    {form.errors.name_en && <p className="mt-1 text-sm text-bad">{form.errors.name_en}</p>}
                </div>
                <div>
                    <label className="label" htmlFor={`bn-${role?.id ?? 'new'}`}>
                        নাম (বাংলা)
                    </label>
                    <input
                        id={`bn-${role?.id ?? 'new'}`}
                        className="field"
                        value={form.data.name_bn}
                        disabled={!canEdit}
                        onChange={(e) => form.setData('name_bn', e.target.value)}
                    />
                    {form.errors.name_bn && <p className="mt-1 text-sm text-bad">{form.errors.name_bn}</p>}
                </div>
            </div>
            {isSuper && <p className="text-sm text-mute">Super admin always holds every permission.</p>}
            <PermissionBoxes
                groups={groups}
                permissions={permissions}
                value={form.data.permissions}
                onChange={(keys) => form.setData('permissions', keys)}
                disabled={!canEdit || isSuper}
            />
            {form.errors.permissions && <p className="text-sm text-bad">{form.errors.permissions}</p>}
            {canEdit && (
                <div className="flex flex-wrap gap-2">
                    <button className="btn-pri" disabled={form.processing}>
                        {role ? 'Save role' : 'Create role'}
                    </button>
                    {role && !role.is_system && (
                        <button
                            type="button"
                            className="btn-soft text-bad"
                            onClick={() => {
                                if (
                                    window.confirm(
                                        `Delete ${role.name_en}? ${role.users} account(s) will lose what it gives them.`,
                                    )
                                )
                                    router.delete(`/admin/roles/${role.id}`);
                            }}
                        >
                            Delete role
                        </button>
                    )}
                </div>
            )}
        </form>
    );
}

export default function Roles({
    roles,
    permissions,
    groups,
    canEdit,
}: {
    roles: RoleRow[];
    permissions: PermissionInfo[];
    groups: PermissionGroup[];
    canEdit: boolean;
}) {
    const [open, setOpen] = useState<number | 'new' | null>(null);

    return (
        <AdminLayout title="Roles">
            <div className="flex flex-wrap items-center justify-between gap-3">
                <div>
                    <h1 className="text-2xl font-bold">Roles · রোল</h1>
                    <p className="mt-1 text-sm text-mute">
                        A role is a set of permissions. Give roles to people on the Users page, limited to some levels,
                        groups, subjects, districts or schools if you like.
                    </p>
                </div>
                {canEdit && (
                    <button className="btn-pri" onClick={() => setOpen(open === 'new' ? null : 'new')}>
                        {open === 'new' ? 'Close' : 'New role'}
                    </button>
                )}
            </div>
            {!canEdit && (
                <p className="card mt-4 p-3 text-sm text-warn">Only a Super admin can change roles. You can look.</p>
            )}

            {open === 'new' && (
                <div className="card mt-4">
                    <RoleEditor
                        role={null}
                        groups={groups}
                        permissions={permissions}
                        canEdit={canEdit}
                        onDone={() => setOpen(null)}
                    />
                </div>
            )}

            <div className="mt-4 space-y-3">
                {roles.map((r) => (
                    <div key={r.id} className="card">
                        <button
                            className="flex w-full flex-wrap items-center justify-between gap-2 p-4 text-left"
                            onClick={() => setOpen(open === r.id ? null : r.id)}
                            aria-expanded={open === r.id}
                        >
                            <span>
                                <span className="block font-semibold">
                                    {r.name_en} <span className="font-normal text-mute">· {r.name_bn}</span>
                                </span>
                                <span className="block text-xs text-mute">
                                    {r.is_system ? 'Built in' : 'Custom'} · {r.keys.length} permission
                                    {r.keys.length === 1 ? '' : 's'} · {r.users} account{r.users === 1 ? '' : 's'}
                                </span>
                            </span>
                            <span className="text-sm text-pri">
                                {open === r.id ? 'Close' : canEdit ? 'Edit' : 'View'}
                            </span>
                        </button>
                        {open === r.id && (
                            <RoleEditor
                                role={r}
                                groups={groups}
                                permissions={permissions}
                                canEdit={canEdit}
                                onDone={() => setOpen(null)}
                            />
                        )}
                    </div>
                ))}
            </div>
        </AdminLayout>
    );
}
