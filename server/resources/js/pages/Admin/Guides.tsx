import { router, useForm } from '@inertiajs/react';
import { useState } from 'react';
import LegalText, { legalLook } from '@/components/LegalText';
import { Field } from '@/components/ProfileParts';
import { siteName, siteNameBn } from '@/lib/brand';
import AdminLayout from '@/layouts/AdminLayout';

interface Source {
    name: string;
    link: string;
}

interface Guide {
    id: ID;
    slug: string;
    title_bn: string;
    title_en: string;
    description_bn: string;
    description_en: string;
    body_bn: string;
    body_en: string;
    sources: Source[];
    practice: string;
    checked_on: string | null;
    published: boolean;
    sort: number;
    file_sum: string;
}

const named = (text: string) => text.replaceAll('{site}', siteName).replaceAll('{site_bn}', siteNameBn);

const addressOf = (slug: string) => (slug === 'about' ? '/about' : `/guides/${slug}`);

/** The About page and the exam guides, which anyone can read. */
export default function Guides({ guides }: { guides: Guide[] }) {
    const [editing, setEditing] = useState<Guide | null>(null);

    return (
        <AdminLayout title="Guides and About">
            <h1 className="text-2xl font-bold">
                Guides and About <span className="font-normal text-mute">গাইড ও পরিচিতি</span>
            </h1>
            <p className="mt-1 max-w-3xl text-sm text-mute">
                Anyone can read these without an account, and search engines and AI assistants read them too. Write only
                facts you can link to. The pages of admission units come from{' '}
                <a href="/admin/admission" className="text-pri hover:underline">
                    Admission
                </a>
                .
            </p>
            <div className="mt-5 grid gap-6 xl:grid-cols-[minmax(0,1fr)_340px]">
                <GuideForm key={editing?.id ?? 'new'} guide={editing} onDone={() => setEditing(null)} />
                <ul className="space-y-3 max-xl:order-first">
                    {guides.map((guide) => (
                        <li key={guide.id} className="card p-4">
                            <div className="flex flex-wrap items-center gap-2 text-xs text-mute">
                                <span
                                    className={`chip ${guide.published ? 'bg-ok-soft text-ok' : 'bg-line text-mute'}`}
                                >
                                    {guide.published ? 'Published' : 'Draft'}
                                </span>
                                {guide.checked_on && <span>checked {guide.checked_on.slice(0, 10)}</span>}
                            </div>
                            <h2 className="mt-2 font-semibold">{named(guide.title_en)}</h2>
                            <p className="text-sm text-mute">{named(guide.title_bn)}</p>
                            <div className="mt-3 flex flex-wrap gap-2">
                                <button
                                    className="btn-soft py-1.5"
                                    onClick={() => {
                                        setEditing(guide);
                                        window.scrollTo({ top: 0 });
                                    }}
                                >
                                    Edit
                                </button>
                                {guide.published && (
                                    <a
                                        href={addressOf(guide.slug)}
                                        target="_blank"
                                        rel="noreferrer"
                                        className="btn-soft py-1.5"
                                    >
                                        Open
                                    </a>
                                )}
                                {!guide.file_sum && (
                                    <button
                                        className="btn-soft py-1.5 text-bad"
                                        onClick={() =>
                                            confirm(`Delete “${named(guide.title_en)}”?`) &&
                                            router.delete(`/admin/guides/${guide.id}`, {
                                                preserveScroll: true,
                                                onSuccess: () => setEditing(null),
                                            })
                                        }
                                    >
                                        Delete
                                    </button>
                                )}
                            </div>
                        </li>
                    ))}
                </ul>
            </div>
        </AdminLayout>
    );
}

