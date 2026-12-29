import { Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';
import AdminArt from '@/components/AdminArt';
import { useAdminMenu } from '@/components/AdminNav';
import Icon from '@/components/Icon';
import { focus } from '@/components/SiteNav';
import { type MetricWeek, measures, weekLabel } from '@/components/SuccessMeasures';
import AdminLayout from '@/layouts/AdminLayout';
import { can, type SharedProps, type StaffAlert } from '@/types';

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
    /** When the last backup reached Google Drive, or null when that is not set up. */
    drive_copy: string | null;
    health: {
        last_deploy: { kind: 'deploy' | 'rollback'; commit: string | null; at: string } | null;
        errors_24h: { server_errors: number; failed_jobs: number };
    };
    // success is the latest week of measures, only for staff who may see analytics.
    success?: MetricWeek | null;
}

// Each status in plain words, in the order a question passes through them.
const statuses = [
    { key: 'published', label: 'Students can see', hint: 'Published', tone: 'text-ok' },
    { key: 'review', label: 'Waiting for a check', hint: 'In the review queue', tone: 'text-warn' },
    { key: 'draft', label: 'Not finished', hint: 'Drafts', tone: '' },
    { key: 'hidden', label: 'Hidden', hint: 'Students reported them', tone: 'text-bad' },
    { key: 'rejected', label: 'Sent back', hint: 'Rejected, to correct', tone: '' },
];

// The pages staff open most, best first. Home offers the first six that this person may open.
const quickPages = [
    '/admin/questions',
    '/admin/review',
    '/admin/ai',
    '/admin/exams',
    '/admin/users',
    '/admin/notices',
    '/admin/board',
    '/admin/tickets',
    '/admin/classes',
    '/teacher',
    '/admin/success',
];

interface Problem {
    title: string;
    hint: string;
    href?: string;
}

/** What is wrong with the site itself, in words an admin can act on. */
function siteProblems({
    setup,
    backup,
    drive_copy,
    health,
}: Pick<Props, 'setup' | 'backup' | 'drive_copy' | 'health'>): Problem[] {
    const hoursSince = (at: string) => (Date.now() - Date.parse(at)) / 3_600_000;
    const hoursOld = backup ? hoursSince(backup.at) : null;
    const { server_errors, failed_jobs } = health.errors_24h;
    const settings = (section: string) => `/admin/settings?section=${section}`;

    return [
        !setup.ai && {
            title: 'AI is off',
            hint: 'Add a Groq or Gemini key so AI can write questions and teach.',
            href: settings('ai'),
        },
        setup.phone &&
            setup.sms_gateway === 'log' && {
                title: 'SMS codes are not sent',
                hint: 'Phone sign-in is on, but no SMS company is set.',
                href: settings('sms'),
            },
        !setup.two_factor && {
            title: 'Staff accounts need more safety',
            hint: 'Ask all staff for a second code when they sign in.',
            href: settings('security'),
        },
        server_errors + failed_jobs > 0 && {
            title: `${server_errors + failed_jobs} errors in the last 24 hours`,
            hint: `${server_errors} on pages, ${failed_jobs} in background work. The server log has the details.`,
        },
        health.last_deploy?.kind === 'rollback' && {
            title: 'The last update was undone',
            hint: `The site went back to the version before it on ${when(health.last_deploy.at)}.`,
        },
        hoursOld === null
            ? {
                  title: 'No backup found',
                  hint: setup.backups_known
                      ? 'Check that the nightly backup runs on the server.'
                      : 'Set BACKUP_DIR on the server so this page can see the backups.',
              }
            : hoursOld >= 36 && { title: 'The last backup is old', hint: `It was made on ${when(backup!.at)}.` },
        drive_copy !== null &&
            hoursSince(drive_copy) >= 36 && {
                title: 'Backups stopped reaching Google Drive',
                hint: `The last copy arrived on ${when(drive_copy)}. Run deploy/setup-drive-backup.sh on the server again.`,
            },
    ].filter((x) => x !== false);
}

