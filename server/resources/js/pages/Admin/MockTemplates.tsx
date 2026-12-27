import { router, useForm } from '@inertiajs/react';
import { useMemo, useState } from 'react';
import AdminLayout from '@/layouts/AdminLayout';
import type { MockTemplate, Subject, TemplatePart, Track } from '@/types';

type Link = { track_id: number; subject_id: number };

const blank = {
    track_id: 0,
    name_en: '',
    name_bn: '',
    duration_minutes: 60,
    negative_mark: 0.25,
    distribution: [] as TemplatePart[],
    active: true,
    sort: 0,
};

const total = (parts: TemplatePart[]) => parts.reduce((n, p) => n + (p.count || 0), 0);

export default function MockTemplates({
    templates,
    tracks,
    subjects,
    links,
}: {
    templates: MockTemplate[];
    tracks: Track[];
    subjects: Subject[];
    links: Link[];
}) {
    const [editing, setEditing] = useState<MockTemplate | null>(null);
    const subjectName = useMemo(() => new Map(subjects.map((s) => [s.id, s.name_en])), [subjects]);

    return (
        <AdminLayout title="Mock test patterns">
            <h1 className="text-2xl font-bold">Mock test patterns · মডেল টেস্টের ছক</h1>
            <p className="mt-1 text-sm text-mute">
                Ready-made mock tests that match a real paper, such as the BCS preliminary. Students see the active ones
                for their group on the new mock test page and in the app. A change applies to new mock tests only.
            </p>

            <div className="mt-4 grid gap-6 xl:grid-cols-[480px_minmax(0,1fr)]">
                <TemplateForm
                    key={editing?.id ?? 'new'}
                    template={editing}
                    tracks={tracks}
                    subjects={subjects}
                    links={links}
                    onDone={() => setEditing(null)}
                />
                <ul className="space-y-3">
                    {templates.length === 0 && <li className="card p-5 text-sm text-mute">No templates yet.</li>}
                    {templates.map((t) => (
                        <li key={t.id} className="card p-4">
                            <div className="flex flex-wrap items-center gap-2 text-xs text-mute">
                                <span className={`chip ${t.active ? 'bg-ok-soft text-ok' : 'bg-line text-mute'}`}>
                                    {t.active ? 'Active' : 'Hidden'}
                                </span>
                                <span>{t.track ? t.track.name_en : 'Every group'}</span>
                                <span>· order {t.sort}</span>
                            </div>
                            <h2 className="mt-2 font-semibold">{t.name_en}</h2>
                            <p className="text-sm text-mute">{t.name_bn}</p>
                            <p className="mt-1 text-sm">
                                {total(t.distribution)} questions · {t.duration_minutes} minutes ·{' '}
                                {t.negative_mark ? `−${t.negative_mark} per wrong answer` : 'no negative marking'}
                            </p>
                            <p className="mt-1 text-xs text-mute">
                                {t.distribution
                                    .map(
                                        (p) =>
                                            `${subjectName.get(p.subject_id) ?? 'Removed subject'} ${p.count}${p.chapter_ids?.length ? ` (${p.chapter_ids.length} chapters)` : ''}`,
                                    )
                                    .join(' · ')}
                            </p>
                            <div className="mt-3 flex gap-2">
                                <button className="btn-soft py-1.5" onClick={() => setEditing(t)}>
                                    Edit
                                </button>
                                <button
                                    className="btn-soft py-1.5 text-bad"
                                    onClick={() => {
                                        if (window.confirm(`Delete “${t.name_en}”? Tests already taken are kept.`))
                                            router.delete(`/admin/mock-templates/${t.id}`, { preserveScroll: true });
                                    }}
                                >
                                    Delete
                                </button>
                            </div>
                        </li>
                    ))}
                </ul>
            </div>
        </AdminLayout>
    );
}

