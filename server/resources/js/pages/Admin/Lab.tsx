import { Link, useForm } from '@inertiajs/react';
import { useState } from 'react';
import type { LabStage } from '@/lab/engine';
import AdminLayout from '@/layouts/AdminLayout';

type Pair = [string, string];

interface LabSettings {
    who: 'everyone' | 'paid' | 'off';
    free_per_day: number;
    plus_per_day: number;
    visitors: boolean;
    visitors_per_day: number;
    readings: number;
    subjects: { key: string; on: boolean; tracks: string[]; free_per_day: number; plus_per_day: number }[];
}

interface Item {
    id: ID;
    kind: 'substance' | 'mixture' | 'part' | 'viva' | 'guide';
    key: string;
    formula: string | null;
    texts: Record<string, Pair>;
    look: { result?: 'react' | 'slow' | 'none' };
    ssc: boolean;
    featured: boolean;
    on: boolean;
    checked_at: string | null;
    checked_name: string;
}

interface Experiment {
    id: ID;
    key: string;
    subject: string;
    name: Pair;
    stages: LabStage[];
    on: boolean;
    items: Item[];
}

interface Group {
    slug: string;
    name: string;
    level: string;
}

const stageNames: [LabStage, string][] = [
    ['ssc', 'SSC'],
    ['hsc', 'HSC'],
    ['adm', 'Admission'],
];

const textNames: Record<string, string> = {
    name: 'Name',
    see: 'What students see',
    why: 'Why it happens',
    type: 'Type of reaction',
    before: 'Before it is lit',
    danger: 'Safety warning',
    about: 'What it is',
    more: 'More for HSC and admission',
    answer: 'Answer',
    theory: 'Theory',
    steps: 'Steps, one on each line',
    care: 'Take care',
};

const results = { react: 'Reacts', slow: 'Very slow', none: 'No reaction' };

function Limit({
    label,
    value,
    min = 0,
    max = 1000,
    onChange,
}: {
    label: string;
    value: number;
    min?: number;
    max?: number;
    onChange: (value: number) => void;
}) {
    return (
        <label className="block text-sm">
            <span className="font-medium">{label}</span>
            <input
                type="number"
                min={min}
                max={max}
                className="field mt-1"
                value={value}
                onChange={(e) => onChange(Number(e.target.value))}
            />
        </label>
    );
}

function Tick({ label, checked, onChange }: { label: string; checked: boolean; onChange: (on: boolean) => void }) {
    return (
        <label className="flex min-h-11 items-center gap-2 text-sm font-medium">
            <input type="checkbox" checked={checked} onChange={(e) => onChange(e.target.checked)} />
            {label}
        </label>
    );
}

