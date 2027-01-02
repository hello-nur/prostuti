import { Link, router, useForm, usePage } from '@inertiajs/react';
import { useState } from 'react';
import Pager from '@/components/Pager';
import PaperPublication, { rightsText } from '@/components/PaperPublication';
import AdminLayout from '@/layouts/AdminLayout';
import type { Paginated, Subject } from '@/types';

interface Paper {
    id: ID;
    source_key: string;
    name: string;
    track: { name_en: string } | null;
    published_at: string | null;
    exam: string;
    board: string | null;
    year: number | null;
    paper_code: string | null;
    rights_status: string;
    subject: Subject | null;
    sources_count: number | null;
    /** Questions that are ready but not on the paper yet. */
    waiting: number;
    can_publish: boolean;
}

interface Filters {
    search: string;
    exam: string;
    board: string;
    status: string;
    subject_id: ID;
}

export default function Index({
    papers,
    filters,
    subjects,
    exams,
    boards,
    rightsStatuses,
}: {
    papers: Paginated<Paper>;
    filters: Filters;
    subjects: Subject[];
    exams: string[];
    boards: string[];
    rightsStatuses: string[];
}) {
    const errors = usePage().props.errors as Record<string, string | undefined>;
    const [search, setSearch] = useState(filters.search ?? '');
    const apply = (changes: Partial<Filters>) => {
        const next = { ...filters, ...changes };
        const query = Object.fromEntries(Object.entries(next).filter(([, value]) => value !== ''));
        router.get('/admin/question-papers', query, { preserveState: true, replace: true });
    };

    return (
        <AdminLayout title="Past papers">
            <div className="flex flex-wrap items-center justify-between gap-3">
                <div>
                    <h1 className="text-2xl font-bold">Past papers · বিগত প্রশ্নপত্র</h1>
                    <p className="mt-1 text-sm text-mute">
                        Publish opens a paper to everyone, and Hide takes it down again. Students read, practise or sit
                        the whole paper under Study → Past papers.
                    </p>
                </div>
                <div className="flex flex-wrap items-start gap-2">
                    <UploadPrepared />
                    <Link href="/admin/question-papers/create" className="btn-pri">
                        Add paper
                    </Link>
                </div>
            </div>

            <form
                className="card mt-4 grid gap-3 p-4 sm:grid-cols-2 lg:grid-cols-5"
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
                    placeholder="Search source key or paper"
                    aria-label="Search papers"
                />
                <select
                    className="field"
                    value={filters.exam}
                    onChange={(event) => apply({ exam: event.target.value })}
                >
                    <option value="">All exams</option>
                    {exams.map((exam) => (
                        <option key={exam}>{exam}</option>
                    ))}
                </select>
                <select
                    className="field"
                    value={filters.board}
                    onChange={(event) => apply({ board: event.target.value })}
                >
                    <option value="">All boards</option>
                    {boards.map((board) => (
                        <option key={board}>{board}</option>
                    ))}
                </select>
                <select
                    className="field"
                    value={filters.status}
                    onChange={(event) => apply({ status: event.target.value })}
                >
                    <option value="">All rights statuses</option>
                    {rightsStatuses.map((status) => (
                        <option key={status} value={status}>
                            {rightsText(status)}
                        </option>
                    ))}
                </select>
                <select
                    className="field"
                    value={filters.subject_id || ''}
                    onChange={(event) => apply({ subject_id: event.target.value })}
                >
                    <option value="">All subjects</option>
                    {subjects.map((subject) => (
                        <option key={subject.id} value={subject.id}>
                            {subject.name_en} ({subject.slug})
                        </option>
                    ))}
                </select>
            </form>

            {errors.paper && <p className="mt-4 text-bad">{errors.paper}</p>}
            <div className="card mt-4 overflow-x-auto">
                <table className="w-full min-w-[760px] text-left text-sm">
                    <thead className="border-b border-line text-xs uppercase text-mute">
                        <tr>
                            <th className="p-3">Paper</th>
                            <th className="p-3">Exam</th>
                            <th className="p-3">Subject</th>
                            <th className="p-3">Rights</th>
                            <th className="p-3">Questions</th>
                            <th className="p-3">Students</th>
                            <th className="p-3">Actions</th>
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-line">
                        {papers.data.map((paper) => (
                            <tr key={paper.id} className="align-top">
                                <td className="p-3">
                                    <Link
                                        href={`/admin/question-papers/${paper.id}`}
                                        className="font-medium text-pri hover:underline"
                                    >
                                        {paper.name}
                                    </Link>
                                    <p className="mt-1 text-xs text-mute">{paper.source_key}</p>
                                </td>
                                <td className="p-3">{paper.exam}</td>
                                <td className="p-3">
                                    {paper.subject?.name_en ?? `Several, ${paper.track?.name_en ?? 'every group'}`}
                                </td>
                                <td className="p-3">
                                    <span className="chip bg-line text-ink">{rightsText(paper.rights_status)}</span>
                                </td>
                                <td className="p-3">
                                    {(paper.sources_count ?? 0) > 0 || paper.waiting === 0
                                        ? (paper.sources_count ?? 0)
                                        : null}
                                    {paper.waiting > 0 && (
                                        <span className="block whitespace-nowrap text-warn">
                                            {paper.waiting} waiting
                                        </span>
                                    )}
                                </td>
                                <td className="p-3">
                                    {paper.published_at ? (
                                        <span className="chip bg-ok-soft text-ok">published</span>
                                    ) : (
                                        <span className="chip bg-line text-mute">hidden</span>
                                    )}
                                </td>
                                <td className="p-3">
                                    <div className="flex items-start gap-4 whitespace-nowrap">
                                        <Link
                                            href={`/admin/question-papers/${paper.id}/edit`}
                                            className="text-pri hover:underline"
                                        >
                                            Edit
                                        </Link>
                                        {paper.can_publish && (
                                            <PaperPublication
                                                id={paper.id}
                                                name={paper.name}
                                                rights={paper.rights_status}
                                                published={!!paper.published_at}
                                                ready={(paper.sources_count ?? 0) + paper.waiting > 0}
                                                small
                                            />
                                        )}
                                    </div>
                                </td>
                            </tr>
                        ))}
                        {papers.data.length === 0 && (
                            <tr>
                                <td colSpan={7} className="p-8 text-center text-mute">
                                    No papers added yet. Add one to start.
                                </td>
                            </tr>
                        )}
                    </tbody>
                </table>
            </div>
            <Pager page={papers} />
        </AdminLayout>
    );
}

/** UploadPrepared takes a file with a paper that was typed up and solved elsewhere. It goes up as soon as it is chosen. */
function UploadPrepared() {
    const form = useForm<{ file: File | null }>({ file: null });

    return (
        <div>
            <label className={`btn-soft cursor-pointer ${form.processing ? 'opacity-60' : ''}`}>
                {form.processing ? 'Uploading…' : 'Upload a prepared paper'}
                <input
                    type="file"
                    accept=".json"
                    className="sr-only"
                    disabled={form.processing}
                    onChange={(e) => {
                        const file = e.target.files?.[0];
                        e.target.value = '';
                        if (!file) return;
                        form.transform(() => ({ file }));
                        form.post('/admin/paper-drafts');
                    }}
                />
            </label>
            {form.errors.file && <p className="mt-1 max-w-xs text-sm text-bad">{form.errors.file}</p>}
        </div>
    );
}
