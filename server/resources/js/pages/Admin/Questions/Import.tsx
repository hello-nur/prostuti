import { Form, Link, usePage } from '@inertiajs/react';
import AdminLayout from '@/layouts/AdminLayout';

const sample = [
    [
        'ssc_phy',
        '2',
        'What is the SI unit of velocity?',
        'm/s',
        'm/s²',
        'km',
        'N',
        'A',
        'Velocity is displacement per second.',
        '2',
        '',
        '',
        '',
    ],
    [
        'ssc_phy',
        '2',
        'Which is a vector quantity?',
        'Mass',
        'Speed',
        'Velocity',
        'Time',
        'C',
        '',
        '3',
        'SSC',
        'Dhaka',
        '2023',
    ],
    [
        'ssc_phy',
        '2',
        'Which is a scalar quantity?',
        'Force',
        'Velocity',
        'Mass',
        'Weight',
        'C',
        '',
        '3',
        'Admission',
        '',
        '2021',
        '',
        'RU',
        'A',
    ],
];

export default function Import({ columns, boards, exams }: { columns: string[]; boards: string[]; exams: string[] }) {
    const { flash } = usePage();
    const problems = Array.isArray(flash.importErrors)
        ? (flash.importErrors as { row: number; message: string }[])
        : [];

    return (
        <AdminLayout title="Import questions">
            <h1 className="text-2xl font-bold">Import MCQs from Excel or CSV</h1>
            <p className="mt-1 max-w-2xl text-sm text-mute">
                Upload an Excel file (.xlsx, first sheet only) or a CSV saved as “CSV UTF-8”. Every row is checked
                first; if any row has a problem, nothing is imported and you see the list below.
            </p>
            <p className="mt-2 text-sm">
                <Link href="/admin/question-packs" className="text-pri hover:underline">
                    Add a whole question pack, such as BnMMLU
                </Link>
            </p>

            <div className="card mt-4 overflow-x-auto p-4">
                <table className="text-left text-sm">
                    <thead>
                        <tr>
                            {columns.map((c) => (
                                <th key={c} className="px-2 py-1 font-semibold whitespace-nowrap">
                                    {c}
                                </th>
                            ))}
                        </tr>
                    </thead>
                    <tbody className="text-mute">
                        {sample.map((row, i) => (
                            <tr key={i}>
                                {row.map((cell, j) => (
                                    <td key={j} className="px-2 py-1 whitespace-nowrap">
                                        {cell}
                                    </td>
                                ))}
                            </tr>
                        ))}
                    </tbody>
                </table>
                <ul className="mt-3 list-disc space-y-1 pl-5 text-xs text-mute">
                    <li>
                        type is optional (mcq when empty). truefalse: answer True or False. fill: the accepted answers
                        in the option columns. order: the steps in their right order. match: each pair as “left =
                        right”. Picture and listening questions are made in the question editor.
                    </li>
                    <li>subject: the subject code shown in the Questions filter or the Syllabus page, like ssc_phy.</li>
                    <li>
                        chapter: the chapter number. answer: A, B, C or D (or 1 to 4). difficulty: 1 to 5, or empty to
                        take it from students&apos; answers.
                    </li>
                    <li>
                        exam, board and year are optional and mark a past exam question for the board question bank.
                        exam is one of {exams.join(', ')}; board is one of {boards.join(', ')}. For a university, leave
                        board empty and fill institution (like RU) and unit (like A), so students see the badge RU-2021
                        · A unit.
                    </li>
                </ul>
                <a className="btn-soft mt-3 py-1.5" href="/admin/imports/template">
                    Download template
                </a>
            </div>

            <Form action="/admin/imports" method="post" className="card mt-4 space-y-4 p-4">
                {({ errors, processing }) => (
                    <>
                        <input
                            type="file"
                            name="file"
                            accept=".xlsx,.csv,text/csv,application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
                            className="field"
                        />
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