function Settings({ lab, names, groups }: { lab: LabSettings; names: Record<string, Pair>; groups: Group[] }) {
    const form = useForm(lab);
    const { data } = form;
    const errors = form.errors as Record<string, string | undefined>;
    const subject = (key: string, change: Partial<LabSettings['subjects'][number]>) =>
        form.setData(
            'subjects',
            data.subjects.map((s) => (s.key === key ? { ...s, ...change } : s)),
        );

    return (
        <form
            className="space-y-5"
            onSubmit={(e) => {
                e.preventDefault();
                form.put('/admin/lab', { preserveScroll: true, onSuccess: () => form.setDefaults() });
            }}
        >
            <section className="card p-5" aria-labelledby="who">
                <h2 id="who" className="text-lg font-semibold">
                    Who can practise, and how often
                </h2>
                <p className="mt-1 mb-4 text-sm text-mute">
                    One practice is one finished try: one mix, one timed swing, one full table of readings or one
                    answered question. Looking around is always free. 0 is no limit. The count starts again at midnight.
                </p>
                <div className="grid gap-4 sm:grid-cols-3">
                    <label className="block text-sm">
                        <span className="font-medium">The lab is</span>
                        <select
                            className="field mt-1"
                            value={data.who}
                            onChange={(e) => form.setData('who', e.target.value as LabSettings['who'])}
                        >
                            <option value="off">Off for everyone</option>
                            <option value="everyone">Open to everyone</option>
                            <option value="paid">Only with Plus</option>
                        </select>
                    </label>
                    <Limit
                        label="Free practices a day, all subjects"
                        value={data.free_per_day}
                        onChange={(value) => form.setData('free_per_day', value)}
                    />
                    <Limit
                        label="Plus practices a day, all subjects"
                        value={data.plus_per_day}
                        onChange={(value) => form.setData('plus_per_day', value)}
                    />
                </div>
                <div className="mt-5 grid items-start gap-4 border-t border-line pt-4 sm:grid-cols-3">
                    <div className="sm:col-span-2">
                        <Tick
                            label="Let people without an account practise"
                            checked={data.visitors}
                            onChange={(visitors) => form.setData('visitors', visitors)}
                        />
                        <p className="text-sm text-mute">
                            {data.who === 'everyone'
                                ? 'The front page and the public menu show the lab. After the limit, it asks people to make an account.'
                                : 'Works only while the lab is open to everyone. Until then the front page does not show the lab.'}
                        </p>
                    </div>
                    {data.visitors && (
                        <Limit
                            label="Practices a day without an account"
                            min={1}
                            max={100}
                            value={data.visitors_per_day}
                            onChange={(value) => form.setData('visitors_per_day', value)}
                        />
                    )}
                </div>
            </section>

            <section className="card p-5" aria-labelledby="measuring">
                <h2 id="measuring" className="text-lg font-semibold">
                    Measuring
                </h2>
                <p className="mt-1 mb-4 text-sm text-mute">
                    In experiments such as Ohm’s law, students read the instrument and write each reading in a table.
                    The lab gives the graph and the result after this many readings.
                </p>
                <div className="grid gap-4 sm:grid-cols-3">
                    <Limit
                        label="Readings for a result"
                        min={3}
                        max={10}
                        value={data.readings}
                        onChange={(value) => form.setData('readings', value)}
                    />
                </div>
            </section>

            <section aria-labelledby="subjects">
                <h2 id="subjects" className="text-lg font-semibold">
                    Subjects
                </h2>
                <p className="mt-1 mb-3 text-sm text-mute">
                    A practice counts for the whole lab and for its subject. The smaller limit stops the student.
                </p>
                <div className="grid items-start gap-4 lg:grid-cols-2">
                    {data.subjects.map((s) => (
                        <fieldset key={s.key} className="card min-w-0 space-y-3 p-5">
                            <legend className="sr-only">{names[s.key][0]}</legend>
                            <div className="flex items-center justify-between gap-3">
                                <h3 className="font-semibold">
                                    {names[s.key][0]}{' '}
                                    <span lang="bn" className="font-normal text-mute">
                                        {names[s.key][1]}
                                    </span>
                                </h3>
                                <Tick label="On" checked={s.on} onChange={(on) => subject(s.key, { on })} />
                            </div>
                            {!s.on && <p className="text-sm text-mute">Students do not see this subject.</p>}
                            <div className="grid grid-cols-2 gap-3">
                                <Limit
                                    label="Free a day"
                                    value={s.free_per_day}
                                    onChange={(free_per_day) => subject(s.key, { free_per_day })}
                                />
                                <Limit
                                    label="Plus a day"
                                    value={s.plus_per_day}
                                    onChange={(plus_per_day) => subject(s.key, { plus_per_day })}
                                />
                            </div>
                            <details>
                                <summary className="text-sm font-medium text-pri">
                                    Groups that see it ({s.tracks.length})
                                </summary>
                                <div className="mt-2 grid gap-x-4 sm:grid-cols-2">
                                    {groups.map((g) => (
                                        <Tick
                                            key={g.slug}
                                            label={`${g.level}: ${g.name}`}
                                            checked={s.tracks.includes(g.slug)}
                                            onChange={(on) =>
                                                subject(s.key, {
                                                    tracks: on
                                                        ? [...s.tracks, g.slug]
                                                        : s.tracks.filter((slug) => slug !== g.slug),
                                                })
                                            }
                                        />
                                    ))}
                                </div>
                            </details>
                        </fieldset>
                    ))}
                </div>
            </section>

            <div
                data-bottom-bar
                className="sticky bottom-[calc(var(--tabbar)+0.75rem)] z-10 flex flex-wrap items-center gap-3 rounded-2xl border border-line bg-card p-3 shadow-[0_8px_24px_rgb(0_0_0/.14)]"
            >
                <button className="btn-pri" disabled={form.processing || !form.isDirty}>
                    Save settings
                </button>
                <span className="text-sm text-mute" role="status">
                    {Object.values(errors)[0] ??
                        (form.isDirty ? 'You have changes that are not saved.' : 'Everything is saved.')}
                </span>
            </div>
        </form>
    );
}