function GuideForm({ guide, onDone }: { guide: Guide | null; onDone: () => void }) {
    const [language, setLanguage] = useState<'bn' | 'en'>('bn');
    const [preview, setPreview] = useState(false);
    const form = useForm({
        slug: guide?.slug ?? '',
        title_bn: guide?.title_bn ?? '',
        title_en: guide?.title_en ?? '',
        description_bn: guide?.description_bn ?? '',
        description_en: guide?.description_en ?? '',
        body_bn: guide?.body_bn ?? '',
        body_en: guide?.body_en ?? '',
        sources: guide?.sources ?? [],
        practice: guide?.practice ?? '',
        checked_on: guide?.checked_on?.slice(0, 10) ?? '',
        published: guide?.published ?? false,
        sort: guide?.sort ?? 100,
    });
    const { data, setData } = form;
    const errors = form.errors as Record<string, string | undefined>;
    const input = (
        name: 'slug' | 'practice' | 'checked_on' | `title_${'bn' | 'en'}`,
        label: string,
        more: React.ComponentProps<'input'> = {},
    ) => (
        <Field id={name} label={label} error={errors[name]}>
            <input
                id={name}
                className="field"
                value={data[name]}
                onChange={(e) => setData(name, e.target.value)}
                {...more}
            />
        </Field>
    );
    const source = (at: number, change: Partial<Source>) =>
        setData(
            'sources',
            data.sources.map((s, i) => (i === at ? { ...s, ...change } : s)),
        );
    const missing = (l: 'bn' | 'en') => [`title_${l}`, `description_${l}`, `body_${l}`].some((name) => errors[name]);

    return (
        <form
            className="card h-fit space-y-4 p-5"
            onSubmit={(e) => {
                e.preventDefault();
                const done = { preserveScroll: true, onSuccess: () => (guide ? onDone() : form.reset()) };
                if (guide) form.put(`/admin/guides/${guide.id}`, done);
                else form.post('/admin/guides', done);
            }}
        >
            <h2 className="text-lg font-semibold">{guide ? `Edit: ${named(guide.title_en)}` : 'New guide'}</h2>
            <div className="flex flex-wrap gap-2">
                {(['bn', 'en'] as const).map((l) => (
                    <button
                        key={l}
                        type="button"
                        aria-pressed={language === l}
                        className={language === l ? 'btn-pri py-1.5' : 'btn-soft py-1.5'}
                        onClick={() => setLanguage(l)}
                    >
                        {l === 'bn' ? 'বাংলা' : 'English'}
                        {missing(l) && ' !'}
                    </button>
                ))}
                <button
                    type="button"
                    className="btn-soft ml-auto py-1.5"
                    aria-pressed={preview}
                    onClick={() => setPreview(!preview)}
                >
                    {preview ? 'Write' : 'Preview'}
                </button>
            </div>
            {input(`title_${language}`, language === 'bn' ? 'Title in Bangla' : 'Title in English', { maxLength: 200 })}
            <Field
                id="description"
                label={`Short description in ${language === 'bn' ? 'Bangla' : 'English'}, shown in search results`}
                error={errors[`description_${language}`]}
            >
                <textarea
                    id="description"
                    className="field"
                    rows={2}
                    maxLength={400}
                    lang={language}
                    value={data[`description_${language}`]}
                    onChange={(e) => setData(`description_${language}`, e.target.value)}
                />
            </Field>
            {preview ? (
                <div className={`rounded-xl border border-line p-4 ${legalLook}`} lang={language}>
                    <LegalText text={data[`body_${language}`]} bangla={language === 'bn'} />
                </div>
            ) : (
                <Field
                    id="body"
                    label={`Text in ${language === 'bn' ? 'Bangla' : 'English'}`}
                    error={errors[`body_${language}`]}
                >
                    <textarea
                        id="body"
                        className="field font-mono text-sm"
                        rows={18}
                        lang={language}
                        value={data[`body_${language}`]}
                        onChange={(e) => setData(`body_${language}`, e.target.value)}
                    />
                    <p className="mt-1 text-xs text-mute">
                        Start a heading with ## and a list line with -. Use **bold**, [words](address) and {'{site}'}{' '}
                        for the site’s name.
                    </p>
                </Field>
            )}

            <fieldset className="space-y-2">
                <legend className="text-sm font-medium">Where the facts come from</legend>
                {data.sources.map((s, i) => (
                    <div key={i} className="grid gap-2 sm:grid-cols-[1fr_1.5fr_auto]">
                        <input
                            className="field"
                            aria-label={`Name of source ${i + 1}`}
                            placeholder="Name"
                            value={s.name}
                            onChange={(e) => source(i, { name: e.target.value })}
                        />
                        <input
                            className="field"
                            aria-label={`Address of source ${i + 1}`}
                            placeholder="https://"
                            value={s.link}
                            onChange={(e) => source(i, { link: e.target.value })}
                        />
                        <button
                            type="button"
                            className="btn-soft"
                            onClick={() =>
                                setData(
                                    'sources',
                                    data.sources.filter((_, j) => j !== i),
                                )
                            }
                        >
                            Remove
                        </button>
                    </div>
                ))}
                <button
                    type="button"
                    className="btn-soft py-1.5"
                    onClick={() => setData('sources', [...data.sources, { name: '', link: '' }])}
                >
                    Add a source
                </button>
                {errors.sources && <p className="text-sm text-bad">{errors.sources}</p>}
            </fieldset>

            <div className="grid gap-4 sm:grid-cols-2">
                {input('slug', 'Web address', {
                    placeholder: 'bcs-written',
                    disabled: Boolean(guide?.file_sum),
                    maxLength: 100,
                })}
                {input('practice', 'Page for the Practise button', {
                    placeholder: '/learn/jobs/job-bcs',
                    maxLength: 200,
                })}
                {input('checked_on', 'Facts last checked on', { type: 'date' })}
                <Field id="sort" label="Order" error={errors.sort}>
                    <input
                        id="sort"
                        type="number"
                        className="field"
                        value={data.sort}
                        onChange={(e) => setData('sort', Number(e.target.value))}
                    />
                </Field>
            </div>
            <label className="flex items-center gap-2 text-sm">
                <input
                    type="checkbox"
                    className="size-5 accent-[var(--color-pri)]"
                    checked={data.published}
                    onChange={(e) => setData('published', e.target.checked)}
                />
                Published
            </label>
            {errors.published && <p className="text-sm text-bad">{errors.published}</p>}
            <div className="flex gap-2">
                <button className="btn-pri" disabled={form.processing}>
                    Save guide
                </button>
                {guide && (
                    <button type="button" className="btn-soft" onClick={onDone}>
                        Cancel
                    </button>
                )}
            </div>
        </form>
    );
}
