import { siteName } from '@/lib/brand';
import { Link, router, useForm } from '@inertiajs/react';
import { useState } from 'react';
import type { AdmissionUnit } from '@/components/admission';
import AdminLayout from '@/layouts/AdminLayout';
import type { Track } from '@/types';

interface Paper {
    id: ID;
    session: string | null;
    title: string | null;
    questions: number | null;
    source_name: string;
    counted: number;
    link: string;
    hidden: boolean;
}
interface Unit extends AdmissionUnit {
    sort: number;
    active: boolean;
    papers?: Paper[];
}
interface SubjectChoice {
    slug: string;
    name_en: string;
    name_bn: string;
}

export default function Admission({
    units,
    subjects,
    tracks,
    ahead,
}: {
    units: Unit[];
    subjects: SubjectChoice[];
    tracks: Track[];
    ahead: Record<string, number>;
}) {
    const [query, setQuery] = useState('');
    const [adding, setAdding] = useState(false);
    const [open, setOpen] = useState<{ id: ID; part: 'edit' | 'papers' } | null>(null);
    const names = new Map(subjects.map((s) => [s.slug, s.name_en]));
    const shown = units.filter((u) =>
        `${u.institution} ${u.unit ?? ''} ${u.short} ${u.university} ${u.name}`
            .toLowerCase()
            .includes(query.trim().toLowerCase()),
    );
    const toggle = (id: ID, part: 'edit' | 'papers') =>
        setOpen(open?.id === id && open.part === part ? null : { id, part });

    return (
        <AdminLayout title="Admission units">
            <h1 className="text-2xl font-bold">Admission units · ভর্তির ইউনিট</h1>
            <p className="mt-1 text-sm text-mute">
                What HSC and admission students see at /admission, always in Bangla. Each unit has practice and a mock
                test from its subjects. A past paper whose questions are counted by chapter opens as a test from
                Prostuti&apos;s own questions, and shapes the likely questions. The links to other sites are for staff
                only. Add exam dates under{' '}
                <Link href="/admin/circulars" className="text-pri hover:underline">
                    Circulars
                </Link>{' '}
                and choose the unit there.
            </p>
            <div className="mt-4 flex flex-wrap gap-2">
                <input
                    type="search"
                    className="field max-w-xs"
                    placeholder="Find a unit"
                    aria-label="Find a unit"
                    value={query}
                    onChange={(e) => setQuery(e.target.value)}
                />
                <button type="button" className="btn-pri" aria-expanded={adding} onClick={() => setAdding(!adding)}>
                    {adding ? 'Cancel' : 'Add a unit'}
                </button>
            </div>
            {adding && (
                <div className="card mt-4 p-4">
                    <UnitForm subjects={subjects} tracks={tracks} onDone={() => setAdding(false)} />
                </div>
            )}

            <ul className="mt-6 space-y-3">
                {shown.map((u) => (
                    <li key={u.id} className="card p-4">
                        <div className="flex flex-wrap items-center gap-3">
                            <div className="min-w-0 flex-1 basis-60">
                                <h2 className="font-semibold">
                                    {u.short} {u.name}{' '}
                                    <span className={`chip ${u.active ? 'bg-ok-soft text-ok' : 'bg-line text-mute'}`}>
                                        {u.active ? 'Shown' : 'Hidden'}
                                    </span>
                                </h2>
                                <p className="text-sm text-mute">
                                    {u.subjects.map((s) => names.get(s) ?? s).join(', ')}
                                </p>
                                <p className="text-sm text-mute">
                                    {(u.papers ?? []).filter((p) => !p.hidden).length} past question links ·{' '}
                                    {ahead[u.id] ? 'exam date added' : 'no exam date ahead'}
                                </p>
                            </div>
                            <button
                                type="button"
                                className="btn-soft"
                                aria-expanded={open?.id === u.id && open.part === 'edit'}
                                onClick={() => toggle(u.id, 'edit')}
                            >
                                Edit
                            </button>
                            <button
                                type="button"
                                className="btn-soft"
                                aria-expanded={open?.id === u.id && open.part === 'papers'}
                                onClick={() => toggle(u.id, 'papers')}
                            >
                                Past questions
                            </button>
                        </div>
                        {open?.id === u.id && (
                            <div className="mt-4 border-t border-line pt-4">
                                {open.part === 'edit' ? (
                                    <UnitForm
                                        unit={u}
                                        subjects={subjects}
                                        tracks={tracks}
                                        onDone={() => setOpen(null)}
                                    />
                                ) : (
                                    <Papers unit={u} />
                                )}
                            </div>
                        )}
                    </li>
                ))}
                {shown.length === 0 && <li className="card p-6 text-center text-mute">No unit found.</li>}
            </ul>
        </AdminLayout>
    );
}

function Field({
    label,
    hint,
    error,
    children,
}: {
    label: string;
    hint?: string;
    error?: string;
    children: React.ReactNode;
}) {
    return (
        <label className="block">
            <span className="font-medium">{label}</span>
            {children}
            {hint && <span className="block text-xs text-mute">{hint}</span>}
            {error && <span className="block text-bad">{error}</span>}
        </label>
    );
}

