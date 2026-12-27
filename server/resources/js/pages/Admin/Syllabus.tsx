import { Link, router, useForm, usePage } from '@inertiajs/react';
import { useState } from 'react';
import AdminLayout from '@/layouts/AdminLayout';
import ConceptCard, { VideoExplainer } from '@/components/ConceptCard';
import type { Chapter, ConceptCard as ConceptCardType, Subject, Topic } from '@/types';

interface TrackRow {
    id: number;
    level_id: number;
    slug: string;
    name_en: string;
    name_bn: string;
    negative_mark: number;
    sort: number;
    placement_count: number;
    placement_minutes: number;
}

interface LevelRow {
    id: number;
    slug: string;
    name_en: string;
    name_bn: string;
    sort: number;
    tracks?: TrackRow[];
}

type SubjectRow = Subject & {
    sort: number;
    chapters_count?: number;
    /** Only the open subject has its chapters here. */
    chapters: (Chapter & { topics?: Topic[] })[] | null;
};

const save = { preserveScroll: true, preserveState: true };

function CurriculumSelect({
    value,
    curricula,
    onChange,
    label,
}: {
    value: string;
    curricula: string[];
    onChange: (value: string) => void;
    label: string;
}) {
    const options = curricula.includes(value) || !value ? curricula : [value, ...curricula];
    return (
        <select className="field w-auto" aria-label={label} value={value} onChange={(e) => onChange(e.target.value)}>
            {options.map((c) => (
                <option key={c} value={c}>
                    {c} curriculum
                </option>
            ))}
        </select>
    );
}

export default function Syllabus({
    levels,
    studied,
    subjects,
    open,
    curricula,
}: {
    levels: LevelRow[];
    /** The subjects of each group, by group id, in their order. */
    studied: Record<string, number[]>;
    subjects: SubjectRow[];
    /** The subject whose chapters are loaded, 0 for none. */
    open: number;
    curricula: string[] | null;
}) {
    const [tab, setTab] = useState<'levels' | 'subjects'>(open ? 'subjects' : 'levels');

    return (
        <AdminLayout title="Syllabus">
            <h1 className="text-2xl font-bold">Syllabus</h1>
            <p className="mt-1 text-sm text-mute">
                Levels (such as SSC, HSC, Admission, Job) hold groups. A group is what a student picks on their profile,
                and it lists the subjects they study. Subjects hold chapters, and chapters hold topics.
            </p>
            <div className="mt-4 flex gap-1 rounded-xl bg-card p-1 ring-1 ring-line" role="tablist">
                {(['levels', 'subjects'] as const).map((t) => (
                    <button
                        key={t}
                        role="tab"
                        aria-selected={tab === t}
                        onClick={() => setTab(t)}
                        className={`flex-1 rounded-lg py-2 text-sm font-medium ${tab === t ? 'bg-pri-soft text-pri' : 'text-mute'}`}
                    >
                        {t === 'levels'
                            ? `Levels and groups (${levels.length})`
                            : `Subjects and chapters (${subjects.length})`}
                    </button>
                ))}
            </div>
            {tab === 'levels' ? (
                <Levels levels={levels} subjects={subjects} studied={studied} />
            ) : (
                <Subjects subjects={subjects} open={open} curricula={curricula ?? []} />
            )}
        </AdminLayout>
    );
}

function Levels({
    levels,
    subjects,
    studied,
}: {
    levels: LevelRow[];
    subjects: SubjectRow[];
    studied: Record<string, number[]>;
}) {
    const add = useForm({
        slug: '',
        name_en: '',
        name_bn: '',
        sort: (levels.at(-1)?.sort ?? 0) + 1,
    });

    return (
        <div className="mt-4 space-y-4">
            {levels.map((l) => (
                <LevelCard key={l.id} level={l} subjects={subjects} studied={studied} />
            ))}
            <form
                className="card space-y-3 p-4"
                onSubmit={(e) => {
                    e.preventDefault();
                    add.post('/admin/levels', { ...save, onSuccess: () => add.reset() });
                }}
            >
                <h2 className="font-semibold">Add a level</h2>
                <div className="grid gap-2 sm:grid-cols-4">
                    <input
                        className="field"
                        placeholder="Code, like bcs"
                        value={add.data.slug}
                        onChange={(e) => add.setData('slug', e.target.value)}
                    />
                    <input
                        className="field"
                        placeholder="English name"
                        value={add.data.name_en}
                        onChange={(e) => add.setData('name_en', e.target.value)}
                    />
                    <input
                        className="field"
                        placeholder="বাংলা নাম"
                        value={add.data.name_bn}
                        onChange={(e) => add.setData('name_bn', e.target.value)}
                    />
                    <button className="btn-pri" disabled={add.processing}>
                        Add level
                    </button>
                </div>
                <Errors errors={add.errors} />
            </form>
        </div>
    );
}

