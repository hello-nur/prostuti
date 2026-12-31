import { router, useForm } from '@inertiajs/react';
import { Field } from '@/components/ProfileParts';

export interface Override {
    id: ID;
    path: string;
    title_bn: string;
    title_en: string;
    description_bn: string;
    description_en: string;
    hidden: boolean;
}

const empty = {
    address: '',
    title_bn: '',
    title_en: '',
    description_bn: '',
    description_en: '',
    hidden: false,
};

const boxes = [
    { name: 'title_bn', label: 'Title in Bangla', rows: 2, max: 150 },
    { name: 'title_en', label: 'Title in English', rows: 2, max: 150 },
    { name: 'description_bn', label: 'Description in Bangla', rows: 3, max: 400 },
    { name: 'description_en', label: 'Description in English', rows: 3, max: 400 },
] as const;

/** Single pages with search words of their own, and those hidden from search. */
export default function SearchOverrides({ overrides }: { overrides: Override[] }) {
    const form = useForm(empty);
    const { data, setData, errors } = form;

    return (
        <div className="grid gap-4 xl:grid-cols-[minmax(0,1fr)_minmax(0,1fr)]">
            <form
                className="card h-fit space-y-4 p-5"
                onSubmit={(e) => {
                    e.preventDefault();
                    form.post('/admin/search/overrides', {
                        preserveScroll: true,
                        onSuccess: () => setData(empty),
                    });
                }}
            >
                <div>
                    <h2 className="text-lg font-semibold">Set one page</h2>
                    <p className="text-sm text-mute">
                        For an important page, such as one chapter, write words that fit only it. Or hide a page from
                        search. A box you leave empty keeps the words of its kind.
                    </p>
                </div>
                <Field id="address" label="Address of the page" error={errors.address}>
                    <input
                        id="address"
                        className="field"
                        required
                        maxLength={300}
                        placeholder="Copy it from your browser: /learn/ssc/ssc-science/ssc_phy/2"
                        value={data.address}
                        onChange={(e) => setData('address', e.target.value)}
                    />
                </Field>
                {boxes.map((box) => (
                    <Field key={box.name} id={box.name} label={box.label} error={errors[box.name]}>
                        <textarea
                            id={box.name}
                            className="field"
                            lang={box.name.slice(-2)}
                            rows={box.rows}
                            maxLength={box.max}
                            value={data[box.name]}
                            onChange={(e) => setData(box.name, e.target.value)}
                        />
                    </Field>
                ))}
                <label className="flex items-start gap-3 text-sm">
                    <input
                        type="checkbox"
                        className="size-5 accent-[var(--color-pri)]"
                        checked={data.hidden}
                        onChange={(e) => setData('hidden', e.target.checked)}
                    />
                    <span>
                        Hide this page from search
                        <span className="block text-xs text-mute">People with the link can still open it.</span>
                    </span>
                </label>
                {errors.hidden && <p className="text-sm text-bad">{errors.hidden}</p>}
                <button className="btn-pri" disabled={form.processing}>
                    Save this page
                </button>
            </form>

            <section className="card h-fit p-5">
                <h2 className="text-lg font-semibold">Pages you set</h2>
                {overrides.length === 0 && (
                    <p className="mt-2 text-sm text-mute">None yet. Every page uses the words of its kind.</p>
                )}
                <ul className="mt-2 divide-y divide-line">
                    {overrides.map((page) => (
                        <li key={page.id} className="flex flex-wrap items-center gap-3 py-3">
                            <div className="min-w-0 flex-1 basis-60">
                                <a
                                    href={page.path}
                                    target="_blank"
                                    rel="noreferrer"
                                    className="text-sm break-all text-pri hover:underline"
                                >
                                    {page.path}
                                </a>
                                {page.hidden && <span className="chip ml-2 bg-warn-soft text-warn">Hidden</span>}
                                <p className="truncate text-sm text-mute">{page.title_bn || page.title_en}</p>
                            </div>
                            <button
                                type="button"
                                className="btn-soft py-1.5"
                                onClick={() => {
                                    form.clearErrors();
                                    setData({
                                        address: page.path,
                                        title_bn: page.title_bn,
                                        title_en: page.title_en,
                                        description_bn: page.description_bn,
                                        description_en: page.description_en,
                                        hidden: page.hidden,
                                    });
                                    document.getElementById('address')?.focus();
                                }}
                            >
                                Edit
                            </button>
                            <button
                                type="button"
                                className="btn-soft py-1.5"
                                onClick={() =>
                                    confirm(`Remove your words for ${page.path}?`) &&
                                    router.delete(`/admin/search/overrides/${page.id}`, { preserveScroll: true })
                                }
                            >
                                Remove
                            </button>
                        </li>
                    ))}
                </ul>
            </section>
        </div>
    );
}
