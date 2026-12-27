import { router, useForm } from '@inertiajs/react';
import { confirmAction } from '@/components/confirm';
import Face from '@/components/group/Face';
import { PostCard } from '@/components/group/GroupPosts';
import SetupFields, { type Setup } from '@/components/group/SetupFields';
import type { Group, SubjectOption } from '@/components/group/types';
import { t } from '@/lib/lang';

const quiet = { preserveScroll: true, preserveState: true };

/** What the leader and the moderators look after: posts and students waiting for an answer, and the group's settings. */
export default function Manage({ group, subjects }: { group: Group; subjects: SubjectOption[] }) {
    const url = `/groups/${group.id}`;

    return (
        <div className="grid items-start gap-4 lg:grid-cols-2">
            <div className="space-y-4">
                <section>
                    <h2 className="text-lg font-semibold">{t('Posts waiting ({0})', group.queue.length)}</h2>
                    {group.queue.length === 0 && (
                        <p className="card mt-2 p-4 text-sm text-mute">{t('No posts are waiting for you.')}</p>
                    )}
                    <ul className="mt-2 space-y-3">
                        {group.queue.map((p) => (
                            <li key={p.id}>
                                <PostCard post={p} group={group} subjects={subjects}>
                                    <div className="mt-3 flex gap-2 border-t border-line pt-3">
                                        <button
                                            className="btn-pri flex-1"
                                            onClick={() => router.post(`${url}/posts/${p.id}/approval`, {}, quiet)}
                                        >
                                            {t('Approve')}
                                        </button>
                                        <button
                                            className="btn-soft flex-1 text-bad"
                                            onClick={() => router.delete(`${url}/posts/${p.id}/approval`, quiet)}
                                        >
                                            {t('Turn down')}
                                        </button>
                                    </div>
                                </PostCard>
                            </li>
                        ))}
                    </ul>
                </section>
                <section className="card p-4 text-sm">
                    <h2 className="text-lg font-semibold">{t('Want to join')}</h2>
                    {group.asking.length === 0 && <p className="mt-1 text-mute">{t('Nobody is waiting.')}</p>}
                    <ul className="divide-y divide-line">
                        {group.asking.map((a) => (
                            <li key={a.id} className="flex flex-wrap items-center gap-3 py-2.5">
                                <Face name={a.name} icon={a.avatar_icon} />
                                <b className="min-w-0 flex-1 truncate">{a.name}</b>
                                <button
                                    className="btn-pri px-3 py-1.5"
                                    onClick={() => router.put(`${url}/requests/${a.id}`, {}, quiet)}
                                >
                                    {t('Let in')}
                                </button>
                                <button
                                    className="btn-soft px-3 py-1.5"
                                    onClick={() => router.delete(`${url}/requests/${a.id}`, quiet)}
                                >
                                    {t('No')}
                                </button>
                            </li>
                        ))}
                    </ul>
                </section>
            </div>
            {group.is_owner ? (
                <Settings group={group} />
            ) : (
                <p className="card p-4 text-sm text-mute">{t('Only the leader changes the settings of the group.')}</p>
            )}
        </div>
    );
}

function Settings({ group }: { group: Group }) {
    const url = `/groups/${group.id}`;
    const form = useForm<Setup & { exam_name: string; exam_on: string }>({
        name: group.name,
        weekly_goal: group.weekly_goal,
        public: group.public,
        approve_posts: group.approve_posts,
        about: group.about,
        rules: group.rules,
        cover: group.cover,
        emblem: group.emblem,
        exam_name: group.exam_name ?? '',
        exam_on: group.exam_on?.slice(0, 10) ?? '',
    });

    return (
        <form
            className="card space-y-4 p-4 text-sm"
            onSubmit={(e) => {
                e.preventDefault();
                form.put(url, quiet);
            }}
        >
            <h2 className="text-lg font-semibold">{t('Group settings')}</h2>
            <SetupFields
                data={form.data}
                set={(change) => form.setData((now) => ({ ...now, ...change }))}
                errors={form.errors}
                canOpen={group.can_open || group.public}
                look={group.key}
            />
            <div className="grid gap-3 sm:grid-cols-2">
                <label className="block">
                    <span className="label">{t('Exam you are getting ready for')}</span>
                    <input
                        className="field"
                        maxLength={80}
                        placeholder={t('For example SSC 2027')}
                        value={form.data.exam_name}
                        onChange={(e) => form.setData('exam_name', e.target.value)}
                    />
                </label>
                <label className="block">
                    <span className="label">{t('Exam date')}</span>
                    <input
                        type="date"
                        className="field"
                        value={form.data.exam_on}
                        onChange={(e) => form.setData('exam_on', e.target.value)}
                    />
                </label>
            </div>
            <div className="flex flex-wrap gap-2">
                <button className="btn-pri" disabled={form.processing}>
                    {t('Save')}
                </button>
                <button
                    type="button"
                    className="btn-soft text-bad"
                    onClick={async () => {
                        const sure = await confirmAction({
                            title: t('Close {0}?', group.name),
                            text: t('It closes for every member, and its posts are deleted. You cannot undo this.'),
                            confirm: t('Close the group'),
                            tone: 'bad',
                        });
                        if (sure) router.post(`${url}/closure`);
                    }}
                >
                    {t('Close the group')}
                </button>
            </div>
        </form>
    );
}
