import { Link, router } from '@inertiajs/react';
import QuestionCard from '@/components/QuestionCard';
import { dateText } from '@/components/format';
import AdminLayout from '@/layouts/AdminLayout';
import type { Paginated } from '@/types';
import type { Report } from '@/types/admin';
import { reasonText } from '@/types/admin';

export default function Index({ reports, filters }: { reports: Paginated<Report>; filters: { status: string } }) {
    const resolve = (r: Report, status: string) =>
        router.put(`/admin/reports/${r.id}`, { status }, { preserveScroll: true });

    return (
        <AdminLayout title="Question reports">
            <div className="flex flex-wrap items-center justify-between gap-3">
                <h1 className="text-2xl font-bold">Question reports · প্রশ্নের ভুল</h1>
                <div className="flex gap-1">
                    {['open', 'fixed', 'dismissed'].map((s) => (
                        <Link
                            key={s}
                            href={`/admin/reports?status=${s}`}
                            className={filters.status === s ? 'btn-pri py-1.5' : 'btn-soft py-1.5'}
                        >
                            {s}
                        </Link>
                    ))}
                </div>
            </div>
            <p className="mt-1 text-sm text-mute">
                A question with 3 open reports is hidden from students automatically. Fix it and publish it again, or
                dismiss the reports.
            </p>

            <ul className="mt-4 space-y-3">
                {reports.data.map((r) => (
                    <li key={r.id} className="card p-4">
                        <div className="mb-3 flex flex-wrap items-center gap-2 rounded-lg bg-bad-soft p-2 text-sm">
                            <span className="font-semibold text-bad">{reasonText[r.reason] ?? r.reason}</span>
                            {r.note && <span>“{r.note}”</span>}
                            <span className="ml-auto text-xs text-mute">
                                {r.user?.name ?? 'App user'} · {dateText(r.created_at)}
                            </span>
                        </div>
                        {r.question && (
                            <QuestionCard q={r.question}>
                                <div className="mt-3 flex flex-wrap gap-2">
                                    <Link href={`/admin/questions/${r.question.id}/edit`} className="btn-pri py-1.5">
                                        Fix question
                                    </Link>
                                    {r.status === 'open' && (
                                        <>
                                            <button className="btn-soft py-1.5" onClick={() => resolve(r, 'fixed')}>
                                                Mark fixed
                                            </button>
                                            <button className="btn-soft py-1.5" onClick={() => resolve(r, 'dismissed')}>
                                                Dismiss (question is right)
                                            </button>
                                        </>
                                    )}
                                    {r.question.status === 'hidden' && (
                                        <button
                                            className="btn-soft py-1.5"
                                            onClick={() =>
                                                router.put(
                                                    '/admin/question-statuses',
                                                    { status: 'published', ids: [r.question_id] },
                                                    { preserveScroll: true },
                                                )
                                            }
                                        >
                                            Publish again
                                        </button>
                                    )}
                                </div>
                            </QuestionCard>
                        )}
                    </li>
                ))}
            </ul>
            {reports.data.length === 0 && (
                <p className="card mt-4 p-6 text-center text-mute">No {filters.status} reports. 🎉</p>
            )}
            {reports.next_page_url && (
                <Link href={reports.next_page_url} className="btn-soft mt-4">
                    More
                </Link>
            )}
        </AdminLayout>
    );
}
