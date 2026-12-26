import { Link, router, useForm, usePage } from '@inertiajs/react';
import { useState } from 'react';
import { confirmAction } from '@/components/confirm';
import { dateText } from '@/components/format';
import ChapterPicker from '@/components/group/ChapterPicker';
import GroupPosts from '@/components/group/GroupPosts';
import type { Group, Practice, SubjectOption } from '@/components/group/types';
import AppLayout from '@/layouts/AppLayout';
import { say, t } from '@/lib/lang';
import type { SharedProps } from '@/types';

const quiet = { preserveScroll: true, preserveState: true };

interface Props {
    group: Group;
    subjects: SubjectOption[];
}

export default function GroupPage({
    group,
    subjects,
    playable,
}: Props & {
    /** The subjects that have questions to practise. */
    playable: number[];
}) {
    const { auth, errors } = usePage<SharedProps & { errors: Record<string, string> }>().props;
    const url = `/groups/${group.id}`;
    const percent = Math.min(100, Math.round((group.week_xp / group.weekly_goal) * 100));
    const problem = Object.values(errors);

    return (
        <AppLayout title={group.name}>
            <Link href="/friends" className="text-sm text-mute hover:text-pri">
                ← {t('Friends')}
            </Link>
            <h1 className="mt-1 text-2xl font-bold break-words">{group.name}</h1>
            {problem.length > 0 && (
                <p className="card sticky top-20 z-10 mt-3 border-bad p-3 text-sm text-bad" role="alert">
                    {problem.join(' ')}
                </p>
            )}

            <div className="mt-4 grid gap-6 lg:grid-cols-[minmax(0,1fr)_20rem]">
                <div className="space-y-6">
                    <section className="card p-4">
                        <div className="flex items-baseline justify-between gap-3">
                            <h2 className="font-semibold">{t("This week's goal")}</h2>
                            <span className="font-bold text-pri tabular-nums">{percent}%</span>
                        </div>
                        <div className="mt-2 h-3 overflow-hidden rounded-full bg-line">
                            <div className="h-full rounded-full bg-pri" style={{ width: `${percent}%` }} />
                        </div>
                        <p className="mt-2 text-sm">
                            {t('{0} / {1} XP together this week', group.week_xp, group.weekly_goal)}
                        </p>
                        {percent >= 100 && (
                            <p className="mt-1 text-sm font-semibold text-ok">
                                🤝 {t('Goal reached! Everyone who helped gets a badge.')}
                            </p>
                        )}
                        {group.exam_days !== null && (
                            <p className="mt-3 rounded-xl bg-pri-soft p-3 text-sm">
                                📅{' '}
                                <b>
                                    {group.exam_days === 0
                                        ? t('{0} is today. Good luck!', group.exam_name)
                                        : t('{0} days to {1}', group.exam_days, group.exam_name)}
                                </b>
                            </p>
                        )}
                    </section>

                    <Practices group={group} subjects={subjects.filter((s) => playable.includes(s.id))} />
                    <Plan group={group} subjects={subjects} />
                    {group.weak.length > 0 && <Weak group={group} />}
                    <GroupPosts group={group} subjects={subjects} />
                </div>

                <aside className="space-y-6">
                    <Members group={group} me={auth.user?.id} />
                    {group.is_owner && <LeaderTools group={group} />}
                    <section className="card space-y-3 p-4 text-sm">
                        <label className="flex items-start gap-2">
                            <input
                                type="checkbox"
                                className="mt-1"
                                checked={!group.muted}
                                onChange={(e) =>
                                    router.put(`${url}/notifications`, { muted: !e.target.checked }, quiet)
                                }
                            />
                            {t('Send me notifications from this group')}
                        </label>
                        <div className="flex flex-wrap gap-2">
                            <button
                                className="btn-soft px-3 py-1.5"
                                onClick={async () => {
                                    const sure = await confirmAction({
                                        title: t('Leave {0}?', group.name),
                                        text: group.is_owner
                                            ? t('The member who joined first becomes the leader.')
                                            : t('You need the leader to let you in again.'),
                                        confirm: t('Leave'),
                                        tone: 'bad',
                                    });
                                    if (sure) router.delete(url);
                                }}
                            >
                                {t('Leave the group')}
                            </button>
                            <button
                                className="btn-soft px-3 py-1.5"
                                onClick={() => {
                                    const reason = prompt(t('What is wrong with this group? (optional)'));
                                    if (reason !== null) router.post(`${url}/reports`, { reason }, quiet);
                                }}
                            >
                                {t('Report')}
                            </button>
                        </div>
                    </section>
                </aside>
            </div>
        </AppLayout>
    );
}

