import { router, useForm } from '@inertiajs/react';
import Pager from '@/components/Pager';
import { useState } from 'react';
import { dateText } from '@/components/format';
import AdminLayout from '@/layouts/AdminLayout';
import type { Paginated } from '@/types';

interface Row {
    id: number;
    name: string;
    owner: string;
    owner_id: number;
    members: number;
    reports: number;
    weekly_goal: number;
    reasons: string | null;
    people: { id: number; name: string; young: boolean }[] | null;
    /** Class 1–5 students together with older ones, from before the rule against it. */
    mixed: boolean;
}

interface ReportedPost {
    id: number;
    user_id: number;
    name: string;
    group: string;
    body: string;
    comment: boolean;
    hidden: boolean;
    worry: boolean;
    reports: number;
    reasons: string | null;
    /** Only for posts about self-harm, so staff can call. */
    phone: string | null;
    guardian_phone: string | null;
    created_at: string;
}

interface Reported {
    reported_id: number;
    name: string;
    blocked: boolean;
    reports: number;
    reporters: number;
    places: string | null;
    reasons: string | null;
    warnings: number;
}

function decide(r: Reported, action: 'warn' | 'block' | 'dismiss') {
    const asks = {
        warn: `Send ${r.name} a warning in their inbox? Add a short note if you like (optional).`,
        block: `Block ${r.name}? They cannot sign in until someone unblocks them in Students.`,
        dismiss: `Dismiss the reports about ${r.name}?`,
    };
    if (action === 'warn') {
        const note = prompt(asks.warn);
        if (note !== null)
            router.put(`/admin/user-reports/${r.reported_id}`, { action, note }, { preserveScroll: true });
        return;
    }
    if (confirm(asks[action])) router.put(`/admin/user-reports/${r.reported_id}`, { action }, { preserveScroll: true });
}

interface BattleRules {
    on: boolean;
    student_list: boolean;
    per_day: number;
    max_players: number;
    questions: number;
    seconds_per_question: number;
}

function BattleForm({ battles }: { battles: BattleRules }) {
    const form = useForm(battles);
    const number = (key: 'per_day' | 'max_players' | 'questions' | 'seconds_per_question', label: string) => (
        <label className="block">
            <span className="font-medium">{label}</span>
            <input
                type="number"
                className="field mt-1"
                value={form.data[key]}
                onChange={(e) => form.setData(key, Number(e.target.value))}
            />
        </label>
    );

    return (
        <form
            className="card mt-6 grid gap-3 p-4 text-sm sm:grid-cols-3"
            onSubmit={(e) => {
                e.preventDefault();
                form.put('/admin/battles', { preserveScroll: true });
            }}
        >
            <h2 className="text-lg font-semibold sm:col-span-3">Live battles · লাইভ ব্যাটল</h2>
            <label className="flex items-center gap-2 sm:col-span-3">
                <input type="checkbox" checked={form.data.on} onChange={(e) => form.setData('on', e.target.checked)} />
                <span>Students can open and join battles</span>
            </label>
            <label className="flex items-start gap-2 sm:col-span-3">
                <input
                    type="checkbox"
                    className="mt-1"
                    checked={form.data.student_list}
                    onChange={(e) => form.setData('student_list', e.target.checked)}
                />
                <span>
                    Students can see and search other students
                    <span className="block text-xs text-mute">
                        To invite them or add them as friends. They see a name, class, school and who is online, never a
                        phone number. A student can hide. Class 1–5 students are never listed.
                    </span>
                </span>
            </label>
            {number('per_day', 'Battles a student may open a day')}
            {number('max_players', 'Most players in a battle')}
            {number('questions', 'Questions in a battle')}
            {number('seconds_per_question', 'Seconds for each question')}
            <div className="self-end">
                <button className="btn-pri" disabled={form.processing}>
                    Save battle rules
                </button>
            </div>
            {Object.values(form.errors).length > 0 && (
                <p className="text-bad sm:col-span-3">{Object.values(form.errors).join(' ')}</p>
            )}
        </form>
    );
}

