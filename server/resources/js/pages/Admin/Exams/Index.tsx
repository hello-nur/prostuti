import { Link, router, usePage } from '@inertiajs/react';
import { useState } from 'react';
import Pager from '@/components/Pager';
import { examGroup, examWindow, PublishExam } from '@/components/ExamPublish';
import ExamStatus from '@/components/ExamStatus';
import AdminLayout from '@/layouts/AdminLayout';
import { type Exam, type Paginated, type Track } from '@/types';

interface Listed extends Exam {
    sittings: number;
}

interface Filters {
    search: string;
    status: string;
    kind: string;
    track_id: number;
}

export default function Index({
    exams,
    now,
    filters,
    tracks,
}: {
    exams: Paginated<Listed>;
    now: string;
    filters: Filters;
    tracks: Track[];
}) {
    const [search, setSearch] = useState(filters.search ?? '');
    const { errors } = usePage().props;
    const apply = (changes: Partial<Filters>) => {
        const next = { ...filters, ...changes };
        const query = Object.fromEntries(Object.entries(next).filter(([, value]) => value !== '' && value !== 0));
        router.get('/admin/exams', query, { preserveState: true, replace: true });
    };

    return (
        <AdminLayout title="Exams">
            <div className="flex flex-wrap items-center justify-between gap-3">
                <div>
                    <h1 className="text-2xl font-bold">Exams</h1>
                    <p className="mt-1 text-sm text-mute">
                        Search and filter exams by schedule, type, or student group.
                    </p>
                </div>
                <Link href="/admin/exams/create" className="btn-pri">
                    New exam
                </Link>
            </div>

            <form
                className="card mt-4 grid gap-3 p-4 sm:grid-cols-2 lg:grid-cols-[minmax(14rem,2fr)_repeat(3,minmax(10rem,1fr))_auto]"
                onSubmit={(event) => {
                    event.preventDefault();
                    apply({ search });
                }}
            >
                <input
                    className="field"
                    type="search"
                    value={search}
                    onChange={(event) => setSearch(event.target.value)}
                    placeholder="Search title, instructions, or group"
                    aria-label="Search exams"
                />
                <select
                    className="field"
                    value={filters.status}
                    onChange={(event) => apply({ status: event.target.value })}
                    aria-label="Filter by status"
                >
                    <option value="">All statuses</option>
                    <option value="draft">Draft</option>
                    <option value="open">Open</option>
                    <option value="waiting">Waiting</option>
                    <option value="running">Running</option>
                    <option value="completed">Completed</option>
                </select>
                <select
                    className="field"
                    value={filters.kind}
                    onChange={(event) => apply({ kind: event.target.value })}
                    aria-label="Filter by type"
                >
                    <option value="">All types</option>
                    <option value="live">Live exam</option>
                    <option value="mock">Model test</option>
                </select>
                <select
                    className="field"
                    value={filters.track_id || ''}
                    onChange={(event) => apply({ track_id: Number(event.target.value) })}
                    aria-label="Filter by student group"
                >
                    <option value="">All groups</option>
                    {tracks.map((track) => (
                        <option key={track.id} value={track.id}>
                            {track.level?.name_en} · {track.name_en}
                        </option>
                    ))}
                </select>
                <button className="btn-soft">Search</button>
            </form>

            {errors.publish && (
                <p role="alert" className="mt-4 rounded-xl bg-bad-soft p-3 text-sm text-bad">
                    {errors.publish}
                </p>
            )}

            <div className="card mt-4 overflow-x-auto">
                <table className="w-full text-left text-sm max-sm:block">
                    <thead className="text-mute max-sm:hidden">
                        <tr>
                            <th className="p-3">Exam</th>
                            <th className="p-3">Schedule</th>
                            <th className="p-3">Status</th>
                            <th className="p-3 text-right">Sat</th>
                            <th className="p-3 text-right">Actions</th>
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-line max-sm:block">
                        {exams.data.length === 0 && (
                            <tr>
                                <td colSpan={5} className="p-6 text-center text-mute">
                                    No exams match these filters.
                                </td>
                            </tr>
                        )}
                        {exams.data.map((exam) => (
                            <tr key={exam.id} className="max-sm:flex max-sm:flex-wrap max-sm:items-center">
                                <td className="p-3 max-sm:basis-full max-sm:pb-0">
                                    <Link
                                        href={`/admin/exams/${exam.id}/edit`}
                                        className="font-medium hover:text-pri hover:underline"
                                    >
                                        {exam.title}
                                    </Link>
                                    <span className="mt-1 block text-xs text-mute">
                                        {exam.kind === 'live' ? 'Live exam' : 'Model test'} · {examGroup(exam)} ·{' '}
                                        {exam.duration_minutes} min · {exam.questions_count ?? 0} questions
                                    </span>
                                </td>
                                <td className="p-3 text-xs text-mute max-sm:basis-full max-sm:pb-0">
                                    {examWindow(exam)}
                                </td>
                                <td className="p-3">
                                    <ExamStatus exam={exam} now={now} />
                                </td>
                                <td className="p-3 text-right tabular-nums">
                                    {exam.sittings}
                                    <span className="text-mute sm:hidden"> sat</span>
                                </td>
                                <td className="p-3 text-right max-sm:ml-auto">
                                    <div className="flex justify-end gap-2">
                                        {exam.status === 'draft' && !!exam.questions_count && (
                                            <PublishExam
                                                exam={exam}
                                                now={now}
                                                label="Publish"
                                                className="btn-pri px-3 py-1.5"
                                            />
                                        )}
                                        <Link
                                            href={`/admin/exams/${exam.id}/edit`}
                                            className="btn-soft px-3 py-1.5"
                                            aria-label={`Edit ${exam.title}`}
                                        >
                                            Edit
                                        </Link>
                                        <Link
                                            href={`/admin/exams/${exam.id}`}
                                            className="btn-soft px-3 py-1.5"
                                            aria-label={`Details of ${exam.title}`}
                                        >
                                            Details
                                        </Link>
                                    </div>
                                </td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>
            <Pager page={exams} />
        </AdminLayout>
    );
}
