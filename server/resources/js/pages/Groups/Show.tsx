import { Link, router, usePage } from '@inertiajs/react';
import { useState } from 'react';
import { confirmAction } from '@/components/confirm';
import { dateText } from '@/components/format';
import CopyText from '@/components/group/CopyText';
import Face from '@/components/group/Face';
import { Cover, Emblem, Openness, RuleList, memberCount } from '@/components/group/GroupCover';
import GroupPosts, { FileLink } from '@/components/group/GroupPosts';
import Invite from '@/components/group/Invite';
import Manage from '@/components/group/Manage';
import Members from '@/components/group/Members';
import More from '@/components/group/More';
import { Plan, Practices, Weak } from '@/components/group/Study';
import type { Group, SubjectOption } from '@/components/group/types';
import Icon from '@/components/Icon';
import AppLayout from '@/layouts/AppLayout';
import { t } from '@/lib/lang';
import type { SharedProps } from '@/types';

const quiet = { preserveScroll: true, preserveState: true };

type Tab = 'posts' | 'study' | 'members' | 'files' | 'about' | 'manage';

export default function GroupPage({
    group,
    subjects,
    playable,
}: {
    group: Group;
    subjects: SubjectOption[];
    /** The subjects that have questions to practise. */
    playable: number[];
}) {
    const { auth, errors } = usePage<SharedProps & { errors: Record<string, string> }>().props;
    const [tab, setTab] = useState<Tab>('posts');
    const problem = Object.values(errors);
    const waiting = group.queue.length + group.asking.length;
    const tabs: [Tab, string][] = [
        ['posts', t('Posts')],
        ['study', t('Study')],
        ['members', t('Members')],
        ...(group.feed.typed ? [['files', t('Files')] as [Tab, string]] : []),
        ['about', t('About and rules')],
        ...(group.runs ? [['manage', t('Manage')] as [Tab, string]] : []),
    ];

    return (
        <AppLayout title={group.name}>
            <Link href="/groups" className="text-sm text-mute hover:text-pri">
                ← {t('Study groups')}
            </Link>
            <header className="card mt-2">
                <Cover look={group} className="h-28 rounded-t-2xl sm:h-40" />
                <div className="px-4 sm:px-5">
                    <div className="flex items-start gap-3 sm:gap-4">
                        <Emblem
                            emblem={group.emblem}
                            className="-mt-8 size-20 text-4xl sm:-mt-10 sm:size-24 sm:text-5xl"
                        />
                        <div className="min-w-0 flex-1 pt-2">
                            <h1 className="text-xl leading-tight font-bold break-words sm:text-2xl">{group.name}</h1>
                            <p className="mt-0.5 text-sm text-mute">
                                <Openness open={group.public} /> · {memberCount(group.people.length)}
                            </p>
                        </div>
                    </div>
                    <div className="mt-3 flex flex-wrap items-center gap-x-4 gap-y-2">
                        <span className="flex items-center gap-1.5 text-sm text-mute">
                            <Icon name="key" className="size-4" /> {t('Key')}
                            <CopyText text={group.key} className="tracking-wider" />
                        </span>
                        <span className="flex -space-x-2" aria-hidden="true">
                            {group.people.slice(0, 6).map((m) => (
                                <Face
                                    key={m.id}
                                    name={m.name}
                                    icon={m.avatar_icon}
                                    className="size-8 rounded-full text-xs ring-2 ring-card"
                                />
                            ))}
                        </span>
                        <span className="ml-auto flex items-center gap-2">
                            {(group.runs || group.public) && (
                                <button className="btn-pri" onClick={() => setTab('members')}>
                                    <Icon name="plus" className="size-4" /> {t('Invite')}
                                </button>
                            )}
                            <GroupMenu group={group} />
                        </span>
                    </div>
                    <nav
                        aria-label={t('Parts of the group')}
                        className="-mx-4 mt-3 flex overflow-x-auto border-t border-line px-2 sm:-mx-5 sm:px-3"
                    >
                        {tabs.map(([id, name]) => (
                            <button
                                key={id}
                                aria-current={tab === id ? 'page' : undefined}
                                className={`min-h-12 shrink-0 border-b-3 px-3 text-sm font-semibold ${tab === id ? 'border-pri text-pri' : 'border-transparent text-mute hover:text-ink'} ${id === 'manage' ? 'sm:ml-auto' : ''}`}
                                onClick={() => setTab(id)}
                            >
                                {name}
                                {id === 'manage' && waiting > 0 && (
                                    <span className="chip ml-1.5 bg-sun text-sun-ink">{waiting}</span>
                                )}
                            </button>
                        ))}
                    </nav>
                </div>
            </header>
            {problem.length > 0 && (
                <p className="card sticky top-20 z-10 mt-3 border-bad p-3 text-sm text-bad" role="alert">
                    {problem.join(' ')}
                </p>
            )}
            <div className="mt-4">
                {tab === 'posts' && (
                    <div className="grid items-start gap-4 lg:grid-cols-[minmax(0,1fr)_19rem] lg:grid-rows-[auto_1fr]">
                        <div className="lg:col-start-2 lg:row-start-1">
                            <Goal group={group} />
                        </div>
                        <div className="lg:col-start-1 lg:row-span-2 lg:row-start-1">
                            <GroupPosts group={group} subjects={subjects} />
                        </div>
                        <aside className="space-y-4 max-lg:hidden lg:col-start-2">
                            {group.rules && (
                                <section className="card p-4 text-sm">
                                    <h2 className="mb-2 font-semibold">{t('Group rules')}</h2>
                                    <RuleList rules={group.rules} />
                                </section>
                            )}
                            <Together group={group} onStudy={() => setTab('study')} />
                        </aside>
                    </div>
                )}
                {tab === 'study' && (
                    <div className="grid items-start gap-4 lg:grid-cols-2">
                        <Practices group={group} subjects={subjects.filter((s) => playable.includes(s.id))} />
                        <div className="space-y-4">
                            <Plan group={group} subjects={subjects} />
                            {group.weak.length > 0 && <Weak group={group} />}
                        </div>
                    </div>
                )}
                {tab === 'members' && (
                    <div className="grid items-start gap-4 lg:grid-cols-[minmax(0,1fr)_22rem]">
                        {(group.runs || group.public) && (
                            <div className="lg:order-2">
                                <Invite group={group} />
                            </div>
                        )}
                        <Members group={group} me={auth.user?.id} />
                    </div>
                )}
                {tab === 'files' && <Library group={group} />}
                {tab === 'about' && <About group={group} />}
                {tab === 'manage' && <Manage group={group} subjects={subjects} />}
            </div>
        </AppLayout>
    );
}

