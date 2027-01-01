import { router, useForm } from '@inertiajs/react';
import Pager from '@/components/Pager';
import { useState } from 'react';
import AdminLayout from '@/layouts/AdminLayout';
import type { Level, Paginated } from '@/types';

interface Circular {
    id: ID;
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
    admission_unit_id: ID | null;
    job_category_id: ID | null;
    vacancies: number | null;
    pay: string | null;
    age_limit: string | null;
    qualification: string | null;
    fee: string | null;
    posts: Post[];
    how_to_apply: string | null;
    apply_link: string | null;
    notice_no: string | null;
    noticed_on: string | null;
    checked_on: string | null;
}

/** One job in a circular. Places is 0 when the notice does not say. */
interface Post {
    name: string;
    places: number;
    pay: string;
    needs: string;
}

interface Category {
    id: ID;
    slug: string;
    name_en: string;
    name_bn: string;
    track: string | null;
    sort: number;
}

interface Unit {
    id: ID;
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
    categories,
    now,
    followers,
}: {
    circulars: Paginated<Circular>;
    levels: Level[];
    units: Unit[];
    categories: Category[];
    now: string;
    followers: Record<string, number>;
}) {
    const [editing, setEditing] = useState<ID | null>(null);
    const [copied, setCopied] = useState<Circular | undefined>();
    const names = new Map(levels.flatMap((l) => (l.tracks ?? []).map((t) => [t.slug, `${l.name_en} · ${t.name_en}`])));

    const categoryNames = new Map(categories.map((c) => [c.id, c.name_en]));

    return (
        <AdminLayout title="Circulars and exam dates">
            <h1 className="text-2xl font-bold">Circulars and exam dates · বিজ্ঞপ্তি ও পরীক্ষার তারিখ</h1>
            <p className="mt-1 text-sm text-mute">
                Admission and job circulars. Students of the chosen groups see them in the app and on the website, and
                get one reminder before the deadline (set the number of days under Reminders). Each published circular
                also gets a public page at /circulars. The dates you add also show on the students&apos; Exam calendar,
                where they follow the exams they will sit. Followers are told when you change an exam date. Job
                circulars also have a page of their own,{' '}
                <a href="/jobs" target="_blank" rel="noreferrer" className="text-pri">
                    /jobs ↗
                </a>
                , by category.
            </p>

            <Categories categories={categories} levels={levels} />

            <CircularForm
                key={copied?.id ?? 'new'}
                levels={levels}
                units={units}
                categories={categories}
                copy={copied}
            />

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
                                        {c.kind === 'job' ? 'Job' : 'Admission'}
                                        {c.job_category_id && ` · ${categoryNames.get(c.job_category_id) ?? ''}`} ·{' '}
                                        {c.organisation} · closes {bdTime(c.deadline)}
                                        {closed && ' (closed)'}
                                        {c.exam_on &&
                                            ` · exam ${day(c.exam_on)}${c.exam_time ? `, ${c.exam_time}` : ''}`}
                                        {c.exam_on && c.dates_tentative && ' (may change)'}
                                        {!c.exam_on && ' · no exam date'}
                                        {(followers[c.id] ?? 0) > 0 && ` · ${followers[c.id]} following`}
                                        {!c.published && ' · hidden'} ·{' '}
                                        {c.tracks.length
                                            ? c.tracks.map((s) => names.get(s) ?? s).join(', ')
                                            : c.kind === 'job'
                                              ? 'All job groups'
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
                                    categories={categories}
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

/** The categories that students filter job circulars by. */
function Categories({ categories, levels }: { categories: Category[]; levels: Level[] }) {
    return (
        <details className="card mt-6 p-4 text-sm">
            <summary className="font-medium">Job categories · চাকরির ধরন ({categories.length})</summary>
            <p className="mt-2 text-mute">
                Students filter /jobs by these. A category shows there once it has a circular. Its group is the one a
                circular links to for practice. Lower numbers come first.
            </p>
            <div className="mt-3 grid gap-3">
                {categories.map((c) => (
                    <CategoryForm key={c.id} category={c} levels={levels} />
                ))}
                <CategoryForm levels={levels} next={Math.max(0, ...categories.map((c) => c.sort)) + 10} />
            </div>
        </details>
    );
}

function CategoryForm({ category, levels, next = 10 }: { category?: Category; levels: Level[]; next?: number }) {
    const form = useForm({
        name_en: category?.name_en ?? '',
        name_bn: category?.name_bn ?? '',
        track: category?.track ?? '',
        sort: category?.sort ?? next,
    });
    const which = category?.name_en ?? 'New category';

    return (
        <form
            className="grid items-start gap-2 border-t border-line pt-3 sm:grid-cols-[1fr_1fr_1fr_5rem_auto]"
            onSubmit={(e) => {
                e.preventDefault();
                if (category) form.put(`/admin/job-categories/${category.id}`, { preserveScroll: true });
                else form.post('/admin/job-categories', { preserveScroll: true, onSuccess: () => form.reset() });
            }}
        >
            <div>
                <input
                    className="field"
                    aria-label={`${which}: name in English`}
                    placeholder="New category (English)"
                    value={form.data.name_en}
                    onChange={(e) => form.setData('name_en', e.target.value)}
                />
                {form.errors.name_en && <span className="text-bad">{form.errors.name_en}</span>}
            </div>
            <div>
                <input
                    className="field"
                    aria-label={`${which}: name in Bangla`}
                    placeholder="নতুন ধরন (বাংলা)"
                    value={form.data.name_bn}
                    onChange={(e) => form.setData('name_bn', e.target.value)}
                />
                {form.errors.name_bn && <span className="text-bad">{form.errors.name_bn}</span>}
            </div>
            <select
                className="field"
                aria-label={`${which}: group for practice`}
                value={form.data.track}
                onChange={(e) => form.setData('track', e.target.value)}
            >
                <option value="">No group for practice</option>
                {levels.flatMap((l) =>
                    (l.tracks ?? []).map((t) => (
                        <option key={t.slug} value={t.slug}>
                            {l.name_en} · {t.name_en}
                        </option>
                    )),
                )}
            </select>
            <input
                type="number"
                min={0}
                max={9999}
                className="field"
                aria-label={`${which}: place in the list`}
                value={form.data.sort}
                onChange={(e) => form.setData('sort', Number(e.target.value))}
            />
            <div className="flex gap-2">
                <button className="btn-soft px-3" disabled={form.processing || (category && !form.isDirty)}>
                    {category ? 'Save' : 'Add'}
                </button>
                {category && (
                    <button
                        type="button"
                        className="btn-soft px-3 text-bad"
                        onClick={() =>
                            confirm(`Remove ${category.name_en}? Its circulars stay, without a category.`) &&
                            router.delete(`/admin/job-categories/${category.id}`, { preserveScroll: true })
                        }
                    >
                        Remove
                    </button>
                )}
            </div>
        </form>
    );
}

function CircularForm({
    levels,
    units,
    categories,
    circular,
    copy,
    onDone,
}: {
    levels: Level[];
    units: Unit[];
    categories: Category[];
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
        admission_unit_id: from?.admission_unit_id ?? '',
        job_category_id: from?.job_category_id ?? '',
        vacancies: from?.vacancies ?? 0,
        pay: from?.pay ?? '',
        age_limit: from?.age_limit ?? '',
        qualification: from?.qualification ?? '',
        fee: from?.fee ?? '',
        posts: from?.posts ?? ([] as Post[]),
        how_to_apply: from?.how_to_apply ?? '',
        apply_link: from?.apply_link ?? '',
        notice_no: from?.notice_no ?? '',
        noticed_on: from?.noticed_on?.slice(0, 10) ?? '',
        checked_on: from?.checked_on?.slice(0, 10) ?? '',
    });
    const setPost = (at: number, change: Partial<Post>) =>
        form.setData(
            'posts',
            form.data.posts.map((p, i) => (i === at ? { ...p, ...change } : p)),
        );
    type DateKey = 'apply_from' | 'admit_card_on' | 'exam_on' | 'result_on' | 'noticed_on' | 'checked_on';
    const date = (key: DateKey, label: string) => (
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
    type TextKey =
        | 'title_en'
        | 'title_bn'
        | 'organisation'
        | 'link'
        | 'pay'
        | 'age_limit'
        | 'fee'
        | 'apply_link'
        | 'notice_no';
    const text = (key: TextKey, label: string, placeholder: string) => (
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
            {text('link', form.data.kind === 'job' ? 'Official notice link' : 'Official link', 'https://')}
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
                <span className="text-xs text-mute">
                    {form.data.kind === 'job'
                        ? 'None chosen: every student who prepares for jobs.'
                        : 'None chosen: every student.'}
                </span>
                {err.tracks && <span className="block text-bad">{err.tracks}</span>}
            </label>
            {form.data.kind === 'admission' && (
                <label className="block sm:col-span-2">
                    <span className="font-medium">University unit · ইউনিট</span>
                    <select
                        className="field mt-1"
                        value={form.data.admission_unit_id}
                        onChange={(e) => form.setData('admission_unit_id', e.target.value)}
                    >
                        <option value="">None</option>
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
            {form.data.kind === 'job' && (
                <fieldset className="grid gap-3 rounded-xl border border-line p-4 sm:col-span-2 sm:grid-cols-2">
                    <legend className="px-1 font-semibold">Job details · চাকরির তথ্য</legend>
                    <p className="text-mute sm:col-span-2">
                        Write these in Bangla, as the notice says them. Anything left empty is not shown.
                    </p>
                    <label className="block">
                        <span className="font-medium">Category · ধরন</span>
                        <select
                            className="field mt-1"
                            value={form.data.job_category_id}
                            onChange={(e) => form.setData('job_category_id', e.target.value)}
                        >
                            <option value="">None</option>
                            {categories.map((c) => (
                                <option key={c.id} value={c.id}>
                                    {c.name_en} · {c.name_bn}
                                </option>
                            ))}
                        </select>
                        {err.job_category_id && <span className="text-bad">{err.job_category_id}</span>}
                    </label>
                    <label className="block">
                        <span className="font-medium">Vacancies · পদসংখ্যা</span>
                        <input
                            type="number"
                            min={0}
                            className="field mt-1"
                            value={form.data.vacancies || ''}
                            onChange={(e) => form.setData('vacancies', Number(e.target.value))}
                        />
                        <span className="text-xs text-mute">Left empty, the posts below are added up.</span>
                        {err.vacancies && <span className="block text-bad">{err.vacancies}</span>}
                    </label>
                    {text('pay', 'Grade and pay · গ্রেড ও বেতন', '৯ম গ্রেড, ২২,০০০–৫৩,০৬০ টাকা')}
                    {text('age_limit', 'Age · বয়স', 'সর্বোচ্চ ৩২ বছর')}
                    {text('fee', 'Application fee · আবেদন ফি', '২০০ টাকা')}
                    {text('apply_link', 'Apply link, if it is another page', 'https://')}
                    {text('notice_no', 'Notice number · স্মারক নম্বর', '')}
                    {date('noticed_on', 'Notice published · বিজ্ঞপ্তি প্রকাশ')}
                    {date('checked_on', 'Last checked with the notice')}
                    <label className="block sm:col-span-2">
                        <span className="font-medium">Qualification · শিক্ষাগত যোগ্যতা</span>
                        <textarea
                            className="field mt-1"
                            rows={2}
                            value={form.data.qualification}
                            onChange={(e) => form.setData('qualification', e.target.value)}
                        />
                        {err.qualification && <span className="text-bad">{err.qualification}</span>}
                    </label>
                    <label className="block sm:col-span-2">
                        <span className="font-medium">How to apply, one step on each line · আবেদনের নিয়ম</span>
                        <textarea
                            className="field mt-1"
                            rows={3}
                            value={form.data.how_to_apply}
                            onChange={(e) => form.setData('how_to_apply', e.target.value)}
                        />
                        {err.how_to_apply && <span className="text-bad">{err.how_to_apply}</span>}
                    </label>
                    <div className="sm:col-span-2">
                        <span className="font-medium">Posts · পদের তালিকা</span>
                        {form.data.posts.map((post, i) => (
                            <div
                                key={i}
                                className="mt-2 grid gap-2 rounded-xl bg-bg p-3 sm:grid-cols-[2fr_6rem_2fr_auto]"
                            >
                                <input
                                    className="field"
                                    aria-label={`Post ${i + 1}: name`}
                                    placeholder="পদের নাম"
                                    value={post.name}
                                    onChange={(e) => setPost(i, { name: e.target.value })}
                                />
                                <input
                                    type="number"
                                    min={0}
                                    className="field"
                                    aria-label={`Post ${i + 1}: how many`}
                                    placeholder="সংখ্যা"
                                    value={post.places || ''}
                                    onChange={(e) => setPost(i, { places: Number(e.target.value) })}
                                />
                                <input
                                    className="field"
                                    aria-label={`Post ${i + 1}: grade and pay`}
                                    placeholder="গ্রেড ও বেতন"
                                    value={post.pay}
                                    onChange={(e) => setPost(i, { pay: e.target.value })}
                                />
                                <button
                                    type="button"
                                    className="btn-soft px-3 text-bad"
                                    onClick={() =>
                                        form.setData(
                                            'posts',
                                            form.data.posts.filter((_, at) => at !== i),
                                        )
                                    }
                                >
                                    Remove
                                </button>
                                <textarea
                                    className="field sm:col-span-4"
                                    rows={2}
                                    aria-label={`Post ${i + 1}: requirements`}
                                    placeholder="যোগ্যতা ও অভিজ্ঞতা"
                                    value={post.needs}
                                    onChange={(e) => setPost(i, { needs: e.target.value })}
                                />
                                {['name', 'places', 'pay', 'needs'].map(
                                    (key) =>
                                        err[`posts.${i}.${key}`] && (
                                            <span key={key} className="text-bad sm:col-span-4">
                                                {err[`posts.${i}.${key}`]}
                                            </span>
                                        ),
                                )}
                            </div>
                        ))}
                        <button
                            type="button"
                            className="btn-soft mt-2 px-3"
                            onClick={() =>
                                form.setData('posts', [...form.data.posts, { name: '', places: 0, pay: '', needs: '' }])
                            }
                        >
                            Add a post
                        </button>
                    </div>
                </fieldset>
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
