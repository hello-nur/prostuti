import { router, useForm } from '@inertiajs/react';
import { useState } from 'react';
import AdminLayout from '@/layouts/AdminLayout';

interface Row {
    id: number;
    name: string;
    owner: string;
    owner_id: number;
    members: number;
    reports: number;
    weekly_goal: number;
    reasons: string | null;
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

export default function StudyGroups({
    groups,
    community,
    battles,
    userReports,
    canBlock,
}: {
    groups: Row[];
    community: {
        challenges_per_day: number;
        group_size: number;
        school_min_active: number;
        blocked_words: string[] | null;
    };
    battles: BattleRules;
    userReports: Reported[];
    canBlock: boolean;
}) {
    const form = useForm({ ...community, blocked_words: community.blocked_words ?? [] });
    const [words, setWords] = useState((community.blocked_words ?? []).join('\n'));

    return (
        <AdminLayout title="Community">
            <h1 className="text-2xl font-bold">Community · কমিউনিটি</h1>
            <p className="mt-1 text-sm text-mute">
                Students and groups that others reported come first. Removing a group cannot be undone.
            </p>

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
                    {userReports.map((r) => (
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
                    {userReports.length === 0 && (
                        <tr>
                            <td colSpan={4} className="p-6 text-center text-mute">
                                No open reports about students.
                            </td>
                        </tr>
                    )}
                </tbody>
            </table>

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
                    <span className="font-medium">Words not allowed in names and group names · নামে যে শব্দ চলবে না</span>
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

            <BattleForm battles={battles} />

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
                    {groups.map((g) => (
                        <tr key={g.id} className={g.reports > 0 ? 'bg-bad-soft/40' : ''}>
                            <td className="p-3">
                                <b>{g.name}</b>
                                {g.reasons && <span className="block text-xs text-mute">{g.reasons}</span>}
                            </td>
                            <td className="p-3">{g.owner}</td>
                            <td className="p-3 text-right tabular-nums">{g.members}</td>
                            <td className="p-3 text-right tabular-nums">{g.reports}</td>
                            <td className="p-3 text-right">
                                <button
                                    className="btn-soft px-3 py-1.5 text-bad"
                                    onClick={() =>
                                        confirm(`Remove ${g.name}?`) &&
                                        router.delete(`/admin/study-groups/${g.id}`, { preserveScroll: true })
                                    }
                                >
                                    Remove
                                </button>
                            </td>
                        </tr>
                    ))}
                    {groups.length === 0 && (
                        <tr>
                            <td colSpan={5} className="p-6 text-center text-mute">
                                No study groups yet.
                            </td>
                        </tr>
                    )}
                </tbody>
            </table>
        </AdminLayout>
    );
}
