import { router, useForm } from '@inertiajs/react';
import { useState } from 'react';
import Pager from '@/components/Pager';
import AdminLayout from '@/layouts/AdminLayout';
import type { Level, Notice, Paginated } from '@/types';

interface Fields {
    title: string;
    body: string;
    link: string;
    level: string;
    pinned: boolean;
    publish: boolean;
}

const blank: Fields = { title: '', body: '', link: '', level: '', pinned: false, publish: true };

export default function Notices({ notices, levels }: { notices: Paginated<Notice>; levels: Level[] }) {
    const [editing, setEditing] = useState<Notice | null>(null);
    const levelName = (slug: string | null) => levels.find((l) => l.slug === slug)?.name_en ?? 'Everyone';

    return (
        <AdminLayout title="Notices">
            <h1 className="text-2xl font-bold">Notices</h1>
            <p className="mt-1 text-sm text-mute">
                Announcements on the students' notice board and in the app. Published exams and results post one
                automatically.
            </p>

            <div className="mt-4 grid gap-6 xl:grid-cols-[400px_minmax(0,1fr)]">
                <NoticeForm
                    key={editing?.id ?? 'new'}
                    notice={editing}
                    levels={levels}
                    onDone={() => setEditing(null)}
                />

                <div>
                    <ul className="space-y-3">
                        {notices.data.length === 0 && <li className="card p-5 text-sm text-mute">No notices yet.</li>}
                        {notices.data.map((n) => (
                            <li key={n.id} className="card p-4">
                                <div className="flex flex-wrap items-center gap-2 text-xs text-mute">
                                    <span
                                        className={`chip ${n.published_at ? 'bg-ok-soft text-ok' : 'bg-line text-mute'}`}
                                    >
                                        {n.published_at ? 'Published' : 'Draft'}
                                    </span>
                                    {n.pinned && <span className="chip bg-pri-soft text-pri">Pinned</span>}
                                    <span>{levelName(n.level)}</span>
                                    <span>· {new Date(n.published_at ?? n.created_at).toLocaleString('en-GB')}</span>
                                </div>
                                <h2 className="mt-2 font-semibold">{n.title}</h2>
                                <p className="mt-1 line-clamp-3 whitespace-pre-line text-sm">{n.body}</p>
                                {n.link && <p className="mt-1 truncate text-xs text-pri">{n.link}</p>}
                                <div className="mt-3 flex gap-2">
                                    <button className="btn-soft py-1.5" onClick={() => setEditing(n)}>
                                        Edit
                                    </button>
                                    <button
                                        className="btn-soft py-1.5 text-bad"
                                        onClick={() => {
                                            if (window.confirm(`Delete “${n.title}”?`))
                                                router.delete(`/admin/notices/${n.id}`, { preserveScroll: true });
                                        }}
                                    >
                                        Delete
                                    </button>
                                </div>
                            </li>
                        ))}
                    </ul>
                    <Pager page={notices} />
                </div>
            </div>
        </AdminLayout>
    );
}

function NoticeForm({ notice, levels, onDone }: { notice: Notice | null; levels: Level[]; onDone: () => void }) {
    const form = useForm<Fields>(
        notice
            ? {
                  title: notice.title,
                  body: notice.body,
                  link: notice.link ?? '',
                  level: notice.level ?? '',
                  pinned: notice.pinned,
                  publish: !!notice.published_at,
              }
            : blank,
    );
    const { data, setData, errors, processing } = form;

    return (
        <form
            className="card h-fit space-y-3 p-4 xl:sticky xl:top-6"
            onSubmit={(e) => {
                e.preventDefault();
                const options = {
                    preserveScroll: true,
                    onSuccess: () => {
                        form.reset();
                        onDone();
                    },
                };
                if (notice) form.put(`/admin/notices/${notice.id}`, options);
                else form.post('/admin/notices', options);
            }}
        >
            <h2 className="font-semibold">{notice ? 'Edit notice' : 'New notice'}</h2>
            <div>
                <label className="label" htmlFor="notice-title">
                    Title
                </label>
                <input
                    id="notice-title"
                    className="field"
                    value={data.title}
                    onChange={(e) => setData('title', e.target.value)}
                />
                {errors.title && <p className="mt-1 text-sm text-bad">{errors.title}</p>}
            </div>
            <div>
                <label className="label" htmlFor="notice-body">
                    Message
                </label>
                <textarea
                    id="notice-body"
                    rows={5}
                    className="field"
                    value={data.body}
                    onChange={(e) => setData('body', e.target.value)}
                />
                {errors.body && <p className="mt-1 text-sm text-bad">{errors.body}</p>}
            </div>
            <div>
                <label className="label" htmlFor="notice-link">
                    Link (optional)
                </label>
                <input
                    id="notice-link"
                    className="field"
                    placeholder="/exams or https://…"
                    value={data.link}
                    onChange={(e) => setData('link', e.target.value)}
                />
                {errors.link && <p className="mt-1 text-sm text-bad">{errors.link}</p>}
            </div>
            <div>
                <label className="label" htmlFor="notice-level">
                    Who sees it
                </label>
                <select
                    id="notice-level"
                    className="field"
                    value={data.level}
                    onChange={(e) => setData('level', e.target.value)}
                >
                    <option value="">Every student</option>
                    {levels.map((l) => (
                        <option key={l.id} value={l.slug}>
                            {l.name_en} only
                        </option>
                    ))}
                </select>
                {errors.level && <p className="mt-1 text-sm text-bad">{errors.level}</p>}
            </div>
            <label className="flex items-center gap-2 text-sm">
                <input type="checkbox" checked={data.pinned} onChange={(e) => setData('pinned', e.target.checked)} />
                Pin to the top
            </label>
            <label className="flex items-center gap-2 text-sm">
                <input type="checkbox" checked={data.publish} onChange={(e) => setData('publish', e.target.checked)} />
                Publish now
            </label>
            <div className="flex gap-2">
                <button className="btn-pri flex-1" disabled={processing}>
                    {notice ? 'Save' : data.publish ? 'Publish notice' : 'Save draft'}
                </button>
                {notice && (
                    <button type="button" className="btn-soft" onClick={onDone}>
                        Cancel
                    </button>
                )}
            </div>
        </form>
    );
}