function Practices({ group, subjects }: Props) {
    const url = `/groups/${group.id}`;
    const [subject, setSubject] = useState<number | null>(subjects[0]?.id ?? null);
    const [chapter, setChapter] = useState<number | null>(null);

    return (
        <section className="card p-4">
            <h2 className="text-lg font-semibold">{t('Study together')}</h2>
            <p className="mt-1 text-sm text-mute">
                {t(
                    'Group practice gives everyone the same questions, each in their own time. A live battle starts now.',
                )}
            </p>
            <div className="mt-3 space-y-2">
                <ChapterPicker
                    subjects={subjects}
                    subject={subject}
                    chapter={chapter}
                    anyChapter={t('All chapters')}
                    onChange={(s, c) => {
                        setSubject(s);
                        setChapter(c);
                    }}
                />
                <div className="flex flex-wrap gap-2">
                    {group.is_owner && (
                        <button
                            className="btn-pri"
                            onClick={() =>
                                router.post(`${url}/practices`, { subject_id: subject, chapter_id: chapter }, quiet)
                            }
                        >
                            {t('Start a group practice')}
                        </button>
                    )}
                    <button
                        className="btn-soft"
                        onClick={() => router.post(`${url}/battles`, { subject_id: subject }, quiet)}
                    >
                        ⚔️ {t('Open a live battle')}
                    </button>
                </div>
                {!group.is_owner && <p className="text-xs text-mute">{t('The leader starts the group practice.')}</p>}
            </div>
            {group.practices.length > 0 && (
                <ul className="mt-4 divide-y divide-line border-t border-line">
                    {group.practices.map((p) => (
                        <PracticeRow key={p.id} practice={p} url={url} />
                    ))}
                </ul>
            )}
        </section>
    );
}

function PracticeRow({ practice: p, url }: { practice: Practice; url: string }) {
    return (
        <li className="py-3 text-sm">
            <div className="flex flex-wrap items-center gap-2">
                <span className="min-w-0 flex-1">
                    <b className="block">
                        {say(p.subject_en, p.subject_bn)}
                        {p.chapter && ` · ${p.chapter}`}
                    </b>
                    <span className="block text-xs text-mute">
                        {t('{0} questions · {1} finished', p.questions, p.done)} · {dateText(p.created_at)}
                    </span>
                </span>
                {p.finished ? (
                    <Link href={`/tests/${p.attempt_id}`} className="btn-soft px-3 py-1.5">
                        {t('See answers')}
                    </Link>
                ) : (
                    <button
                        className="btn-pri px-3 py-1.5"
                        onClick={() => router.post(`${url}/practices/${p.id}/attempt`)}
                    >
                        {p.attempt_id ? t('Continue') : t('Practise')}
                    </button>
                )}
            </div>
            {p.top.length > 0 && (
                <ol className="mt-2 space-y-1">
                    {p.top.map((r) => (
                        <li
                            key={r.user_id}
                            className={`flex gap-2 rounded-lg px-2 py-1 ${r.me ? 'bg-pri-soft font-semibold' : ''}`}
                        >
                            <span className="w-6 tabular-nums">{r.rank}.</span>
                            <span className="min-w-0 flex-1 truncate">{r.me ? t('You') : r.name}</span>
                            <span className="tabular-nums">
                                {r.correct}/{p.questions}
                            </span>
                        </li>
                    ))}
                </ol>
            )}
        </li>
    );
}

