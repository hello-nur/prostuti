import { router, useForm } from '@inertiajs/react';
import { useState } from 'react';
import type { PaperLink, Track } from '@/types';

type Fields = Omit<PaperLink, 'id'>;

const blank: Fields = {
    level: 'ssc',
    tracks: [],
    subject_en: '',
    subject_bn: '',
    year: new Date().getFullYear(),
    mcq_boards: [],
    cq_boards: [],
    source_name: '',
    link: '',
    hidden: false,
};

const boardList = (boards: string[], all: string[]) =>
    boards.length === 0 ? 'none' : all.every((b) => boards.includes(b)) ? 'all nine boards' : boards.join(', ');

/** Staff add, correct and hide the links to past board papers on other sites. */
export default function PaperLinksAdmin({
    papers,
    tracks,
    boards,
}: {
    papers: PaperLink[];
    tracks: Track[];
    boards: string[];
}) {
    const [editing, setEditing] = useState<PaperLink | 'new' | null>(null);
    const [level, setLevel] = useState<'ssc' | 'hsc'>('ssc');
    const [year, setYear] = useState(0);
    const years = [...new Set(papers.map((p) => p.year))];
    const shown = papers.filter((p) => p.level === level && p.year === (year || years[0]));

    return (
        <section className="mt-8">
            <h2 className="text-lg font-bold">Past papers on other sites · অন্য সাইটের বোর্ড প্রশ্ন</h2>
            <p className="mt-1 text-sm text-mute">
                Students see these under Questions and answers, with the name of the site. Add a page only after you
                have opened it and seen its board, year and subject.
            </p>
            <div className="mt-3 flex flex-wrap items-center gap-2">
                <select
                    className="field w-auto"
                    aria-label="Class"
                    value={level}
                    onChange={(e) => setLevel(e.target.value as 'ssc' | 'hsc')}
                >
                    <option value="ssc">SSC</option>
                    <option value="hsc">HSC</option>
                </select>
                <select
                    className="field w-auto"
                    aria-label="Year"
                    value={year || years[0]}
                    onChange={(e) => setYear(Number(e.target.value))}
                >
                    {years.map((y) => (
                        <option key={y}>{y}</option>
                    ))}
                </select>
                <button className="btn-pri" onClick={() => setEditing('new')}>
                    Add papers
                </button>
            </div>
            {editing === 'new' && (
                <PaperForm tracks={tracks} boards={boards} fields={blank} onDone={() => setEditing(null)} />
            )}
            <ul className="card mt-3 divide-y divide-line text-sm">
                {shown.length === 0 && <li className="p-4 text-mute">No papers for this class and year yet.</li>}
                {shown.map((p) => (
                    <li key={p.id} className="p-3">
                        <div className="flex flex-wrap items-center gap-2">
                            <span className={`min-w-0 basis-full sm:flex-1 sm:basis-0 ${p.hidden ? 'text-mute' : ''}`}>
                                <a
                                    href={p.link}
                                    target="_blank"
                                    rel="noreferrer"
                                    className="font-medium hover:underline"
                                >
                                    {p.subject_en} · {p.subject_bn}
                                </a>
                                <span className="block text-xs text-mute">
                                    Multiple choice: {boardList(p.mcq_boards, boards)} · Written:{' '}
                                    {boardList(p.cq_boards, boards)} · {p.source_name}
                                    {p.hidden && ' · hidden'}
                                </span>
                            </span>
                            <button
                                className="btn-soft px-3 py-1.5"
                                onClick={() => setEditing(editing === p ? null : p)}
                            >
                                Edit
                            </button>
                            <button
                                className="btn-soft px-3 py-1.5"
                                onClick={() =>
                                    router.put(
                                        `/admin/official/papers/${p.id}`,
                                        { ...p, hidden: !p.hidden },
                                        { preserveScroll: true },
                                    )
                                }
                            >
                                {p.hidden ? 'Show' : 'Hide'}
                            </button>
                        </div>
                        {editing === p && (
                            <PaperForm
                                id={p.id}
                                tracks={tracks}
                                boards={boards}
                                fields={p}
                                onDone={() => setEditing(null)}
                            />
                        )}
                    </li>
                ))}
            </ul>
        </section>
    );
}

