import { router, useForm } from '@inertiajs/react';
import ParentSteps from '@/components/ParentSteps';
import { t } from '@/lib/lang';
import AppLayout from '@/layouts/AppLayout';

export interface ChildSummary {
    link_id: number;
    name: string;
    group: string;
    streak: number;
    best_streak: number;
    days_active: number;
    mastered: number;
    strong: number;
    mocks: number;
    answers: number;
    accuracy: number;
    weekly_sms: boolean;
    sms_language: string;
    summary_link: string;
}

/** SummaryCard is one child's week, read-only. */
export function SummaryCard({ child, children }: { child: ChildSummary; children?: React.ReactNode }) {
    const stats: [string, number | string][] = [
        [t('Streak'), t('{0} days', child.streak)],
        [t('Days studied this week'), `${child.days_active} / 7`],
        [t('Chapters mastered'), child.mastered],
        [t('Chapters strong'), child.strong],
        [t('Mock tests this week'), child.mocks],
        [t('Questions this week'), child.answers],
        [t('Right this week'), `${child.accuracy}%`],
    ];

    return (
        <article className="card p-5">
            <h2 className="text-lg font-semibold">
                {child.name} <span className="text-sm font-normal text-mute">{child.group}</span>
            </h2>
            <dl className="mt-3 grid gap-2 sm:grid-cols-2">
                {stats.map(([label, value]) => (
                    <div key={label} className="flex justify-between rounded-lg bg-bg p-3 text-sm">
                        <dt>{label}</dt>
                        <dd className="font-semibold">{value}</dd>
                    </div>
                ))}
            </dl>
            {children}
        </article>
    );
}

export default function ParentIndex({
    children,
    code,
    max,
    sms,
    hasPhone,
}: {
    children: ChildSummary[];
    /** The code from the link the child sent, or "". */
    code: string;
    max: number;
    sms: boolean;
    hasPhone: boolean;
}) {
    const form = useForm({ code });

    return (
        <AppLayout title={t('For parents')}>
            <h1 className="text-2xl font-bold">{t('For parents')}</h1>
            <p className="mt-1 text-sm text-mute">
                {t(
                    'Follow your child’s study with the code on their Prostuti profile page. You see a weekly summary only: streak, chapters mastered and mock tests, never their answers, messages or other students.',
                )}
            </p>

            {children.length < max && (
                <form
                    className="card mt-6 flex flex-wrap items-end gap-3 p-4"
                    onSubmit={(e) => {
                        e.preventDefault();
                        form.post('/parent/children', { onSuccess: () => form.setData('code', '') });
                    }}
                >
                    <label className="block grow text-sm">
                        <span className="font-medium">{t('Your child’s code')}</span>
                        <input
                            className="field mt-1 font-mono uppercase"
                            value={form.data.code}
                            onChange={(e) => form.setData('code', e.target.value)}
                            autoComplete="off"
                        />
                        {form.errors.code && <span className="text-xs text-bad">{form.errors.code}</span>}
                    </label>
                    <button className="btn-pri" disabled={form.processing}>
                        {t('Link')}
                    </button>
                </form>
            )}

            <div className="mt-6 grid gap-4">
                {children.length === 0 && (
                    <div className="card p-5 text-sm">
                        <h2 className="font-semibold">{t('How to get the code')}</h2>
                        <ParentSteps />
                    </div>
                )}
                {children.map((c) => (
                    <SummaryCard key={c.link_id} child={c}>
                        <div className="mt-4 flex flex-wrap items-center gap-4 text-sm">
                            {sms && (
                                <label className="flex items-center gap-2">
                                    <input
                                        type="checkbox"
                                        checked={c.weekly_sms}
                                        disabled={!hasPhone}
                                        onChange={(e) =>
                                            router.put(
                                                `/parent/children/${c.link_id}`,
                                                { weekly_sms: e.target.checked, sms_language: c.sms_language },
                                                { preserveScroll: true },
                                            )
                                        }
                                    />
                                    {t('Weekly text message')}
                                    {!hasPhone && (
                                        <span className="text-xs text-mute">{t('(add a phone number first)')}</span>
                                    )}
                                </label>
                            )}
                            {sms && c.weekly_sms && (
                                <select
                                    className="field w-auto py-1"
                                    aria-label={t('Text message language')}
                                    value={c.sms_language}
                                    onChange={(e) =>
                                        router.put(
                                            `/parent/children/${c.link_id}`,
                                            { weekly_sms: true, sms_language: e.target.value },
                                            { preserveScroll: true },
                                        )
                                    }
                                >
                                    <option value="bn">বাংলা</option>
                                    <option value="en">{t('English')}</option>
                                </select>
                            )}
                            <a href={c.summary_link} className="text-pri hover:underline">
                                {t('Private summary link')}
                            </a>
                            <button
                                type="button"
                                className="text-bad hover:underline"
                                onClick={() => router.delete(`/parent/children/${c.link_id}`, { preserveScroll: true })}
                            >
                                {t('Stop following')}
                            </button>
                        </div>
                    </SummaryCard>
                ))}
            </div>
        </AppLayout>
    );
}