function LevelCard({
    level,
    subjects,
    studied,
}: {
    level: LevelRow;
    subjects: SubjectRow[];
    studied: Record<string, number[]>;
}) {
    const form = useForm({
        name_en: level.name_en,
        name_bn: level.name_bn,
        sort: level.sort,
    });
    const add = useForm({
        level_id: level.id,
        slug: '',
        name_en: '',
        name_bn: '',
        negative_mark: 0,
        sort: (level.tracks?.at(-1)?.sort ?? 0) + 1,
        subject_ids: [] as number[],
    });
    const [adding, setAdding] = useState(false);

    return (
        <section className="card p-4">
            <form
                className="flex flex-wrap items-center gap-2"
                onSubmit={(e) => {
                    e.preventDefault();
                    form.put(`/admin/levels/${level.id}`, save);
                }}
            >
                <span className="chip bg-pri-soft font-mono text-pri">{level.slug}</span>
                <input
                    className="field w-auto flex-1 font-semibold"
                    aria-label="English name"
                    value={form.data.name_en}
                    onChange={(e) => form.setData('name_en', e.target.value)}
                />
                <input
                    className="field w-auto flex-1"
                    aria-label="Bangla name"
                    value={form.data.name_bn}
                    onChange={(e) => form.setData('name_bn', e.target.value)}
                />
                <input
                    type="number"
                    className="field w-20"
                    aria-label="Order"
                    value={form.data.sort}
                    onChange={(e) => form.setData('sort', Number(e.target.value))}
                />
                <button className="btn-soft py-2" disabled={!form.isDirty || form.processing}>
                    Save
                </button>
            </form>
            <Errors errors={form.errors} />

            <ul className="mt-3 space-y-2">
                {level.tracks?.map((t) => (
                    <TrackRowView key={t.id} track={t} studied={studied[t.id] ?? []} subjects={subjects} />
                ))}
            </ul>

            {adding ? (
                <form
                    className="mt-3 space-y-2 rounded-lg bg-bg p-3"
                    onSubmit={(e) => {
                        e.preventDefault();
                        add.post('/admin/tracks', {
                            ...save,
                            onSuccess: () => (add.reset(), setAdding(false)),
                        });
                    }}
                >
                    <div className="grid gap-2 sm:grid-cols-4">
                        <input
                            className="field"
                            placeholder="Code, like bcs-preli"
                            value={add.data.slug}
                            onChange={(e) => add.setData('slug', e.target.value)}
                        />
                        <input
                            className="field"
                            placeholder="English name"
                            value={add.data.name_en}
                            onChange={(e) => add.setData('name_en', e.target.value)}
                        />
                        <input
                            className="field"
                            placeholder="বাংলা নাম"
                            value={add.data.name_bn}
                            onChange={(e) => add.setData('name_bn', e.target.value)}
                        />
                        <label className="flex items-center gap-2 text-sm">
                            Negative
                            <input
                                type="number"
                                step="0.05"
                                min={0}
                                max={1}
                                className="field"
                                value={add.data.negative_mark}
                                onChange={(e) => add.setData('negative_mark', Number(e.target.value))}
                            />
                        </label>
                    </div>
                    <SubjectPicker
                        subjects={subjects}
                        value={add.data.subject_ids}
                        onChange={(ids) => add.setData('subject_ids', ids)}
                    />
                    <Errors errors={add.errors} />
                    <div className="flex gap-2">
                        <button className="btn-pri py-2" disabled={add.processing}>
                            Add group
                        </button>
                        <button type="button" className="btn-soft py-2" onClick={() => setAdding(false)}>
                            Cancel
                        </button>
                    </div>
                </form>
            ) : (
                <button className="mt-3 text-sm text-pri hover:underline" onClick={() => setAdding(true)}>
                    + Add a group to {level.name_en}
                </button>
            )}
        </section>
    );
}