export default function Dashboard({ byStatus, stats, setup, backup, drive_copy, health, success }: Props) {
    const { auth, alerts = [] } = usePage<SharedProps & { alerts?: StaffAlert[] }>().props;
    const user = auth.user!;
    const { menu } = useAdminMenu();
    const mine = menu.flatMap((p) => p.items);
    const quick = quickPages
        .map((href) => mine.find((i) => i.href === href))
        .filter((i) => i !== undefined)
        .slice(0, 6);
    const problems = user.is_admin ? siteProblems({ setup, backup, drive_copy, health }) : [];
    const count = (s: string) => byStatus.find((b) => b.status === s)?.total ?? 0;
    const canList = can(user, 'questions.view') || can(user, 'questions.edit');

    return (
        <AdminLayout title="Home">
            <Today
                name={user.name}
                alerts={alerts}
                stats={stats}
                write={can(user, 'questions.edit')}
                problems={problems.length}
            />

            {quick.length > 0 && (
                <nav
                    aria-label="Quick start"
                    className="card mt-4 grid grid-cols-3 gap-y-3 rounded-3xl px-2 py-4 sm:mt-5 sm:grid-cols-6"
                >
                    {quick.map((i) => (
                        <Link
                            key={i.href}
                            href={i.href}
                            title={i.hint}
                            className={`group flex flex-col items-center gap-1 rounded-xl py-1 text-center text-sm font-semibold leading-tight ${focus}`}
                        >
                            <span className="transition-transform duration-200 group-hover:-translate-y-0.5">
                                <AdminArt page={i} />
                            </span>
                            {i.label}
                            <span lang="bn" className="font-normal text-mute">
                                {i.labelBn}
                            </span>
                        </Link>
                    ))}
                </nav>
            )}

            <div className="mt-6 grid gap-6 lg:grid-cols-[minmax(0,1fr)_360px] lg:items-start">
                <aside className="space-y-3 lg:order-2" aria-labelledby="waiting">
                    <h2 id="waiting" className="text-xl font-bold">
                        To do <Bn>করার আছে</Bn>
                    </h2>
                    {alerts.length + problems.length === 0 && (
                        <p className="card flex items-center gap-3 p-4 text-sm">
                            <span className="grid size-10 shrink-0 place-items-center rounded-full bg-ok-soft text-ok">
                                <Icon name="check" />
                            </span>
                            All done. New work will show up here.
                        </p>
                    )}
                    {alerts.map((a) => (
                        <Link
                            key={a.href}
                            href={a.href}
                            className={`card flex items-center gap-3 p-4 hover:border-pri ${focus}`}
                        >
                            <span className="grid h-11 min-w-11 shrink-0 place-items-center rounded-2xl bg-bad-soft px-2 text-lg font-bold text-bad tabular-nums">
                                {a.count.toLocaleString()}
                            </span>
                            <span className="min-w-0 flex-1 font-semibold leading-snug">{a.label}</span>
                            <Icon name="arrow" className="size-5 shrink-0 text-pri" />
                        </Link>
                    ))}
                    {problems.map((p) => (
                        <ProblemCard key={p.title} problem={p} />
                    ))}
                </aside>

                <div className="space-y-8">
                    <section aria-labelledby="bank">
                        <h2 id="bank" className="mb-3 text-xl font-bold">
                            Questions <Bn>প্রশ্ন</Bn>
                        </h2>
                        <div className="grid grid-cols-2 gap-3 sm:grid-cols-3">
                            {statuses.map((s) => (
                                <Figure
                                    key={s.key}
                                    value={count(s.key).toLocaleString()}
                                    label={s.label}
                                    hint={s.hint}
                                    tone={count(s.key) > 0 ? s.tone : ''}
                                    href={canList ? `/admin/questions?status=${s.key}` : undefined}
                                />
                            ))}
                            <Figure
                                value={stats.flagged.toLocaleString()}
                                label="Too easy or too hard"
                                hint="From students’ answers"
                                href={can(user, 'questions.publish') ? '/admin/adaptive' : undefined}
                            />
                        </div>
                    </section>

                    {success !== undefined && (
                        <section aria-labelledby="week">
                            <div className="mb-3 flex flex-wrap items-baseline justify-between gap-2">
                                <h2 id="week" className="text-xl font-bold">
                                    Last week <Bn>গত সপ্তাহ</Bn>
                                </h2>
                                <Link href="/admin/success" className="text-sm font-semibold text-pri hover:underline">
                                    See all weeks
                                </Link>
                            </div>
                            {success ? (
                                <>
                                    <p className="-mt-2 mb-3 text-sm text-mute">{weekLabel(success)}</p>
                                    <div className="grid grid-cols-2 gap-3 sm:grid-cols-3">
                                        {measures.map((m) => (
                                            <Figure key={m.key} value={m.show(success)} label={m.en} hint={m.bn} />
                                        ))}
                                    </div>
                                </>
                            ) : (
                                <p className="card p-4 text-sm text-mute">
                                    These numbers appear after the first night.
                                </p>
                            )}
                        </section>
                    )}

                    {user.is_admin && (
                        <details className="card group p-4">
                            <summary
                                className={`flex list-none items-center justify-between gap-3 font-semibold ${focus}`}
                            >
                                Server details, for the person who runs the server
                                <Icon
                                    name="chevron"
                                    className="size-5 shrink-0 text-mute transition-transform group-open:rotate-180"
                                />
                            </summary>
                            <dl className="mt-3 divide-y divide-line text-sm">
                                <Row label="Last update">
                                    {health.last_deploy
                                        ? `${when(health.last_deploy.at)}, ${health.last_deploy.kind === 'rollback' ? 'rolled back' : 'deployed'}${health.last_deploy.commit ? ` · ${health.last_deploy.commit}` : ''}`
                                        : 'Not recorded yet. Run deploy/deploy.sh on the server.'}
                                </Row>
                                <Row label="Last backup">
                                    {backup
                                        ? `${when(backup.at)} · ${backup.name} · ${(backup.bytes / 1_048_576).toFixed(1)} MB`
                                        : 'None found'}
                                </Row>
                                <Row label="Copy in Google Drive">
                                    {drive_copy
                                        ? when(drive_copy)
                                        : 'Not set up. Run deploy/setup-drive-backup.sh on the server.'}
                                </Row>
                                <Row label="Errors in the last 24 hours">
                                    {health.errors_24h.server_errors} server errors, {health.errors_24h.failed_jobs}{' '}
                                    failed jobs
                                </Row>
                                <Row label="Sign-in">{signInText(setup)}</Row>
                                <Row label="AI today">
                                    {stats.ai_ok_today.toLocaleString()} answers, {stats.ai_failed_today} failed,{' '}
                                    {stats.ai_tokens_today.toLocaleString()} tokens
                                </Row>
                                <Row label="AI this month">
                                    {stats.ai_tokens_month.toLocaleString()} tokens
                                    {setup.ai_budget > 0 && ` of ${setup.ai_budget.toLocaleString()}`}
                                </Row>
                            </dl>
                        </details>
                    )}
                </div>
            </div>
        </AdminLayout>
    );
}

