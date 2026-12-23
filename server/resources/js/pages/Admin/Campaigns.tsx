import { router, useForm } from '@inertiajs/react';
import { useState } from 'react';
import Pager from '@/components/Pager';
import AdminLayout from '@/layouts/AdminLayout';
import type { Paginated } from '@/types';

interface Audience {
    levels: string[];
    tracks: string[];
    districts: string[];
    schools: number[];
}

interface Campaign {
    id: number;
    title_en: string;
    title_bn: string;
    audience: Audience | null;
    send_at: string;
    sent_at: string | null;
    recipients: number;
    creator?: { name: string };
}

interface Level {
    slug: string;
    name_en: string;
    tracks: { slug: string; name_en: string }[];
}

const when = (iso: string) =>
    new Date(iso).toLocaleString('en-GB', {
        timeZone: 'Asia/Dhaka',
        day: 'numeric',
        month: 'short',
        year: 'numeric',
        hour: 'numeric',
        minute: '2-digit',
    });

function xsrf() {
    const hit = document.cookie.split('; ').find((c) => c.startsWith('XSRF-TOKEN='));
    return hit ? decodeURIComponent(hit.slice('XSRF-TOKEN='.length)) : '';
}

const describe = (a: Audience | null) => {
    if (!a) return 'Everyone';
    const parts = [a.levels, a.tracks, a.districts].flatMap((l) => l ?? []);
    if (a.schools?.length) parts.push(`${a.schools.length} school(s)`);
    return parts.length ? parts.join(', ') : 'Everyone';
};