function GroupMenu({ group }: { group: Group }) {
    const url = `/groups/${group.id}`;
    return (
        <More
            label={t('More about the group')}
            choices={[
                {
                    text: group.muted ? `🔔 ${t('Turn notifications on')}` : `🔕 ${t('Turn notifications off')}`,
                    onClick: () => router.put(`${url}/notifications`, { muted: !group.muted }, quiet),
                },
                {
                    text: t('Report the group'),
                    onClick: () => {
                        const reason = prompt(t('What is wrong with this group? (optional)'));
                        if (reason !== null) router.post(`${url}/reports`, { reason }, quiet);
                    },
                },
                {
                    text: t('Leave the group'),
                    bad: true,
                    onClick: async () => {
                        const sure = await confirmAction({
                            title: t('Leave {0}?', group.name),
                            text: group.is_owner
                                ? t('A moderator, or the member who joined first, becomes the leader.')
                                : group.public
                                  ? t('You can join again any time.')
                                  : t('You need the leader to let you in again.'),
                            confirm: t('Leave'),
                            tone: 'bad',
                        });
                        if (sure) router.delete(url);
                    },
                },
            ]}
        />
    );
}

function Goal({ group }: { group: Group }) {
    const percent = Math.min(100, Math.round((group.week_xp / group.weekly_goal) * 100));
    return (
        <section className="card p-4">
            <div className="flex items-baseline justify-between gap-3">
                <h2 className="font-semibold">{t("This week's goal")}</h2>
                <span className="font-bold text-pri tabular-nums">{percent}%</span>
            </div>
            <div className="mt-2 h-2.5 overflow-hidden rounded-full bg-line">
                <div className="h-full rounded-full bg-pri" style={{ width: `${percent}%` }} />
            </div>
            <p className="mt-2 text-sm text-mute">
                {t('{0} / {1} XP together this week', group.week_xp, group.weekly_goal)}
            </p>
            {percent >= 100 && (
                <p className="mt-1 text-sm font-semibold text-ok">
                    🤝 {t('Goal reached! Everyone who helped gets a badge.')}
                </p>
            )}
            {group.exam_days !== null && (
                <p className="mt-3 border-t border-line pt-3 font-semibold">
                    📅{' '}
                    {group.exam_days === 0
                        ? t('{0} is today. Good luck!', group.exam_name)
                        : t('{0} days to {1}', group.exam_days, group.exam_name)}
                </p>
            )}
        </section>
    );
}

