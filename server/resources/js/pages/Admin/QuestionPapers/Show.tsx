import { Link } from '@inertiajs/react';
import AdminLayout from '@/layouts/AdminLayout';
import type { Chapter, Subject } from '@/types';

interface LinkedQuestion {
    id: number;
    stem: string;
    status: string;
    subject?: Subject;
    chapter?: Chapter;
}

interface PaperSource {
    id: number;
    paper_item: string | null;
    question?: LinkedQuestion;
}

interface Paper {
    id: number;
    source_key: string;
    exam: string;
    board: string | null;
    year: number | null;
    paper_code: string | null;
    source_url: string;
    source_hash: string;
    rights_basis: string;
    rights_reference: string;
    rights_status: string;
    rights_verified_at: string;
    subject?: Subject;
    sources?: PaperSource[];
    sources_count: number | null;
}

export default function Show({ paper, canAddQuestions }: { paper: Paper; canAddQuestions: boolean }) {
    return (
        <AdminLayout title={paper.source_key}>
            <Link href="/admin/question-papers" className="text-sm text-mute hover:text-ink">
                ← Board papers
            </Link>
            <div className="mt-2 flex flex-wrap items-center justify-between gap-3">
                <div>
                    <h1 className="text-2xl font-bold">{paper.source_key}</h1>
                    <p className="mt-1 text-sm text-mute">
                        {[paper.exam, paper.board, paper.year, paper.subject?.name_en, paper.paper_code]
                            .filter(Boolean)
                            .join(' · ')}
                    </p>
                </div>
                <div className="flex gap-2">
                    <Link href={`/admin/question-papers/${paper.id}/edit`} className="btn-soft">
                        Edit paper
                    </Link>
                    {canAddQuestions && (
                        <Link href={`/admin/questions/create?paper_id=${paper.id}`} className="btn-pri">
                            Add a question
                        </Link>
                    )}
                </div>
            </div>

            {paper.rights_status !== 'authorized' && (
                <p className="mt-4 rounded-xl bg-warn-soft p-4 text-sm text-warn">
                    Rights are {paper.rights_status}. Questions from this paper will not appear to students unless
                    rights are authorized and the questions are published.
                </p>
            )}

            <section className="card mt-4 grid gap-4 p-4 sm:grid-cols-2">
                <Detail label="Rights basis" value={paper.rights_basis.replaceAll('_', ' ')} />
                <Detail label="Rights status" value={paper.rights_status} />
                <Detail label="Evidence reference" value={paper.rights_reference} />
                <Detail label="Verified at" value={paper.rights_verified_at || 'Not verified'} />
                <div className="sm:col-span-2">
                    <p className="text-xs font-semibold uppercase text-mute">Original paper</p>
                    <a
                        className="break-all text-pri hover:underline"
                        href={paper.source_url}
                        target="_blank"
                        rel="noreferrer"
                    >
                        {paper.source_url}
                    </a>
                    <p className="mt-1 break-all font-mono text-xs text-mute">SHA-256: {paper.source_hash}</p>
                </div>
            </section>

            <section className="mt-6">
                <h2 className="text-lg font-semibold">Linked questions ({paper.sources_count ?? 0})</h2>
                {!paper.sources?.length ? (
                    <p className="card mt-3 p-5 text-sm text-mute">
                        No questions linked yet. After rights are authorized, add questions from the editor here.
                    </p>
                ) : (
                    <ol className="card mt-3 divide-y divide-line">
                        {paper.sources.map((source) => (
                            <li key={source.id} className="flex flex-wrap items-start justify-between gap-3 p-3">
                                <div className="min-w-0">
                                    <p className="text-xs text-mute">{source.paper_item || 'Item label missing'}</p>
                                    <p className="mt-1 line-clamp-2 text-sm">
                                        {source.question?.stem ?? 'Question was deleted'}
                                    </p>
                                    <p className="mt-1 text-xs text-mute">
                                        {source.question?.subject?.name_en} · {source.question?.chapter?.name} ·{' '}
                                        {source.question?.status}
                                    </p>
                                </div>
                                {source.question && (
                                    <Link
                                        href={`/admin/questions/${source.question.id}/edit`}
                                        className="shrink-0 text-sm text-pri hover:underline"
                                    >
                                        Edit question
                                    </Link>
                                )}
                            </li>
                        ))}
                    </ol>
                )}
            </section>
        </AdminLayout>
    );
}

function Detail({ label, value }: { label: string; value: string }) {
    return (
        <div>
            <p className="text-xs font-semibold uppercase text-mute">{label}</p>
            <p className="mt-1 whitespace-pre-wrap text-sm">{value}</p>
        </div>
    );
}