function TrackRowView({ track, studied, subjects }: { track: TrackRow; studied: number[]; subjects: SubjectRow[] }) {
    const [open, setOpen] = useState(false);
    const form = useForm({
        name_en: track.name_en,
        name_bn: track.name_bn,
        negative_mark: track.negative_mark,
        sort: track.sort,
        subject_ids: studied,
    });

    return (
        <li className="rounded-lg border border-line">
            <button className="flex w-full items-center gap-3 p-3 text-left text-sm" onClick={() => setOpen(!open)}>
                <span className="font-mono text-xs text-mute">{track.slug}</span>
                <span className="flex-1 font-medium">
                    {track.name_en} <span className="text-mute">· {track.name_bn}</span>
                </span>
                <span className="text-xs text-mute">
                    {studied.length} subjects
                    {track.negative_mark > 0 && ` · −${track.negative_mark}`}
                </span>
                <span className="text-mute">{open ? '−' : '+'}</span>
            </button>
            {open && (
                <form
                    className="space-y-2 border-t border-line p-3"
                    onSubmit={(e) => {
                        e.preventDefault();
                        form.put(`/admin/tracks/${track.id}`, save);
                    }}
                >
                    <div className="grid gap-2 sm:grid-cols-4">
                        <input
                            className="field"
                            aria-label="English name"
                            value={form.data.name_en}
                            onChange={(e) => form.setData('name_en', e.target.value)}
                        />
                        <input
                            className="field"
                            aria-label="Bangla name"
                            value={form.data.name_bn}
                            onChange={(e) => form.setData('name_bn', e.target.value)}
                        />
                        <label className="flex items-center gap-2 text-sm">
                            Negative
                            <input
                                type="number"
                                step="0.05"
                                min={0}
                                max={1}
                                className="field"
                                value={form.data.negative_mark}
                                onChange={(e) => form.setData('negative_mark', Number(e.target.value))}
                            />
                        </label>
                        <label className="flex items-center gap-2 text-sm">
                            Order
                            <input
                                type="number"
                                className="field"
                                value={form.data.sort}
                                onChange={(e) => form.setData('sort', Number(e.target.value))}
                            />
                        </label>
                    </div>
                    <SubjectPicker
                        subjects={subjects}
                        value={form.data.subject_ids}
                        onChange={(ids) => form.setData('subject_ids', ids)}
                    />
                    <Errors errors={form.errors} />
                    <button className="btn-pri py-2" disabled={!form.isDirty || form.processing}>
                        Save group
                    </button>
                </form>
            )}
            {open && <PlacementForm track={track} />}
        </li>
    );
}

function PlacementForm({ track }: { track: TrackRow }) {
    const form = useForm({
        placement_count: track.placement_count,
        placement_minutes: track.placement_minutes,
    });

    return (
        <form
            className="flex flex-wrap items-end gap-3 border-t border-line p-3 text-sm"
            onSubmit={(e) => {
                e.preventDefault();
                form.put(`/admin/tracks/${track.id}/placement`, save);
            }}
        >
            <span className="w-full font-medium">Placement test · প্লেসমেন্ট টেস্ট</span>
            <label className="flex items-center gap-2">
                Questions
                <input
                    type="number"
                    min={5}
                    max={100}
                    className="field w-24"
                    value={form.data.placement_count}
                    onChange={(e) => form.setData('placement_count', Number(e.target.value))}
                />
            </label>
            <label className="flex items-center gap-2">
                Minutes
                <input
                    type="number"
                    min={2}
                    max={60}
                    className="field w-24"
                    value={form.data.placement_minutes}
                    onChange={(e) => form.setData('placement_minutes', Number(e.target.value))}
                />
            </label>
            <button className="btn-soft py-2" disabled={!form.isDirty || form.processing}>
                Save placement test
            </button>
            <Errors errors={form.errors} />
        </form>
    );
}

