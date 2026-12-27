import { router, useForm, usePage } from '@inertiajs/react';
import { useState } from 'react';
import Pager from '@/components/Pager';
import AdminLayout from '@/layouts/AdminLayout';
import type { Paginated } from '@/types';

interface School {
    id: ID;
    name_en: string;
    name_bn: string;
    eiin: string | null;
    type: string;
    district: string;
    upazila: string | null;
    students_count?: number;
}

export default function Schools({
    schools,
    filters,
    districts,
    types,
}: {
    schools: Paginated<School>;
    filters: { q: string; district: string };
    districts: string[];
    types: string[];
}) {
    const [editing, setEditing] = useState<ID | null>(null);
    const [merging, setMerging] = useState<ID | null>(null);
    const [q, setQ] = useState(filters.q ?? '');
    const { flash } = usePage();
    const skipped = Array.isArray(flash.skipped) ? (flash.skipped as string[]) : [];
    const upload = useForm<{ file: File | null }>({ file: null });

    return (
        <AdminLayout title="Schools">
            <h1 className="text-2xl font-bold">Schools · স্কুল</h1>
            <p className="mt-1 text-sm text-mute">
                The list students pick their school from. Merge duplicates to move their students to the school you
                keep.
            </p>

            <SchoolForm districts={districts} types={types} />

            <form
                className="card mt-4 flex flex-wrap items-center gap-2 p-4 text-sm"
                onSubmit={(e) => {
                    e.preventDefault();
                    upload.post('/admin/school-imports', { forceFormData: true, onSuccess: () => upload.reset() });
                }}
            >
                <span className="font-medium">Import a CSV or Excel file</span>
                <span className="text-xs text-mute">Columns: name_en, name_bn, eiin, type, district, upazila</span>
                <input
                    type="file"
                    accept=".csv,.xlsx"
                    onChange={(e) => upload.setData('file', e.target.files?.[0] ?? null)}
                />
                <button className="btn-soft px-3 py-1.5" disabled={!upload.data.file || upload.processing}>
                    Import
                </button>
                {upload.errors.file && <span className="text-bad">{upload.errors.file}</span>}
                {skipped.length > 0 && (
                    <ul className="w-full text-xs text-warn">
                        {skipped.map((s) => (
                            <li key={s}>{s}</li>
                        ))}
                    </ul>
                )}
            </form>

            <form
                className="mt-6 flex gap-2 text-sm"
                onSubmit={(e) => {
                    e.preventDefault();
                    router.get(
                        '/admin/schools',
                        { q: q || undefined, district: filters.district || undefined },
                        { preserveState: true },
                    );
                }}
            >
                <input
                    className="field"
                    placeholder="Search name or EIIN"
                    value={q}
                    onChange={(e) => setQ(e.target.value)}
                />
                <select
                    className="field w-auto"
                    aria-label="District"
                    value={filters.district ?? ''}
                    onChange={(e) =>
                        router.get('/admin/schools', { q: q || undefined, district: e.target.value || undefined })
                    }
                >
                    <option value="">All districts</option>
                    {districts.map((d) => (
                        <option key={d}>{d}</option>
                    ))}
                </select>
                <button className="btn-soft">Search</button>
            </form>

            <ul className="card mt-3 divide-y divide-line text-sm">
                {schools.data.map((s) => (
                    <li key={s.id} className="p-3">
                        <div className="flex flex-wrap items-center gap-3">
                            <span className="min-w-0 flex-1">
                                <b>{s.name_en}</b> · {s.name_bn}
                                <span className="block text-xs text-mute">
                                    {s.type} · {s.district}
                                    {s.upazila && `, ${s.upazila}`} · EIIN {s.eiin ?? '—'} · {s.students_count ?? 0}{' '}
                                    students
                                    {merging !== null && merging !== s.id && <code className="ml-2">{s.id}</code>}
                                </span>
                            </span>
                            <button
                                className="btn-soft px-3 py-1.5"
                                onClick={() => setEditing(editing === s.id ? null : s.id)}
                            >
                                Edit
                            </button>
                            <button
                                className="btn-soft px-3 py-1.5"
                                onClick={() => setMerging(merging === s.id ? null : s.id)}
                            >
                                Merge
                            </button>
                            <button
                                className="btn-soft px-3 py-1.5 text-bad"
                                onClick={() =>
                                    confirm(`Remove ${s.name_en}?`) &&
                                    router.delete(`/admin/schools/${s.id}`, { preserveScroll: true })
                                }
                            >
                                Remove
                            </button>
                        </div>
                        {editing === s.id && (
                            <SchoolForm
                                districts={districts}
                                types={types}
                                school={s}
                                onDone={() => setEditing(null)}
                            />
                        )}
                        {merging === s.id && <MergeForm school={s} onDone={() => setMerging(null)} />}
                    </li>
                ))}
                {schools.data.length === 0 && <li className="p-6 text-center text-mute">No schools found.</li>}
            </ul>
            <Pager page={schools} />
        </AdminLayout>
    );
}