function ExperimentForm({ experiment }: { experiment: Experiment }) {
    const form = useForm({
        name_en: experiment.name[0],
        name_bn: experiment.name[1],
        stages: experiment.stages,
        on: experiment.on,
    });
    const { data, errors } = form;

    return (
        <form
            className="space-y-3"
            onSubmit={(e) => {
                e.preventDefault();
                form.put(`/admin/lab/experiments/${experiment.id}`, {
                    preserveScroll: true,
                    onSuccess: () => form.setDefaults(),
                });
            }}
        >
            <div className="grid gap-3 sm:grid-cols-2">
                <label className="block text-sm">
                    <span className="font-medium">Name in English</span>
                    <input
                        className="field mt-1"
                        value={data.name_en}
                        onChange={(e) => form.setData('name_en', e.target.value)}
                    />
                </label>
                <label className="block text-sm">
                    <span className="font-medium">Name in Bangla</span>
                    <input
                        lang="bn"
                        className="field mt-1"
                        value={data.name_bn}
                        onChange={(e) => form.setData('name_bn', e.target.value)}
                    />
                </label>
            </div>
            <div className="flex flex-wrap items-center gap-x-5 gap-y-1">
                <Tick label="On" checked={data.on} onChange={(on) => form.setData('on', on)} />
                {stageNames.map(([key, name]) => (
                    <Tick
                        key={key}
                        label={`${name} students see it`}
                        checked={data.stages.includes(key)}
                        onChange={(on) =>
                            form.setData('stages', on ? [...data.stages, key] : data.stages.filter((s) => s !== key))
                        }
                    />
                ))}
                <button className="btn-soft ml-auto" disabled={form.processing || !form.isDirty}>
                    Save experiment
                </button>
            </div>
            {Object.values(errors).length > 0 && (
                <p className="text-sm text-bad" role="alert">
                    {Object.values(errors)[0]}
                </p>
            )}
        </form>
    );
}

function ItemForm({ item }: { item: Item }) {
    const form = useForm({
        formula: item.formula ?? '',
        texts: item.texts,
        ssc: item.ssc,
        featured: item.featured,
        on: item.on,
        checked: item.checked_at !== null,
    });
    const { data } = form;
    const errors = form.errors as Record<string, string | undefined>;
    const label = (name: string) => (name === 'name' && item.kind === 'viva' ? 'Question' : (textNames[name] ?? name));
    const write = (name: string, at: 0 | 1, value: string) => {
        const pair: Pair = [...data.texts[name]];
        pair[at] = value;
        form.setData('texts', { ...data.texts, [name]: pair });
    };

    return (
        <form
            className="space-y-3 border-t border-line p-4"
            onSubmit={(e) => {
                e.preventDefault();
                form.put(`/admin/lab/items/${item.id}`, { preserveScroll: true, onSuccess: () => form.setDefaults() });
            }}
        >
            {item.formula !== null && (
                <label className="block text-sm">
                    <span className="font-medium">
                        {item.kind === 'mixture' ? 'Equation, such as 2H2 + O2 -> 2H2O' : 'Formula'}
                    </span>
                    <input
                        className="field mt-1 font-mono"
                        value={data.formula}
                        aria-invalid={!!errors.formula}
                        onChange={(e) => form.setData('formula', e.target.value)}
                    />
                    {errors.formula && <span className="mt-1 block text-xs text-bad">{errors.formula}</span>}
                </label>
            )}
            {Object.keys(item.texts).map((name) => (
                <div key={name}>
                    <p className="text-sm font-medium">{label(name)}</p>
                    <div className="mt-1 grid gap-2 sm:grid-cols-2">
                        {([0, 1] as const).map((at) => (
                            <textarea
                                key={at}
                                lang={at ? 'bn' : 'en'}
                                aria-label={`${label(name)}, ${at ? 'Bangla' : 'English'}`}
                                rows={name === 'name' || name === 'type' ? 1 : name === 'steps' ? 7 : 3}
                                className="field"
                                value={data.texts[name][at]}
                                onChange={(e) => write(name, at, e.target.value)}
                            />
                        ))}
                    </div>
                    {errors[`texts.${name}`] && <p className="mt-1 text-xs text-bad">{errors[`texts.${name}`]}</p>}
                </div>
            ))}
            <div className="flex flex-wrap items-center gap-x-5 gap-y-1">
                <Tick label="On" checked={data.on} onChange={(on) => form.setData('on', on)} />
                {item.kind !== 'guide' && (
                    <Tick label="SSC students see it" checked={data.ssc} onChange={(ssc) => form.setData('ssc', ssc)} />
                )}
                {item.kind === 'mixture' && (
                    <Tick
                        label="Suggest it first"
                        checked={data.featured}
                        onChange={(featured) => form.setData('featured', featured)}
                    />
                )}
                <Tick
                    label="A teacher checked this"
                    checked={data.checked}
                    onChange={(checked) => form.setData('checked', checked)}
                />
                <button className="btn-pri ml-auto" disabled={form.processing || !form.isDirty}>
                    Save
                </button>
            </div>
        </form>
    );
}

