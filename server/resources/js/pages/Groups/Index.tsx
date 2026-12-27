import { Link, router, useForm, usePage } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';
import { Cover, Emblem, Openness, memberCount } from '@/components/group/GroupCover';
import SetupFields, { type Setup } from '@/components/group/SetupFields';
import type { OpenGroup } from '@/components/group/types';
import Icon from '@/components/Icon';
import Pager from '@/components/Pager';
import AppLayout from '@/layouts/AppLayout';
import { t } from '@/lib/lang';
import type { Paginated } from '@/types';

export interface MyGroup {
    id: number;
    name: string;
    key: string;
    public: boolean;
    cover: string;
    emblem: string;
    weekly_goal: number;
    week_xp: number;
    members: string[];
    waiting: number;
    banned_at: string | null;
}

export interface GroupInvite {
    group_id: number;
    name: string;
    leader: string;
    members: number;
    invited: boolean;
}

const fresh: Setup = {
    name: '',
    weekly_goal: 500,
    public: false,
    approve_posts: true,
    about: '',
    rules: '',
    cover: 'board',
    emblem: 'books',
};

export default function Groups({
    groups,
    invites,
    open,
    search,
    on,
    can_open,
}: {
    groups: MyGroup[];
    invites: GroupInvite[];
    open: Paginated<OpenGroup>;
    search: string;
    /** Whether staff have study groups switched on. */
    on: boolean;
    can_open: boolean;
}) {
    const [starting, setStarting] = useState(false);
    const form = useForm<Setup>(fresh);
    const join = useForm({ code: '' });

    if (!on)
        return (
            <AppLayout title={t('Study groups')}>
                <h1 className="text-2xl font-bold">{t('Study groups')}</h1>
                <p className="card mt-4 p-6 text-center">{t('Study groups are turned off right now.')}</p>
            </AppLayout>
        );

    return (
        <AppLayout title={t('Study groups')}>
            <div className="flex flex-wrap items-center gap-3">
                <div className="min-w-0 flex-1">
                    <h1 className="text-2xl font-bold">{t('Study groups')}</h1>
                    <p className="text-sm text-mute">
                        {t('Study with friends, share notes and reach a goal together.')}
                    </p>
                </div>
                <button className="btn-pri" aria-expanded={starting} onClick={() => setStarting(!starting)}>
                    <Icon name={starting ? 'close' : 'plus'} className="size-4" />{' '}
                    {starting ? t('Cancel') : t('Start a group')}
                </button>
            </div>

            {starting && (
                <form
                    className="card mx-auto mt-4 max-w-xl p-4"
                    onSubmit={(e) => {
                        e.preventDefault();
                        form.post('/groups', { preserveScroll: true });
                    }}
                >
                    <h2 className="mb-3 text-lg font-semibold">{t('Start a group')}</h2>
                    <SetupFields
                        data={form.data}
                        set={(change) => form.setData((now) => ({ ...now, ...change }))}
                        errors={form.errors}
                        canOpen={can_open}
                    />
                    <button className="btn-pri mt-4 w-full" disabled={form.processing}>
                        {t('Start')}
                    </button>
                </form>
            )}

            <Invites invites={invites} />

            {groups.length > 0 && (
                <section className="mt-6">
                    <h2 className="text-lg font-semibold">{t('My groups')}</h2>
                    <ul className="mt-2 grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
                        {groups.map((g) => (
                            <li key={g.id}>
                                <GroupCard
                                    look={g}
                                    open={g.public}
                                    members={g.members.length}
                                    note={
                                        g.banned_at ? (
                                            <span className="chip bg-bad-soft text-bad">{t('Closed by our team')}</span>
                                        ) : g.waiting > 0 ? (
                                            <span className="chip bg-warn-soft text-warn">
                                                {t('{0} waiting for your answer', g.waiting)}
                                            </span>
                                        ) : (
                                            <span className="text-xs text-mute">
                                                {t('{0} / {1} XP together this week', g.week_xp, g.weekly_goal)}
                                            </span>
                                        )
                                    }
                                />
                            </li>
                        ))}
                    </ul>
                </section>
            )}

            <form
                className="card mt-6 flex flex-wrap items-end gap-3 p-4 text-sm"
                onSubmit={(e) => {
                    e.preventDefault();
                    join.post('/group-members', {
                        preserveScroll: true,
                        onSuccess: () => join.reset(),
                    });
                }}
            >
                <label className="min-w-0 flex-1 basis-52">
                    <span className="label">{t('Join with a code or key')}</span>
                    <input
                        className="field uppercase placeholder:normal-case"
                        maxLength={12}
                        placeholder={t('Code or key from a friend')}
                        value={join.data.code}
                        onChange={(e) => join.setData('code', e.target.value)}
                    />
                </label>
                <button className="btn-pri" disabled={join.processing || !join.data.code.trim()}>
                    {t('Join')}
                </button>
                {join.errors.code && <p className="w-full text-bad">{join.errors.code}</p>}
            </form>

            {can_open && <Find open={open} search={search} />}
        </AppLayout>
    );
}