function MergeForm({ school, onDone }: { school: School; onDone: () => void }) {
    const form = useForm({ into_id: '' });
    return (
        <form
            className="mt-3 flex flex-wrap items-center gap-2 text-sm"
            onSubmit={(e) => {
                e.preventDefault();
                if (
                    confirm(
                        `Move every student of ${school.name_en} to school ${form.data.into_id} and remove ${school.name_en}?`,
                    )
                )
                    form.post(`/admin/schools/${school.id}/merge`, { preserveScroll: true, onSuccess: onDone });
            }}
        >
            <span>Merge into the school with this code</span>
            <input
                className="field w-56"
                value={form.data.into_id}
                onChange={(e) => form.setData('into_id', e.target.value)}
            />
            <button className="btn-pri px-3 py-1.5">Merge</button>
            {form.errors.into_id && <span className="text-bad">{form.errors.into_id}</span>}
        </form>
    );
}

function SchoolForm({
    districts,
    types,
    school,
    onDone,
}: {
    districts: string[];
    types: string[];
    school?: School;
    onDone?: () => void;
}) {
    const form = useForm({
        name_en: school?.name_en ?? '',
        name_bn: school?.name_bn ?? '',
        eiin: school?.eiin ?? '',
        type: school?.type ?? 'school',
        district: school?.district ?? districts[0] ?? '',
        upazila: school?.upazila ?? '',
    });

    return (
        <form
            className={`${school ? 'mt-3' : 'card mt-6 p-4'} grid gap-2 text-sm sm:grid-cols-3`}
            onSubmit={(e) => {
                e.preventDefault();
                const opts = { preserveScroll: true, onSuccess: () => (school ? onDone?.() : form.reset()) };
                if (school) form.put(`/admin/schools/${school.id}`, opts);
                else form.post('/admin/schools', opts);
            }}
        >
            <input
                className="field"
                placeholder="Name (English)"
                value={form.data.name_en}
                onChange={(e) => form.setData('name_en', e.target.value)}
            />
            <input
                className="field"
                placeholder="নাম (বাংলা)"
                value={form.data.name_bn}
                onChange={(e) => form.setData('name_bn', e.target.value)}
            />
            <input
                className="field"
                placeholder="EIIN (optional)"
                value={form.data.eiin}
                onChange={(e) => form.setData('eiin', e.target.value)}
            />
            <select
                className="field"
                aria-label="Type"
                value={form.data.type}
                onChange={(e) => form.setData('type', e.target.value)}
            >
                {types.map((t) => (
                    <option key={t}>{t}</option>
                ))}
            </select>
            <select
                className="field"
                aria-label="District"
                value={form.data.district}
                onChange={(e) => form.setData('district', e.target.value)}
            >
                {districts.map((d) => (
                    <option key={d}>{d}</option>
                ))}
            </select>
            <input
                className="field"
                placeholder="Upazila (optional)"
                value={form.data.upazila}
                onChange={(e) => form.setData('upazila', e.target.value)}
            />
            {Object.values(form.errors).length > 0 && (
                <p className="text-bad sm:col-span-3">{Object.values(form.errors).join(' ')}</p>
            )}
            <div className="sm:col-span-3">
                <button className="btn-pri" disabled={form.processing}>
                    {school ? 'Save school' : 'Add school'}
                </button>
            </div>
        </form>
    );
}
