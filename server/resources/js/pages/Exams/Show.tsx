import { Link, router } from '@inertiajs/react';
import { useEffect, useMemo, useState } from 'react';
import { round } from '@/components/format';
import Icon from '@/components/Icon';
import RankTable from '@/components/RankTable';
import AppLayout from '@/layouts/AppLayout';
import { dhakaTime, type Attempt, type Exam, type RankRow } from '@/types';
import { stateChip, type ExamState } from './Index';

export default function Show({
    exam,
    state,
    sitting,
    now,
    filters,
    districts,
    ranks,
    mine,
    sat,
    merit_open,
    other_device,
    eligible,
}: {
    exam: Exam;
    state: ExamState;
    sitting: Attempt | null;
    now: string;
    filters: { district: string };
    districts: string[];
    ranks: RankRow[] | null;
    mine: RankRow | null;
    sat: number;
    merit_open: boolean;
    other_device: boolean;
    eligible: boolean;
}) {
    const chip = stateChip[state];
    const open = state === 'live' || state === 'open';
    const start = () => router.post(`/exams/${exam.id}/sitting`);
    const targetGroup =
        [exam.track?.level?.name_en, exam.track?.name_en].filter(Boolean).join(' · ') || 'another study group';

    return (
        <AppLayout title={exam.title}>
            <Link href="/exams" className="text-sm text-mute hover:text-ink">
                ← All exams
            </Link>

            <section className="card mt-3 p-5">
                <div className="flex flex-wrap items-center gap-2">
                    <span className={`chip ${chip.tone}`}>{chip.text}</span>
                    {exam.track && <span className="text-xs text-mute">{targetGroup}</span>}
                </div>
                <h1 className="mt-2 text-2xl font-bold">{exam.title}</h1>
                {exam.description && <p className="mt-2 whitespace-pre-line text-sm">{exam.description}</p>}

                <dl className="mt-4 grid grid-cols-2 gap-3 text-sm sm:grid-cols-4">
                    <Fact label="Questions" value={exam.questions_count ?? 0} />
                    <Fact label="Time" value={`${exam.duration_minutes} min`} />
                    <Fact label="Wrong answer" value={exam.negative_mark > 0 ? `−${exam.negative_mark}` : 'No cut'} />
                    <Fact label="Finished" value={sat} />
                </dl>

                {exam.kind === 'live' && exam.starts_at && (
                    <p className="mt-4 text-sm">
                        <Icon name="calendar" className="mr-1 inline size-4 align-[-3px] text-mute" />
                        Opens {dhakaTime(exam.starts_at)}
                        {exam.ends_at && `, closes ${dhakaTime(exam.ends_at)}`} (Bangladesh time)
                    </p>
                )}
                {state === 'upcoming' && exam.starts_at && <Countdown to={exam.starts_at} now={now} />}

                {!eligible && (
                    <p className="mt-3 rounded-xl bg-warn-soft p-3 text-sm text-warn">
                        This exam is for {targetGroup}. You can view its details, but only students in that group can
                        start it or see its results.
                    </p>
                )}

                {eligible && exam.kind === 'live' && open && !sitting && exam.entry_minutes && exam.starts_at ? (
                    <p className="mt-2 text-sm text-warn">
                        Begin within {exam.entry_minutes} minutes of opening, by{' '}
                        {dhakaTime(new Date(Date.parse(exam.starts_at) + exam.entry_minutes * 60_000).toISOString())}. ·
                        খোলার {exam.entry_minutes} মিনিটের মধ্যে শুরু করতে হবে।
                    </p>
                ) : null}

                <div className="mt-5 flex flex-wrap items-center gap-3">
                    {other_device && sitting && !sitting.submitted_at ? (
                        <div className="w-full rounded-xl bg-warn-soft p-4 text-sm text-warn">
                            <p>
                                This sitting is open on another phone or browser. Continue here and the other one stops.
                                · পরীক্ষাটি অন্য ডিভাইসে খোলা। এখানে চালালে অন্যটি বন্ধ হবে।
                            </p>
                            <button
                                className="btn-pri mt-3"
                                onClick={() => router.post(`/exams/${exam.id}/sitting`, { take_over: true })}
                            >
                                Continue on this device
                            </button>
                        </div>
                    ) : sitting ? (
                        <Link href={`/tests/${sitting.id}`} className="btn-pri">
                            {sitting.submitted_at ? 'Review your answers' : 'Continue your sitting'}
                        </Link>
                    ) : open && eligible ? (
                        <button className="btn-pri" onClick={start}>
                            Start the exam
                        </button>
                    ) : null}
                    {!sitting && open && eligible && exam.kind === 'live' && (
                        <p className="text-xs text-mute">
                            You get one sitting. The clock does not stop, and it ends when the exam closes.
                        </p>
                    )}
                    {sitting?.submitted_at && ranks && (
                        <p className="text-sm">
                            Your score <strong>{round(sitting.score)}</strong>/{sitting.total}
                            {mine && (
                                <>
                                    {' '}
                                    · rank <strong>{mine.rank}</strong>
                                </>
                            )}
                        </p>
                    )}
                </div>
            </section>

            <section className="mt-6">
                <div className="mb-3 flex flex-wrap items-center justify-between gap-3">
                    <h2 className="text-lg font-semibold">Ranks</h2>
                    {ranks && (
                        <select
                            className="field w-auto"
                            aria-label="Rank within a district"
                            value={filters.district ?? ''}
                            onChange={(e) =>
                                router.get(
                                    `/exams/${exam.id}`,
                                    { district: e.target.value || undefined },
                                    { preserveScroll: true, preserveState: true },
                                )
                            }
                        >
                            <option value="">Nationwide</option>
                            {districts.map((d) => (
                                <option key={d}>{d}</option>
                            ))}
                        </select>
                    )}
                </div>
                {ranks ? (
                    <RankTable ranks={ranks} mine={mine} showTime />
                ) : (
                    <p className="card p-5 text-sm text-mute">
                        {!eligible ? (
                            <>Results are only available to students preparing for {targetGroup}.</>
                        ) : state === 'ended' && !merit_open ? (
                            <>
                                Answers are open. Ranks appear when the merit list is published. · মেধাতালিকা প্রকাশের পর
                                র‍্যাঙ্ক দেখা যাবে।
                            </>
                        ) : (
                            <>
                                Answers open when the exam ends
                                {exam.ends_at ? `, at ${dhakaTime(exam.ends_at)}` : ''}; ranks when the merit list is
                                published.
                            </>
                        )}
                    </p>
                )}
            </section>
        </AppLayout>
    );
}