/** The groups waiting for the student's answer, and those they asked to join. */
export function Invites({ invites }: { invites: GroupInvite[] }) {
    const { errors } = usePage<{ errors: Record<string, string> }>().props;
    if (invites.length === 0) return null;
    return (
        <ul className="card mt-4 divide-y divide-line text-sm">
            {errors.group && <li className="p-3 text-bad">{errors.group}</li>}
            {invites.map((i) => (
                <li key={i.group_id} className="flex flex-wrap items-center gap-2 p-3">
                    <span className="min-w-0 flex-1">
                        <b>{i.name}</b>
                        <span className="block text-xs text-mute">
                            {i.invited
                                ? t('{0} invites you · {1} members', i.leader, i.members)
                                : t('Waiting for {0} to let you in', i.leader)}
                        </span>
                    </span>
                    {i.invited && (
                        <button
                            className="btn-pri px-3 py-1.5"
                            onClick={() => router.put(`/group-invites/${i.group_id}`)}
                        >
                            {t('Join')}
                        </button>
                    )}
                    <button
                        className="btn-soft px-3 py-1.5"
                        onClick={() => router.delete(`/group-invites/${i.group_id}`, { preserveScroll: true })}
                    >
                        {i.invited ? t('No thanks') : t('Cancel request')}
                    </button>
                </li>
            ))}
        </ul>
    );
}

export function GroupCard({
    look,
    open,
    members,
    note,
}: {
    look: { id: number; name: string; key: string; cover: string; emblem: string };
    open: boolean;
    members: number;
    note: React.ReactNode;
}) {
    return (
        <Link href={`/groups/${look.id}`} className="card block h-full overflow-hidden hover:border-pri">
            <Cover look={look} className="h-20" />
            <span className="flex items-start gap-3 px-3 pb-3">
                <Emblem emblem={look.emblem} className="-mt-5 size-14 text-2xl" />
                <span className="min-w-0 flex-1 pt-2">
                    <b className="block truncate">{look.name}</b>
                    <span className="block text-xs text-mute">
                        <Openness open={open} /> · {memberCount(members)}
                    </span>
                    <span className="mt-1 block">{note}</span>
                </span>
            </span>
        </Link>
    );
}

function Find({ open, search }: { open: Paginated<OpenGroup>; search: string }) {
    const [text, setText] = useState(search);
    const asked = useRef(search);
    useEffect(() => {
        if (text.trim() === asked.current) return;
        const id = setTimeout(() => {
            asked.current = text.trim();
            router.get('/groups', asked.current ? { q: asked.current } : {}, {
                only: ['open', 'search'],
                preserveState: true,
                preserveScroll: true,
                replace: true,
            });
        }, 400);
        return () => clearTimeout(id);
    }, [text]);

    return (
        <section className="mt-6" data-list>
            <h2 className="text-lg font-semibold">{t('Find public groups')}</h2>
            <input
                type="search"
                className="field mt-2"
                aria-label={t('Search by group name or key')}
                placeholder={t('Search by group name or key')}
                maxLength={60}
                value={text}
                onChange={(e) => setText(e.target.value)}
            />
            {open.data.length === 0 && (
                <p className="card mt-3 p-6 text-center text-sm text-mute">
                    {search ? t('No public group matches.') : t('No public groups yet. Start the first one!')}
                </p>
            )}
            <ul className="mt-3 grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
                {open.data.map((g) => (
                    <li key={g.id}>
                        <GroupCard
                            look={g}
                            open
                            members={g.members}
                            note={
                                <span className="line-clamp-2 text-xs text-mute">
                                    {g.about || t('Led by {0}', g.leader)}
                                </span>
                            }
                        />
                    </li>
                ))}
            </ul>
            <Pager page={open} keepState />
        </section>
    );
}
