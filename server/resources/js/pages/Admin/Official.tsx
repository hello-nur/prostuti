import { router, useForm } from '@inertiajs/react';
import { useState } from 'react';
import Pager from '@/components/Pager';
import PaperLinksAdmin from '@/components/PaperLinksAdmin';
import AdminLayout from '@/layouts/AdminLayout';
import type { OfficialItem, OfficialKind, OfficialSource, Paginated, PaperLink, Track } from '@/types';

interface Fields {
    name_en: string;
    name_bn: string;
    url: string;
    kind: '' | OfficialKind;
    collect: boolean;
    active: boolean;
    hide_guides: boolean;
}

const kinds: Record<OfficialKind, string> = { notice: 'Notice', routine: 'Exam routine', question: 'Question paper' };
const blank: Fields = { name_en: '', name_bn: '', url: '', kind: '', collect: true, active: true, hide_guides: true };

export default function Official({
    sources,
    items,
    papers,
    tracks,
    boards,
}: {
    sources: OfficialSource[];
    items: Paginated<OfficialItem>;
    papers: PaperLink[];
    tracks: Track[];
    boards: string[];
}) {
    const [editing, setEditing] = useState<OfficialSource | null>(null);

    return (
        <AdminLayout title="Board notices">
            <h1 className="text-2xl font-bold">Board notices · বোর্ডের নোটিশ</h1>
            <p className="mt-1 text-sm text-mute">
                The site reads these official pages every three hours and lists what students need under Board notices
                and routines. Office matters and lists of names are left out. Only titles and links are kept; files open
                on the official site.
            </p>

            <div className="mt-4 grid grid-cols-[minmax(0,1fr)] gap-6 xl:grid-cols-[380px_minmax(0,1fr)]">
                <SourceForm key={editing?.id ?? 'new'} source={editing} onDone={() => setEditing(null)} />
                <ul className="card h-fit divide-y divide-line text-sm">
                    {sources.map((s) => (
                        <li key={s.id} className="p-3">
                            <div className="flex flex-wrap items-center gap-2">
                                <span className="min-w-0 basis-full sm:flex-1 sm:basis-0">
                                    <b>{s.name_en}</b> · {s.name_bn}
                                    <a
                                        href={s.url}
                                        target="_blank"
                                        rel="noreferrer"
                                        className="block truncate text-xs text-pri"
                                    >
                                        {s.url}
                                    </a>
                                    <span className={`block text-xs ${s.problem ? 'text-bad' : 'text-mute'}`}>
                                        {status(s)}
                                    </span>
                                </span>
                                {s.collect && (
                                    <button
                                        className="btn-soft px-3 py-1.5"
                                        onClick={() =>
                                            router.post(
                                                `/admin/official/sources/${s.id}/check`,
                                                {},
                                                { preserveScroll: true },
                                            )
                                        }
                                    >
                                        Check now
                                    </button>
                                )}
                                <button className="btn-soft px-3 py-1.5" onClick={() => setEditing(s)}>
                                    Edit
                                </button>
                                <button
                                    className="btn-soft px-3 py-1.5 text-bad"
                                    onClick={() => {
                                        if (window.confirm(`Remove ${s.name_en} and everything collected from it?`))
                                            router.delete(`/admin/official/sources/${s.id}`, { preserveScroll: true });
                                    }}
                                >
                                    Remove
                                </button>
                            </div>
                        </li>
                    ))}
                </ul>
            </div>

            <PaperLinksAdmin papers={papers} tracks={tracks} boards={boards} />

            <h2 className="mt-8 text-lg font-bold">Collected ({items.total})</h2>
            <ul className="card mt-3 divide-y divide-line text-sm">
                {items.data.length === 0 && <li className="p-4 text-mute">Nothing collected yet.</li>}
                {items.data.map((item) => (
                    <li key={item.id} className="flex flex-wrap items-center gap-2 p-3">
                        <span className={`min-w-0 basis-full sm:flex-1 sm:basis-0 ${item.hidden ? 'text-mute' : ''}`}>
                            <a
                                href={item.link}
                                target="_blank"
                                rel="noreferrer"
                                className="font-medium hover:underline"
                            >
                                {item.title}
                            </a>
                            <span className="block text-xs text-mute">
                                {item.source?.name_en}
                                {item.published_on && ` · ${item.published_on.slice(0, 10)}`}
                                {item.levels.length > 0 && ` · ${item.levels.join(', ').toUpperCase()}`}
                                {item.hidden && ' · hidden'}
                            </span>
                        </span>
                        <select
                            className="field w-40"
                            aria-label={`Kind of ${item.title}`}
                            value={item.kind}
                            onChange={(e) => save(item, { kind: e.target.value as OfficialKind })}
                        >
                            {Object.entries(kinds).map(([key, label]) => (
                                <option key={key} value={key}>
                                    {label}
                                </option>
                            ))}
                        </select>
                        <button className="btn-soft px-3 py-1.5" onClick={() => save(item, { hidden: !item.hidden })}>
                            {item.hidden ? 'Show' : 'Hide'}
                        </button>
                    </li>
                ))}
            </ul>
            <Pager page={items} />
        </AdminLayout>
    );
}