/** The first thing staff see: how much is waiting, one button to start on it, and how the site does today. */
function Today({
    name,
    alerts,
    stats,
    write,
    problems,
}: {
    name: string;
    alerts: StaffAlert[];
    stats: Record<string, number>;
    write: boolean;
    problems: number;
}) {
    const waiting = alerts.reduce((n, a) => n + a.count, 0);
    const button =
        'inline-flex min-h-13 w-full items-center justify-center gap-2 rounded-2xl bg-sun px-6 text-lg font-bold text-sun-ink outline-none transition hover:brightness-105 focus-visible:ring-4 focus-visible:ring-white/50 sm:w-auto';
    const today = [
        ['Students studying', stats.active_today],
        ['New students', stats.new_students],
        ['Tests started', stats.tests_today],
        ['All students', stats.students],
    ] as const;

    return (
        <section className="rounded-3xl bg-board p-5 text-white sm:p-7">
            <div className="flex flex-wrap items-center gap-6 md:flex-nowrap lg:gap-10">
                <div className="min-w-0 flex-1 basis-full md:basis-0">
                    <h1 className="text-3xl leading-tight font-bold text-balance lg:text-4xl lg:leading-tight">
                        Hello, {name.split(' ')[0]}!
                    </h1>
                    <p className="mt-1 text-xl font-semibold text-balance">
                        {waiting > 0
                            ? `${waiting.toLocaleString()} ${waiting === 1 ? 'thing is' : 'things are'} waiting for you`
                            : problems > 0
                              ? 'No work from students is waiting'
                              : 'Nothing is waiting for you'}
                    </p>
                    <p className="mt-0.5 text-board-mute">
                        {waiting > 0
                            ? `Start with: ${alerts[0].label}`
                            : problems > 0
                              ? 'The site itself needs a look. See To do below.'
                              : 'A good time to add a few new questions.'}
                    </p>
                    {(waiting > 0 || write) && (
                        <div className="mt-4">
                            <Link href={waiting > 0 ? alerts[0].href : '/admin/questions/create'} className={button}>
                                {waiting > 0 ? 'Start' : 'Write a question'}
                                <Icon name="arrow" />
                            </Link>
                        </div>
                    )}
                </div>
                <div className="w-full min-w-0 rounded-2xl bg-black/20 p-4 md:w-88 md:shrink-0">
                    <p className="font-semibold">
                        Today <span lang="bn">আজ</span>
                    </p>
                    <dl className="mt-3 grid grid-cols-2 gap-x-4 gap-y-3">
                        {today.map(([label, value]) => (
                            <div key={label} className="flex flex-col-reverse">
                                <dt className="text-sm text-board-mute">{label}</dt>
                                <dd className="font-display text-3xl leading-tight font-bold text-sun tabular-nums">
                                    {value.toLocaleString()}
                                </dd>
                            </div>
                        ))}
                    </dl>
                </div>
            </div>
        </section>
    );
}