export default function Campaigns({
    campaigns,
    levels,
    districts,
    schools,
}: {
    campaigns: Paginated<Campaign>;
    levels: Level[];
    districts: string[];
    schools: { id: number; name_en: string; district: string }[];
}) {
    const form = useForm({
        title_en: '',
        title_bn: '',
        body_en: '',
        body_bn: '',
        url: '',
        send_at: '',
        audience: { levels: [], tracks: [], districts: [], schools: [] } as Audience,
    });
    const [count, setCount] = useState<number | null>(null);
    const err = (k: string) => (form.errors as Record<string, string>)[k];
    const pick = <K extends keyof Audience>(key: K, values: Audience[K]) => {
        form.setData('audience', { ...form.data.audience, [key]: values });
        setCount(null);
    };
    const multi = (e: React.ChangeEvent<HTMLSelectElement>) => Array.from(e.target.selectedOptions, (o) => o.value);

    const preview = async () => {
        const res = await fetch('/admin/campaigns/audience', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json', Accept: 'application/json', 'X-XSRF-TOKEN': xsrf() },
            body: JSON.stringify({ ...form.data, title_en: 'x', title_bn: 'x', body_en: 'x', body_bn: 'x' }),
        });
        if (res.ok) setCount((await res.json()).students);
    };

    return (
        <AdminLayout title="Send a message">
            <h1 className="text-2xl font-bold">Send a message · বার্তা পাঠাও</h1>
            <p className="mt-1 text-sm text-mute">
                A message to students' inboxes, phones and browsers, and by email to those who allow it. Students who
                turned off news are skipped, and nothing arrives during quiet hours.
            </p>

            <form
                className="card mt-6 grid gap-3 p-4 text-sm"
                onSubmit={(e) => {
                    e.preventDefault();
                    form.post('/admin/campaigns', { preserveScroll: true, onSuccess: () => form.reset() });
                }}
            >
                <div className="grid gap-3 sm:grid-cols-2">
                    <label className="block">
                        <span className="font-medium">Title (English)</span>
                        <input
                            className="field mt-1"
                            value={form.data.title_en}
                            onChange={(e) => form.setData('title_en', e.target.value)}
                        />
                        {err('title_en') && <span className="text-xs text-bad">{err('title_en')}</span>}
                    </label>
                    <label className="block">
                        <span className="font-medium">শিরোনাম (বাংলা)</span>
                        <input
                            className="field mt-1"
                            value={form.data.title_bn}
                            onChange={(e) => form.setData('title_bn', e.target.value)}
                        />
                        {err('title_bn') && <span className="text-xs text-bad">{err('title_bn')}</span>}
                    </label>
                    <label className="block">
                        <span className="font-medium">Message (English)</span>
                        <textarea
                            className="field mt-1 h-20"
                            value={form.data.body_en}
                            onChange={(e) => form.setData('body_en', e.target.value)}
                        />
                        {err('body_en') && <span className="text-xs text-bad">{err('body_en')}</span>}
                    </label>
                    <label className="block">
                        <span className="font-medium">বার্তা (বাংলা)</span>
                        <textarea
                            className="field mt-1 h-20"
                            value={form.data.body_bn}
                            onChange={(e) => form.setData('body_bn', e.target.value)}
                        />
                        {err('body_bn') && <span className="text-xs text-bad">{err('body_bn')}</span>}
                    </label>
                    <label className="block">
                        <span className="font-medium">Opens page (optional)</span>
                        <input
                            className="field mt-1"
                            placeholder="/exams"
                            value={form.data.url}
                            onChange={(e) => form.setData('url', e.target.value)}
                        />
                        {err('url') && <span className="text-xs text-bad">{err('url')}</span>}
                    </label>
                    <label className="block">
                        <span className="font-medium">Send at (Bangladesh time; empty = now)</span>
                        <input
                            type="datetime-local"
                            className="field mt-1"
                            value={form.data.send_at}
                            onChange={(e) => form.setData('send_at', e.target.value)}
                        />
                        {err('send_at') && <span className="text-xs text-bad">{err('send_at')}</span>}
                    </label>
                </div>

                <h2 className="mt-2 font-semibold">Who gets it · কারা পাবে</h2>
                <p className="text-xs text-mute">
                    Leave a list empty to include everyone. Hold Ctrl (or ⌘) to pick several.
                </p>
                <div className="grid gap-3 sm:grid-cols-4">
                    <select
                        multiple
                        className="field h-32"
                        value={form.data.audience.levels}
                        onChange={(e) => pick('levels', multi(e))}
                    >
                        {levels.map((l) => (
                            <option key={l.slug} value={l.slug}>
                                {l.name_en}
                            </option>
                        ))}
                    </select>
                    <select
                        multiple
                        className="field h-32"
                        value={form.data.audience.tracks}
                        onChange={(e) => pick('tracks', multi(e))}
                    >
                        {levels.flatMap((l) =>
                            l.tracks.map((t) => (
                                <option key={t.slug} value={t.slug}>
                                    {l.name_en} · {t.name_en}
                                </option>
                            )),
                        )}
                    </select>
                    <select
                        multiple
                        className="field h-32"
                        value={form.data.audience.districts}
                        onChange={(e) => pick('districts', multi(e))}
                    >
                        {districts.map((d) => (
                            <option key={d}>{d}</option>
                        ))}
                    </select>
                    <select
                        multiple
                        className="field h-32"
                        value={form.data.audience.schools.map(String)}
                        onChange={(e) => pick('schools', multi(e).map(Number))}
                    >
                        {schools.map((s) => (
                            <option key={s.id} value={s.id}>
                                {s.name_en} ({s.district})
                            </option>
                        ))}
                    </select>
                </div>
                <div className="flex flex-wrap items-center gap-3">
                    <button type="button" className="btn-soft" onClick={preview}>
                        Count students
                    </button>
                    {count !== null && <span>{count} students match (before their own choices).</span>}
                    <button className="btn-pri ml-auto" disabled={form.processing}>
                        {form.data.send_at ? 'Schedule' : 'Send now'}
                    </button>
                </div>
            </form>

            <table className="card mt-6 w-full text-left text-sm">
                <thead className="text-xs text-mute">
                    <tr>
                        <th className="p-3">Campaign</th>
                        <th className="p-3">Audience</th>
                        <th className="p-3">When</th>
                        <th className="p-3">Reached</th>
                        <th className="p-3" />
                    </tr>
                </thead>
                <tbody className="divide-y divide-line">
                    {campaigns.data.map((c) => (
                        <tr key={c.id}>
                            <td className="p-3">
                                <b>{c.title_en}</b>
                                <span className="block text-xs text-mute">
                                    {c.title_bn}
                                    {c.creator && ` · by ${c.creator.name}`}
                                </span>
                            </td>
                            <td className="p-3">{describe(c.audience)}</td>
                            <td className="p-3">
                                {when(c.send_at)}
                                <span className="block text-xs text-mute">{c.sent_at ? 'Sent' : 'Waiting'}</span>
                            </td>
                            <td className="p-3">{c.sent_at ? c.recipients : '–'}</td>
                            <td className="p-3 text-right">
                                {!c.sent_at && (
                                    <button
                                        type="button"
                                        className="btn-soft"
                                        onClick={() =>
                                            router.delete(`/admin/campaigns/${c.id}`, { preserveScroll: true })
                                        }
                                    >
                                        Cancel
                                    </button>
                                )}
                            </td>
                        </tr>
                    ))}
                    {campaigns.data.length === 0 && (
                        <tr>
                            <td colSpan={5} className="p-6 text-center text-mute">
                                No campaigns yet.
                            </td>
                        </tr>
                    )}
                </tbody>
            </table>
            <Pager page={campaigns} />
        </AdminLayout>
    );
}
