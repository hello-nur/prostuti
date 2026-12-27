import { router, useForm } from '@inertiajs/react';
import Pager, { usePages } from '@/components/Pager';
import { useState } from 'react';
import AdminLayout from '@/layouts/AdminLayout';
import type { Badge, ChapterChoice, Paginated, SubjectChoice } from '@/types';

interface Quest {
    id: number;
    title_en: string;
    title_bn: string;
    goal: string;
    target: number;
    subject_id: number | null;
    chapter_id: number | null;
    period: string;
    starts_on: string | null;
    ends_on: string | null;
    xp: number;
    badge_id: number | null;
    active: boolean;
    badge?: Badge;
}

const goalNames: Record<string, string> = {
    answers: 'Answer N questions · Nটি প্রশ্নের উত্তর',
    mocks: 'Finish N mock tests or exams · Nটি মডেল টেস্ট',
    mastered: 'Reach Mastered in N chapters · Nটি অধ্যায় আয়ত্ত',
    streak: 'Keep a streak of N days · N দিনের ধারা',
};
const periodNames: Record<string, string> = {
    day: 'Every day',
    week: 'Every week',
    season: 'Once, in a season',
};

export default function Quests({
    quests,
    badges,
    subjects,
    chapters,
    finished,
    goals,
    periods,
}: {
    quests: Paginated<Quest>;
    badges: Badge[];
    subjects: SubjectChoice[];
    chapters: ChapterChoice[];
    finished: { quest_id: number; count: number }[];
    goals: string[];
    periods: string[];
}) {
    const [editing, setEditing] = useState<number | null>(null);
    const props = { badges, subjects, chapters, goals, periods };

    const badgePages = usePages(badges, 10);

    return (
        <AdminLayout title="Quests and badges">
            <h1 className="text-2xl font-bold">Quests and badges · কোয়েস্ট ও ব্যাজ</h1>
            <p className="mt-1 text-sm text-mute">
                Build a goal from what students already do. Progress counts automatically on the website and in the app;
                the XP is paid once per period and a badge once ever.
            </p>

            <QuestForm {...props} />

            <ul className="card mt-6 divide-y divide-line text-sm">
                {quests.data.map((q) => (
                    <li key={q.id} className="p-3">
                        <div className="flex flex-wrap items-center gap-3">
                            <span className={`min-w-0 flex-1 ${q.active ? '' : 'text-mute'}`}>
                                <b>{q.title_en}</b> · {q.title_bn}
                                <span className="block text-xs text-mute">
                                    {goalNames[q.goal]} · N = {q.target} · {periodNames[q.period]} · {q.xp} XP
                                    {q.badge && ` · ${q.badge.icon} ${q.badge.name_en}`} ·{' '}
                                    {finished.find((f) => f.quest_id === q.id)?.count ?? 0} finished
                                    {!q.active && ' · paused'}
                                </span>
                            </span>
                            <button
                                className="btn-soft px-3 py-1.5"
                                onClick={() => setEditing(editing === q.id ? null : q.id)}
                            >
                                Edit
                            </button>
                            <button
                                className="btn-soft px-3 py-1.5 text-bad"
                                onClick={() =>
                                    confirm(`Delete ${q.title_en}? Students keep badges they earned.`) &&
                                    router.delete(`/admin/quests/${q.id}`, {
                                        preserveScroll: true,
                                    })
                                }
                            >
                                Delete
                            </button>
                        </div>
                        {editing === q.id && <QuestForm {...props} quest={q} onDone={() => setEditing(null)} />}
                    </li>
                ))}
                {quests.data.length === 0 && <li className="p-6 text-center text-mute">No quests yet.</li>}
            </ul>
            <Pager page={quests} />

            <h2 className="mt-10 text-xl font-bold">Badges · ব্যাজ</h2>
            <BadgeForm />
            <ul className="card mt-4 divide-y divide-line text-sm">
                {badgePages.shown.map((b) => (
                    <li key={b.id} className="p-3">
                        <BadgeForm badge={b} />
                    </li>
                ))}
            </ul>
            {badgePages.pager}
        </AdminLayout>
    );
}

function Errors({ errors }: { errors: Record<string, string> }) {
    if (Object.keys(errors).length === 0) return null;
    return (
        <ul className="text-bad sm:col-span-2">
            {Object.entries(errors).map(([k, v]) => (
                <li key={k}>{v}</li>
            ))}
        </ul>
    );
}

