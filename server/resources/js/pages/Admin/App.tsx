import { router, useForm } from '@inertiajs/react';
import { useState } from 'react';
import Pager from '@/components/Pager';
import AdminLayout from '@/layouts/AdminLayout';
import type { Paginated } from '@/types';

interface AppVersions {
    latest_version: number;
    latest_name: string;
    min_version: number;
    update_url: string;
}

interface ClientError {
    id: number;
    user_id: number | null;
    kind: 'js' | 'crash';
    message: string;
    stack: string | null;
    source: string | null;
    app_version: number;
    version_name: string | null;
    device: string | null;
    created_at: string;
}

export default function App({
    app,
    errors,
    version,
}: {
    app: AppVersions;
    errors: Paginated<ClientError>;
    version: number;
}) {
    const form = useForm<AppVersions>(app);
    const { data, setData } = form;
    const err = form.errors as Record<string, string>;
    const [open, setOpen] = useState<number | null>(null);

    return (
        <AdminLayout title="Android app">
            <h1 className="text-2xl font-bold">Android app · অ্যান্ড্রয়েড অ্যাপ</h1>
            <p className="mt-1 text-sm text-mute">
                Versions are the app’s version code (the number Google Play shows under “Version code”). Phones on an
                older version than the latest see “Update available”; below the minimum they must update before going
                on.
            </p>
            <form
                className="card mt-6 grid gap-4 p-5 text-sm sm:grid-cols-2"
                onSubmit={(e) => {
                    e.preventDefault();
                    form.put('/admin/app', { preserveScroll: true });
                }}
            >
                <label className="block">
                    <span className="font-medium">Latest version code</span>
                    <input
                        type="number"
                        min={0}
                        className="field mt-1"
                        value={data.latest_version}
                        onChange={(e) => setData('latest_version', Number(e.target.value))}
                    />
                </label>
                <label className="block">
                    <span className="font-medium">Latest version name</span>
                    <input
                        className="field mt-1"
                        placeholder="2.1"
                        value={data.latest_name}
                        onChange={(e) => setData('latest_name', e.target.value)}
                    />
                </label>
                <label className="block">
                    <span className="font-medium">Minimum version code (0 = none)</span>
                    <input
                        type="number"
                        min={0}
                        className="field mt-1"
                        value={data.min_version}
                        onChange={(e) => setData('min_version', Number(e.target.value))}
                    />
                    {err.min_version && <span className="text-bad">{err.min_version}</span>}
                </label>
                <label className="block">
                    <span className="font-medium">Update link</span>
                    <input
                        className="field mt-1"
                        value={data.update_url}
                        onChange={(e) => setData('update_url', e.target.value)}
                    />
                    {err.update_url && <span className="text-bad">{err.update_url}</span>}
                </label>
                <div className="sm:col-span-2">
                    <button className="btn-pri" disabled={form.processing || !form.isDirty}>
                        Save versions
                    </button>
                </div>
            </form>

            <div className="mt-8 flex flex-wrap items-end justify-between gap-3">
                <h2 className="text-lg font-semibold">Errors from phones · ফোনের ত্রুটি</h2>
                <label className="flex items-center gap-2 text-sm">
                    Version code
                    <input
                        type="number"
                        className="field w-28"
                        defaultValue={version || ''}
                        onKeyDown={(e) => {
                            if (e.key === 'Enter')
                                router.get('/admin/app', {
                                    version: (e.target as HTMLInputElement).value || undefined,
                                });
                        }}
                    />
                </label>
            </div>
            <p className="text-xs text-mute">Kept for 30 days. {errors.total} in total.</p>
            <ul className="card mt-3 divide-y divide-line text-sm">
                {errors.data.map((e) => (
                    <li key={e.id} className="p-3">
                        <button
                            className="flex w-full items-start gap-3 text-left"
                            onClick={() => setOpen(open === e.id ? null : e.id)}
                        >
                            <span
                                className={`shrink-0 rounded-full px-2 py-0.5 text-xs ${e.kind === 'crash' ? 'bg-bad text-white' : 'bg-warn-soft text-warn'}`}
                            >
                                {e.kind === 'crash' ? 'Crash' : 'JS'}
                            </span>
                            <span className="min-w-0 flex-1">
                                <span className="block truncate font-medium">{e.message}</span>
                                <span className="text-xs text-mute">
                                    v{e.version_name ?? '?'} ({e.app_version}) · {e.device ?? 'unknown phone'} ·{' '}
                                    {new Date(e.created_at).toLocaleString('en-GB')}
                                    {e.user_id ? ` · user #${e.user_id}` : ''}
                                </span>
                            </span>
                        </button>
                        {open === e.id && (
                            <pre className="mt-2 overflow-x-auto rounded-lg bg-line p-3 text-xs whitespace-pre-wrap">
                                {[e.source, e.stack].filter(Boolean).join('\n\n') || 'No stack trace.'}
                            </pre>
                        )}
                    </li>
                ))}
                {errors.data.length === 0 && <li className="p-6 text-center text-mute">No errors reported. 🎉</li>}
            </ul>
            <Pager page={errors} />
        </AdminLayout>
    );
}
