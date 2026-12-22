import { Link, usePage } from '@inertiajs/react';
import { type MetricWeek, measures, weekLabel } from '@/components/SuccessMeasures';
import AdminLayout from '@/layouts/AdminLayout';
import { can, type SharedProps } from '@/types';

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
    health: {
        last_deploy: { kind: 'deploy' | 'rollback'; commit: string | null; at: string } | null;
        errors_24h: { server_errors: number; failed_jobs: number };
    };
    // success is the latest week of measures, only for staff who may see analytics.
    success?: MetricWeek | null;
}

const statusLabel: Record<string, string> = {
    published: 'Published',
    review: 'Waiting for review',
    draft: 'Drafts',
    hidden: 'Hidden (reported)',
    rejected: 'Rejected',
};

export default function Dashboard({ byStatus, stats, setup, backup, health, success }: Props) {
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
    ];

    return (
        <AdminLayout title="Overview">
            <div className="flex flex-wrap items-center justify-between gap-3">
                <h1 className="text-2xl font-bold">Overview</h1>
                <Link href="/admin/menu" className="btn-soft py-1.5 text-sm">
                    See all admin pages · সব পাতা
                </Link>
            </div>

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
                <Card
                    label="New problem reports"
                    value={stats.new_tickets}
                    href={can(user, 'support.handle') ? '/admin/tickets?status=open' : undefined}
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

            {success !== undefined && (
                <>
                    <h2 className="mt-8 mb-3 font-semibold">
                        Last week{success ? ` · ${weekLabel(success)}` : ''}{' '}
                        <Link href="/admin/success" className="text-sm font-normal text-pri">
                            All weeks
                        </Link>
                    </h2>
                    {success ? (
                        <div className="grid grid-cols-2 gap-3 md:grid-cols-4">
                            {measures.map((m) => (
                                <div key={m.key} className="card p-4">
                                    <p className="text-2xl font-bold">{m.show(success)}</p>
                                    <p className="text-xs text-mute">{m.en}</p>
                                </div>
                            ))}
                        </div>
                    ) : (
                        <p className="card p-4 text-sm text-mute">Success measures appear after the first night.</p>
                    )}
                </>
            )}

            {user.is_admin && (
                <>
                    <h2 className="mt-8 mb-3 font-semibold">Site health</h2>
                    <div className="grid grid-cols-1 gap-3 md:grid-cols-3">
                        <HealthCard
                            label="Last deploy"
                            ok={health.last_deploy !== null && health.last_deploy.kind === 'deploy'}
                            value={health.last_deploy ? when(health.last_deploy.at) : 'Not recorded yet'}
                            sub={
                                health.last_deploy
                                    ? `${health.last_deploy.kind === 'rollback' ? 'Rolled back' : 'Deployed'}${health.last_deploy.commit ? ` · ${health.last_deploy.commit}` : ''}`
                                    : 'Run deploy/deploy.sh on the server'
                            }
                        />
                        <HealthCard
                            label="Last backup"
                            ok={backupAge !== null && backupAge < 36}
                            value={backup ? when(backup.at) : 'None found'}
                            sub={
                                backup
                                    ? `${backup.name} · ${(backup.bytes / 1_048_576).toFixed(1)} MB`
                                    : setup.backups_known
                                      ? 'Check the backup timer'
                                      : 'Set BACKUP_DIR so the app can see backups'
                            }
                        />
                        <HealthCard
                            label="Errors in the last 24 hours"
                            ok={health.errors_24h.server_errors + health.errors_24h.failed_jobs === 0}
                            value={(health.errors_24h.server_errors + health.errors_24h.failed_jobs).toLocaleString()}
                            sub={`${health.errors_24h.server_errors} server errors · ${health.errors_24h.failed_jobs} failed jobs`}
                        />
                    </div>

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

const when = (at: string) => new Date(at).toLocaleString('en-GB', { dateStyle: 'medium', timeStyle: 'short' });

function HealthCard({ label, value, sub, ok }: { label: string; value: string; sub: string; ok: boolean }) {
    return (
        <div className="card p-4">
            <p className="flex items-center gap-2 text-xs text-mute">
                <span className={ok ? 'text-ok' : 'text-warn'} aria-hidden="true">
                    {ok ? '✓' : '!'}
                </span>
                {label}
            </p>
            <p className="mt-1 text-lg font-bold">{value}</p>
            <p className="mt-1 text-xs break-all text-mute">{sub}</p>
        </div>
    );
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
