import { router, useForm } from '@inertiajs/react';
import ParentSteps from '@/components/ParentSteps';
import AppLayout from '@/layouts/AppLayout';

export interface ChildSummary {
    link_id: number;
    name: string;
    group: string;
    streak: number;
    best_streak: number;
    days_active: number;
    mastered: number;
    strong: number;
    mocks: number;
    answers: number;
    accuracy: number;
    weekly_sms: boolean;
    sms_language: string;
    summary_link: string;
}

/** SummaryCard is one child's week, read-only. */
export function SummaryCard({ child, children }: { child: ChildSummary; children?: React.ReactNode }) {
    const stats: [string, string, number | string][] = [
        ['Streak', 'ধারাবাহিকতা', `${child.streak} days`],
        ['Days studied this week', 'এ সপ্তাহে পড়ার দিন', `${child.days_active} / 7`],
        ['Chapters mastered', 'আয়ত্ত অধ্যায়', child.mastered],
        ['Chapters strong', 'দক্ষ অধ্যায়', child.strong],
        ['Mock tests this week', 'এ সপ্তাহে মডেল টেস্ট', child.mocks],
        ['Questions this week', 'এ সপ্তাহে প্রশ্ন', child.answers],
        ['Right this week', 'এ সপ্তাহে সঠিক', `${child.accuracy}%`],
    ];

    return (
        <article className="card p-5">
            <h2 className="text-lg font-semibold">
                {child.name} <span className="text-sm font-normal text-mute">{child.group}</span>
            </h2>
            <dl className="mt-3 grid gap-2 sm:grid-cols-2">
                {stats.map(([en, bn, value]) => (
                    <div key={en} className="flex justify-between rounded-lg bg-bg p-3 text-sm">
                        <dt>
                            {en} · {bn}
                        </dt>
                        <dd className="font-semibold">{value}</dd>
                    </div>
                ))}
            </dl>
            {children}
        </article>
    );
}

export default function ParentIndex({
    children,
    code,
    max,
    sms,
    hasPhone,
}: {
    children: ChildSummary[];
    /** The code from the link the child sent, or "". */
    code: string;
    max: number;
    sms: boolean;
    hasPhone: boolean;
}) {
    const form = useForm({ code });

    return (
        <AppLayout title="For parents">
            <h1 className="text-2xl font-bold">For parents · অভিভাবকদের জন্য</h1>
            <p className="mt-1 text-sm text-mute">
                Follow your child’s study with the code on their Prostuti profile page. You see a weekly summary only:
                streak, chapters mastered and mock tests, never their answers, messages or other students. · সন্তানের
                প্রোফাইলের কোড দিয়ে সাপ্তাহিক সারাংশ দেখুন।
            </p>

            {children.length < max && (
                <form
                    className="card mt-6 flex flex-wrap items-end gap-3 p-4"
                    onSubmit={(e) => {
                        e.preventDefault();
                        form.post('/parent/children', { onSuccess: () => form.setData('code', '') });
                    }}
                >
                    <label className="block grow text-sm">
                        <span className="font-medium">Your child’s code · সন্তানের কোড</span>
                        <input
                            className="field mt-1 font-mono uppercase"
                            value={form.data.code}
                            onChange={(e) => form.setData('code', e.target.value)}
                            autoComplete="off"
                        />
                        {form.errors.code && <span className="text-xs text-bad">{form.errors.code}</span>}
                    </label>
                    <button className="btn-pri" disabled={form.processing}>
                        Link · যুক্ত করুন
                    </button>
                </form>
            )}

            <div className="mt-6 grid gap-4">
                {children.length === 0 && (
                    <div className="card p-5 text-sm">
                        <h2 className="font-semibold">How to get the code · কোড কোথায় পাবেন</h2>
                        <ParentSteps />
                    </div>
                )}
                {children.map((c) => (
                    <SummaryCard key={c.link_id} child={c}>
                        <div className="mt-4 flex flex-wrap items-center gap-4 text-sm">
                            {sms && (
                                <label className="flex items-center gap-2">
                                    <input
                                        type="checkbox"
                                        checked={c.weekly_sms}
                                        disabled={!hasPhone}
                                        onChange={(e) =>
                                            router.put(
                                                `/parent/children/${c.link_id}`,
                                                { weekly_sms: e.target.checked, sms_language: c.sms_language },
                                                { preserveScroll: true },
                                            )
                                        }
                                    />
                                    Weekly text message · সাপ্তাহিক এসএমএস
                                    {!hasPhone && <span className="text-xs text-mute">(add a phone number first)</span>}
                                </label>
                            )}
                            {sms && c.weekly_sms && (
                                <select
                                    className="field w-auto py-1"
                                    aria-label="Text message language"
                                    value={c.sms_language}
                                    onChange={(e) =>
                                        router.put(
                                            `/parent/children/${c.link_id}`,
                                            { weekly_sms: true, sms_language: e.target.value },
                                            { preserveScroll: true },
                                        )
                                    }
                                >
                                    <option value="bn">বাংলা</option>
                                    <option value="en">English</option>
                                </select>
                            )}
                            <a href={c.summary_link} className="text-pri hover:underline">
                                Private summary link · ব্যক্তিগত লিংক
                            </a>
                            <button
                                type="button"
                                className="text-bad hover:underline"
                                onClick={() => router.delete(`/parent/children/${c.link_id}`, { preserveScroll: true })}
                            >
                                Stop following · বাদ দিন
                            </button>
                        </div>
                    </SummaryCard>
                ))}
            </div>
        </AppLayout>
    );
}
