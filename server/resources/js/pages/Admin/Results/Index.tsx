import { Form, Link } from '@inertiajs/react';
import { useState } from 'react';
import Pager from '@/components/Pager';
import AdminLayout from '@/layouts/AdminLayout';
import { resultKindText, type Paginated, type ResultSource } from '@/types';

export default function Index({ results, kinds }: { results: Paginated<ResultSource>; kinds: string[] }) {
    const [adding, setAdding] = useState(results.data.length === 0);

    return (
        <AdminLayout title="Results">
            <div className="flex flex-wrap items-center justify-between gap-3">
                <div>
                    <h1 className="text-2xl font-bold">Results</h1>
                    <p className="mt-1 text-sm text-mute">
                        Add a published result: its official link, and the result PDF so students can search their roll.
                    </p>
                </div>
                <button className="btn-pri" onClick={() => setAdding(!adding)}>
                    {adding ? 'Close' : 'Add result'}
                </button>
            </div>

            {adding && (
                <Form action="/admin/results" method="post" className="card mt-4 grid gap-3 p-4 sm:grid-cols-2">
                    {({ errors, processing }) => (
                        <>
                            <div className="sm:col-span-2">
                                <label className="label" htmlFor="r-title">
                                    Title
                                </label>
                                <input
                                    id="r-title"
                                    name="title"
                                    className="field"
                                    placeholder="46th BCS preliminary result"
                                />
                                {errors.title && <p className="mt-1 text-sm text-bad">{errors.title}</p>}
                            </div>
                            <div>
                                <label className="label" htmlFor="r-kind">
                                    Kind
                                </label>
                                <select id="r-kind" name="kind" className="field" defaultValue="bpsc">
                                    {kinds.map((k) => (
                                        <option key={k} value={k}>
                                            {resultKindText[k] ?? k}
                                        </option>
                                    ))}
                                </select>
                            </div>
                            <div>
                                <label className="label" htmlFor="r-date">
                                    Result date
                                </label>
                                <input id="r-date" name="result_date" type="date" className="field" />
                                {errors.result_date && <p className="mt-1 text-sm text-bad">{errors.result_date}</p>}
                            </div>
                            <div className="sm:col-span-2">
                                <label className="label" htmlFor="r-url">
                                    Official link
                                </label>
                                <input
                                    id="r-url"
                                    name="official_url"
                                    type="url"
                                    className="field"
                                    placeholder="https://bpsc.gov.bd/…"
                                />
                                {errors.official_url && <p className="mt-1 text-sm text-bad">{errors.official_url}</p>}
                            </div>
                            <label className="flex items-center gap-2 text-sm sm:col-span-2">
                                <input type="checkbox" name="announce" value="1" />
                                Post a notice now that the result date is announced
                            </label>
                            <div className="sm:col-span-2">
                                <button className="btn-pri" disabled={processing}>
                                    Add as draft
                                </button>
                            </div>
                        </>
                    )}
                </Form>
            )}

            <div className="card mt-4 overflow-x-auto">
                <table className="w-full text-left text-sm">
                    <thead className="text-mute">
                        <tr>
                            <th className="p-3">Result</th>
                            <th className="p-3">Date</th>
                            <th className="p-3 text-right">Rolls</th>
                            <th className="p-3">Status</th>
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-line">
                        {results.data.length === 0 && (
                            <tr>
                                <td colSpan={4} className="p-5 text-center text-mute">
                                    No results yet.
                                </td>
                            </tr>
                        )}
                        {results.data.map((r) => (
                            <tr key={r.id}>
                                <td className="p-3">
                                    <Link href={`/admin/results/${r.id}/edit`} className="font-medium hover:text-pri">
                                        {r.title}
                                    </Link>
                                    <span className="block text-xs text-mute">{resultKindText[r.kind] ?? r.kind}</span>
                                </td>
                                <td className="p-3 text-xs text-mute">
                                    {r.result_date ? new Date(r.result_date).toLocaleDateString('en-GB') : '–'}
                                </td>
                                <td className="p-3 text-right tabular-nums">{r.rolls_count}</td>
                                <td className="p-3">
                                    <span
                                        className={`chip ${r.status === 'published' ? 'bg-ok-soft text-ok' : 'bg-line text-mute'}`}
                                    >
                                        {r.status === 'published' ? 'Published' : 'Draft'}
                                    </span>
                                </td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>
            <Pager page={results} />
        </AdminLayout>
    );
}