function SubjectPicker({
    subjects,
    value,
    onChange,
}: {
    subjects: SubjectRow[];
    value: number[];
    onChange: (ids: number[]) => void;
}) {
    const [filter, setFilter] = useState('');
    const shown = subjects.filter((s) => `${s.name_en} ${s.slug}`.toLowerCase().includes(filter.toLowerCase()));

    return (
        <fieldset>
            <legend className="label">Subjects in this group ({value.length}), in the order ticked</legend>
            <input
                className="field mb-2 py-1.5"
                placeholder="Filter subjects…"
                value={filter}
                onChange={(e) => setFilter(e.target.value)}
            />
            <div className="grid max-h-48 gap-1 overflow-y-auto sm:grid-cols-3">
                {shown.map((s) => (
                    <label key={s.id} className="flex items-center gap-2 text-sm">
                        <input
                            type="checkbox"
                            checked={value.includes(s.id)}
                            onChange={(e) =>
                                onChange(e.target.checked ? [...value, s.id] : value.filter((x) => x !== s.id))
                            }
                            className="accent-[var(--color-pri)]"
                        />
                        <span className="truncate">
                            {s.name_en} <span className="text-xs text-mute">{s.slug}</span>
                        </span>
                    </label>
                ))}
            </div>
        </fieldset>
    );
}

function Subjects({ subjects, open, curricula }: { subjects: SubjectRow[]; open: number; curricula: string[] }) {
    // Opening a subject fetches its chapters, and puts it in the address so that saving comes back to it.
    const setOpen = (id: number | null) =>
        router.get('/admin/syllabus', id ? { subject: id } : {}, {
            preserveScroll: true,
            preserveState: true,
            replace: true,
            only: ['subjects', 'open'],
        });
    const add = useForm({
        slug: '',
        name_en: '',
        name_bn: '',
        icon: '',
        sort: (subjects.at(-1)?.sort ?? 0) + 1,
        curriculum: curricula[0] ?? '2012',
        one_version: false,
    });

    return (
        <div className="mt-4 space-y-4">
            <ul className="card divide-y divide-line">
                {subjects.map((s) => (
                    <li key={s.id}>
                        <button
                            className="flex w-full items-center gap-3 p-3 text-left"
                            onClick={() => setOpen(open === s.id ? null : s.id)}
                        >
                            <span className="grid size-9 place-items-center rounded-lg bg-pri-soft text-pri">
                                {s.icon}
                            </span>
                            <span className="flex-1">
                                <span className="block font-medium">
                                    {s.name_en} <span className="text-xs text-mute">({s.slug})</span>
                                </span>
                                <span className="text-xs text-mute">
                                    {s.chapters_count ?? 0} chapters · {s.questions_count ?? 0} questions ·{' '}
                                    {s.curriculum} curriculum
                                </span>
                            </span>
                            <span className="text-mute">{open === s.id ? '−' : '+'}</span>
                        </button>
                        {open === s.id && <SubjectEditor subject={s} curricula={curricula} />}
                    </li>
                ))}
            </ul>
            <form
                className="card space-y-3 p-4"
                onSubmit={(e) => {
                    e.preventDefault();
                    add.transform((d) => ({ ...d, icon: d.icon || null }));
                    add.post('/admin/subjects', {
                        ...save,
                        onSuccess: () => add.reset(),
                    });
                }}
            >
                <h2 className="font-semibold">Add a subject</h2>
                <div className="grid gap-2 sm:grid-cols-5">
                    <input
                        className="field"
                        placeholder="Code, like bcs_gk"
                        value={add.data.slug}
                        onChange={(e) => add.setData('slug', e.target.value)}
                    />
                    <input
                        className="field sm:col-span-2"
                        placeholder="English name"
                        value={add.data.name_en}
                        onChange={(e) => add.setData('name_en', e.target.value)}
                    />
                    <input
                        className="field"
                        placeholder="বাংলা নাম"
                        value={add.data.name_bn}
                        onChange={(e) => add.setData('name_bn', e.target.value)}
                    />
                    <input
                        className="field"
                        placeholder="Icon (emoji)"
                        value={add.data.icon}
                        onChange={(e) => add.setData('icon', e.target.value)}
                    />
                    <CurriculumSelect
                        label="Curriculum"
                        value={add.data.curriculum}
                        curricula={curricula}
                        onChange={(v) => add.setData('curriculum', v)}
                    />
                </div>
                <label className="flex items-center gap-2 text-sm">
                    <input
                        type="checkbox"
                        checked={add.data.one_version}
                        onChange={(e) => add.setData('one_version', e.target.checked)}
                    />
                    Same in the Bangla and English versions, such as a language subject
                </label>
                <Errors errors={add.errors} />
                <button className="btn-pri" disabled={add.processing}>
                    Add subject
                </button>
                <p className="text-xs text-mute">Then tick it in a group on the other tab so students see it.</p>
            </form>
        </div>
    );
}