function TemplateForm({
    template,
    tracks,
    subjects,
    links,
    onDone,
}: {
    template: MockTemplate | null;
    tracks: Track[];
    subjects: Subject[];
    links: Link[];
    onDone: () => void;
}) {
    const form = useForm(
        template
            ? {
                  track_id: template.track_id ?? 0,
                  name_en: template.name_en,
                  name_bn: template.name_bn,
                  duration_minutes: template.duration_minutes,
                  negative_mark: template.negative_mark,
                  distribution: template.distribution.map((p) => ({ ...p })),
                  active: template.active,
                  sort: template.sort,
              }
            : { ...blank, distribution: [] as TemplatePart[] },
    );
    const { data, setData, errors } = form;

    // The group's own subjects come first, so a template for BCS lists the BCS subjects; others stay reachable.
    const ordered = useMemo(() => {
        const own = links.filter((l) => l.track_id === data.track_id).map((l) => l.subject_id);
        const first = own.map((id) => subjects.find((s) => s.id === id)).filter((s): s is Subject => !!s);
        return { own: first, rest: subjects.filter((s) => !own.includes(s.id)) };
    }, [links, subjects, data.track_id]);

    const setTrack = (id: number) => {
        const own = links.filter((l) => l.track_id === id).map((l) => ({ subject_id: l.subject_id, count: 0 }));
        setData({ ...data, track_id: id, distribution: data.distribution.length ? data.distribution : own });
    };
    const setPart = (i: number, part: Partial<TemplatePart>) =>
        setData(
            'distribution',
            data.distribution.map((p, k) => (k === i ? { ...p, ...part } : p)),
        );
    const used = data.distribution.map((p) => p.subject_id);
    const sum = total(data.distribution);
    const err = errors as Record<string, string | undefined>;

    return (
        <form
            className="card h-fit space-y-3 p-5"
            onSubmit={(e) => {
                e.preventDefault();
                const done = { preserveScroll: true, onSuccess: () => (template ? onDone() : form.reset()) };
                if (template) form.put(`/admin/mock-templates/${template.id}`, done);
                else form.post('/admin/mock-templates', done);
            }}
        >
            <h2 className="font-semibold">{template ? 'Edit template' : 'New template'}</h2>
            <label className="block text-sm font-medium">
                Group
                <select className="field mt-1" value={data.track_id} onChange={(e) => setTrack(Number(e.target.value))}>
                    <option value={0}>Every group</option>
                    {tracks.map((t) => (
                        <option key={t.id} value={t.id}>
                            {t.name_en}
                        </option>
                    ))}
                </select>
                {errors.track_id && <span className="text-xs text-bad">{errors.track_id}</span>}
            </label>
            <label className="block text-sm font-medium">
                Name (English)
                <input
                    className="field mt-1"
                    placeholder="BCS preliminary (200 marks)"
                    value={data.name_en}
                    onChange={(e) => setData('name_en', e.target.value)}
                />
                {errors.name_en && <span className="text-xs text-bad">{errors.name_en}</span>}
            </label>
            <label className="block text-sm font-medium">
                নাম (বাংলা)
                <input
                    className="field mt-1"
                    value={data.name_bn}
                    onChange={(e) => setData('name_bn', e.target.value)}
                />
                {errors.name_bn && <span className="text-xs text-bad">{errors.name_bn}</span>}
            </label>
            <div className="grid grid-cols-3 gap-3">
                <label className="block text-sm font-medium">
                    Minutes
                    <input
                        type="number"
                        className="field mt-1"
                        value={data.duration_minutes}
                        onChange={(e) => setData('duration_minutes', Number(e.target.value))}
                    />
                    {errors.duration_minutes && <span className="text-xs text-bad">{errors.duration_minutes}</span>}
                </label>
                <label className="block text-sm font-medium">
                    Negative mark
                    <input
                        type="number"
                        step={0.05}
                        className="field mt-1"
                        value={data.negative_mark}
                        onChange={(e) => setData('negative_mark', Number(e.target.value))}
                    />
                    {errors.negative_mark && <span className="text-xs text-bad">{errors.negative_mark}</span>}
                </label>
                <label className="block text-sm font-medium">
                    Order
                    <input
                        type="number"
                        className="field mt-1"
                        value={data.sort}
                        onChange={(e) => setData('sort', Number(e.target.value))}
                    />
                </label>
            </div>

            <div>
                <p className="label">Questions per subject</p>
                <ul className="space-y-2">
                    {data.distribution.map((p, i) => (
                        <li key={i} className="flex items-center gap-2">
                            <select
                                aria-label="Subject"
                                className="field flex-1"
                                value={p.subject_id}
                                onChange={(e) =>
                                    setPart(i, { subject_id: Number(e.target.value), chapter_ids: undefined })
                                }
                            >
                                <option value={0}>Choose a subject</option>
                                {[...ordered.own, ...ordered.rest].map((s) => (
                                    <option
                                        key={s.id}
                                        value={s.id}
                                        disabled={s.id !== p.subject_id && used.includes(s.id)}
                                    >
                                        {s.name_en}
                                    </option>
                                ))}
                            </select>
                            <input
                                aria-label="Questions"
                                type="number"
                                min={0}
                                className="field w-20"
                                value={p.count}
                                onChange={(e) => setPart(i, { count: Number(e.target.value) })}
                            />
                            <button
                                type="button"
                                className="btn-soft px-2 py-1.5 text-bad"
                                aria-label="Remove subject"
                                onClick={() =>
                                    setData(
                                        'distribution',
                                        data.distribution.filter((_, k) => k !== i),
                                    )
                                }
                            >
                                ×
                            </button>
                        </li>
                    ))}
                </ul>
                <button
                    type="button"
                    className="btn-soft mt-2 py-1.5"
                    onClick={() => setData('distribution', [...data.distribution, { subject_id: 0, count: 10 }])}
                >
                    Add subject
                </button>
                <p className="mt-2 text-sm">
                    Total: <b>{sum}</b> questions
                    <span className="text-mute"> · subjects left at 0 are skipped</span>
                </p>
                {err.distribution && <p className="text-xs text-bad">{err.distribution}</p>}
            </div>

            <label className="flex items-center gap-2 text-sm">
                <input type="checkbox" checked={data.active} onChange={(e) => setData('active', e.target.checked)} />
                Active (students can pick it)
            </label>
            <div className="flex gap-2">
                <button className="btn-pri" disabled={form.processing}>
                    Save template
                </button>
                {template && (
                    <button type="button" className="btn-soft" onClick={onDone}>
                        Cancel
                    </button>
                )}
            </div>
        </form>
    );
}
