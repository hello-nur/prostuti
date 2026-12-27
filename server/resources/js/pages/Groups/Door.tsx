import { Link, router, usePage } from '@inertiajs/react';
import { Cover, Emblem, Openness, RuleList, memberCount } from '@/components/group/GroupCover';
import type { OpenGroup } from '@/components/group/types';
import AppLayout from '@/layouts/AppLayout';
import { t } from '@/lib/lang';

interface Banned {
    id: number;
    name: string;
    key: string;
    cover: string;
    emblem: string;
    reason: string;
}

/** A public group for a student who is not in it yet, or a group our team closed for those who were. */
export default function Door({ group, banned }: { group?: OpenGroup; banned?: Banned }) {
    const { errors } = usePage<{ errors: Record<string, string> }>().props;
    const look = group ?? banned!;

    return (
        <AppLayout title={look.name}>
            <div className="mx-auto max-w-xl">
                <Link href="/groups" className="text-sm text-mute hover:text-pri">
                    ← {t('Study groups')}
                </Link>
                <section className="card mt-2">
                    <Cover look={look} className="h-32 rounded-t-2xl" />
                    <div className="space-y-4 px-5 pb-5">
                        <div className="flex items-start gap-3">
                            <Emblem emblem={look.emblem} className="-mt-8 size-20 text-4xl" />
                            <div className="min-w-0 pt-2">
                                <h1 className="text-xl font-bold break-words">{look.name}</h1>
                                {group && (
                                    <p className="text-sm text-mute">
                                        <Openness open /> · {memberCount(group.members)}
                                    </p>
                                )}
                            </div>
                        </div>
                        {banned && (
                            <>
                                <div className="rounded-xl bg-bad-soft p-4 text-sm">
                                    <p className="font-semibold">🚫 {t('Our team has closed this group.')}</p>
                                    <p className="mt-1 break-words">{banned.reason}</p>
                                </div>
                                <button className="btn-soft" onClick={() => router.delete(`/groups/${banned.id}`)}>
                                    {t('Leave the group')}
                                </button>
                            </>
                        )}
                        {group && (
                            <>
                                {group.about && <p className="break-words whitespace-pre-line">{group.about}</p>}
                                <ul className="space-y-1 text-sm text-mute">
                                    <li>👑 {t('Led by {0}', group.leader)}</li>
                                    <li>⚡ {t('{0} XP together this week', group.week_xp)}</li>
                                    {group.exam_name && <li>📅 {group.exam_name}</li>}
                                    <li>
                                        🔑 {t('Key')} <b className="tracking-wider text-ink">{group.key}</b>
                                    </li>
                                </ul>
                                {group.rules && (
                                    <div className="rounded-xl bg-pri-soft p-4 text-sm">
                                        <h2 className="mb-2 font-semibold">📜 {t('Group rules')}</h2>
                                        <RuleList rules={group.rules} />
                                    </div>
                                )}
                                {Object.values(errors).length > 0 && (
                                    <p className="text-sm text-bad" role="alert">
                                        {Object.values(errors).join(' ')}
                                    </p>
                                )}
                                <button
                                    className="btn-pri w-full"
                                    disabled={group.full}
                                    onClick={() => router.post(`/groups/${group.id}/membership`)}
                                >
                                    {group.full
                                        ? t('This group is full')
                                        : group.rules
                                          ? t('Agree to the rules and join')
                                          : t('Join the group')}
                                </button>
                                <p className="text-center text-xs text-mute">
                                    {t('You see the posts and the members after you join.')}
                                </p>
                            </>
                        )}
                    </div>
                </section>
            </div>
        </AppLayout>
    );
}