function status(s: OfficialSource): string {
    if (!s.active) return 'Switched off';
    if (!s.collect) return 'Link only, nothing is collected';
    if (s.problem) return s.problem;
    return s.checked_at
        ? `Last checked ${new Date(s.checked_at).toLocaleString('en-GB', { timeZone: 'Asia/Dhaka' })}`
        : 'Not checked yet';
}

function save(item: OfficialItem, change: { kind?: OfficialKind; hidden?: boolean }) {
    router.put(
        `/admin/official/items/${item.id}`,
        { kind: item.kind, hidden: item.hidden, ...change },
        { preserveScroll: true },
    );
}

function SourceForm({ source, onDone }: { source: OfficialSource | null; onDone: () => void }) {
    const form = useForm<Fields>(
        source
            ? {
                  name_en: source.name_en,
                  name_bn: source.name_bn,
                  url: source.url,
                  kind: source.kind,
                  collect: source.collect,
                  active: source.active,
                  hide_guides: source.hide_guides,
              }
            : blank,
    );
    const { data, setData, errors, processing } = form;
    const text = (name: 'name_en' | 'name_bn' | 'url', label: string) => (
        <div>
            <label className="label" htmlFor={`source-${name}`}>
                {label}
            </label>
            <input
                id={`source-${name}`}
                className="field"
                value={data[name]}
                onChange={(e) => setData(name, e.target.value)}
            />
            {errors[name] && <p className="mt-1 text-sm text-bad">{errors[name]}</p>}
        </div>
    );

    return (
        <form
            className="card h-fit space-y-3 p-4"
            onSubmit={(e) => {
                e.preventDefault();
                const options = {
                    preserveScroll: true,
                    onSuccess: () => {
                        form.reset();
                        onDone();
                    },
                };
                if (source) form.put(`/admin/official/sources/${source.id}`, options);
                else form.post('/admin/official/sources', options);
            }}
        >
            <h2 className="font-semibold">{source ? 'Edit source' : 'Add a source'}</h2>
            {text('name_en', 'Name in English')}
            {text('name_bn', 'Name in Bangla')}
            {text('url', 'Page that lists the notices (.gov.bd)')}
            <div>
                <label className="label" htmlFor="source-kind">
                    What the page lists
                </label>
                <select
                    id="source-kind"
                    className="field"
                    value={data.kind}
                    onChange={(e) => setData('kind', e.target.value as Fields['kind'])}
                >
                    <option value="">Decide from each title</option>
                    <option value="notice">Only notices</option>
                    <option value="routine">Only exam routines</option>
                    <option value="question">Only question papers</option>
                </select>
            </div>
            <label className="flex items-center gap-2 text-sm">
                <input type="checkbox" checked={data.collect} onChange={(e) => setData('collect', e.target.checked)} />
                Collect from this page (off: show students a link only)
            </label>
            <label className="flex items-center gap-2 text-sm">
                <input type="checkbox" checked={data.active} onChange={(e) => setData('active', e.target.checked)} />
                Show to students
            </label>
            <label className="flex items-center gap-2 text-sm">
                <input
                    type="checkbox"
                    checked={data.hide_guides}
                    onChange={(e) => setData('hide_guides', e.target.checked)}
                />
                Hide marking guides and sample answers written for examiners
            </label>
            <div className="flex gap-2">
                <button className="btn-pri flex-1" disabled={processing}>
                    {source ? 'Save' : 'Add source'}
                </button>
                {source && (
                    <button type="button" className="btn-soft" onClick={onDone}>
                        Cancel
                    </button>
                )}
            </div>
        </form>
    );
}