function QuestForm({
    badges,
    subjects,
    chapters,
    goals,
    periods,
    quest,
    onDone,
}: {
    badges: Badge[];
    subjects: SubjectChoice[];
    chapters: ChapterChoice[];
    goals: string[];
    periods: string[];
    quest?: Quest;
    onDone?: () => void;
}) {
    const form = useForm({
        title_en: quest?.title_en ?? '',
        title_bn: quest?.title_bn ?? '',
        goal: quest?.goal ?? 'answers',
        target: quest?.target ?? 20,
        subject_id: quest?.subject_id ?? null,
        chapter_id: quest?.chapter_id ?? null,
        period: quest?.period ?? 'day',
        starts_on: quest?.starts_on?.slice(0, 10) ?? '',
        ends_on: quest?.ends_on?.slice(0, 10) ?? '',
        xp: quest?.xp ?? 20,
        badge_id: quest?.badge_id ?? null,
        active: quest?.active ?? true,
    });
    const subject = subjects.find((s) => s.id === form.data.subject_id);
    const scoped = form.data.goal === 'answers' || form.data.goal === 'mastered';

    return (
        <form
            className={`${quest ? 'mt-3' : 'card mt-6 p-4'} grid gap-3 text-sm sm:grid-cols-2`}
            onSubmit={(e) => {
                e.preventDefault();
                const opts = {
                    preserveScroll: true,
                    onSuccess: () => (quest ? onDone?.() : form.reset()),
                };
                if (quest) form.put(`/admin/quests/${quest.id}`, opts);
                else form.post('/admin/quests', opts);
            }}
        >
            <label className="block">
                <span className="font-medium">Title (English)</span>
                <input
                    className="field mt-1"
                    value={form.data.title_en}
                    onChange={(e) => form.setData('title_en', e.target.value)}
                />
            </label>
            <label className="block">
                <span className="font-medium">Title (Bangla)</span>
                <input
                    className="field mt-1"
                    value={form.data.title_bn}
                    onChange={(e) => form.setData('title_bn', e.target.value)}
                />
            </label>
            <label className="block">
                <span className="font-medium">Goal</span>
                <select
                    className="field mt-1"
                    value={form.data.goal}
                    onChange={(e) => form.setData('goal', e.target.value)}
                >
                    {goals.map((g) => (
                        <option key={g} value={g}>
                            {goalNames[g] ?? g}
                        </option>
                    ))}
                </select>
            </label>
            <label className="block">
                <span className="font-medium">N</span>
                <input
                    type="number"
                    className="field mt-1"
                    value={form.data.target}
                    onChange={(e) => form.setData('target', Number(e.target.value))}
                />
            </label>
            {scoped && (
                <>
                    <label className="block">
                        <span className="font-medium">Subject (optional)</span>
                        <select
                            className="field mt-1"
                            value={form.data.subject_id ?? ''}
                            onChange={(e) => {
                                form.setData((d) => ({
                                    ...d,
                                    subject_id: e.target.value ? Number(e.target.value) : null,
                                    chapter_id: null,
                                }));
                            }}
                        >
                            <option value="">Any subject</option>
                            {subjects.map((s) => (
                                <option key={s.id} value={s.id}>
                                    {s.name_en}
                                </option>
                            ))}
                        </select>
                    </label>
                    <label className="block">
                        <span className="font-medium">Chapter (optional)</span>
                        <select
                            className="field mt-1"
                            value={form.data.chapter_id ?? ''}
                            disabled={!subject}
                            onChange={(e) => form.setData('chapter_id', e.target.value ? Number(e.target.value) : null)}
                        >
                            <option value="">Any chapter</option>
                            {chapters
                                .filter((c) => c.subject_id === subject?.id)
                                .map((c) => (
                                    <option key={c.id} value={c.id}>
                                        {c.number}. {c.name}
                                    </option>
                                ))}
                        </select>
                    </label>
                </>
            )}
            <label className="block">
                <span className="font-medium">Period</span>
                <select
                    className="field mt-1"
                    value={form.data.period}
                    onChange={(e) => form.setData('period', e.target.value)}
                >
                    {periods.map((p) => (
                        <option key={p} value={p}>
                            {periodNames[p] ?? p}
                        </option>
                    ))}
                </select>
            </label>
            {form.data.period === 'season' && (
                <div className="grid grid-cols-2 gap-2">
                    <label className="block">
                        <span className="font-medium">Starts</span>
                        <input
                            type="date"
                            className="field mt-1"
                            value={form.data.starts_on}
                            onChange={(e) => form.setData('starts_on', e.target.value)}
                        />
                    </label>
                    <label className="block">
                        <span className="font-medium">Ends</span>
                        <input
                            type="date"
                            className="field mt-1"
                            value={form.data.ends_on}
                            onChange={(e) => form.setData('ends_on', e.target.value)}
                        />
                    </label>
                </div>
            )}
            <label className="block">
                <span className="font-medium">XP reward</span>
                <input
                    type="number"
                    className="field mt-1"
                    value={form.data.xp}
                    onChange={(e) => form.setData('xp', Number(e.target.value))}
                />
            </label>
            <label className="block">
                <span className="font-medium">Badge (optional)</span>
                <select
                    className="field mt-1"
                    value={form.data.badge_id ?? ''}
                    onChange={(e) => form.setData('badge_id', e.target.value ? Number(e.target.value) : null)}
                >
                    <option value="">No badge</option>
                    {badges.map((b) => (
                        <option key={b.id} value={b.id}>
                            {b.icon} {b.name_en}
                        </option>
                    ))}
                </select>
            </label>
            <label className="flex items-center gap-2">
                <input
                    type="checkbox"
                    checked={form.data.active}
                    onChange={(e) => form.setData('active', e.target.checked)}
                />
                Running (students see it)
            </label>
            <Errors errors={form.errors} />
            <div className="sm:col-span-2">
                <button className="btn-pri" disabled={form.processing}>
                    {quest ? 'Save quest' : 'Create quest'}
                </button>
            </div>
        </form>
    );
}

