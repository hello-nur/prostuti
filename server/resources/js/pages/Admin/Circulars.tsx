import { router, useForm } from '@inertiajs/react';
import Pager from '@/components/Pager';
import { useState } from 'react';
import AdminLayout from '@/layouts/AdminLayout';
import type { Level, Paginated } from '@/types';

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
    admit_card_on: string | null;
    exam_on: string | null;
    exam_time: string | null;
    result_on: string | null;
    dates_tentative: boolean;
    link: string;
    tracks: string[];
    published: boolean;
    admission_unit_id: number | null;
}

interface Unit {
    id: number;
    short: string;
    name: string;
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

const day = (iso: string) =>
    new Date(iso).toLocaleDateString('en-GB', {
        timeZone: 'UTC',
        day: 'numeric',
        month: 'short',
        year: 'numeric',
    });

export default function Circulars({
    circulars,
    levels,
    units,
    now,
    followers,
}: {
    circulars: Paginated<Circular>;
    levels: Level[];
    units: Unit[];
    now: string;
    followers: Record<string, number>;
}) {
    const [editing, setEditing] = useState<number | null>(null);
    const [copied, setCopied] = useState<Circular | undefined>();
    const names = new Map(levels.flatMap((l) => (l.tracks ?? []).map((t) => [t.slug, `${l.name_en} · ${t.name_en}`])));

    return (
        <AdminLayout title="Circulars and exam dates">
            <h1 className="text-2xl font-bold">Circulars and exam dates · বিজ্ঞপ্তি ও পরীক্ষার তারিখ</h1>
            <p className="mt-1 text-sm text-mute">
                Admission and job circulars. Students of the chosen groups see them in the app and on the website, and
                get one reminder before the deadline (set the number of days under Reminders). Each published circular
                also gets a public page at /circulars. The dates you add also show on the students&apos; Exam calendar,
                where they follow the exams they will sit. Followers are told when you change an exam date.
            </p>

            <CircularForm key={copied?.id ?? 'new'} levels={levels} units={units} copy={copied} />

            <ul className="card mt-6 divide-y divide-line text-sm">
                {circulars.data.map((c) => {
                    const closed = Date.parse(c.deadline) < Date.parse(now);
                    return (
                        <li key={c.id} className="p-3">
                            <div className="flex flex-wrap items-center gap-3">
                                <span
                                    className={`min-w-0 basis-full sm:flex-1 sm:basis-0 ${closed ? 'text-mute' : ''}`}
                                >
                                    <b>{c.title_en}</b> · {c.title_bn}
                                    <span className="block text-xs text-mute">
                                        {c.kind === 'job' ? 'Job' : 'Admission'} · {c.organisation} · closes{' '}
                                        {bdTime(c.deadline)}
                                        {closed && ' (closed)'}
                                        {c.exam_on &&
                                            ` · exam ${day(c.exam_on)}${c.exam_time ? `, ${c.exam_time}` : ''}`}
                                        {c.exam_on && c.dates_tentative && ' (may change)'}
                                        {!c.exam_on && ' · no exam date'}
                                        {(followers[c.id] ?? 0) > 0 && ` · ${followers[c.id]} following`}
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
                                    className="btn-soft px-3 py-1.5"
                                    title="Fill the form above with these details, for another unit or post"
                                    onClick={() => {
                                        setCopied({ ...c });
                                        window.scrollTo({ top: 0, behavior: 'smooth' });
                                    }}
                                >
                                    Copy
                                </button>
                                <button
                                    className="btn-soft px-3 py-1.5 text-bad"
                                    onClick={() =>
                                        confirm(
                                            `Remove ${c.title_en}?${followers[c.id] ? ` ${followers[c.id]} students follow it.` : ''}`,
                                        ) &&
                                        router.delete(`/admin/circulars/${c.id}`, {
                                            preserveScroll: true,
                                        })
                                    }
                                >
                                    Remove
                                </button>
                            </div>
                            {editing === c.id && (
                                <CircularForm
                                    levels={levels}
                                    units={units}
                                    circular={c}
                                    onDone={() => setEditing(null)}
                                />
                            )}
                        </li>
                    );
                })}
                {circulars.data.length === 0 && <li className="p-6 text-center text-mute">No circulars yet.</li>}
            </ul>
            <Pager page={circulars} />
        </AdminLayout>
    );
}

function CircularForm({
    levels,
    units,
    circular,
    copy,
    onDone,
}: {
    levels: Level[];
    units: Unit[];
    circular?: Circular;
    /** Details to start a new circular from. */
    copy?: Circular;
    onDone?: () => void;
}) {
    const from = circular ?? copy;
    const form = useForm({
        kind: from?.kind ?? 'admission',
        title_en: from?.title_en ?? '',
        title_bn: from?.title_bn ?? '',
        organisation: from?.organisation ?? '',
        details: from?.details ?? '',
        apply_from: from?.apply_from?.slice(0, 10) ?? '',
        deadline: from ? localInput(from.deadline) : '',
        admit_card_on: from?.admit_card_on?.slice(0, 10) ?? '',
        exam_on: from?.exam_on?.slice(0, 10) ?? '',
        exam_time: from?.exam_time ?? '',
        result_on: from?.result_on?.slice(0, 10) ?? '',
        dates_tentative: from?.dates_tentative ?? false,
        link: from?.link ?? '',
        tracks: from?.tracks ?? ([] as string[]),
        published: from?.published ?? true,
        admission_unit_id: from?.admission_unit_id ?? 0,
    });
    const date = (key: 'apply_from' | 'admit_card_on' | 'exam_on' | 'result_on', label: string) => (
        <label className="block">
            <span className="font-medium">{label}</span>
            <input
                type="date"
                className="field mt-1"
                value={form.data[key]}
                onChange={(e) => form.setData(key, e.target.value)}
            />
            {err[key] && <span className="text-bad">{err[key]}</span>}
        </label>
    );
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
                const opts = {
                    preserveScroll: true,
                    onSuccess: () => (circular ? onDone?.() : form.reset()),
                };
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
            {date('apply_from', 'Applications open · আবেদন শুরু')}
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
            {date('admit_card_on', 'Admit card from · প্রবেশপত্র')}
            {date('exam_on', 'Exam day · পরীক্ষার দিন')}
            <label className="block">
                <span className="font-medium">Exam time (Bangladesh time) · পরীক্ষার সময়</span>
                <input
                    type="time"
                    className="field mt-1"
                    value={form.data.exam_time}
                    onChange={(e) => form.setData('exam_time', e.target.value)}
                />
                <span className="text-xs text-mute">Leave dates and time empty until they are announced.</span>
                {err.exam_time && <span className="block text-bad">{err.exam_time}</span>}
            </label>
            {date('result_on', 'Result day · ফলাফলের দিন')}
            <label className="flex items-center gap-2 sm:col-span-2">
                <input
                    type="checkbox"
                    className="size-4 accent-[var(--color-pri)]"
                    checked={form.data.dates_tentative}
                    onChange={(e) => form.setData('dates_tentative', e.target.checked)}
                />
                These dates may still change · তারিখ বদলাতে পারে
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
            {form.data.kind === 'admission' && (
                <label className="block sm:col-span-2">
                    <span className="font-medium">University unit · ইউনিট</span>
                    <select
                        className="field mt-1"
                        value={form.data.admission_unit_id}
                        onChange={(e) => form.setData('admission_unit_id', Number(e.target.value))}
                    >
                        <option value={0}>None</option>
                        {units.map((u) => (
                            <option key={u.id} value={u.id}>
                                {u.short} {u.name}
                            </option>
                        ))}
                    </select>
                    <span className="text-xs text-mute">
                        The dates then also show on that unit&apos;s page in the Admission section.
                    </span>
                    {err.admission_unit_id && <span className="block text-bad">{err.admission_unit_id}</span>}
                </label>
            )}
            <label className="block sm:col-span-2">
                <span className="font-medium">Details · বিস্তারিত</span>
                <textarea
                    className="field mt-1"
                    rows={3}
                    placeholder="Eligibility, fee, marks, seats…"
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
