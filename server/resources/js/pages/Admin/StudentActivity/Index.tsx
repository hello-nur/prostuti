import { Link, router, useForm } from '@inertiajs/react';
import { useState } from 'react';
import { Share } from '@/components/ActivityCharts';
import ActivityDates, { AreaCredit, type Dates } from '@/components/ActivityDates';
import Pager from '@/components/Pager';
import AdminLayout from '@/layouts/AdminLayout';
import type { Paginated } from '@/types';

interface Row {
    id: ID;
    name: string;
    track: string | null;
    district: string | null;
    last_seen_at: string | null;
    totals: { days: number; answers: number; marked: number; right: number; area: string | null };
}

interface Filters extends Dates {
    search: string;
    track: string;
    district: string;
}

export interface Kept {
    pages: boolean;
    area: boolean;
    keep_days: number;
}

const moment = (iso: string | null) =>
    iso
        ? new Date(iso).toLocaleString('en-GB', {
              day: 'numeric',
              month: 'short',
              hour: 'numeric',
              minute: '2-digit',
              hour12: true,
              timeZone: 'Asia/Dhaka',
          })
        : '–';

function KeepForm({ kept, most }: { kept: Kept; most: number }) {
    const form = useForm(kept);

    return (
        <form
            className="card mt-8 space-y-3 p-5 text-sm"
            onSubmit={(e) => {
                e.preventDefault();
                form.put('/admin/student-activity', { preserveScroll: true });
            }}
        >
            <h2 className="font-semibold">What to record · কী কী রাখা হবে</h2>
            <p className="text-mute">
                Tests, answers and AI questions are always in the log. These two are extra. The privacy policy promises
                students a notice before you start, so{' '}
                <Link href="/admin/notices" className="text-pri underline">
                    post a notice
                </Link>{' '}
                first.
            </p>
            <label className="flex items-start gap-2">
                <input
                    type="checkbox"
                    className="mt-1 accent-pri"
                    checked={form.data.pages}
                    onChange={(e) => form.setData('pages', e.target.checked)}
                />
                <span>
                    Pages a student opens, and when · কোন পাতা কখন খুলল
                    <span className="block text-xs text-mute">For the Android app: only that it was used.</span>
                </span>
            </label>
            <label className="flex items-start gap-2">
                <input
                    type="checkbox"
                    className="mt-1 accent-pri"
                    checked={form.data.area}
                    onChange={(e) => form.setData('area', e.target.checked)}
                />
                <span>
                    The district they are in · কোন জেলা থেকে
                    <span className="block text-xs text-mute">
                        Never an address, an exact place or the internet address.
                    </span>
                </span>
            </label>
            <label className="block">
                Delete both after this many days · কত দিন পর মুছে যাবে
                <input
                    type="number"
                    min={7}
                    max={most}
                    required
                    className="field mt-1 block w-28"
                    value={form.data.keep_days}
                    onChange={(e) => form.setData('keep_days', Number(e.target.value))}
                />
                {form.errors.keep_days && <span className="mt-1 block text-bad">{form.errors.keep_days}</span>}
            </label>
            <button className="btn-pri" disabled={form.processing}>
                Save · সেভ
            </button>
        </form>
    );
}

export default function Index({
    students,
    filters,
    today,
    tracks,
    districts,
    kept,
    mostKept,
    canKeep,
}: {
    students: Paginated<Row>;
    filters: Filters;
    today: string;
    tracks: { slug: string; name_en: string; name_bn: string }[];
    districts: string[];
    kept: Kept;
    mostKept: number;
    canKeep: boolean;
}) {
    const [search, setSearch] = useState(filters.search);
    const apply = (change: Partial<Filters>) => {
        const next = { ...filters, search, ...change };
        router.get(
            '/admin/student-activity',
            Object.fromEntries(Object.entries(next).filter(([, v]) => v !== '')) as Record<string, string>,
            { preserveState: true },
        );
    };
    const trackName = (slug: string | null) => tracks.find((t) => t.slug === slug)?.name_en ?? '–';

    return (
        <AdminLayout title="Student activity">
            <h1 className="text-2xl font-bold">Student activity · শিক্ষার্থীর কার্যক্রম</h1>
            <p className="mt-1 text-sm text-mute">
                Who studied on these days. Open a student for graphs and everything they did, day by day. A search looks
                through every student, active or not.
            </p>
            <div className="mt-4">
                <ActivityDates dates={filters} today={today} onChange={(d) => apply(d)} />
            </div>
            <div className="mt-2 flex flex-wrap gap-2">
                <form
                    className="min-w-48 flex-1"
                    onSubmit={(e) => {
                        e.preventDefault();
                        apply({});
                    }}
                >
                    <input
                        className="field"
                        type="search"
                        aria-label="Search students"
                        placeholder="Search name, email or phone…"
                        value={search}
                        onChange={(e) => setSearch(e.target.value)}
                    />
                </form>
                <select
                    className="field w-auto max-w-full"
                    aria-label="Class or exam"
                    value={filters.track}
                    onChange={(e) => apply({ track: e.target.value })}
                >
                    <option value="">All classes and exams</option>
                    {tracks.map((t) => (
                        <option key={t.slug} value={t.slug}>
                            {t.name_en}
                        </option>
                    ))}
                </select>
                <select
                    className="field w-auto"
                    aria-label="District"
                    value={filters.district}
                    onChange={(e) => apply({ district: e.target.value })}
                >
                    <option value="">All districts</option>
                    {districts.map((d) => (
                        <option key={d}>{d}</option>
                    ))}
                </select>
            </div>

            <div className="card mt-4 overflow-x-auto">
                <table className="w-full text-left text-sm">
                    <thead className="text-mute">
                        <tr>
                            <th className="p-3">Student</th>
                            <th className="p-3">Active days</th>
                            <th className="p-3">Questions</th>
                            <th className="p-3">Right</th>
                            <th className="p-3">District</th>
                            {kept.area && <th className="p-3">Last seen in</th>}
                            <th className="p-3">Last here</th>
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-line">
                        {students.data.map((s) => (
                            <tr key={s.id}>
                                <td className="p-3">
                                    <Link
                                        href={`/admin/student-activity/${s.id}?from=${filters.from}&to=${filters.to}`}
                                        className="font-medium text-pri hover:underline"
                                    >
                                        {s.name}
                                    </Link>
                                    <span className="block text-xs text-mute">{trackName(s.track)}</span>
                                </td>
                                <td className="p-3 tabular-nums">{s.totals.days}</td>
                                <td className="p-3 tabular-nums">{s.totals.answers.toLocaleString()}</td>
                                <td className="p-3">
                                    <Share right={s.totals.right} of={s.totals.marked} />
                                </td>
                                <td className="p-3 text-mute">{s.district ?? '–'}</td>
                                {kept.area && <td className="p-3 text-mute">{s.totals.area ?? '–'}</td>}
                                <td className="p-3 whitespace-nowrap text-mute">{moment(s.last_seen_at)}</td>
                            </tr>
                        ))}
                        {students.data.length === 0 && (
                            <tr>
                                <td colSpan={7} className="p-6 text-center text-mute">
                                    {filters.search ? 'No students match.' : 'Nobody studied on these days.'}
                                </td>
                            </tr>
                        )}
                    </tbody>
                </table>
            </div>
            <p className="mt-4 text-sm text-mute">{students.total} students</p>
            <Pager page={students} />
            {kept.area && <AreaCredit />}
            {canKeep && <KeepForm kept={kept} most={mostKept} />}
        </AdminLayout>
    );
}