function Plan({ group, subjects }: Props) {
    const url = `/groups/${group.id}/tasks`;
    const [subject, setSubject] = useState<number | null>(subjects[0]?.id ?? null);
    const [chapter, setChapter] = useState<number | null>(null);

    return (
        <section className="card p-4">
            <h2 className="text-lg font-semibold">{t("This week's plan")}</h2>
            {group.tasks.length === 0 && (
                <p className="mt-1 text-sm text-mute">
                    {group.is_owner
                        ? t('Add the chapters your group will finish this week.')
                        : t('The leader has not added chapters for this week yet.')}
                </p>
            )}
            <ul className="divide-y divide-line">
                {group.tasks.map((task) => (
                    <li key={task.id} className="flex items-center gap-3 py-3 text-sm">
                        <label className="flex min-w-0 flex-1 items-start gap-3">
                            <input
                                type="checkbox"
                                className="mt-1 size-5 accent-pri"
                                checked={task.mine}
                                onChange={(e) => router.put(`${url}/${task.id}`, { done: e.target.checked }, quiet)}
                            />
                            <span className="min-w-0">
                                <b className="block">
                                    {task.number}. {task.chapter}
                                </b>
                                <span className="text-xs text-mute">
                                    {say(task.subject_en, task.subject_bn)} ·{' '}
                                    {t('{0} of {1} members finished', task.done, group.people.length)}
                                </span>
                            </span>
                        </label>
                        {group.is_owner && (
                            <button
                                className="px-2 py-2 text-xs text-mute hover:text-bad"
                                aria-label={t('Remove {0} from the plan', task.chapter)}
                                onClick={() => router.delete(`${url}/${task.id}`, quiet)}
                            >
                                {t('Remove')}
                            </button>
                        )}
                    </li>
                ))}
            </ul>
            {group.is_owner && (
                <div className="mt-3 space-y-2">
                    <ChapterPicker
                        subjects={subjects}
                        subject={subject}
                        chapter={chapter}
                        anyChapter={t('Choose a chapter')}
                        onChange={(s, c) => {
                            setSubject(s);
                            setChapter(c);
                        }}
                    />
                    <button
                        className="btn-soft"
                        disabled={!chapter}
                        onClick={() =>
                            router.post(url, { chapter_id: chapter }, { ...quiet, onSuccess: () => setChapter(null) })
                        }
                    >
                        {t('Add to the plan')}
                    </button>
                </div>
            )}
        </section>
    );
}

function Weak({ group }: { group: Group }) {
    return (
        <section className="card p-4">
            <h2 className="text-lg font-semibold">{t('Chapters your group finds hard')}</h2>
            <p className="mt-1 text-sm text-mute">{t('From everyone’s answers together. No names are shown.')}</p>
            <ul className="mt-2 divide-y divide-line">
                {group.weak.map((w) => (
                    <li key={w.chapter_id} className="flex flex-wrap items-center gap-2 py-3 text-sm">
                        <span className="min-w-0 flex-1">
                            <b className="block">{w.chapter}</b>
                            <span className="text-xs text-mute">
                                {say(w.subject_en, w.subject_bn)} · {t('{0}% of answers wrong', w.wrong)}
                            </span>
                        </span>
                        {group.is_owner && (
                            <button
                                className="btn-soft px-3 py-1.5"
                                onClick={() =>
                                    router.post(
                                        `/groups/${group.id}/practices`,
                                        { subject_id: w.subject_id, chapter_id: w.chapter_id },
                                        quiet,
                                    )
                                }
                            >
                                {t('Practise together')}
                            </button>
                        )}
                    </li>
                ))}
            </ul>
        </section>
    );
}

function Members({ group, me }: { group: Group; me?: number }) {
    const url = `/groups/${group.id}`;
    const report = (id: number, name: string) => {
        const reason = prompt(t('Report {0} to the Prostuti team? Tell us what happened (optional).', name));
        if (reason !== null) router.post(`/users/${id}/reports`, { reason, place: 'group' }, quiet);
    };
    const lead = async (id: number, name: string) => {
        const sure = await confirmAction({
            title: t('Make {0} the leader?', name),
            text: t('You stay in the group as a member.'),
            confirm: t('Make leader'),
        });
        if (sure) router.put(`${url}/leader`, { user_id: id }, quiet);
    };
    const remove = async (id: number, name: string) => {
        const sure = await confirmAction({
            title: t('Remove {0}?', name),
            text: t('They cannot come back with the code. You can invite them again.'),
            confirm: t('Remove'),
            tone: 'bad',
        });
        if (sure) router.delete(`${url}/members/${id}`, quiet);
    };
    const small = 'py-1.5 text-xs text-mute hover:text-pri';

    return (
        <section className="card p-4">
            <h2 className="font-semibold">{t('Members ({0})', group.people.length)}</h2>
            <ul className="mt-1 divide-y divide-line">
                {group.people.map((m) => (
                    <li key={m.id} className="py-2 text-sm">
                        <p className="flex items-center gap-2">
                            {m.online && (
                                <span className="size-2.5 rounded-full bg-ok" role="img" aria-label={t('Online')} />
                            )}
                            <b className="min-w-0 truncate">{m.id === me ? t('You') : m.name}</b>
                            {m.id === group.owner_id && (
                                <span className="chip bg-pri-soft text-pri">{t('Leader')}</span>
                            )}
                        </p>
                        {m.id !== me && (
                            <p className="flex flex-wrap gap-x-3">
                                {group.is_owner && (
                                    <>
                                        <button className={small} onClick={() => lead(m.id, m.name)}>
                                            {t('Make leader')}
                                        </button>
                                        <button
                                            className={small}
                                            onClick={() =>
                                                router.put(`${url}/members/${m.id}`, { silent: !m.silenced }, quiet)
                                            }
                                        >
                                            {m.silenced ? t('Let them post again') : t('Stop posts for 7 days')}
                                        </button>
                                        <button className={small} onClick={() => remove(m.id, m.name)}>
                                            {t('Remove')}
                                        </button>
                                    </>
                                )}
                                <button className={small} onClick={() => report(m.id, m.name)}>
                                    {t('Report')}
                                </button>
                            </p>
                        )}
                    </li>
                ))}
            </ul>
        </section>
    );
}