interface GroupRules {
    on: boolean;
    max: number;
    typed: boolean;
    posts_per_day: number;
    comments_per_day: number;
    hide_after: number;
    pause_after: number;
    practice_questions: number;
    practices_per_day: number;
    ready: { en: string; bn: string }[];
    worry_words: string[] | null;
    help_en: string;
    help_bn: string;
}

const lines = (text: string) =>
    text
        .split('\n')
        .map((line) => line.trim())
        .filter(Boolean);

function GroupRulesForm({ rules }: { rules: GroupRules }) {
    const form = useForm({ ...rules, worry_words: rules.worry_words ?? [] });
    const [ready, setReady] = useState(rules.ready.map((m) => `${m.en} | ${m.bn}`).join('\n'));
    const [words, setWords] = useState((rules.worry_words ?? []).join('\n'));
    const number = (
        key:
            | 'max'
            | 'posts_per_day'
            | 'comments_per_day'
            | 'hide_after'
            | 'pause_after'
            | 'practice_questions'
            | 'practices_per_day',
        label: string,
    ) => (
        <label className="block">
            <span className="font-medium">{label}</span>
            <input
                type="number"
                className="field mt-1"
                value={form.data[key]}
                onChange={(e) => form.setData(key, Number(e.target.value))}
            />
        </label>
    );

    return (
        <form
            className="card mt-6 grid gap-3 p-4 text-sm sm:grid-cols-3"
            onSubmit={(e) => {
                e.preventDefault();
                form.put('/admin/group-rules', { preserveScroll: true });
            }}
        >
            <h2 className="text-lg font-semibold sm:col-span-3">Study groups · স্টাডি গ্রুপ</h2>
            <label className="flex items-center gap-2 sm:col-span-3">
                <input type="checkbox" checked={form.data.on} onChange={(e) => form.setData('on', e.target.checked)} />
                <span>Students can use study groups</span>
            </label>
            <label className="flex items-start gap-2 sm:col-span-3">
                <input
                    type="checkbox"
                    className="mt-1"
                    checked={form.data.typed}
                    onChange={(e) => form.setData('typed', e.target.checked)}
                />
                <span>
                    Students from Class 6 up can write posts and comments
                    <span className="block text-xs text-mute">
                        Turn this on only when someone checks the reported posts on this page every day. Without it, and
                        always for Class 1–5, members send only the ready-made messages below.
                    </span>
                </span>
            </label>
            {number('max', 'Most groups a student can be in')}
            {number('posts_per_day', 'Posts a student may write a day')}
            {number('comments_per_day', 'Comments a student may write a day')}
            {number('hide_after', 'Reports that hide a post until you check it')}
            {number('pause_after', 'Reports that stop new members joining a group')}
            {number('practice_questions', 'Questions in a group practice')}
            {number('practices_per_day', 'Practices a group may start a day')}
            <label className="block sm:col-span-3">
                <span className="font-medium">Ready-made messages · তৈরি বার্তা</span>
                <span className="block text-xs text-mute">One per line: English | বাংলা</span>
                <textarea
                    className="field mt-1 h-36"
                    value={ready}
                    onChange={(e) => {
                        setReady(e.target.value);
                        form.setData(
                            'ready',
                            lines(e.target.value).map((line) => {
                                const [en, bn = ''] = line.split('|');
                                return { en: en.trim(), bn: bn.trim() };
                            }),
                        );
                    }}
                />
            </label>
            <label className="block sm:col-span-3">
                <span className="font-medium">Words that may mean a student needs help · যে শব্দে সাহায্য লাগতে পারে</span>
                <span className="block text-xs text-mute">
                    One per line. A post with one of these is hidden at once, the writer sees the text below, and staff
                    get a notification at any hour.
                </span>
                <textarea
                    className="field mt-1 h-32 font-mono"
                    value={words}
                    onChange={(e) => {
                        setWords(e.target.value);
                        form.setData('worry_words', lines(e.target.value));
                    }}
                />
            </label>
            <div className="grid gap-3 sm:col-span-3 sm:grid-cols-2">
                <label className="block">
                    <span className="font-medium">Help text in English</span>
                    <textarea
                        className="field mt-1 h-28"
                        value={form.data.help_en}
                        onChange={(e) => form.setData('help_en', e.target.value)}
                    />
                </label>
                <label className="block">
                    <span className="font-medium">Help text in Bangla · সাহায্যের লেখা</span>
                    <textarea
                        className="field mt-1 h-28"
                        value={form.data.help_bn}
                        onChange={(e) => form.setData('help_bn', e.target.value)}
                    />
                </label>
            </div>
            <div>
                <button className="btn-pri" disabled={form.processing}>
                    Save group rules
                </button>
            </div>
            {Object.values(form.errors).length > 0 && (
                <p className="text-bad sm:col-span-3">{Object.values(form.errors).join(' ')}</p>
            )}
        </form>
    );
}

