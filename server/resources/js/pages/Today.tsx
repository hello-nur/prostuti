import { Form, Link } from '@inertiajs/react';
import Icon from '@/components/Icon';
import AppLayout from '@/layouts/AppLayout';
import type { StreakState, XPState } from '@/types';

interface Dose {
    id: number;
    day: string;
    question_ids: number[];
    attempt_id: number | null;
    finished_at: string | null;
}

interface Rules {
    daily_count: number;
    xp_correct: number;
    xp_review: number;
    xp_daily: number;
    xp_mock: number;
    freeze_after: number;
}

export default function Today({
    dose,
    answered,
    count,
    streak,
    xp,
    week,
    rules,
}: {
    dose: Dose | null;
    answered: number;
    count: number;
    streak: StreakState;
    xp: XPState;
    week: { day: string; done: boolean }[];
    rules: Rules;
}) {
    const total = dose?.question_ids.length ?? count;
    const finished = !!dose?.finished_at;
    const started = !!dose?.attempt_id;

    return (
        <AppLayout title="Daily Dose">
            <h1 className="text-2xl font-bold">Daily Dose · আজকের ডোজ</h1>
            <p className="mt-1 text-sm text-mute">
                {total} questions a day: first the ones you got wrong before, then your next chapter, then one mixed
                question. Finish it every day to grow your streak.
            </p>

            <section className="mt-6 grid grid-cols-3 gap-3">
                <div className="card p-4">
                    <p className="text-2xl font-bold">🔥 {streak.current}</p>
                    <p className="text-xs text-mute">day streak · দিনের ধারাবাহিকতা</p>
                </div>
                <div className="card p-4">
                    <p className="text-2xl font-bold">{xp.total}</p>
                    <p className="text-xs text-mute">XP · {xp.today} today</p>
                </div>
                <div className="card p-4">
                    <p className="text-2xl font-bold">🧊 {streak.freezes}</p>
                    <p className="text-xs text-mute">streak freeze{streak.freezes === 1 ? '' : 's'}</p>
                </div>
            </section>

            <section className="card mt-4 p-5">
                {finished ? (
                    <div className="flex flex-wrap items-center justify-between gap-3">
                        <div>
                            <p className="font-semibold text-ok">Done for today! · আজকের ডোজ শেষ!</p>
                            <p className="text-sm text-mute">Come back tomorrow to keep your streak.</p>
                        </div>
                        {dose?.attempt_id && (
                            <Link href={`/tests/${dose.attempt_id}`} className="btn-soft">
                                See answers
                            </Link>
                        )}
                    </div>
                ) : (
                    <div className="flex flex-wrap items-center justify-between gap-3">
                        <div className="min-w-0 flex-1">
                            <p className="font-semibold">
                                {started ? `${answered} of ${total} answered` : `Today’s ${total} questions are ready`}
                            </p>
                            <div className="mt-2 h-2 rounded-full bg-line">
                                <div
                                    className="h-2 rounded-full bg-pri"
                                    style={{ width: `${Math.round((answered / Math.max(total, 1)) * 100)}%` }}
                                />
                            </div>
                        </div>
                        <Form action="/today" method="post">
                            {({ processing }) => (
                                <button className="btn-pri" disabled={processing}>
                                    {started ? 'Continue' : 'Start'} · {started ? 'চালিয়ে যাও' : 'শুরু করো'}
                                </button>
                            )}
                        </Form>
                    </div>
                )}
            </section>

            <h2 className="mt-8 mb-3 font-semibold">This week</h2>
            <ol className="grid grid-cols-7 gap-2 text-center text-xs">
                {week.map((d) => (
                    <li key={d.day} className={`card p-2 ${d.done ? 'border-ok bg-ok-soft text-ok' : 'text-mute'}`}>
                        <span className="block">
                            {new Date(d.day + 'T00:00:00').toLocaleDateString('en-GB', { weekday: 'short' })}
                        </span>
                        <span className="mt-1 block text-base">
                            {d.done ? <Icon name="check" className="mx-auto size-4" /> : '·'}
                        </span>
                    </li>
                ))}
            </ol>

            <h2 className="mt-8 mb-2 font-semibold">How you earn XP</h2>
            <ul className="card divide-y divide-line text-sm">
                <li className="flex justify-between p-3">
                    <span>Each right answer</span>
                    <span className="font-semibold">+{rules.xp_correct}</span>
                </li>
                <li className="flex justify-between p-3">
                    <span>Each review question you now get right</span>
                    <span className="font-semibold">+{rules.xp_review}</span>
                </li>
                <li className="flex justify-between p-3">
                    <span>Finishing the Daily Dose</span>
                    <span className="font-semibold">+{rules.xp_daily}</span>
                </li>
                <li className="flex justify-between p-3">
                    <span>Finishing a mock test</span>
                    <span className="font-semibold">+{rules.xp_mock}</span>
                </li>
            </ul>
            {rules.freeze_after > 0 && (
                <p className="mt-3 text-xs text-mute">
                    A {rules.freeze_after}-day run earns a streak freeze. It is used by itself on a day you miss, so
                    your streak survives. Days follow Bangladesh time.
                </p>
            )}
        </AppLayout>
    );
}
