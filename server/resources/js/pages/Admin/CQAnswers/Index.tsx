import { Link } from '@inertiajs/react';
import Pager from '@/components/Pager';
import AdminLayout from '@/layouts/AdminLayout';
import type { Paginated } from '@/types';

interface Row {
    id: number;
    status: string;
    created_at: string;
    user?: { name: string };
    question?: { stem: string };
}

export default function CQAnswersIndex({ answers }: { answers: Paginated<Row> }) {
    return (
        <AdminLayout title="Written answers">
            <h1 className="text-2xl font-bold">Written answers · লিখিত উত্তর</h1>
            <p className="mt-1 text-sm text-mute">
                Creative answers from students in your classes, marked by the AI. Open one to change a part's mark.
            </p>
            <ul className="card mt-6 divide-y divide-line text-sm">
                {answers.data.map((a) => (
                    <li key={a.id}>
                        <Link
                            href={`/admin/cq-answers/${a.id}`}
                            className="flex flex-wrap items-center gap-3 p-3 hover:bg-pri-soft/40"
                        >
                            <b>{a.user?.name}</b>
                            <span className="min-w-0 flex-1 truncate text-mute">{a.question?.stem}</span>
                            <span className="chip bg-pri-soft text-pri">{a.status}</span>
                            <span className="text-xs text-mute">
                                {new Date(a.created_at).toLocaleDateString('en-GB')}
                            </span>
                        </Link>
                    </li>
                ))}
                {answers.data.length === 0 && <li className="p-6 text-center text-mute">No written answers yet.</li>}
            </ul>
            <Pager page={answers} />
        </AdminLayout>
    );
}
