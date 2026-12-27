import { router } from '@inertiajs/react';
import { useState } from 'react';
import { dateText } from '@/components/format';
import Pager from '@/components/Pager';
import AdminLayout from '@/layouts/AdminLayout';
import type { Paginated } from '@/types';

interface Log {
    id: ID;
    action: string;
    subject_type: string | null;
    /** The record's own number, which never opens a page. */
    subject_id: number | null;
    /** Where the record is edited, for a question. */
    url?: string;
    changes: Record<string, unknown> | null;
    ip: string | null;
    created_at: string;
    user?: { id: ID; name: string } | null;
}

const areas = ['', 'question', 'questions', 'syllabus', 'user', 'settings', 'report', 'two_factor', 'ai'];

export default function Audit({
    logs,
    filters,
}: {
    logs: Paginated<Log>;
    filters: { action: string; user_id: ID };
}) {
    const [open, setOpen] = useState<ID | null>(null);
    const filter = (action: string) =>
        router.get(
            '/admin/audit',
            { ...(action && { action }), ...(filters.user_id && { user_id: filters.user_id }) },
            {
                preserveState: true,
                replace: true,
            },
        );

    return (
        <AdminLayout title="Who changed what">
            <div className="flex flex-wrap items-end justify-between gap-3">
                <div>
                    <h1 className="text-2xl font-bold">Who changed what · কে কী বদলেছে</h1>
                    <p className="mt-1 text-sm text-mute">
                        Every change staff made in the admin panel. {logs.total} entries.
                    </p>
                </div>
                <label className="text-sm">
                    <span className="label">Area</span>
                    <select className="field" value={filters.action} onChange={(e) => filter(e.target.value)}>
                        {areas.map((a) => (
                            <option key={a} value={a}>
                                {a ? a.replace('_', ' ') : 'Everything'}
                            </option>
                        ))}
                    </select>
                </label>
            </div>
            {filters.user_id && (
                <button className="mt-3 text-sm text-pri hover:underline" onClick={() => router.get('/admin/audit')}>
                    Showing one person · show everyone
                </button>
            )}

            <ul className="card mt-4 divide-y divide-line">
                {logs.data.map((l) => (
                    <li key={l.id} className="p-3 text-sm">
                        <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
                            <span className="font-mono text-xs">{l.action}</span>
                            {l.subject_type && l.subject_id ? (
                                <span className="text-mute">
                                    {l.url ? (
                                        <a
                                            href={l.url}
                                            className="text-pri hover:underline"
                                        >
                                            {l.subject_type} #{l.subject_id}
                                        </a>
                                    ) : (
                                        `${l.subject_type} #${l.subject_id}`
                                    )}
                                </span>
                            ) : null}
                            <span className="ml-auto text-xs text-mute">
                                {l.user ? (
                                    <button
                                        className="hover:text-ink hover:underline"
                                        onClick={() => router.get('/admin/audit', { user_id: l.user!.id })}
                                    >
                                        {l.user.name}
                                    </button>
                                ) : (
                                    'System'
                                )}{' '}
                                · {dateText(l.created_at)} {l.ip && `· ${l.ip}`}
                            </span>
                        </div>
                        {l.changes && (
                            <button
                                className="mt-1 text-xs text-pri hover:underline"
                                onClick={() => setOpen(open === l.id ? null : l.id)}
                            >
                                {open === l.id ? 'Hide details' : 'Details'}
                            </button>
                        )}
                        {open === l.id && l.changes && (
                            <pre className="mt-2 overflow-x-auto rounded-lg bg-bg p-3 text-xs">
                                {JSON.stringify(l.changes, null, 2)}
                            </pre>
                        )}
                    </li>
                ))}
                {logs.data.length === 0 && <li className="p-6 text-center text-mute">Nothing recorded yet.</li>}
            </ul>
            <Pager page={logs} />
        </AdminLayout>
    );
}
