import { router, useForm } from '@inertiajs/react';
import { useState } from 'react';
import AdminLayout from '@/layouts/AdminLayout';
import type { Level } from '@/types';

interface Circular {
    id: number;
    kind: 'admission' | 'job';
    title_en: string;
    title_bn: string;
    organisation: string;
    slug: string;
    details: string | null;
    apply_from: string | null;
    deadline: string;
    link: string;
    tracks: string[];
    published: boolean;
}

// localInput turns a time into the datetime-local value in Bangladesh time.
function localInput(iso: string): string {
    return new Date(Date.parse(iso) + 6 * 3600_000).toISOString().slice(0, 16);
}

function bdTime(iso: string): string {
    return new Date(iso).toLocaleString('en-GB', {
        timeZone: 'Asia/Dhaka',
        day: 'numeric',
        month: 'short',
        year: 'numeric',
        hour: 'numeric',
        minute: '2-digit',
    });
}

export default function Circulars({ circulars, levels, now }: { circulars: Circular[]; levels: Level[]; now: string }) {
    const [editing, setEditing] = useState<number | null>(null);
    const names = new Map(levels.flatMap((l) => (l.tracks ?? []).map((t) => [t.slug, `${l.name_en} · ${t.name_en}`])));

    return (
        <AdminLayout title="Circulars">
            <h1 className="text-2xl font-bold">Circulars · ভর্তি ও চাকরির বিজ্ঞপ্তি</h1>
            <p className="mt-1 text-sm text-mute">
                Admission and job circulars. Students of the chosen groups see them in the app and on the website, and
                get one reminder before the deadline (set the number of days under Notifications). Each published
                circular also gets a public page at /circulars.
            </p>

            <CircularForm levels={levels} />

            <ul className="card mt-6 divide-y divide-line text-sm">
                {circulars.map((c) => {
                    const closed = Date.parse(c.deadline) < Date.parse(now);
                    return (
                        <li key={c.id} className="p-3">
                            <div className="flex flex-wrap items-center gap-3">
                                <span className={`min-w-0 flex-1 ${closed ? 'text-mute' : ''}`}>
                                    <b>{c.title_en}</b> · {c.title_bn}
                                    <span className="block text-xs text-mute">
                                        {c.kind === 'job' ? 'Job' : 'Admission'} · {c.organisation} · closes{' '}
                                        {bdTime(c.deadline)}
                                        {closed && ' (closed)'}
                                        {!c.published && ' · hidden'} ·{' '}
                                        {c.tracks.length
                                            ? c.tracks.map((s) => names.get(s) ?? s).join(', ')
                                            : 'All groups'}
                                    </span>
                                </span>
                                {c.published && (
                                    <a
                                        href={`/circulars/${c.id}-${c.slug}`}
                                        target="_blank"
                                        rel="noreferrer"
                                        className="text-pri"
                                    >
                                        Open ↗
                                    </a>
                                )}
                                <button
                                    className="btn-soft px-3 py-1.5"
                                    onClick={() => setEditing(editing === c.id ? null : c.id)}
                                >
                                    Edit
                                </button>
                                <button
                                    className="btn-soft px-3 py-1.5 text-bad"
                                    onClick={() =>
                                        confirm(`Remove ${c.title_en}?`) &&
                                        router.delete(`/admin/circulars/${c.id}`, { preserveScroll: true })
                                    }
                                >
                                    Remove
                                </button>
                            </div>
                            {editing === c.id && (
                                <CircularForm levels={levels} circular={c} onDone={() => setEditing(null)} />
                            )}
                        </li>
                    );
                })}
                {circulars.length === 0 && <li className="p-6 text-center text-mute">No circulars yet.</li>}
            </ul>
        </AdminLayout>
    );
}

