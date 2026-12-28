import { Link, router, useForm } from '@inertiajs/react';
import Pager from '@/components/Pager';
import AdminLayout from '@/layouts/AdminLayout';
import type { Paginated, Track } from '@/types';
import { flagText } from '@/types/admin';

interface Flagged {
    id: ID;
    stem: string;
    stats_flag: string;
    answered_count: number;
    correct_count: number;
    difficulty_logit: number | null;
    discrimination: number | null;
    subject?: { name_en: string };
    chapter?: { number: number; name: string };
}

interface Thresholds {
    min_answers: number;
    too_easy: number;
    too_hard: number;
    min_discrimination: number;
    above: number;
    ability_days: number;
}

interface Props {
    flagged: Paginated<Flagged>;
    counts: { flag: string; count: number }[];
    filters: { flag: string };
    tracks: (Track & { adaptive: boolean; active: boolean })[];
    adaptive: Thresholds;
    defaults: Thresholds;
    students: number;
    canManage: boolean;
}

const fields: { key: keyof Thresholds; label: string; step: number }[] = [
    {
        key: 'min_answers',
        label: 'Students who must answer a question before its statistics count and its difficulty shows',
        step: 1,
    },
    { key: 'too_easy', label: 'Flag as too easy at this share right (0–1)', step: 0.01 },
    { key: 'too_hard', label: 'Flag as too hard at this share right (0–1)', step: 0.01 },
    { key: 'min_discrimination', label: 'Flag when discrimination is below (−1 to 0.5)', step: 0.01 },
    { key: 'above', label: 'Daily Dose aims this far above ability (logits)', step: 0.1 },
    { key: 'ability_days', label: 'Days of answers an ability is estimated from', step: 1 },
];

export default function Adaptive({ flagged, counts, filters, tracks, adaptive, defaults, students, canManage }: Props) {
    const form = useForm<Thresholds>({ ...defaults, ...adaptive });
    const count = (flag: string) => counts.find((c) => c.flag === flag)?.count ?? 0;

    return (
        <AdminLayout title="Too easy or too hard">
            <h1 className="text-2xl font-bold">Too easy or too hard · খুব সহজ বা কঠিন</h1>
            <p className="mt-1 text-sm text-mute">
                Every night the server measures each question from students’ answers: how hard it is, and how well it
                separates strong students from weak ones. It also estimates each student’s ability per subject (
                {students} students so far). In groups with adaptive picking on, the Daily Dose picks new questions just
                above the student’s ability. · প্রতি রাতে প্রশ্নের কাঠিন্য ও শিক্ষার্থীর দক্ষতা মাপা হয়।
            </p>

            <section className="mt-6">
                <h2 className="font-semibold">Flagged for reviewers · যাচাইয়ের জন্য চিহ্নিত</h2>
                <div className="mt-2 flex flex-wrap gap-2 text-sm">
                    {['', 'too_easy', 'too_hard', 'strong_wrong'].map((f) => (
                        <Link
                            key={f}
                            href={f ? `/admin/adaptive?flag=${f}` : '/admin/adaptive'}
                            className={`chip ${filters.flag === f ? 'bg-pri text-white' : 'bg-line text-ink'}`}
                        >
                            {f ? `${flagText[f]} (${count(f)})` : 'All flags'}
                        </Link>
                    ))}
                </div>
                {flagged.data.length === 0 ? (
                    <p className="card mt-3 p-6 text-center text-mute">No flagged questions. · কোনো প্রশ্ন চিহ্নিত নেই।</p>
                ) : (
                    <div className="card mt-3 overflow-x-auto">
                        <table className="w-full text-sm">
                            <thead className="text-left text-mute">
                                <tr>
                                    <th className="p-3">Question</th>
                                    <th className="p-3">Flag</th>
                                    <th className="p-3">Right</th>
                                    <th className="p-3">Difficulty</th>
                                    <th className="p-3">Discrimination</th>
                                </tr>
                            </thead>
                            <tbody>
                                {flagged.data.map((q) => (
                                    <tr key={q.id} className="border-t border-line">
                                        <td className="p-3">
                                            <Link
                                                href={`/admin/questions/${q.id}/edit`}
                                                className="text-pri hover:underline"
                                            >
                                                #{q.id}
                                            </Link>{' '}
                                            {q.stem.slice(0, 90)}
                                            {q.stem.length > 90 ? '…' : ''}
                                            <span className="block text-xs text-mute">
                                                {q.subject?.name_en} · Ch {q.chapter?.number}
                                            </span>
                                        </td>
                                        <td className="p-3">
                                            <span className="chip bg-warn-soft text-warn">
                                                {flagText[q.stats_flag]}
                                            </span>
                                        </td>
                                        <td className="p-3">
                                            {q.answered_count
                                                ? `${Math.round((q.correct_count / q.answered_count) * 100)}% of ${q.answered_count}`
                                                : '–'}
                                        </td>
                                        <td className="p-3">{q.difficulty_logit?.toFixed(2) ?? '–'}</td>
                                        <td className="p-3">{q.discrimination?.toFixed(2) ?? '–'}</td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    </div>
                )}
                <Pager page={flagged} />
            </section>

            {canManage && (
                <>
                    <section className="mt-8">
                        <h2 className="font-semibold">Adaptive picking per group · বিভাগ অনুযায়ী</h2>
                        <ul className="card mt-2 divide-y divide-line">
                            {tracks.map((t) => (
                                <li key={t.id} className="flex items-center justify-between p-3 text-sm">
                                    <span>
                                        {t.level?.name_en} · {t.name_en}
                                        {!t.active && <span className="ml-2 text-xs text-mute">(hidden)</span>}
                                    </span>
                                    <label className="flex items-center gap-2">
                                        <input
                                            type="checkbox"
                                            aria-label={`Adaptive picking for ${t.name_en}`}
                                            checked={t.adaptive}
                                            onChange={(e) =>
                                                router.put(
                                                    `/admin/tracks/${t.id}/adaptive`,
                                                    { adaptive: e.target.checked },
                                                    { preserveScroll: true },
                                                )
                                            }
                                        />
                                        Adaptive
                                    </label>
                                </li>
                            ))}
                        </ul>
                    </section>

                    <form
                        className="card mt-8 grid gap-3 p-4 text-sm sm:grid-cols-2"
                        onSubmit={(e) => {
                            e.preventDefault();
                            form.put('/admin/adaptive', { preserveScroll: true });
                        }}
                    >
                        <h2 className="font-semibold sm:col-span-2">Thresholds · সীমা</h2>
                        {fields.map((f) => (
                            <label key={f.key} className="block">
                                <span className="font-medium">{f.label}</span>
                                <input
                                    type="number"
                                    step={f.step}
                                    className="field mt-1"
                                    value={form.data[f.key]}
                                    onChange={(e) => form.setData(f.key, Number(e.target.value))}
                                />
                                {form.errors[f.key] && <span className="text-xs text-bad">{form.errors[f.key]}</span>}
                            </label>
                        ))}
                        <div className="sm:col-span-2">
                            <button className="btn-pri" disabled={form.processing}>
                                Save · সংরক্ষণ
                            </button>
                        </div>
                    </form>
                </>
            )}
        </AdminLayout>
    );
}