function Fact({ label, value }: { label: string; value: string | number }) {
    return (
        <div className="rounded-xl bg-bg p-3">
            <dt className="text-xs text-mute">{label}</dt>
            <dd className="mt-0.5 font-semibold">{value}</dd>
        </div>
    );
}

function Countdown({ to, now }: { to: string; now: string }) {
    const offset = useMemo(() => Date.parse(now) - Date.now(), [now]);
    const left = () => Math.max(0, Math.round((Date.parse(to) - (Date.now() + offset)) / 1000));
    const [seconds, setSeconds] = useState(left);

    useEffect(() => {
        const id = setInterval(() => {
            const s = left();
            setSeconds(s);
            if (s === 0) {
                clearInterval(id);
                router.reload();
            }
        }, 1000);
        return () => clearInterval(id);
    }, [to, offset]);

    const d = Math.floor(seconds / 86400);
    const h = Math.floor((seconds % 86400) / 3600);
    const m = Math.floor((seconds % 3600) / 60);
    const s = seconds % 60;

    return (
        <p className="mt-2 text-sm text-mute" aria-live="off">
            Starts in{' '}
            <span className="font-mono font-semibold text-ink">
                {d > 0 && `${d}d `}
                {h}h {String(m).padStart(2, '0')}m {String(s).padStart(2, '0')}s
            </span>
        </p>
    );
}
