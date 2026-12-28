import { siteName } from '@/lib/brand';
import { Form, Link, router, useForm } from '@inertiajs/react';
import Icon from '@/components/Icon';
import AdminLayout from '@/layouts/AdminLayout';
import { resultKindText, type ResultSource } from '@/types';

export default function Edit({
    result,
    result_date,
    pdf_url,
    sample,
    checks,
    kinds,
}: {
    result: ResultSource;
    result_date: string;
    pdf_url: string | null;
    sample: string[];
    checks: number;
    kinds: string[];
}) {
    const base = `/admin/results/${result.id}`;
    const form = useForm({
        title: result.title,
        kind: result.kind,
        official_url: result.official_url ?? '',
        result_date,
        note: result.note ?? '',
        status: result.status,
    });
    const { data, setData, errors, processing } = form;
    const published = result.status === 'published';

    return (
        <AdminLayout title={result.title}>
            <Link href="/admin/results" className="text-sm text-mute hover:text-ink">
                ← Results
            </Link>
            <div className="mt-2 flex flex-wrap items-center gap-3">
                <h1 className="min-w-0 flex-1 text-2xl font-bold">{result.title}</h1>
                <span className={`chip ${published ? 'bg-ok-soft text-ok' : 'bg-line text-mute'}`}>
                    {published ? 'Published' : 'Draft'}
                </span>
            </div>

            <ol className="mt-4 grid gap-3 text-sm sm:grid-cols-3">
                <Step n={1} done label="Details and official link" />
                <Step n={2} done={result.rolls_count > 0} label="Read the roll numbers" />
                <Step n={3} done={published} label="Publish and notify students" />
            </ol>

            <div className="mt-6 grid gap-6 xl:grid-cols-2">
                <section className="card space-y-4 p-5">
                    <h2 className="font-semibold">Roll numbers</h2>
                    <p className="text-sm text-mute">
                        Upload the official PDF. {siteName} reads every number of 5 to 10 digits as a roll; years, page
                        numbers and serials are shorter, so they are left out. Scanned PDFs have no text: paste the
                        rolls instead.
                    </p>
                    <Form
                        action={`${base}/rolls`}
                        method="post"
                        options={{ preserveScroll: true }}
                        resetOnSuccess
                        className="space-y-3"
                    >
                        {({ errors, processing }) => (
                            <>
                                <label className="block">
                                    <span className="label">Result PDF</span>
                                    <input
                                        type="file"
                                        name="pdf"
                                        accept="application/pdf"
                                        className="field file:mr-3 file:rounded-md file:border-0 file:bg-pri-soft file:px-3 file:py-1 file:text-pri"
                                    />
                                </label>
                                {errors.pdf && <p className="text-sm text-bad">{errors.pdf}</p>}
                                <details className="text-sm">
                                    <summary className="cursor-pointer text-mute">Or paste the rolls</summary>
                                    <textarea
                                        name="rolls"
                                        rows={5}
                                        className="field mt-2 font-mono"
                                        placeholder="100234 100567 100891…"
                                    />
                                </details>
                                {errors.rolls && <p className="text-sm text-bad">{errors.rolls}</p>}
                                <button className="btn-pri" disabled={processing}>
                                    <Icon name="upload" className="size-4" /> {processing ? 'Reading…' : 'Read rolls'}
                                </button>
                            </>
                        )}
                    </Form>

                    <div className="border-t border-line pt-4">
                        <p className="text-sm">
                            <strong>{result.rolls_count.toLocaleString('en-GB')}</strong> rolls stored
                            {checks > 0 && <span className="text-mute"> · checked {checks} times by students</span>}
                        </p>
                        {pdf_url && (
                            <a href={pdf_url} target="_blank" rel="noopener noreferrer" className="text-sm text-pri">
                                Open the uploaded PDF ↗
                            </a>
                        )}
                        {sample.length > 0 && (
                            <>
                                <p className="mt-3 text-xs text-mute">
                                    The first {sample.length}, in PDF order. Check they look like rolls before
                                    publishing:
                                </p>
                                <p className="mt-1 flex flex-wrap gap-1.5 font-mono text-xs">
                                    {sample.map((r) => (
                                        <span key={r} className="rounded bg-bg px-1.5 py-0.5">
                                            {r}
                                        </span>
                                    ))}
                                </p>
                            </>
                        )}
                    </div>
                </section>

                <form
                    className="card h-fit space-y-3 p-5"
                    onSubmit={(e) => {
                        e.preventDefault();
                        form.put(base, { preserveScroll: true });
                    }}
                >
                    <h2 className="font-semibold">Details</h2>
                    <div>
                        <label className="label" htmlFor="title">
                            Title
                        </label>
                        <input
                            id="title"
                            className="field"
                            value={data.title}
                            onChange={(e) => setData('title', e.target.value)}
                        />
                        {errors.title && <p className="mt-1 text-sm text-bad">{errors.title}</p>}
                    </div>
                    <div className="grid grid-cols-2 gap-3">
                        <div>
                            <label className="label" htmlFor="kind">
                                Kind
                            </label>
                            <select
                                id="kind"
                                className="field"
                                value={data.kind}
                                onChange={(e) => setData('kind', e.target.value)}
                            >
                                {kinds.map((k) => (
                                    <option key={k} value={k}>
                                        {resultKindText[k] ?? k}
                                    </option>
                                ))}
                            </select>
                        </div>
                        <div>
                            <label className="label" htmlFor="date">
                                Result date
                            </label>
                            <input
                                id="date"
                                type="date"
                                className="field"
                                value={data.result_date}
                                onChange={(e) => setData('result_date', e.target.value)}
                            />
                        </div>
                    </div>
                    <div>
                        <label className="label" htmlFor="url">
                            Official link
                        </label>
                        <input
                            id="url"
                            type="url"
                            className="field"
                            value={data.official_url}
                            onChange={(e) => setData('official_url', e.target.value)}
                        />
                        {errors.official_url && <p className="mt-1 text-sm text-bad">{errors.official_url}</p>}
                    </div>
                    <div>
                        <label className="label" htmlFor="note">
                            Note for students (optional)
                        </label>
                        <textarea
                            id="note"
                            rows={3}
                            className="field"
                            value={data.note}
                            onChange={(e) => setData('note', e.target.value)}
                            placeholder="Written exam dates will be announced later."
                        />
                    </div>
                    <label className="flex items-center gap-2 text-sm">
                        <input
                            type="checkbox"
                            checked={data.status === 'published'}
                            onChange={(e) => setData('status', e.target.checked ? 'published' : 'draft')}
                        />
                        Published{!published && ': students get a notice'}
                    </label>
                    {errors.status && <p className="text-sm text-bad">{errors.status}</p>}
                    <div className="flex items-center gap-3">
                        <button className="btn-pri" disabled={processing}>
                            Save
                        </button>
                        <button
                            type="button"
                            className="ml-auto text-sm text-bad hover:underline"
                            onClick={() => {
                                if (window.confirm(`Delete “${result.title}” and its rolls?`)) router.delete(base);
                            }}
                        >
                            Delete result
                        </button>
                    </div>
                </form>
            </div>
        </AdminLayout>
    );
}

function Step({ n, done, label }: { n: number; done: boolean; label: string }) {
    return (
        <li className={`card flex items-center gap-3 p-3 ${done ? 'border-ok' : ''}`}>
            <span
                className={`grid size-7 shrink-0 place-items-center rounded-full text-xs font-bold ${done ? 'bg-ok text-white' : 'bg-line text-mute'}`}
            >
                {done ? '✓' : n}
            </span>
            {label}
        </li>
    );
}
