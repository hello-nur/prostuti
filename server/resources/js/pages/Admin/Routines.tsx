import { router, useForm } from '@inertiajs/react';
import { usePages } from '@/components/Pager';
import { useState } from 'react';
import AdminLayout from '@/layouts/AdminLayout';
import type { Track } from '@/types';

interface Paper {
    id: number;
    track_id: number;
    paper_name_en: string;
    paper_name_bn: string;
    starts_at: string;
    link: string | null;
    source_name: string | null;
    source_link: string | null;
    track?: Track;
}

// localInput turns a time into the datetime-local value in Bangladesh time.
function localInput(iso: string): string {
    return new Date(Date.parse(iso) + 6 * 3600_000).toISOString().slice(0, 16);
}

function bdTime(iso: string): string {
    return new Date(iso).toLocaleString('en-GB', {
        timeZone: 'Asia/Dhaka',
        weekday: 'short',
        day: 'numeric',
        month: 'short',
        year: 'numeric',
        hour: 'numeric',
        minute: '2-digit',
    });
}

export default function Routines({ routines, tracks, now }: { routines: Paper[]; tracks: Track[]; now: string }) {
    const [editing, setEditing] = useState<number | null>(null);
    const [trackFilter, setTrackFilter] = useState<number>(0);
    const matching = routines.filter((p) => !trackFilter || p.track_id === trackFilter);
    const { shown, pager } = usePages(matching, 25, String(trackFilter));

    return (
        <AdminLayout title="Exam routines">
            <h1 className="text-2xl font-bold">Exam routines · পরীক্ষার রুটিন</h1>
            <p className="mt-1 text-sm text-mute">
                Each group’s papers. Students see a countdown to the next one on their home page and in the app. Times
                are Bangladesh time; past papers are hidden from students.
            </p>

            <PaperForm tracks={tracks} />

            <div className="mt-6 flex items-center gap-2 text-sm">
                <label htmlFor="filter" className="text-mute">
                    Group
                </label>
                <select
                    id="filter"
                    className="field w-auto"
                    value={trackFilter}
                    onChange={(e) => setTrackFilter(Number(e.target.value))}
                >
                    <option value={0}>All groups</option>
                    {tracks.map((t) => (
                        <option key={t.id} value={t.id}>
                            {t.name_en}
                        </option>
                    ))}
                </select>
            </div>
            <ul className="card mt-3 divide-y divide-line text-sm">
                {shown.map((p) => (
                    <li key={p.id} className="p-3">
                        <div className="flex flex-wrap items-center gap-3">
                            <span
                                className={`min-w-0 flex-1 ${Date.parse(p.starts_at) < Date.parse(now) ? 'text-mute' : ''}`}
                            >
                                <b>{p.paper_name_en}</b> · {p.paper_name_bn}
                                <span className="block text-xs text-mute">
                                    {p.track?.name_en} · {bdTime(p.starts_at)}
                                    {p.source_name && ` · from ${p.source_name}`}
                                </span>
                            </span>
                            <button
                                className="btn-soft px-3 py-1.5"
                                onClick={() => setEditing(editing === p.id ? null : p.id)}
                            >
                                Edit
                            </button>
                            <button
                                className="btn-soft px-3 py-1.5 text-bad"
                                onClick={() =>
                                    confirm(`Remove ${p.paper_name_en}?`) &&
                                    router.delete(`/admin/routines/${p.id}`, {
                                        preserveScroll: true,
                                    })
                                }
                            >
                                Remove
                            </button>
                        </div>
                        {editing === p.id && <PaperForm tracks={tracks} paper={p} onDone={() => setEditing(null)} />}
                    </li>
                ))}
                {shown.length === 0 && <li className="p-6 text-center text-mute">No papers yet.</li>}
            </ul>
            {pager}
        </AdminLayout>
    );
}

function PaperForm({ tracks, paper, onDone }: { tracks: Track[]; paper?: Paper; onDone?: () => void }) {
    const form = useForm({
        track_id: paper?.track_id ?? tracks[0]?.id ?? 0,
        paper_name_en: paper?.paper_name_en ?? '',
        paper_name_bn: paper?.paper_name_bn ?? '',
        starts_at: paper ? localInput(paper.starts_at) : '',
        link: paper?.link ?? '',
        source_name: paper?.source_name ?? '',
        source_link: paper?.source_link ?? '',
    });

    return (
        <form
            className={`${paper ? 'mt-3' : 'card mt-6 p-4'} grid gap-3 text-sm sm:grid-cols-2`}
            onSubmit={(e) => {
                e.preventDefault();
                const opts = {
                    preserveScroll: true,
                    onSuccess: () => (paper ? onDone?.() : form.reset()),
                };
                if (paper) form.put(`/admin/routines/${paper.id}`, opts);
                else form.post('/admin/routines', opts);
            }}
        >
            <label className="block">
                <span className="font-medium">Group</span>
                <select
                    className="field mt-1"
                    value={form.data.track_id}
                    onChange={(e) => form.setData('track_id', Number(e.target.value))}
                >
                    {tracks.map((t) => (
                        <option key={t.id} value={t.id}>
                            {t.name_en}
                        </option>
                    ))}
                </select>
            </label>
            <label className="block">
                <span className="font-medium">Starts (Bangladesh time)</span>
                <input
                    type="datetime-local"
                    className="field mt-1"
                    value={form.data.starts_at}
                    onChange={(e) => form.setData('starts_at', e.target.value)}
                />
            </label>
            <label className="block">
                <span className="font-medium">Paper (English)</span>
                <input
                    className="field mt-1"
                    placeholder="Bangla 1st paper"
                    value={form.data.paper_name_en}
                    onChange={(e) => form.setData('paper_name_en', e.target.value)}
                />
            </label>
            <label className="block">
                <span className="font-medium">Paper (Bangla)</span>
                <input
                    className="field mt-1"
                    placeholder="বাংলা ১ম পত্র"
                    value={form.data.paper_name_bn}
                    onChange={(e) => form.setData('paper_name_bn', e.target.value)}
                />
            </label>
            <label className="block sm:col-span-2">
                <span className="font-medium">Link to the official routine (optional)</span>
                <input
                    className="field mt-1"
                    placeholder="https://"
                    value={form.data.link}
                    onChange={(e) => form.setData('link', e.target.value)}
                />
            </label>
            <label className="block">
                <span className="font-medium">Where the date came from (students see this)</span>
                <input
                    className="field mt-1"
                    placeholder="Dhaka Board notice, 24 August 2026"
                    value={form.data.source_name}
                    onChange={(e) => form.setData('source_name', e.target.value)}
                />
            </label>
            <label className="block">
                <span className="font-medium">Link to that page (optional)</span>
                <input
                    className="field mt-1"
                    placeholder="https://"
                    value={form.data.source_link}
                    onChange={(e) => form.setData('source_link', e.target.value)}
                />
            </label>
            {Object.values(form.errors).length > 0 && (
                <ul className="text-bad sm:col-span-2">
                    {Object.entries(form.errors).map(([k, v]) => (
                        <li key={k}>{v}</li>
                    ))}
                </ul>
            )}
            <div className="sm:col-span-2">
                <button className="btn-pri" disabled={form.processing}>
                    {paper ? 'Save paper' : 'Add paper'}
                </button>
            </div>
        </form>
    );
}
