import { Link, router, useForm, usePage } from '@inertiajs/react';
import type { SharedProps } from '@/types';
import { say, t } from '@/lib/lang';
import { MorePeople, PeopleSearch, PersonRow, type Person } from '@/components/People';
import AppLayout from '@/layouts/AppLayout';

interface Friend {
    friendship_id: number;
    user_id: number;
    name: string;
    online: boolean;
}

interface Side {
    name: string;
    started: boolean;
    finished: boolean;
    correct: number | null;
    seconds: number | null;
}

interface Challenge {
    id: number;
    subject: string;
    mine: Side;
    theirs: Side;
    done: boolean;
    for_me: boolean;
    attempt_id: number | null;
}

interface Group {
    id: number;
    name: string;
    weekly_goal: number;
    week_xp: number;
    members: string[];
    /** Students who asked to come in, for the leader. */
    waiting: number;
}

interface GroupInvite {
    group_id: number;
    name: string;
    leader: string;
    members: number;
    /** Whether the leader invited them; if not, they asked with a code. */
    invited: boolean;
}

function reportUser(id: number, name: string, place: string) {
    const reason = prompt(t('Report {0} to the Prostuti team? Tell us what happened (optional).', name));
    if (reason !== null) router.post(`/users/${id}/reports`, { reason, place }, { preserveScroll: true });
}

function CancelRequest({ person }: { person: { user_id: number; name: string } }) {
    return (
        <button
            className="btn-soft shrink-0 px-3 py-1.5"
            aria-label={t('Cancel the request to {0}', person.name)}
            onClick={() =>
                router.delete(`/friend-requests/${person.user_id}`, {
                    preserveScroll: true,
                })
            }
        >
            {t('Cancel request')}
        </button>
    );
}

// What a search or a request changes on the page.
const LIST = ['people', 'more_people', 'search'];

interface Subject {
    id: number;
    name_en: string;
    name_bn: string;
}

function Errors({ errors }: { errors: Record<string, string> }) {
    const list = Object.values(errors);
    return list.length ? <p className="mt-2 text-sm text-bad">{list.join(' ')}</p> : null;
}