function SubjectEditor({ subject, curricula }: { subject: SubjectRow; curricula: string[] }) {
    const form = useForm({
        name_en: subject.name_en,
        name_bn: subject.name_bn,
        icon: subject.icon ?? '',
        sort: subject.sort,
        curriculum: subject.curriculum ?? '2012',
        one_version: subject.one_version,
        book_bn: subject.book_bn ?? '',
        book_en: subject.book_en ?? '',
    });
    const add = useForm({ subject_id: subject.id, name: '' });

    return (
        <div className="space-y-3 bg-bg/60 px-4 pb-4">
            <form
                className="flex flex-wrap gap-2 pt-1"
                onSubmit={(e) => {
                    e.preventDefault();
                    form.transform((d) => ({ ...d, icon: d.icon || null }));
                    form.put(`/admin/subjects/${subject.id}`, save);
                }}
            >
                <input
                    className="field w-auto flex-1"
                    aria-label="English name"
                    value={form.data.name_en}
                    onChange={(e) => form.setData('name_en', e.target.value)}
                />
                <input
                    className="field w-auto flex-1"
                    aria-label="Bangla name"
                    value={form.data.name_bn}
                    onChange={(e) => form.setData('name_bn', e.target.value)}
                />
                <input
                    className="field w-20"
                    aria-label="Icon"
                    value={form.data.icon}
                    onChange={(e) => form.setData('icon', e.target.value)}
                />
                <input
                    type="number"
                    className="field w-20"
                    aria-label="Order"
                    value={form.data.sort}
                    onChange={(e) => form.setData('sort', Number(e.target.value))}
                />
                <CurriculumSelect
                    label="Subject curriculum"
                    value={form.data.curriculum}
                    curricula={curricula}
                    onChange={(v) => form.setData('curriculum', v)}
                />
                <CurriculumSelect
                    label="Subject curriculum"
                    value={form.data.curriculum}
                    curricula={curricula}
                    onChange={(v) => form.setData('curriculum', v)}
                />
                {(['book_bn', 'book_en'] as const).map((k) => (
                    <input
                        key={k}
                        className="field basis-full sm:basis-0 sm:grow"
                        type="url"
                        placeholder={`Textbook address, ${k === 'book_bn' ? 'Bangla' : 'English'} version (https://…)`}
                        aria-label={`Textbook address, ${k === 'book_bn' ? 'Bangla' : 'English'} version`}
                        value={form.data[k]}
                        onChange={(e) => form.setData(k, e.target.value)}
                    />
                ))}
                <label className="flex items-center gap-2 text-sm">
                    <input
                        type="checkbox"
                        checked={form.data.one_version}
                        onChange={(e) => form.setData('one_version', e.target.checked)}
                    />
                    Same in the Bangla and English versions
                </label>
                <button className="btn-soft py-2" disabled={!form.isDirty || form.processing}>
                    Save subject
                </button>
            </form>
            <Errors errors={form.errors} />

            <div className="space-y-2">
                {(subject.chapters ?? []).map((c) => (
                    <ChapterRow key={c.id} chapter={c} curricula={curricula} />
                ))}
            </div>
            <form
                className="flex gap-2"
                onSubmit={(e) => {
                    e.preventDefault();
                    add.post('/admin/chapters', {
                        ...save,
                        onSuccess: () => add.reset('name'),
                    });
                }}
            >
                <input
                    className="field"
                    placeholder="New chapter name"
                    value={add.data.name}
                    onChange={(e) => add.setData('name', e.target.value)}
                />
                <button className="btn-pri" disabled={add.processing || !add.data.name}>
                    Add chapter
                </button>
            </form>
        </div>
    );
}