function BadgeForm({ badge }: { badge?: Badge }) {
    const form = useForm({
        name_en: badge?.name_en ?? '',
        name_bn: badge?.name_bn ?? '',
        description_en: badge?.description_en ?? '',
        description_bn: badge?.description_bn ?? '',
        icon: badge?.icon ?? '🏅',
    });

    return (
        <form
            className={`${badge ? '' : 'card mt-4 p-4'} grid gap-2 text-sm sm:grid-cols-[4rem_1fr_1fr_auto]`}
            onSubmit={(e) => {
                e.preventDefault();
                if (badge) form.put(`/admin/badges/${badge.id}`, { preserveScroll: true });
                else
                    form.post('/admin/badges', {
                        preserveScroll: true,
                        onSuccess: () => form.reset(),
                    });
            }}
        >
            <input
                className="field text-center"
                aria-label="Icon"
                value={form.data.icon}
                onChange={(e) => form.setData('icon', e.target.value)}
            />
            <input
                className="field"
                placeholder="Name (English)"
                value={form.data.name_en}
                onChange={(e) => form.setData('name_en', e.target.value)}
            />
            <input
                className="field"
                placeholder="নাম (বাংলা)"
                value={form.data.name_bn}
                onChange={(e) => form.setData('name_bn', e.target.value)}
            />
            <div className="flex gap-2">
                <button className="btn-pri px-3 py-1.5" disabled={form.processing}>
                    {badge ? 'Save' : 'Add badge'}
                </button>
                {badge && (
                    <button
                        type="button"
                        className="btn-soft px-3 py-1.5 text-bad"
                        onClick={() =>
                            confirm(`Delete ${badge.name_en}?`) &&
                            router.delete(`/admin/badges/${badge.id}`, {
                                preserveScroll: true,
                            })
                        }
                    >
                        Delete
                    </button>
                )}
            </div>
            <input
                className="field sm:col-span-2 sm:col-start-2"
                placeholder="What it is for (English)"
                value={form.data.description_en}
                onChange={(e) => form.setData('description_en', e.target.value)}
            />
            <input
                className="field"
                placeholder="কীসের জন্য (বাংলা)"
                value={form.data.description_bn}
                onChange={(e) => form.setData('description_bn', e.target.value)}
            />
            {Object.keys(form.errors).length > 0 && (
                <p className="text-bad sm:col-span-4">{Object.values(form.errors).join(' ')}</p>
            )}
        </form>
    );
}
