import { Link, usePage } from '@inertiajs/react';
import AdminLayout from '@/layouts/AdminLayout';
import type { SharedProps } from '@/types';

interface Setup {
    ai: boolean;
    ai_budget: number;
    google: boolean;
    phone: boolean;
    sms_gateway: string;
    two_factor: boolean;
    backups_known: boolean;
}

interface Props {
    byStatus: { status: string; total: number }[];
    stats: Record<string, number>;
    setup: Setup;
    backup: { name: string; bytes: number; at: string } | null;
}

const statusLabel: Record<string, string> = {
    published: 'Published',
    review: 'Waiting for review',
    draft: 'Drafts',
    hidden: 'Hidden (reported)',
    rejected: 'Rejected',
};

export default function Dashboard({ byStatus, stats, setup, backup }: Props) {
    const user = usePage<SharedProps>().props.auth.user!;
    const count = (s: string) => byStatus.find((b) => b.status === s)?.total ?? 0;
    const backupAge = backup ? (Date.now() - Date.parse(backup.at)) / 3_600_000 : null;
    const checks = [
        { ok: setup.ai, text: setup.ai ? 'AI key is set' : 'No AI key: AI questions and the tutor are off' },
        { ok: setup.google || setup.phone, text: signInText(setup) },
        {
            ok: !setup.phone || setup.sms_gateway !== 'log',
            text:
                setup.phone && setup.sms_gateway === 'log'
                    ? 'Phone sign-in is on, but codes are only written to the log. Set an SMS gateway.'
                    : 'SMS gateway is ready',
        },
        {
            ok: setup.two_factor,
            text: setup.two_factor ? 'Two-factor is required for staff' : 'Two-factor is optional for staff',
        },
        {
            ok: backupAge !== null && backupAge < 36,
            text: !setup.backups_known
                ? 'The app cannot see the backup folder (set BACKUP_DIR)'
                : backup
                  ? `Last backup ${new Date(backup.at).toLocaleString('en-GB')} (${(backup.bytes / 1_048_576).toFixed(1)} MB)`
                  : 'No backup found yet',
        },
    ];

    return (
        <AdminLayout title="Overview">
            <h1 className="text-2xl font-bold">Overview</h1>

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
            <div className="grid grid-cols-2 gap-3 md:grid-cols-4">
                <Card
                    label="Open reports"
                    value={stats.open_reports}
                    href={user.can_review ? '/admin/reports' : undefined}
                />
                <Card
                    label="Published but too easy or hard"
                    value={stats.flagged}
                    href={user.can_review ? '/admin/questions?status=published&flag=too_hard' : undefined}
                />
                <Card label="Students" value={stats.students} />
                <Card label="New sign-ups today" value={stats.new_students} />
                <Card label="Students active today" value={stats.active_today} />
                <Card label="Tests started today" value={stats.tests_today} />
                <Card label="AI calls today" value={stats.ai_ok_today} sub={`${stats.ai_failed_today} failed`} />
                <Card
                    label="AI tokens this month"
                    value={stats.ai_tokens_month}
                    sub={
                        setup.ai_budget
                            ? `of ${setup.ai_budget.toLocaleString()} budget`
                            : `${stats.ai_tokens_today.toLocaleString()} today`
                    }
                />
            </div>

            {user.is_admin && (
                <>
                    <h2 className="mt-8 mb-3 font-semibold">Setup</h2>
                    <ul className="card divide-y divide-line">
                        {checks.map((c) => (
                            <li key={c.text} className="flex items-center gap-3 p-3 text-sm">
                                <span className={c.ok ? 'text-ok' : 'text-warn'} aria-hidden="true">
                                    {c.ok ? '✓' : '!'}
                                </span>
                                <span>{c.text}</span>
                            </li>
                        ))}
                    </ul>
                    <Link href="/admin/settings" className="mt-3 inline-block text-sm text-pri hover:underline">
                        Open settings →
                    </Link>
                </>
            )}
        </AdminLayout>
    );
}

function signInText(s: Setup): string {
    const ways = [s.google && 'Google', s.phone && 'phone code'].filter(Boolean);
    return ways.length ? `Students sign in with ${ways.join(' and ')}` : 'No sign-in method is on';
}

function Card({ label, value, href, sub }: { label: string; value: number; href?: string; sub?: string }) {
    const body = (
        <>
            <p className="text-2xl font-bold">{(value ?? 0).toLocaleString()}</p>
            <p className="text-xs text-mute">{label}</p>
            {sub && <p className="mt-1 text-xs text-mute">{sub}</p>}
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