/** What an experiment says, one row each; only the open row draws its form. */
function Items({ items }: { items: Item[] }) {
    const [open, setOpen] = useState<ID | null>(null);
    const [waiting, setWaiting] = useState(false);
    const [search, setSearch] = useState('');
    const names = new Map(items.filter((i) => i.kind === 'substance').map((i) => [i.key, i.texts.name[0]]));
    const title = (item: Item) =>
        item.kind === 'mixture'
            ? item.key
                  .split('+')
                  .map((key) => names.get(key) ?? key)
                  .join(' + ')
            : item.texts.name[0];
    const checked = items.filter((i) => i.checked_at).length;
    const typed = search.trim().toLowerCase();
    const shown = items.filter(
        (i) =>
            (!waiting || !i.checked_at || i.id === open) &&
            `${title(i)} ${i.key} ${i.formula ?? ''}`.toLowerCase().includes(typed),
    );

    return (
        <div className="mt-4 border-t border-line pt-4">
            <div className="flex flex-wrap items-center gap-3">
                <p className="text-sm font-medium">
                    {checked} of {items.length} checked by a teacher
                </p>
                <input
                    type="search"
                    className="field sm:max-w-60"
                    placeholder="Find, such as copper"
                    aria-label="Find a result"
                    value={search}
                    onChange={(e) => setSearch(e.target.value)}
                />
                <Tick label="Only those not checked" checked={waiting} onChange={setWaiting} />
            </div>
            <ul className="mt-3 max-h-[36rem] divide-y divide-line overflow-y-auto rounded-xl border border-line">
                {shown.map((item) => (
                    <li key={item.id}>
                        <button
                            type="button"
                            aria-expanded={open === item.id}
                            onClick={() => setOpen(open === item.id ? null : item.id)}
                            className="flex min-h-11 w-full flex-wrap items-center gap-2 px-4 py-2 text-left text-sm hover:bg-pri-soft/60"
                        >
                            <span className="min-w-0 flex-1 font-medium">{title(item)}</span>
                            {item.kind === 'viva' && <span className="chip bg-line text-mute">Viva</span>}
                            {!item.on && <span className="chip bg-bad-soft text-bad">Off</span>}
                            {item.look.result && (
                                <span className="chip bg-line text-mute">{results[item.look.result]}</span>
                            )}
                            {item.checked_at ? (
                                <span className="chip bg-ok-soft text-ok">Checked: {item.checked_name || 'staff'}</span>
                            ) : (
                                <span className="chip bg-warn-soft text-warn">Not checked</span>
                            )}
                        </button>
                        {open === item.id && <ItemForm item={item} />}
                    </li>
                ))}
                {shown.length === 0 && <li className="p-4 text-sm text-mute">Nothing here.</li>}
            </ul>
        </div>
    );
}

export default function Lab({
    lab,
    names,
    experiments,
    groups,
}: {
    lab: LabSettings;
    names: Record<string, Pair>;
    experiments: Experiment[];
    groups: Group[];
}) {
    return (
        <AdminLayout title="Science lab">
            <div className="mb-5 flex flex-wrap items-start justify-between gap-3">
                <div>
                    <h1 className="font-display text-3xl font-bold">Science lab</h1>
                    <p className="mt-1 max-w-2xl text-mute">
                        3D experiments for science students. Have a teacher check the results before you open the lab.
                    </p>
                </div>
                <Link href="/admin/lab/preview" className="btn-soft">
                    Try the lab
                </Link>
            </div>
            <Settings lab={lab} names={names} groups={groups} />
            <section className="mt-8" aria-labelledby="experiments">
                <h2 id="experiments" className="text-lg font-semibold">
                    Experiments
                </h2>
                <p className="mt-1 mb-3 text-sm text-mute">
                    Turn one off, choose who sees it, or correct what it says. The app gets changes the next time it is
                    online.
                </p>
                <div className="space-y-4">
                    {experiments.map((e) => (
                        <article key={e.id} className="card p-5" aria-label={e.name[0]}>
                            <p className="mb-2 text-xs font-medium text-mute">{names[e.subject][0]}</p>
                            <ExperimentForm experiment={e} />
                            {e.items.length > 0 && <Items items={e.items} />}
                        </article>
                    ))}
                </div>
            </section>
        </AdminLayout>
    );
}