function ReportedPosts({ posts }: { posts: Paginated<ReportedPost> }) {
    const act = (p: ReportedPost, action: 'restore' | 'delete' | 'warn') => {
        const asks = {
            restore: `Show this post by ${p.name} to the group again?`,
            delete: `Delete this post by ${p.name}?`,
            warn: `Delete this post and send ${p.name} a warning?`,
        };
        if (confirm(asks[action])) router.put(`/admin/group-posts/${p.id}`, { action }, { preserveScroll: true });
    };

    return (
        <section data-list>
            <h2 className="mt-6 text-lg font-semibold">Study group posts to check · যে পোস্ট দেখতে হবে</h2>
            <ul className="card mt-2 divide-y divide-line text-sm">
                {posts.data.map((p) => (
                    <li key={p.id} className={`p-3 ${p.worry ? 'bg-bad-soft/40' : ''}`}>
                        {p.worry && (
                            <p className="mb-1 font-semibold text-bad">
                                This student may need help now. Call them or their guardian first.
                            </p>
                        )}
                        <p>
                            <b>{p.name}</b>{' '}
                            <span className="text-xs text-mute">
                                {p.comment ? 'commented' : 'posted'} in {p.group} · {dateText(p.created_at)} ·{' '}
                                {p.reports} reports · {p.hidden ? 'hidden from members' : 'members still see it'}
                            </span>
                        </p>
                        <p className="mt-1 whitespace-pre-line break-words">{p.body}</p>
                        {p.reasons && <p className="mt-1 text-xs text-mute">Why: {p.reasons}</p>}
                        {p.worry && !p.phone && !p.guardian_phone && (
                            <p className="mt-1">
                                No phone number is saved. Write to them from Students, or call their school.
                            </p>
                        )}
                        {(p.phone || p.guardian_phone) && (
                            <p className="mt-1">
                                {p.phone && <>Student: {p.phone} </>}
                                {p.guardian_phone && <>Guardian: {p.guardian_phone}</>}
                            </p>
                        )}
                        <div className="mt-2 flex flex-wrap gap-2">
                            <button className="btn-soft px-3 py-1.5" onClick={() => act(p, 'restore')}>
                                Show it again
                            </button>
                            <button className="btn-soft px-3 py-1.5 text-bad" onClick={() => act(p, 'delete')}>
                                Delete
                            </button>
                            {!p.worry && (
                                <button className="btn-soft px-3 py-1.5 text-bad" onClick={() => act(p, 'warn')}>
                                    Delete and warn
                                </button>
                            )}
                        </div>
                    </li>
                ))}
                {posts.data.length === 0 && <li className="p-6 text-center text-mute">No posts to check.</li>}
            </ul>
            <Pager page={posts} />
        </section>
    );
}

