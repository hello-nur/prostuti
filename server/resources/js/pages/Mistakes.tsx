import { Form } from '@inertiajs/react';
import MathText from '@/components/MathText';
import EmptyState from '@/components/EmptyState';
import AppLayout from '@/layouts/AppLayout';
import type { StudyCard } from '@/types';

type DueCard = StudyCard & { step: number };

export default function Mistakes({
    due,
    upcoming,
    active,
    done,
    steps,
}: {
    due: DueCard[];
    upcoming: { day: string; count: number }[];
    active: number;
    done: number;
    steps: number[];
}) {
    return (
        <AppLayout title="My mistakes">
            <div className="flex flex-wrap items-end justify-between gap-3">
                <div>
                    <h1 className="text-2xl font-bold">My mistakes · আমার ভুলগুলো</h1>
                    <p className="mt-1 text-sm text-mute">
                        A question you get wrong comes back after {steps.join(', ')} days. Get it right each time and it
                        is learnt. ভুল প্রশ্ন আবার আসবে, প্রতিবার ঠিক করলে শেখা হয়ে যাবে।
                    </p>
                </div>
                {due.length > 0 && (
                    <Form action="/mistakes" method="post">
                        {({ processing }) => (
                            <button className="btn-pri" disabled={processing}>
                                Review {Math.min(due.length, 20)} now · এখন রিভিউ করো
                            </button>
                        )}
                    </Form>
                )}
            </div>

            <section className="mt-6 grid grid-cols-3 gap-3">
                <div className="card p-4">
                    <p className="text-2xl font-bold">{due.length}</p>
                    <p className="text-xs text-mute">due today · আজ বাকি</p>
                </div>
                <div className="card p-4">
                    <p className="text-2xl font-bold">{active}</p>
                    <p className="text-xs text-mute">still to learn · শেখা বাকি</p>
                </div>
                <div className="card p-4">
                    <p className="text-2xl font-bold">{done}</p>
                    <p className="text-xs text-mute">learnt · শেখা হয়েছে</p>
                </div>
            </section>

            <h2 className="mt-8 mb-3 font-semibold">Due today · আজকের রিভিউ</h2>
            {due.length === 0 ? (
                <EmptyState
                    icon="check"
                    text="Nothing is due today. Questions you get wrong come back here."
                    bn="আজ কোনো রিভিউ নেই। যে প্রশ্ন ভুল হবে, তা এখানে ফিরে আসবে।"
                    href="/dashboard#subjects"
                    action="Practise a chapter · অনুশীলন করো"
                    className=""
                />
            ) : (
                <ol className="card divide-y divide-line">
                    {due.map((q) => (
                        <li key={q.id} className="flex items-start gap-3 p-3 text-sm">
                            <span className="min-w-0 flex-1">
                                <MathText text={q.stem} />
                                <span className="mt-1 block text-xs text-mute">
                                    {q.subject} · {q.chapter}
                                </span>
                            </span>
                            <span className="shrink-0 rounded-full bg-line px-2 py-0.5 text-xs">
                                step {q.step} of {steps.length}
                            </span>
                        </li>
                    ))}
                </ol>
            )}

            {upcoming.length > 0 && (
                <>
                    <h2 className="mt-8 mb-3 font-semibold">Coming back this week</h2>
                    <ul className="flex flex-wrap gap-2 text-sm">
                        {upcoming.map((u) => (
                            <li key={u.day} className="card px-3 py-2">
                                {new Date(u.day + 'T00:00:00').toLocaleDateString('en-GB', {
                                    weekday: 'short',
                                    day: 'numeric',
                                    month: 'short',
                                })}
                                : <b>{u.count}</b>
                            </li>
                        ))}
                    </ul>
                </>
            )}
        </AppLayout>
    );
}