function Bn({ children }: { children: string }) {
    return (
        <span lang="bn" className="text-base font-normal text-mute">
            {children}
        </span>
    );
}

function ProblemCard({ problem }: { problem: Problem }) {
    const body = (
        <>
            <span className="grid size-11 shrink-0 place-items-center rounded-2xl bg-warn-soft text-xl font-bold text-warn">
                <span aria-hidden="true">!</span>
            </span>
            <span className="min-w-0 flex-1">
                <span className="block font-semibold leading-snug">{problem.title}</span>
                <span className="block text-sm break-words text-mute">{problem.hint}</span>
            </span>
        </>
    );
    return problem.href ? (
        <Link href={problem.href} className={`card flex items-center gap-3 p-4 hover:border-pri ${focus}`}>
            {body}
            <Icon name="arrow" className="size-5 shrink-0 text-pri" />
        </Link>
    ) : (
        <div className="card flex items-center gap-3 p-4">{body}</div>
    );
}

function Row({ label, children }: { label: string; children: ReactNode }) {
    return (
        <div className="grid gap-x-4 py-2.5 sm:grid-cols-[12rem_1fr]">
            <dt className="text-mute">{label}</dt>
            <dd className="min-w-0 break-words">{children}</dd>
        </div>
    );
}

function signInText(s: Setup): string {
    const ways = [s.google && 'Google', s.phone && 'phone code'].filter(Boolean);
    return ways.length ? `Students sign in with ${ways.join(' and ')}` : 'No sign-in method is on';
}

const when = (at: string) => new Date(at).toLocaleString('en-GB', { dateStyle: 'medium', timeStyle: 'short' });

function Figure({
    value,
    label,
    hint,
    tone = '',
    href,
}: {
    value: string;
    label: string;
    hint: string;
    tone?: string;
    href?: string;
}) {
    const body = (
        <>
            <span className={`block font-display text-3xl leading-tight font-bold ${tone}`}>{value}</span>
            <span className="block text-sm font-semibold">{label}</span>
            <span className="block text-xs text-mute">{hint}</span>
        </>
    );
    return href ? (
        <Link href={href} className={`card p-4 hover:border-pri ${focus}`}>
            {body}
        </Link>
    ) : (
        <div className="card p-4">{body}</div>
    );
}