function PaperForm({
    id,
    fields,
    tracks,
    boards,
    onDone,
}: {
    id?: number;
    fields: Fields;
    tracks: Track[];
    boards: string[];
    onDone: () => void;
}) {
    const { data, setData, errors, processing, post, put } = useForm<Fields>(fields);
    const text = (name: 'subject_en' | 'subject_bn' | 'source_name' | 'link', label: string) => (
        <label className="block">
            <span className="label">{label}</span>
            <input className="field" value={data[name]} onChange={(e) => setData(name, e.target.value)} />
        </label>
    );
    const choices = (name: 'tracks' | 'mcq_boards' | 'cq_boards', label: string, options: [string, string][]) => (
        <fieldset className="sm:col-span-2">
            <legend className="label">{label}</legend>
            <div className="flex flex-wrap gap-x-4 gap-y-2">
                {options.map(([value, shown]) => (
                    <label key={value} className="flex items-center gap-2">
                        <input
                            type="checkbox"
                            checked={data[name].includes(value)}
                            onChange={(e) =>
                                setData(
                                    name,
                                    e.target.checked
                                        ? [...data[name], value]
                                        : data[name].filter((chosen) => chosen !== value),
                                )
                            }
                        />
                        {shown}
                    </label>
                ))}
            </div>
        </fieldset>
    );
    const boardOptions = ['All boards', 'Some boards', ...boards].map((b): [string, string] => [
        b,
        b === 'All boards' ? 'One paper for all boards' : b === 'Some boards' ? 'Boards not noted yet' : b,
    ]);

    return (
        <form
            className="card mt-3 grid gap-3 p-4 text-sm sm:grid-cols-2"
            onSubmit={(e) => {
                e.preventDefault();
                const options = { preserveScroll: true, onSuccess: onDone };
                if (id) put(`/admin/official/papers/${id}`, options);
                else post('/admin/official/papers', options);
            }}
        >
            <label className="block">
                <span className="label">Class</span>
                <select
                    className="field"
                    value={data.level}
                    onChange={(e) => setData({ ...data, level: e.target.value as Fields['level'], tracks: [] })}
                >
                    <option value="ssc">SSC</option>
                    <option value="hsc">HSC</option>
                </select>
            </label>
            <label className="block">
                <span className="label">Year</span>
                <input
                    type="number"
                    className="field"
                    value={data.year}
                    onChange={(e) => setData('year', Number(e.target.value))}
                />
            </label>
            {text('subject_en', 'Subject and paper in English')}
            {text('subject_bn', 'Subject and paper in Bangla')}
            {text('source_name', 'Name of the site (students see this)')}
            {text('link', 'Link to the page')}
            {choices(
                'tracks',
                'Groups (none chosen: every group)',
                tracks.filter((t) => t.slug.startsWith(`${data.level}-`)).map((t) => [t.slug, t.name_en]),
            )}
            {choices('mcq_boards', 'Boards with the multiple-choice paper', boardOptions)}
            {choices('cq_boards', 'Boards with the written paper', boardOptions)}
            {Object.keys(errors).length > 0 && (
                <ul className="text-bad sm:col-span-2">
                    {Object.entries(errors).map(([field, message]) => (
                        <li key={field}>{message}</li>
                    ))}
                </ul>
            )}
            <div className="flex gap-2 sm:col-span-2">
                <button className="btn-pri" disabled={processing}>
                    Save
                </button>
                <button type="button" className="btn-soft" onClick={onDone}>
                    Cancel
                </button>
            </div>
        </form>
    );
}