export default function Friends({
    code,
    findable,
    people,
    more_people,
    search,
    listed,
    student_list,
    friends,
    requests,
    sent,
    challenges,
    groups,
    groups_on,
    group_invites,
    subjects,
    chat_on,
}: {
    code: string;
    findable: boolean;
    people: Person[];
    more_people: boolean;
    search: string;
    listed: boolean;
    /** Whether this student may see and search others. */
    student_list: boolean;
    friends: Friend[];
    requests: Friend[];
    /** Requests this student sent that nobody has answered yet. */
    sent: Friend[];
    challenges: Challenge[];
    groups: Group[];
    /** Whether staff have study groups switched on. */
    groups_on: boolean;
    group_invites: GroupInvite[];
    subjects: Subject[];
    /** Whether staff let friends chat. */
    chat_on: boolean;
}) {
    const { errors } = usePage<SharedProps & { errors: Record<string, string> }>().props;
    const add = useForm({ code: '' });
    const challenge = useForm({
        friend_id: friends[0]?.user_id ?? 0,
        subject_id: subjects[0]?.id ?? 0,
    });
    const group = useForm({ name: '', weekly_goal: 500 });
    const join = useForm({ code: '' });

    return (
        <AppLayout title={t('Friends')}>
            <h1 className="text-2xl font-bold">{t('Friends')}</h1>

            {requests.length > 0 && (
                <section className="card mt-4 divide-y divide-line">
                    {requests.map((f) => (
                        <div key={f.friendship_id} className="flex items-center gap-2 p-3 text-sm">
                            <span className="flex-1">
                                <b>{f.name}</b> {t('wants to be friends')}
                            </span>
                            <button
                                className="btn-pri px-3 py-1.5"
                                onClick={() => router.put(`/friends/${f.friendship_id}`, {}, { preserveScroll: true })}
                            >
                                {t('Accept')}
                            </button>
                            <button
                                className="btn-soft px-3 py-1.5"
                                onClick={() =>
                                    router.delete(`/friends/${f.friendship_id}`, {
                                        preserveScroll: true,
                                    })
                                }
                            >
                                {t('No thanks')}
                            </button>
                        </div>
                    ))}
                </section>
            )}

            {student_list && (
                <section className="card mt-4 p-4">
                    <h2 className="text-lg font-semibold">{t('Find students')}</h2>
                    <PeopleSearch url="/friends" search={search} only={LIST} />
                    <ul className="mt-1 divide-y divide-line">
                        {people.map((p) => (
                            <PersonRow key={p.user_id} person={p}>
                                <button
                                    className="shrink-0 px-1 text-xs text-mute hover:text-bad"
                                    aria-label={t('Report {0}', p.name)}
                                    onClick={() => reportUser(p.user_id, p.name, 'friends')}
                                >
                                    {t('Report')}
                                </button>
                                {p.asked ? (
                                    <CancelRequest person={p} />
                                ) : (
                                    <button
                                        className="btn-pri shrink-0 px-3 py-1.5"
                                        onClick={() =>
                                            router.post('/friends', { user_id: p.user_id }, { preserveScroll: true })
                                        }
                                    >
                                        {t('Add friend')}
                                    </button>
                                )}
                            </PersonRow>
                        ))}
                    </ul>
                    {people.length === 0 && <p className="mt-3 text-sm text-mute">{t('No student found.')}</p>}
                    {more_people && <MorePeople url="/friends" search={search} shown={people.length} only={LIST} />}
                    {errors.user_id && <Errors errors={{ user_id: errors.user_id }} />}
                    <label className="mt-3 flex items-start gap-2 border-t border-line pt-3 text-sm">
                        <input
                            type="checkbox"
                            className="mt-1"
                            checked={listed}
                            onChange={(e) =>
                                router.put('/friend-settings', { listed: e.target.checked }, { preserveScroll: true })
                            }
                        />
                        {t('Show me to other students: my name, class, school and when I am online')}
                    </label>
                </section>
            )}

            {sent.length > 0 && (
                <>
                    <h2 className="mt-6 text-lg font-semibold">{t('Requests you sent')}</h2>
                    <ul className="card mt-2 divide-y divide-line px-4 text-sm">
                        {sent.map((f) => (
                            <PersonRow key={f.friendship_id} person={f}>
                                <CancelRequest person={f} />
                            </PersonRow>
                        ))}
                    </ul>
                </>
            )}

            <h2 className="mt-6 text-lg font-semibold">{t('Your friends')}</h2>
            {errors.chat && <Errors errors={{ chat: errors.chat }} />}
            <ul className="card mt-2 divide-y divide-line px-4 text-sm">
                {friends.map((f) => (
                    <PersonRow key={f.friendship_id} person={f}>
                        {chat_on && (
                            <button
                                className="btn-pri mr-3 px-3 py-1.5"
                                aria-label={t('Write to {0}', f.name)}
                                onClick={() => router.post('/chats', { user_id: f.user_id }, { preserveScroll: true })}
                            >
                                {t('Message')}
                            </button>
                        )}
                        <button
                            className="mr-3 text-xs text-mute hover:text-bad"
                            onClick={() => reportUser(f.user_id, f.name, 'friends')}
                        >
                            {t('Report')}
                        </button>
                        <button
                            className="text-xs text-mute hover:text-bad"
                            onClick={() =>
                                confirm(t('Remove {0} from your friends?', f.name)) &&
                                router.delete(`/friends/${f.friendship_id}`, {
                                    preserveScroll: true,
                                })
                            }
                        >
                            {t('Remove')}
                        </button>
                    </PersonRow>
                ))}
                {friends.length === 0 && (
                    <li className="py-4 text-mute">{t('No friends yet. Add a classmate from the list above.')}</li>
                )}
            </ul>

            <section className="card mt-4 p-4">
                <h2 className="text-lg font-semibold">{t('Find one exact person')}</h2>
                <p className="mt-1 text-sm text-mute">{t('Your friend code')}</p>
                <p className="text-2xl font-bold tracking-widest">{code}</p>
                <p className="mt-1 text-xs text-mute">
                    {t('Give this code to a friend, or type theirs. Nobody sees your phone number.')}
                </p>
                <form
                    className="mt-3 flex gap-2"
                    onSubmit={(e) => {
                        e.preventDefault();
                        add.post('/friends', {
                            preserveScroll: true,
                            onSuccess: () => add.reset(),
                        });
                    }}
                >
                    <input
                        className="field"
                        placeholder={t("Friend's code")}
                        value={add.data.code}
                        onChange={(e) => add.setData('code', e.target.value)}
                    />
                    <button className="btn-pri" disabled={add.processing}>
                        {t('Add')}
                    </button>
                </form>
                <Errors errors={add.errors} />
                <label className="mt-3 flex items-center gap-2 text-sm">
                    <input
                        type="checkbox"
                        checked={findable}
                        onChange={(e) =>
                            router.put('/friend-settings', { findable: e.target.checked }, { preserveScroll: true })
                        }
                    />
                    {t('Let friends who have my number in their contacts find me in the app')}
                </label>
            </section>

            <h2 className="mt-6 text-lg font-semibold">{t('Challenge a friend')}</h2>
            {friends.length === 0 ? (
                <p className="text-sm text-mute">{t('Add a friend to challenge them to the same 10 questions.')}</p>
            ) : (
                <form
                    className="card mt-2 grid gap-2 p-4 sm:grid-cols-[1fr_1fr_auto]"
                    onSubmit={(e) => {
                        e.preventDefault();
                        challenge.post('/challenges');
                    }}
                >
                    <select
                        className="field"
                        aria-label={t('Friend')}
                        value={challenge.data.friend_id}
                        onChange={(e) => challenge.setData('friend_id', Number(e.target.value))}
                    >
                        {friends.map((f) => (
                            <option key={f.user_id} value={f.user_id}>
                                {f.name}
                            </option>
                        ))}
                    </select>
                    <select
                        className="field"
                        aria-label={t('Subject')}
                        value={challenge.data.subject_id}
                        onChange={(e) => challenge.setData('subject_id', Number(e.target.value))}
                    >
                        {subjects.map((s) => (
                            <option key={s.id} value={s.id}>
                                {say(s.name_en, s.name_bn)}
                            </option>
                        ))}
                    </select>
                    <button className="btn-pri" disabled={challenge.processing}>
                        {t('Start 10 questions')}
                    </button>
                    <div className="sm:col-span-3">
                        <Errors errors={challenge.errors} />
                    </div>
                </form>
            )}

            {challenges.length > 0 && (
                <ul className="card mt-3 divide-y divide-line text-sm">
                    {challenges.map((c) => (
                        <li key={c.id} className="flex flex-wrap items-center gap-2 p-3">
                            <span className="min-w-0 flex-1">
                                <b>
                                    {c.for_me
                                        ? t('{0} challenged you', c.theirs.name)
                                        : t('You challenged {0}', c.theirs.name)}
                                </b>
                                <span className="block text-xs text-mute">{c.subject}</span>
                            </span>
                            {c.done ? (
                                <span>
                                    {t('You {0}/10 · {1} {2}/10', c.mine.correct, c.theirs.name, c.theirs.correct)}
                                </span>
                            ) : !c.mine.started ? (
                                <button
                                    className="btn-pri px-3 py-1.5"
                                    onClick={() => router.post(`/challenges/${c.id}/attempt`)}
                                >
                                    {t('Play')}
                                </button>
                            ) : !c.mine.finished && c.attempt_id ? (
                                <a className="btn-soft px-3 py-1.5" href={`/tests/${c.attempt_id}`}>
                                    {t('Continue')}
                                </a>
                            ) : (
                                <span className="text-mute">{t('Waiting for {0}', c.theirs.name)}</span>
                            )}
                        </li>
                    ))}
                </ul>
            )}

            {groups_on && (
                <StudyGroups groups={groups} invites={group_invites}>
                    <div className="mt-3 grid gap-3 sm:grid-cols-2">
                        <form
                            className="card p-4 text-sm"
                            onSubmit={(e) => {
                                e.preventDefault();
                                group.post('/groups', {
                                    preserveScroll: true,
                                    onSuccess: () => group.reset(),
                                });
                            }}
                        >
                            <b>{t('Start a group')}</b>
                            <input
                                className="field mt-2"
                                placeholder={t('Group name')}
                                value={group.data.name}
                                onChange={(e) => group.setData('name', e.target.value)}
                            />
                            <label className="mt-2 block">
                                {t('Weekly XP goal')}
                                <input
                                    type="number"
                                    className="field mt-1"
                                    value={group.data.weekly_goal}
                                    onChange={(e) => group.setData('weekly_goal', Number(e.target.value))}
                                />
                            </label>
                            <button className="btn-pri mt-2" disabled={group.processing}>
                                {t('Start')}
                            </button>
                            <Errors errors={group.errors} />
                        </form>
                        <form
                            className="card p-4 text-sm"
                            onSubmit={(e) => {
                                e.preventDefault();
                                join.post('/group-members', {
                                    preserveScroll: true,
                                    onSuccess: () => join.reset(),
                                });
                            }}
                        >
                            <b>{t('Join with a code')}</b>
                            <p className="mt-1 text-xs text-mute">{t('The leader lets you in.')}</p>
                            <input
                                className="field mt-2"
                                placeholder={t('Invite code')}
                                value={join.data.code}
                                onChange={(e) => join.setData('code', e.target.value)}
                            />
                            <button className="btn-pri mt-2" disabled={join.processing}>
                                {t('Join')}
                            </button>
                            <Errors errors={join.errors} />
                        </form>
                    </div>
                </StudyGroups>
            )}
        </AppLayout>
    );
}