export default function StudyGroups({
    groups,
    rules,
    posts,
    community,
    battles,
    userReports,
    canBlock,
}: {
    groups: Paginated<Row>;
    rules: GroupRules;
    posts: Paginated<ReportedPost>;
    community: {
        challenges_per_day: number;
        group_size: number;
        school_min_active: number;
        blocked_words: string[] | null;
    };
    battles: BattleRules;
    userReports: Paginated<Reported>;
    canBlock: boolean;
}) {
    const form = useForm({
        ...community,
        blocked_words: community.blocked_words ?? [],
    });
    const [words, setWords] = useState((community.blocked_words ?? []).join('\n'));

    return (
        <AdminLayout title="Community">
            <h1 className="text-2xl font-bold">Community · কমিউনিটি</h1>
            <p className="mt-1 text-sm text-mute">
                Students and groups that others reported come first. Removing a group cannot be undone.
            </p>

            <ReportedPosts posts={posts} />

            <section data-list>
                <h2 className="mt-6 text-lg font-semibold">Reported students · অভিযোগ পাওয়া শিক্ষার্থী</h2>
                <table className="card mt-2 w-full text-sm">
                    <thead className="text-left text-mute">
                        <tr>
                            <th className="p-3">Student</th>
                            <th className="p-3 text-right">Reports</th>
                            <th className="p-3 text-right">Earlier warnings</th>
                            <th className="p-3" />
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-line">
                        {userReports.data.map((r) => (
                            <tr key={r.reported_id}>
                                <td className="p-3">
                                    <b>{r.name}</b>
                                    {r.blocked && <span className="ml-2 text-xs text-bad">Blocked</span>}
                                    {r.places && <span className="block text-xs text-mute">Met in: {r.places}</span>}
                                    {r.reasons && <span className="block text-xs text-mute">{r.reasons}</span>}
                                </td>
                                <td className="p-3 text-right tabular-nums">
                                    {r.reports} from {r.reporters}
                                </td>
                                <td className="p-3 text-right tabular-nums">{r.warnings}</td>
                                <td className="p-3 text-right whitespace-nowrap">
                                    <button className="btn-soft px-3 py-1.5" onClick={() => decide(r, 'warn')}>
                                        Warn
                                    </button>
                                    {canBlock && !r.blocked && (
                                        <button
                                            className="btn-soft ml-2 px-3 py-1.5 text-bad"
                                            onClick={() => decide(r, 'block')}
                                        >
                                            Block
                                        </button>
                                    )}
                                    <button className="btn-soft ml-2 px-3 py-1.5" onClick={() => decide(r, 'dismiss')}>
                                        Dismiss
                                    </button>
                                </td>
                            </tr>
                        ))}
                        {userReports.data.length === 0 && (
                            <tr>
                                <td colSpan={4} className="p-6 text-center text-mute">
                                    No open reports about students.
                                </td>
                            </tr>
                        )}
                    </tbody>
                </table>
                <Pager page={userReports} />
            </section>

            <form
                className="card mt-6 grid gap-3 p-4 text-sm sm:grid-cols-3"
                onSubmit={(e) => {
                    e.preventDefault();
                    form.put('/admin/community', { preserveScroll: true });
                }}
            >
                <label className="block">
                    <span className="font-medium">Challenges a student may start a day</span>
                    <input
                        type="number"
                        className="field mt-1"
                        value={form.data.challenges_per_day}
                        onChange={(e) => form.setData('challenges_per_day', Number(e.target.value))}
                    />
                </label>
                <label className="block">
                    <span className="font-medium">Most members in a group</span>
                    <input
                        type="number"
                        className="field mt-1"
                        value={form.data.group_size}
                        onChange={(e) => form.setData('group_size', Number(e.target.value))}
                    />
                </label>
                <label className="block">
                    <span className="font-medium">Active students before a school is ranked</span>
                    <input
                        type="number"
                        className="field mt-1"
                        value={form.data.school_min_active}
                        onChange={(e) => form.setData('school_min_active', Number(e.target.value))}
                    />
                </label>
                <label className="block sm:col-span-3">
                    <span className="font-medium">
                        Words not allowed in names and study group posts · নাম ও পোস্টে যে শব্দ চলবে না
                    </span>
                    <span className="block text-xs text-mute">
                        One per line. Case, spaces, dots and number-for-letter swaps (0 for o) are ignored. Words of
                        three letters or fewer only match a whole word.
                    </span>
                    <textarea
                        className="field mt-1 h-32 font-mono"
                        value={words}
                        onChange={(e) => {
                            setWords(e.target.value);
                            form.setData(
                                'blocked_words',
                                e.target.value
                                    .split('\n')
                                    .map((w) => w.trim())
                                    .filter(Boolean),
                            );
                        }}
                    />
                </label>
                <div className="self-end">
                    <button className="btn-pri" disabled={form.processing}>
                        Save limits and words
                    </button>
                </div>
                {Object.values(form.errors).length > 0 && (
                    <p className="text-bad sm:col-span-3">{Object.values(form.errors).join(' ')}</p>
                )}
            </form>

            <GroupRulesForm rules={rules} />
            <BattleForm battles={battles} />

            <section data-list>
                <table className="card mt-6 w-full text-sm">
                    <thead className="text-left text-mute">
                        <tr>
                            <th className="p-3">Group</th>
                            <th className="p-3">Started by</th>
                            <th className="p-3 text-right">Members</th>
                            <th className="p-3 text-right">Reports</th>
                            <th className="p-3" />
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-line">
                        {groups.data.map((g) => (
                            <tr key={g.id} className={g.reports > 0 ? 'bg-bad-soft/40' : ''}>
                                <td className="p-3">
                                    <b>{g.name}</b>
                                    {g.reasons && <span className="block text-xs text-mute">{g.reasons}</span>}
                                    {g.mixed && (
                                        <span className="mt-1 block text-xs text-bad">
                                            Class 1–5 students are together with older ones. Remove one side.
                                        </span>
                                    )}
                                    <details className="mt-1 text-xs">
                                        <summary className="cursor-pointer text-pri">See members</summary>
                                        <ul className="mt-1 space-y-1">
                                            {(g.people ?? []).map((m) => (
                                                <li key={m.id}>
                                                    {m.name}
                                                    {m.young && ' (Class 1–5)'}{' '}
                                                    <button
                                                        className="ml-1 text-bad underline"
                                                        onClick={() =>
                                                            confirm(`Remove ${m.name} from ${g.name}?`) &&
                                                            router.delete(
                                                                `/admin/study-groups/${g.id}/members/${m.id}`,
                                                                {
                                                                    preserveScroll: true,
                                                                },
                                                            )
                                                        }
                                                    >
                                                        Remove
                                                    </button>
                                                </li>
                                            ))}
                                        </ul>
                                    </details>
                                </td>
                                <td className="p-3">{g.owner}</td>
                                <td className="p-3 text-right tabular-nums">{g.members}</td>
                                <td className="p-3 text-right tabular-nums">{g.reports}</td>
                                <td className="p-3 text-right">
                                    {g.reports > 0 && (
                                        <button
                                            className="btn-soft mr-2 px-3 py-1.5"
                                            onClick={() =>
                                                router.put(`/admin/study-groups/${g.id}`, {}, { preserveScroll: true })
                                            }
                                        >
                                            Close reports
                                        </button>
                                    )}
                                    <button
                                        className="btn-soft px-3 py-1.5 text-bad"
                                        onClick={() =>
                                            confirm(`Remove ${g.name}?`) &&
                                            router.delete(`/admin/study-groups/${g.id}`, {
                                                preserveScroll: true,
                                            })
                                        }
                                    >
                                        Remove
                                    </button>
                                </td>
                            </tr>
                        ))}
                        {groups.data.length === 0 && (
                            <tr>
                                <td colSpan={5} className="p-6 text-center text-mute">
                                    No study groups yet.
                                </td>
                            </tr>
                        )}
                    </tbody>
                </table>
                <Pager page={groups} />
            </section>
        </AdminLayout>
    );
}