const without = (split: Record<string, number>, slug: string) =>
    Object.fromEntries(Object.entries(split).filter(([key]) => key !== slug));

function UnitForm({
    unit,
    subjects,
    tracks,
    onDone,
}: {
    unit?: Unit;
    subjects: SubjectChoice[];
    tracks: Track[];
    onDone: () => void;
}) {
    const form = useForm({
        university: unit?.university ?? '',
        short: unit?.short ?? '',
        name: unit?.name ?? '',
        institution: unit?.institution ?? '',
        unit: unit?.unit ?? '',
        subjects: unit?.subjects ?? ([] as string[]),
        tracks: unit?.tracks ?? ([] as string[]),
        questions: unit?.questions ?? 60,
        minutes: unit?.minutes ?? 60,
        negative_mark: unit?.negative_mark ?? 0.25,
        split: unit?.split ?? ({} as Record<string, number>),
        link: unit?.link ?? '',
        sort: unit?.sort ?? 0,
        active: unit?.active ?? true,
    });
    const err = form.errors as Record<string, string | undefined>;
    const text = (
        key: 'university' | 'short' | 'name' | 'institution' | 'unit' | 'link',
        label: string,
        placeholder: string,
        hint?: string,
    ) => (
        <Field label={label} hint={hint} error={err[key]}>
            <input
                className="field mt-1"
                placeholder={placeholder}
                value={form.data[key]}
                onChange={(e) => form.setData(key, e.target.value)}
            />
        </Field>
    );
    const number = (key: 'questions' | 'minutes' | 'negative_mark' | 'sort', label: string, step = 1) => (
        <Field label={label} error={err[key]}>
            <input
                type="number"
                step={step}
                min={0}
                className="field mt-1"
                value={form.data[key]}
                onChange={(e) => form.setData(key, Number(e.target.value))}
            />
        </Field>
    );
    const ticks = (key: 'subjects' | 'tracks', label: string, choices: { slug: string; name: string }[]) => (
        <fieldset className="sm:col-span-2">
            <legend className="font-medium">{label}</legend>
            <div className="mt-1 grid gap-x-4 sm:grid-cols-2 lg:grid-cols-3">
                {choices.map((c) => (
                    <label key={c.slug} className="flex min-h-9 items-center gap-2">
                        <input
                            type="checkbox"
                            className="size-4 accent-[var(--color-pri)]"
                            checked={form.data[key].includes(c.slug)}
                            onChange={(e) =>
                                form.setData({
                                    ...form.data,
                                    [key]: e.target.checked
                                        ? [...form.data[key], c.slug]
                                        : form.data[key].filter((x) => x !== c.slug),
                                    split: without(form.data.split, c.slug),
                                })
                            }
                        />
                        {c.name}
                    </label>
                ))}
            </div>
            {err[key] && <span className="text-bad">{err[key]}</span>}
        </fieldset>
    );

    return (
        <form
            className="grid gap-3 text-sm sm:grid-cols-2"
            onSubmit={(e) => {
                e.preventDefault();
                const options = { preserveScroll: true, onSuccess: onDone };
                if (unit) form.put(`/admin/admission/${unit.id}`, options);
                else form.post('/admin/admission', options);
            }}
        >
            {text('university', 'University (Bangla)', 'ঢাকা বিশ্ববিদ্যালয়')}
            {text('short', 'Short name (Bangla)', 'ঢাবি')}
            {text('name', 'Unit name (Bangla)', 'A ইউনিট (বিজ্ঞান)')}
            {text('link', 'Official admission site', 'https://')}
            {text(
                'institution',
                'University code',
                'DU',
                `Past papers on ${siteName} with the same university and unit show here.`,
            )}
            {text('unit', 'Unit letter', 'A', 'Empty when the test has no units.')}
            {ticks(
                'subjects',
                'Subjects tested',
                subjects.map((s) => ({ slug: s.slug, name: s.name_en })),
            )}
            {ticks(
                'tracks',
                'Suits these groups',
                tracks.map((t) => ({ slug: t.slug, name: `${t.level?.name_en ?? ''} · ${t.name_en}` })),
            )}
            <fieldset className="sm:col-span-2">
                <legend className="font-medium">Questions of each subject in the real test</legend>
                <p className="text-mute">
                    Only when the circular says so. Leave all empty to share the questions evenly.
                </p>
                <div className="mt-2 grid gap-2 sm:grid-cols-2 lg:grid-cols-3">
                    {form.data.subjects.map((slug) => (
                        <label key={slug} className="flex items-center justify-between gap-2">
                            {subjects.find((s) => s.slug === slug)?.name_en ?? slug}
                            <input
                                type="number"
                                min={0}
                                className="field w-20"
                                value={form.data.split[slug] ?? ''}
                                onChange={(e) =>
                                    form.setData('split', {
                                        ...without(form.data.split, slug),
                                        ...(Number(e.target.value) > 0 ? { [slug]: Number(e.target.value) } : {}),
                                    })
                                }
                            />
                        </label>
                    ))}
                </div>
                {err.split && <span className="text-bad">{err.split}</span>}
            </fieldset>
            {number('questions', 'Mock test: questions at the start')}
            {number('minutes', 'Mock test: minutes')}
            {number('negative_mark', 'Mock test: marks cut for a wrong answer', 0.05)}
            {number('sort', 'Place in the list')}
            <label className="flex items-center gap-2">
                <input
                    type="checkbox"
                    className="size-4 accent-[var(--color-pri)]"
                    checked={form.data.active}
                    onChange={(e) => form.setData('active', e.target.checked)}
                />
                Show to students · শিক্ষার্থীদের দেখাও
            </label>
            <div className="flex justify-end gap-2">
                <button type="button" className="btn-soft" onClick={onDone}>
                    Cancel
                </button>
                <button className="btn-pri" disabled={form.processing}>
                    {unit ? 'Save' : 'Add unit'}
                </button>
            </div>
        </form>
    );
}

