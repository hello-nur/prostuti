import { Link } from '@inertiajs/react';
import AdminLayout from '@/layouts/AdminLayout';

interface Props {
    byStatus: { status: string; total: number }[];
    stats: Record<string, number>;
    aiConfigured: boolean;
}

const statusLabel: Record<string, string> = {
    published: 'Published',
    review: 'Waiting for review',
    draft: 'Drafts',
    hidden: 'Hidden (reported)',
    rejected: 'Rejected',
};

export default function Dashboard({ byStatus, stats, aiConfigured }: Props) {
    const count = (s: string) => byStatus.find((b) => b.status === s)?.total ?? 0;

    return (
        <AdminLayout title="Overview">
            <h1 className="text-2xl font-bold">Overview</h1>
            {!aiConfigured && (
                <p className="card mt-4 border-warn bg-warn-soft p-4 text-sm text-warn">
                    No AI key is set on the server, so AI questions are off. Add GROQ_API_KEY or GEMINI_API_KEY to the
                    server's .env file.
                </p>
            )}

            <h2 className="mt-6 mb-3 font-semibold">Question bank</h2>
            <div className="grid grid-cols-2 gap-3 md:grid-cols-5">
                {Object.keys(statusLabel).map((s) => (
                    <Link key={s} href={`/admin/questions?status=${s}`} className="card p-4 hover:border-pri">
                        <p className="text-2xl font-bold">{count(s)}</p>
                        <p className="text-xs text-mute">{statusLabel[s]}</p>
                    </Link>
                ))}
            </div>

            <h2 className="mt-8 mb-3 font-semibold">Today</h2>
            <div className="grid grid-cols-2 gap-3 md:grid-cols-3">
                <Card label="Open reports" value={stats.open_reports} href="/admin/reports" />
                <Card label="Students" value={stats.students} />
                <Card label="New sign-ups today" value={stats.new_students} />
                <Card label="Tests started today" value={stats.tests_today} />
                <Card label="AI calls today" value={stats.ai_ok_today} />
                <Card label="Failed AI calls today" value={stats.ai_failed_today} />
            </div>
        </AdminLayout>
    );
}

function Card({ label, value, href }: { label: string; value: number; href?: string }) {
    const body = (
        <>
            <p className="text-2xl font-bold">{value}</p>
            <p className="text-xs text-mute">{label}</p>
        </>
    );
    return href ? (
        <Link href={href} className="card p-4 hover:border-pri">
            {body}
        </Link>
    ) : (
        <div className="card p-4">{body}</div>
    );
}