function CircularForm({ levels, circular, onDone }: { levels: Level[]; circular?: Circular; onDone?: () => void }) {
    const form = useForm({
        kind: circular?.kind ?? 'admission',
        title_en: circular?.title_en ?? '',
        title_bn: circular?.title_bn ?? '',
        organisation: circular?.organisation ?? '',
        details: circular?.details ?? '',
        apply_from: circular?.apply_from?.slice(0, 10) ?? '',
        deadline: circular ? localInput(circular.deadline) : '',
        link: circular?.link ?? '',
        tracks: circular?.tracks ?? ([] as string[]),
        published: circular?.published ?? true,
    });
    const err = form.errors as Record<string, string | undefined>;
    const text = (key: 'title_en' | 'title_bn' | 'organisation' | 'link', label: string, placeholder: string) => (
        <label className="block">
            <span className="font-medium">{label}</span>
            <input
                className="field mt-1"
                placeholder={placeholder}
                value={form.data[key]}
                onChange={(e) => form.setData(key, e.target.value)}
            />
            {err[key] && <span className="text-bad">{err[key]}</span>}
        </label>
    );

    return (
        <form
            className={`${circular ? 'mt-3' : 'card mt-6 p-4'} grid gap-3 text-sm sm:grid-cols-2`}
            onSubmit={(e) => {
                e.preventDefault();
                const opts = { preserveScroll: true, onSuccess: () => (circular ? onDone?.() : form.reset()) };
                if (circular) form.put(`/admin/circulars/${circular.id}`, opts);
                else form.post('/admin/circulars', opts);
            }}
        >
            <label className="block">
                <span className="font-medium">Kind · ধরন</span>
                <select
                    className="field mt-1"
                    value={form.data.kind}
                    onChange={(e) => form.setData('kind', e.target.value as Circular['kind'])}
                >
                    <option value="admission">Admission · ভর্তি</option>
                    <option value="job">Job · চাকরি</option>
                </select>
            </label>
            {text('organisation', 'Organisation · প্রতিষ্ঠান', 'University of Dhaka')}
            {text('title_en', 'Title (English)', 'DU admission 2026–27, Ka unit')}
            {text('title_bn', 'Title (Bangla)', 'ঢাবি ভর্তি ২০২৬–২৭, ক ইউনিট')}
            <label className="block">
                <span className="font-medium">Applications open · আবেদন শুরু</span>
                <input
                    type="date"
                    className="field mt-1"
                    value={form.data.apply_from}
                    onChange={(e) => form.setData('apply_from', e.target.value)}
                />
                {err.apply_from && <span className="text-bad">{err.apply_from}</span>}
            </label>
            <label className="block">
                <span className="font-medium">Deadline (Bangladesh time) · শেষ সময়</span>
                <input
                    type="datetime-local"
                    className="field mt-1"
                    value={form.data.deadline}
                    onChange={(e) => form.setData('deadline', e.target.value)}
                />
                {err.deadline && <span className="text-bad">{err.deadline}</span>}
            </label>
            {text('link', 'Official link', 'https://')}
            <label className="block">
                <span className="font-medium">For groups · কোন বিভাগের জন্য</span>
                <select
                    multiple
                    className="field mt-1 h-28"
                    value={form.data.tracks}
                    onChange={(e) =>
                        form.setData(
                            'tracks',
                            Array.from(e.target.selectedOptions, (o) => o.value),
                        )
                    }
                >
                    {levels.flatMap((l) =>
                        (l.tracks ?? []).map((t) => (
                            <option key={t.slug} value={t.slug}>
                                {l.name_en} · {t.name_en}
                            </option>
                        )),
                    )}
                </select>
                <span className="text-xs text-mute">None chosen: every student.</span>
                {err.tracks && <span className="block text-bad">{err.tracks}</span>}
            </label>
            <label className="block sm:col-span-2">
                <span className="font-medium">Details · বিস্তারিত</span>
                <textarea
                    className="field mt-1"
                    rows={3}
                    placeholder="Eligibility, fee, exam date…"
                    value={form.data.details}
                    onChange={(e) => form.setData('details', e.target.value)}
                />
            </label>
            <label className="flex items-center gap-2">
                <input
                    type="checkbox"
                    className="size-4 accent-[var(--color-pri)]"
                    checked={form.data.published}
                    onChange={(e) => form.setData('published', e.target.checked)}
                />
                Show to students · শিক্ষার্থীদের দেখাও
            </label>
            <div className="flex justify-end gap-2">
                {circular && (
                    <button type="button" className="btn-soft px-4 py-2" onClick={onDone}>
                        Cancel
                    </button>
                )}
                <button className="btn-pri px-4 py-2" disabled={form.processing}>
                    {circular ? 'Save' : 'Post circular'}
                </button>
            </div>
        </form>
    );
}