function ChapterRow({ chapter, curricula }: { chapter: Chapter & { topics?: Topic[] }; curricula: string[] }) {
    const [name, setName] = useState(chapter.name);
    const [curriculum, setCurriculum] = useState(chapter.curriculum ?? '2012');
    const [nameBn, setNameBn] = useState(chapter.name_bn ?? '');
    const [nameEn, setNameEn] = useState(chapter.name_en ?? '');
    const [importance, setImportance] = useState(chapter.importance);
    const same =
        name === chapter.name &&
        curriculum === chapter.curriculum &&
        nameBn === (chapter.name_bn ?? '') &&
        nameEn === (chapter.name_en ?? '') &&
        importance === chapter.importance;
    const [open, setOpen] = useState(false);
    const add = useForm({ chapter_id: chapter.id, name: '' });

    return (
        <div className="rounded-lg bg-card p-2 ring-1 ring-line">
            <div className="flex items-center gap-2 text-sm">
                <span className="w-7 text-mute">{chapter.number}</span>
                <input
                    className="field py-1.5"
                    value={name}
                    onChange={(e) => setName(e.target.value)}
                    aria-label={`Chapter ${chapter.number} name`}
                />
                <CurriculumSelect
                    label={`Chapter ${chapter.number} curriculum`}
                    value={curriculum}
                    curricula={curricula}
                    onChange={setCurriculum}
                />
                <span className="w-14 shrink-0 text-right text-xs text-mute">{chapter.questions_count ?? 0} Q</span>
                <button
                    className="btn-soft py-1.5"
                    disabled={same || !name}
                    onClick={() =>
                        router.put(
                            `/admin/chapters/${chapter.id}`,
                            {
                                name,
                                curriculum,
                                name_bn: nameBn,
                                name_en: nameEn,
                                importance,
                            },
                            save,
                        )
                    }
                >
                    Save
                </button>
                <button className="shrink-0 text-xs text-pri hover:underline" onClick={() => setOpen(!open)}>
                    {chapter.topics?.length ?? 0} topics
                </button>
                <Link
                    href={`/admin/chapters/${chapter.id}/reading`}
                    className="shrink-0 text-xs text-pri hover:underline"
                    title="The chapter students read page by page"
                >
                    Reading
                </Link>
                <Link
                    href={`/admin/chapters/${chapter.id}/sheet`}
                    className="shrink-0 text-xs text-pri hover:underline"
                    title="One-page formula and summary sheet"
                >
                    {chapter.sheet_updated_at ? 'Sheet ✓' : 'Sheet'}
                </Link>
            </div>
            <div className="mt-2 grid gap-2 pl-9 sm:grid-cols-3">
                <select
                    className="field py-1.5 text-sm"
                    aria-label={`Chapter ${chapter.number} importance`}
                    value={importance}
                    onChange={(e) => setImportance(Number(e.target.value) as Chapter['importance'])}
                >
                    <option value={0}>No label</option>
                    <option value={1}>Important</option>
                    <option value={2}>Most important</option>
                </select>
                <input
                    className="field py-1.5 text-sm"
                    placeholder="Name in the Bangla version, if different"
                    aria-label={`Chapter ${chapter.number} name in the Bangla version`}
                    value={nameBn}
                    onChange={(e) => setNameBn(e.target.value)}
                />
                <input
                    className="field py-1.5 text-sm"
                    placeholder="Name in the English version, if different"
                    aria-label={`Chapter ${chapter.number} name in the English version`}
                    value={nameEn}
                    onChange={(e) => setNameEn(e.target.value)}
                />
            </div>
            {open && (
                <div className="mt-2 space-y-1 pl-9">
                    {chapter.topics?.map((t) => (
                        <TopicRow key={t.id} topic={t} />
                    ))}
                    <form
                        className="flex gap-2"
                        onSubmit={(e) => {
                            e.preventDefault();
                            add.post('/admin/topics', {
                                ...save,
                                onSuccess: () => add.reset('name'),
                            });
                        }}
                    >
                        <input
                            className="field py-1.5"
                            placeholder="New topic"
                            value={add.data.name}
                            onChange={(e) => add.setData('name', e.target.value)}
                        />
                        <button className="btn-soft py-1.5" disabled={add.processing || !add.data.name}>
                            Add
                        </button>
                    </form>
                    <Errors errors={add.errors} />
                </div>
            )}
        </div>
    );
}

