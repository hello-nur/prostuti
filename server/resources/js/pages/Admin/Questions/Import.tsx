import { Form, usePage } from '@inertiajs/react';
import AdminLayout from '@/layouts/AdminLayout';

export default function Import({ columns }: { columns: string[] }) {
    const { flash } = usePage();
    const problems = Array.isArray(flash.importErrors)
        ? (flash.importErrors as { row: number; message: string }[])
        : [];
    const sample = `${columns.join(',')}\nssc_phy,2,"What is the SI unit of velocity?",m/s,m/s²,km,N,A,"Velocity is displacement per second.",2`;

    return (
        <AdminLayout title="Import questions">
            <h1 className="text-2xl font-bold">Import questions from a CSV file</h1>
            <p className="mt-1 max-w-2xl text-sm text-mute">
                Make a sheet in Excel or Google Sheets with these columns, then save it as “CSV UTF-8”. Every row is
                checked first; if any row has a problem, nothing is imported and you see the list below.
            </p>

            <div className="card mt-4 overflow-x-auto p-4">
                <table className="text-left text-sm">
                    <thead>
                        <tr>
                            {columns.map((c) => (
                                <th key={c} className="px-2 py-1 font-semibold">
                                    {c}
                                </th>
                            ))}
                        </tr>
                    </thead>
                    <tbody className="text-mute">
                        <tr>
                            <td className="px-2 py-1">ssc_phy</td>
                            <td className="px-2 py-1">2</td>
                            <td className="px-2 py-1">What is the SI unit of velocity?</td>
                            <td className="px-2 py-1">m/s</td>
                            <td className="px-2 py-1">m/s²</td>
                            <td className="px-2 py-1">km</td>
                            <td className="px-2 py-1">N</td>
                            <td className="px-2 py-1">A</td>
                            <td className="px-2 py-1">Velocity is displacement per second.</td>
                            <td className="px-2 py-1">2</td>
                        </tr>
                    </tbody>
                </table>
                <ul className="mt-3 list-disc space-y-1 pl-5 text-xs text-mute">
                    <li>subject: the subject code shown in the Questions filter, like ssc_phy or hsc_bio.</li>
                    <li>
                        chapter: the chapter number. answer: A, B, C or D. difficulty: 1 (easy) to 5 (admission level),
                        optional.
                    </li>
                </ul>
                <a
                    className="btn-soft mt-3 py-1.5"
                    download="prostuti-questions-template.csv"
                    href={`data:text/csv;charset=utf-8,${encodeURIComponent('\ufeff' + sample)}`}
                >
                    Download template
                </a>
            </div>

            <Form action="/admin/imports" method="post" className="card mt-4 space-y-4 p-4">
                {({ errors, processing }) => (
                    <>
                        <input type="file" name="file" accept=".csv,text/csv" className="field" />
                        {errors.file && <p className="text-sm text-bad">{errors.file}</p>}
                        <label className="flex items-center gap-2 text-sm">
                            <input type="checkbox" name="publish" value="1" className="accent-[var(--color-pri)]" />
                            Publish right away (otherwise they go to the review queue)
                        </label>
                        <button className="btn-pri" disabled={processing}>
                            {processing ? 'Importing…' : 'Import'}
                        </button>
                    </>
                )}
            </Form>

            {problems.length > 0 && (
                <div className="card mt-4 border-bad p-4">
                    <h2 className="font-semibold text-bad">Rows to fix</h2>
                    <ul className="mt-2 space-y-1 text-sm">
                        {problems.map((p) => (
                            <li key={p.row}>
                                Row {p.row}: {p.message}
                            </li>
                        ))}
                    </ul>
                </div>
            )}
        </AdminLayout>
    );
}