/** Who is here now, and the way to study with them. */
function Together({ group, onStudy }: { group: Group; onStudy: () => void }) {
    const online = group.people.filter((m) => m.online);
    return (
        <section className="card p-4 text-sm">
            <h2 className="font-semibold">{t('Study together')}</h2>
            {online.length > 0 ? (
                <div className="mt-2 flex items-center gap-3">
                    <span className="flex -space-x-2">
                        {online.slice(0, 5).map((m) => (
                            <Face key={m.id} name={m.name} icon={m.avatar_icon} className="size-9 ring-card" />
                        ))}
                    </span>
                    <span className="text-mute">{t('{0} online', online.length)}</span>
                </div>
            ) : (
                <p className="mt-1 text-mute">{t('Nobody else is online now.')}</p>
            )}
            <button className="btn-soft mt-3 w-full" onClick={onStudy}>
                ⚔️ {t('Practice, battles and plan')}
            </button>
        </section>
    );
}

function Library({ group }: { group: Group }) {
    const photos = group.files.filter((f) => f.image);
    const others = group.files.filter((f) => !f.image);
    return (
        <section className="card p-4">
            <h2 className="text-lg font-semibold">{t('Photos and files')}</h2>
            <p className="mt-1 text-sm text-mute">
                {group.feed.attach
                    ? group.feed.attach.days > 0
                        ? t('From the posts of the group. Each one is deleted after {0} days.', group.feed.attach.days)
                        : t('From the posts of the group.')
                    : t('Photos and files are turned off in this group.')}
            </p>
            {group.files.length === 0 && <p className="mt-4 text-sm">{t('Nothing here yet.')}</p>}
            {photos.length > 0 && (
                <ul className="mt-4 grid grid-cols-3 gap-1.5 sm:grid-cols-5">
                    {photos.map((f) => (
                        <li key={f.id}>
                            <a href={`/group-files/${f.id}`} target="_blank" rel="noopener">
                                <img
                                    src={`/group-files/${f.id}`}
                                    alt={f.name}
                                    loading="lazy"
                                    className="aspect-square w-full rounded-xl object-cover"
                                />
                            </a>
                            <span className="block truncate text-xs text-mute">{f.by}</span>
                        </li>
                    ))}
                </ul>
            )}
            <ul className="mt-4 grid gap-2 sm:grid-cols-2">
                {others.map((f) => (
                    <li key={f.id}>
                        <FileLink file={f} />
                    </li>
                ))}
            </ul>
        </section>
    );
}

function About({ group }: { group: Group }) {
    const leader = group.people.find((m) => m.id === group.owner_id);
    const helpers = group.people.filter((m) => m.moderator);
    return (
        <div className="grid items-start gap-4 lg:grid-cols-2">
            <section className="card space-y-3 p-4 text-sm">
                <h2 className="text-lg font-semibold">{t('About the group')}</h2>
                {group.about && <p className="break-words whitespace-pre-line">{group.about}</p>}
                <p>
                    <b className="block">
                        <Openness open={group.public} />
                    </b>
                    <span className="text-mute">
                        {group.public
                            ? t('Students of about your age find it and join at once. Posts stay inside the group.')
                            : t('Nobody finds it. The leader lets each student in.')}
                    </span>
                </p>
                <p>
                    <b className="block">🔑 {t('Key')}</b>
                    <CopyText text={group.key} className="tracking-wider" />
                    <span className="block text-mute">
                        {t('Every group has its own key, because two groups can have one name.')}
                    </span>
                </p>
                <p>
                    <b className="block">👑 {t('Who runs it')}</b>
                    {[leader, ...helpers]
                        .filter((m) => m !== undefined)
                        .map((m) => m.name)
                        .join(', ')}
                </p>
                <p className="text-mute">{t('Started on {0}', dateText(group.created_at))}</p>
            </section>
            <section className="card p-4 text-sm">
                <h2 className="mb-2 text-lg font-semibold">{t('Group rules')}</h2>
                {group.rules ? (
                    <RuleList rules={group.rules} />
                ) : (
                    <p className="text-mute">{t('The leader has not written rules yet.')}</p>
                )}
                <p className="mt-4 border-t border-line pt-3 text-mute">
                    {t(
                        'In every group: be kind, and no phone numbers, emails or links. A post that members report is hidden until our team checks it.',
                    )}
                </p>
            </section>
        </div>
    );
}