function StudyGroups({
    groups,
    invites,
    children,
}: {
    groups: Group[];
    invites: GroupInvite[];
    children: React.ReactNode;
}) {
    return (
        <>
            <h2 className="mt-6 text-lg font-semibold">{t('Study groups')}</h2>
            {invites.length > 0 && (
                <ul className="card mt-2 divide-y divide-line text-sm">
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
                                onClick={() =>
                                    router.delete(`/group-invites/${i.group_id}`, {
                                        preserveScroll: true,
                                    })
                                }
                            >
                                {i.invited ? t('No thanks') : t('Cancel request')}
                            </button>
                        </li>
                    ))}
                </ul>
            )}
            <ul className="mt-2 grid gap-3 sm:grid-cols-2">
                {groups.map((g) => (
                    <li key={g.id}>
                        <Link href={`/groups/${g.id}`} className="card block h-full p-4 text-sm hover:border-pri">
                            <b className="text-base">{g.name}</b>
                            <span className="ml-2 text-xs text-mute">{t('· {0} members', g.members.length)}</span>
                            <span className="mt-2 block h-2 overflow-hidden rounded-full bg-line">
                                <span
                                    className="block h-full bg-pri"
                                    style={{
                                        width: `${Math.min(100, Math.round((g.week_xp / g.weekly_goal) * 100))}%`,
                                    }}
                                />
                            </span>
                            <span className="mt-1 block">
                                {t('{0} / {1} XP together this week', g.week_xp, g.weekly_goal)}
                            </span>
                            {g.waiting > 0 && (
                                <span className="chip mt-2 bg-warn-soft text-warn">
                                    {t('{0} waiting for your answer', g.waiting)}
                                </span>
                            )}
                            <span className="mt-2 block font-semibold text-pri">{t('Open the group')} →</span>
                        </Link>
                    </li>
                ))}
            </ul>
            {children}
        </>
    );
}