function TopicRow({ topic }: { topic: Topic }) {
    const [name, setName] = useState(topic.name);
    const [editing, setEditing] = useState(false);
    const [video, setVideo] = useState(false);

    return (
        <div>
            <div className="flex items-center gap-2 text-sm">
                <input
                    className="field py-1.5"
                    value={name}
                    onChange={(e) => setName(e.target.value)}
                    aria-label="Topic name"
                />
                <span className="w-14 shrink-0 text-right text-xs text-mute">{topic.questions_count ?? 0} Q</span>
                <button
                    className="btn-soft py-1.5"
                    disabled={name === topic.name || !name}
                    onClick={() => router.put(`/admin/topics/${topic.id}`, { name }, save)}
                >
                    Save
                </button>
                <button
                    className="text-xs text-mute hover:text-bad"
                    onClick={() => {
                        if (window.confirm(`Remove the topic “${topic.name}”? Its questions stay in the chapter.`))
                            router.delete(`/admin/topics/${topic.id}`, save);
                    }}
                >
                    Remove
                </button>
                <button
                    className={`shrink-0 text-xs font-medium ${topic.card ? 'text-ok' : 'text-pri'} hover:underline`}
                    aria-expanded={editing}
                    onClick={() => setEditing(!editing)}
                >
                    {topic.card ? 'Card ✓' : 'Add card'}
                </button>
                <button
                    className={`shrink-0 text-xs font-medium ${topic.video ? 'text-ok' : 'text-pri'} hover:underline`}
                    aria-expanded={video}
                    onClick={() => setVideo(!video)}
                >
                    {topic.video ? 'Video ✓' : 'Add video'}
                </button>
            </div>
            {editing && <CardEditor topic={topic} onDone={() => setEditing(false)} />}
            {video && <VideoEditor topic={topic} onDone={() => setVideo(false)} />}
        </div>
    );
}

function CardEditor({ topic, onDone }: { topic: Topic; onDone: () => void }) {
    const form = useForm<{
        body_en: string;
        body_bn: string;
        formula: string;
        image: File | null;
        remove_image: boolean;
    }>({
        body_en: topic.card?.body_en ?? '',
        body_bn: topic.card?.body_bn ?? '',
        formula: topic.card?.formula ?? '',
        image: null,
        remove_image: false,
    });
    const { data, setData, errors } = form;
    const preview: ConceptCardType = {
        id: topic.card?.id ?? 0,
        topic_id: topic.id,
        body_en: data.body_en,
        body_bn: data.body_bn,
        formula: data.formula,
        image: data.remove_image ? null : (topic.card?.image ?? null),
        video: topic.video ?? null,
    };

    return (
        <div className="mt-2 mb-4 grid gap-3 rounded-xl border border-line p-3 lg:grid-cols-2">
            <div className="space-y-2 text-sm">
                <label className="block">
                    Bangla · বাংলা
                    <textarea
                        className="field mt-1"
                        rows={4}
                        value={data.body_bn}
                        onChange={(e) => setData('body_bn', e.target.value)}
                    />
                </label>
                <label className="block">
                    English
                    <textarea
                        className="field mt-1"
                        rows={4}
                        value={data.body_en}
                        onChange={(e) => setData('body_en', e.target.value)}
                    />
                </label>
                <label className="block">
                    Key formula in LaTeX, such as v = u + at
                    <input
                        className="field mt-1"
                        value={data.formula}
                        onChange={(e) => setData('formula', e.target.value)}
                    />
                </label>
                <label className="block">
                    Picture (optional)
                    <input
                        type="file"
                        accept="image/png,image/jpeg,image/webp,image/gif"
                        className="field mt-1"
                        onChange={(e) => setData('image', e.target.files?.[0] ?? null)}
                    />
                </label>
                {topic.card?.image && (
                    <label className="flex items-center gap-2 text-xs text-mute">
                        <input
                            type="checkbox"
                            checked={data.remove_image}
                            onChange={(e) => setData('remove_image', e.target.checked)}
                        />
                        Remove the picture
                    </label>
                )}
                <Errors errors={errors} />
                <div className="flex gap-2">
                    <button
                        className="btn-pri py-1.5"
                        disabled={form.processing}
                        onClick={() =>
                            form.post(`/admin/topics/${topic.id}/card`, {
                                forceFormData: true,
                                preserveScroll: true,
                                onSuccess: onDone,
                            })
                        }
                    >
                        Save card
                    </button>
                    {topic.card && (
                        <button
                            className="btn-soft py-1.5 text-bad"
                            onClick={() => {
                                if (window.confirm('Remove this concept card?'))
                                    router.delete(`/admin/topics/${topic.id}/card`, {
                                        preserveScroll: true,
                                        onSuccess: onDone,
                                    });
                            }}
                        >
                            Remove card
                        </button>
                    )}
                </div>
            </div>
            <div>
                <p className="mb-1 text-xs text-mute">Preview: what students see</p>
                <ConceptCard card={preview} title={topic.name} />
            </div>
        </div>
    );
}

