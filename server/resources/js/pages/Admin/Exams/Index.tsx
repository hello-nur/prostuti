import { Link } from '@inertiajs/react';
import Pager from '@/components/Pager';
import AdminLayout from '@/layouts/AdminLayout';
import { dhakaTime, type Exam, type Paginated } from '@/types';

interface Listed extends Exam {
    sittings: number;
}

function stage(e: Listed, now: string) {
    if (e.status === 'draft') return { text: 'Draft', tone: 'bg-line text-mute' };
    if (e.kind === 'mock') return { text: 'Open', tone: 'bg-ok-soft text-ok' };
    if (e.starts_at && Date.parse(now) < Date.parse(e.starts_at))
        return { text: 'Scheduled', tone: 'bg-warn-soft text-warn' };
    if (e.ends_at && Date.parse(now) >= Date.parse(e.ends_at)) return { text: 'Ended', tone: 'bg-line text-mute' };
    return { text: 'Live now', tone: 'bg-bad-soft text-bad' };
}

export default function Index({ exams, now }: { exams: Paginated<Listed>; now: string }) {
    return (
        <AdminLayout title="Exams">
            <div className="flex flex-wrap items-center justify-between gap-3">
                <div>
                    <h1 className="text-2xl font-bold">Exams</h1>
                    <p className="mt-1 text-sm text-mute">Live exams at a fixed time, and model tests open any time.</p>
                </div>
                <Link href="/admin/exams/create" className="btn-pri">
                    New exam
                </Link>
            </div>

            {exams.data.length === 0 ? (
                <p className="card mt-6 p-6 text-center text-mute">No exams yet. Build the first one.</p>
            ) : (
                <div className="card mt-6 overflow-x-auto">
                    <table className="w-full text-left text-sm">
                        <thead className="text-mute">
                            <tr>
                                <th className="p-3">Exam</th>
                                <th className="p-3">When</th>
                                <th className="p-3 text-right">Questions</th>
                                <th className="p-3 text-right">Sat</th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-line">
                            {exams.data.map((e) => {
                                const s = stage(e, now);
                                return (
                                    <tr key={e.id}>
                                        <td className="p-3">
                                            <Link
                                                href={`/admin/exams/${e.id}/edit`}
                                                className="font-medium hover:text-pri"
                                            >
                                                {e.title}
                                            </Link>
                                            <span className="mt-1 flex flex-wrap items-center gap-2 text-xs text-mute">
                                                <span className={`chip ${s.tone}`}>{s.text}</span>
                                                {e.kind === 'live' ? 'Live' : 'Model test'} ·{' '}
                                                {e.track?.name_en ?? 'Every student'} · {e.duration_minutes} min
                                            </span>
                                        </td>
                                        <td className="p-3 text-xs text-mute">
                                            {e.starts_at ? dhakaTime(e.starts_at) : 'Any time'}
                                        </td>
                                        <td className="p-3 text-right tabular-nums">{e.questions_count ?? 0}</td>
                                        <td className="p-3 text-right tabular-nums">{e.sittings}</td>
                                    </tr>
                                );
                            })}
                        </tbody>
                    </table>
                </div>
            )}
            <Pager page={exams} />
        </AdminLayout>
    );
}