/** What only the leader sees: who wants to come in, friends to invite, the code, and the group's settings. */
function LeaderTools({ group }: { group: Group }) {
    const url = `/groups/${group.id}`;
    const form = useForm({
        name: group.name,
        weekly_goal: group.weekly_goal,
        exam_name: group.exam_name ?? '',
        exam_on: group.exam_on?.slice(0, 10) ?? '',
    });

    return (
        <>
            {group.asking.length > 0 && (
                <section className="card border-pri p-4 text-sm">
                    <h2 className="font-semibold">{t('Want to join')}</h2>
                    <ul className="divide-y divide-line">
                        {group.asking.map((a) => (
                            <li key={a.id} className="flex flex-wrap items-center gap-2 py-2">
                                <b className="min-w-0 flex-1">{a.name}</b>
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
            )}
            <section className="card p-4 text-sm">
                <h2 className="font-semibold">{t('Invite friends')}</h2>
                <ul className="divide-y divide-line">
                    {group.friends.map((f) => (
                        <li key={f.user_id} className="flex items-center gap-2 py-2">
                            <span className="min-w-0 flex-1 truncate">{f.name}</span>
                            <button
                                className="btn-soft px-3 py-1.5"
                                onClick={() => router.post(`${url}/invites`, { user_id: f.user_id }, quiet)}
                            >
                                {t('Invite')}
                            </button>
                        </li>
                    ))}
                </ul>
                {group.friends.length === 0 && (
                    <p className="mt-1 text-mute">{t('All your friends are here or already invited.')}</p>
                )}
                <p className="mt-3 border-t border-line pt-3 text-mute">
                    {t('Or share this code. You let each one in.')}
                </p>
                <p className="mt-1 flex items-center justify-between gap-2">
                    <b className="text-xl tracking-widest">{group.invite_code}</b>
                    <button
                        className="btn-soft px-3 py-1.5"
                        onClick={async () => {
                            const sure = await confirmAction({
                                title: t('Make a new code?'),
                                text: t('The old code stops working.'),
                                confirm: t('New code'),
                            });
                            if (sure) router.post(`${url}/code`, {}, quiet);
                        }}
                    >
                        {t('New code')}
                    </button>
                </p>
            </section>
            <form
                className="card space-y-3 p-4 text-sm"
                onSubmit={(e) => {
                    e.preventDefault();
                    form.put(url, { preserveScroll: true });
                }}
            >
                <h2 className="font-semibold">{t('Group settings')}</h2>
                <label className="block">
                    {t('Group name')}
                    <input
                        className="field mt-1"
                        maxLength={60}
                        value={form.data.name}
                        onChange={(e) => form.setData('name', e.target.value)}
                    />
                </label>
                <label className="block">
                    {t('Weekly XP goal')}
                    <input
                        type="number"
                        className="field mt-1"
                        value={form.data.weekly_goal}
                        onChange={(e) => form.setData('weekly_goal', Number(e.target.value))}
                    />
                </label>
                <label className="block">
                    {t('Exam you are getting ready for')}
                    <input
                        className="field mt-1"
                        maxLength={80}
                        placeholder={t('For example SSC 2027')}
                        value={form.data.exam_name}
                        onChange={(e) => form.setData('exam_name', e.target.value)}
                    />
                </label>
                <label className="block">
                    {t('Exam date')}
                    <input
                        type="date"
                        className="field mt-1"
                        value={form.data.exam_on}
                        onChange={(e) => form.setData('exam_on', e.target.value)}
                    />
                </label>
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
        </>
    );
}