function Papers({ unit }: { unit: Unit }) {
    const [editing, setEditing] = useState<ID | null>(null);
    const [added, setAdded] = useState(0);
    const setHidden = (p: Paper) =>
        router.put(
            `/admin/admission/papers/${p.id}`,
            {
                session: p.session ?? '',
                title: p.title ?? '',
                questions: p.questions ?? 0,
                source_name: p.source_name,
                link: p.link,
                hidden: !p.hidden,
            },
            { preserveScroll: true },
        );

    return (
        <div className="text-sm">
            <ul className="divide-y divide-line">
                {(unit.papers ?? []).map((p) => (
                    <li key={p.id} className="py-2">
                        <div className="flex flex-wrap items-center gap-2">
                            <span className={`min-w-0 flex-1 basis-52 ${p.hidden ? 'text-mute line-through' : ''}`}>
                                <b>{[p.session, p.title].filter(Boolean).join(', ')}</b>
                                {p.questions ? ` · ${p.questions} questions` : ''} · {p.source_name} ·{' '}
                                {p.counted ? 'students see it' : 'not counted yet, students do not see it'}
                            </span>
                            <a href={p.link} target="_blank" rel="noopener noreferrer" className="px-2 text-pri">
                                Open ↗
                            </a>
                            <button
                                type="button"
                                className="btn-soft px-3 py-1.5"
                                onClick={() => setEditing(editing === p.id ? null : p.id)}
                            >
                                Edit
                            </button>
                            <button type="button" className="btn-soft px-3 py-1.5" onClick={() => setHidden(p)}>
                                {p.hidden ? 'Show' : 'Hide'}
                            </button>
                        </div>
                        {editing === p.id && <PaperForm unit={unit} paper={p} onDone={() => setEditing(null)} />}
                    </li>
                ))}
            </ul>
            <h3 className="mt-4 font-semibold">Add a link</h3>
            <PaperForm key={added} unit={unit} onDone={() => setAdded(added + 1)} />
        </div>
    );
}

function PaperForm({ unit, paper, onDone }: { unit: Unit; paper?: Paper; onDone: () => void }) {
    const form = useForm({
        session: paper?.session ?? '',
        title: paper?.title ?? '',
        questions: paper?.questions ?? 0,
        source_name: paper?.source_name ?? '',
        link: paper?.link ?? '',
        hidden: paper?.hidden ?? false,
    });
    const err = form.errors as Record<string, string | undefined>;
    const text = (key: 'session' | 'title' | 'source_name' | 'link', label: string, placeholder: string) => (
        <Field label={label} error={err[key]}>
            <input
                className="field mt-1"
                placeholder={placeholder}
                value={form.data[key]}
                onChange={(e) => form.setData(key, e.target.value)}
            />
        </Field>
    );

    return (
        <form
            className="mt-2 grid gap-3 sm:grid-cols-2"
            onSubmit={(e) => {
                e.preventDefault();
                const options = { preserveScroll: true, onSuccess: onDone };
                if (paper) form.put(`/admin/admission/papers/${paper.id}`, options);
                else form.post(`/admin/admission/${unit.id}/papers`, options);
            }}
        >
            {text('link', 'Address', 'https://')}
            {text('source_name', 'Name of the source', 'Admission Circular BD')}
            {text('session', 'Session, or empty for many years together', '2025-26')}
            {text('title', 'Extra words (Bangla)', 'শিফট ১')}
            <Field label="Number of questions, 0 if not known" error={err.questions}>
                <input
                    type="number"
                    min={0}
                    className="field mt-1"
                    value={form.data.questions}
                    onChange={(e) => form.setData('questions', Number(e.target.value))}
                />
            </Field>
            <div className="flex items-end justify-end">
                <button className="btn-pri" disabled={form.processing}>
                    {paper ? 'Save' : 'Add link'}
                </button>
            </div>
        </form>
    );
}