function VideoEditor({ topic, onDone }: { topic: Topic; onDone: () => void }) {
    const { videoMB } = usePage<{ videoMB: number }>().props;
    const form = useForm<{ video_url: string; file: File | null }>({
        video_url: topic.video_url ?? '',
        file: null,
    });
    const { data, setData, errors } = form;

    return (
        <div className="mt-2 mb-4 grid gap-3 rounded-xl border border-line p-3 lg:grid-cols-2">
            <div className="space-y-2 text-sm">
                <p className="text-xs text-mute">
                    A short explainer students see under the concept card. Paste a YouTube link, or upload an MP4 or
                    WebM file up to {videoMB} MB. An upload replaces a link, and a link replaces an upload.
                </p>
                <label className="block">
                    YouTube link
                    <input
                        className="field mt-1"
                        placeholder="https://youtu.be/…"
                        value={data.video_url}
                        onChange={(e) => setData('video_url', e.target.value)}
                    />
                </label>
                <label className="block">
                    Or upload a video
                    <input
                        type="file"
                        accept="video/mp4,video/webm"
                        className="field mt-1"
                        onChange={(e) => setData('file', e.target.files?.[0] ?? null)}
                    />
                </label>
                <Errors errors={errors} />
                <div className="flex gap-2">
                    <button
                        className="btn-pri py-1.5"
                        disabled={form.processing || (!data.video_url && !data.file)}
                        onClick={() =>
                            form.post(`/admin/topics/${topic.id}/video`, {
                                forceFormData: true,
                                preserveScroll: true,
                                onSuccess: onDone,
                            })
                        }
                    >
                        {form.progress ? `Uploading ${form.progress.percentage ?? 0}%` : 'Save video'}
                    </button>
                    {topic.video && (
                        <button
                            className="btn-soft py-1.5 text-bad"
                            onClick={() => {
                                if (window.confirm('Remove this video?'))
                                    router.delete(`/admin/topics/${topic.id}/video`, {
                                        preserveScroll: true,
                                        onSuccess: onDone,
                                    });
                            }}
                        >
                            Remove video
                        </button>
                    )}
                </div>
            </div>
            <div>
                <p className="mb-1 text-xs text-mute">What students see now</p>
                {topic.video ? (
                    <VideoExplainer video={topic.video} />
                ) : (
                    <p className="text-sm text-mute">No video yet.</p>
                )}
                {!topic.card && (
                    <p className="mt-2 text-xs text-warn">
                        Students see the video under the topic’s concept card, so add a card too.
                    </p>
                )}
            </div>
        </div>
    );
}

function Errors({ errors }: { errors: Record<string, string | undefined> }) {
    const list = Object.values(errors).filter(Boolean);
    if (list.length === 0) return null;

    return (
        <ul className="text-sm text-bad">
            {list.map((e) => (
                <li key={e}>{e}</li>
            ))}
        </ul>
    );
}
