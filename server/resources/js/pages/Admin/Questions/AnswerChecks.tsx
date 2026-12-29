import { Link, router, useForm } from '@inertiajs/react';
import { type ReactNode, useState } from 'react';
import { dateText } from '@/components/format';
import MathText from '@/components/MathText';
import AdminLayout from '@/layouts/AdminLayout';
import { useLive } from '@/lib/live';

interface Check {
    id: ID;
    question_id: ID;
    result: 'fixed' | 'undone';
    subject_name: string;
    stem: string;
    old: string | null;
    new: string | null;
    /** The answer the question has today, which a person may have changed since. */
    now: string | null;
    live: boolean;
    explanation: string | null;
    updated_at: string;
}

type Group = 'doubtful' | 'missed' | 'unchecked';

const groups: { value: Group; label: string; hint: string }[] = [
    {
        value: 'doubtful',
        label: 'Doubtful answers',
        hint: 'They wait in the review queue, so students do not see them.',
    },
    { value: 'missed', label: 'Students got them wrong', hint: 'The most missed questions first.' },
    { value: 'unchecked', label: 'Never checked', hint: 'The questions students answer most first.' },
];

type Reason =
    | 'next'
    | 'day'
    | 'month'
    | 'limited'
    | 'busy'
    | 'failed'
    | 'cut'
    | 'no_key'
    | 'no_worker'
    | 'no_scheduler';

interface Queue {
    state: 'running' | 'waiting' | 'stopped';
    reason: Reason | '';
    error: string;
    started_at: string | null;
    tried_at: string | null;
    last_at: string | null;
    next_at: string | null;
    used: number;
    limit: number;
    free_at: string | null;
}

interface Props {
    /** Null when no question waits. */
    queue: Queue | null;
    filters: { subject_id: ID };
    configured: boolean;
    subjects: { id: ID; name: string }[];
    groups: Record<Group, number>;
    counts: Partial<Record<'waiting' | 'agreed' | 'fixed' | 'unsure' | 'undone', number>>;
    checks: Check[];
}

export default function AnswerChecks({ filters, configured, subjects, groups: left, queue, counts, checks }: Props) {
    const waiting = counts.waiting ?? 0;
    const form = useForm<{ group: Group; count: 50 | 100; subject_id: ID }>({
        group: groups.find((g) => left[g.value] > 0)?.value ?? 'doubtful',
        count: 50,
        subject_id: filters.subject_id,
    });
    useLive(waiting > 0, ['groups', 'queue', 'counts', 'checks']);

    return (
        <AdminLayout title="Fix wrong answers">
            <h1 className="text-2xl font-bold">Fix wrong answers · ভুল উত্তর ঠিক করো</h1>
            <p className="mt-1 max-w-3xl text-sm text-mute">
                The AI solves each question of your packs without seeing its answer. When it finds another answer, a
                different AI solves the question too, and only when both agree does the answer change. Otherwise, and
                for every Bangla language question, it goes to the review queue. Both can be wrong, so look over the
                changes below.
            </p>

            <form
                className="card mt-4 grid max-w-3xl gap-4 p-4 text-sm"
                onSubmit={(e) => {
                    e.preventDefault();
                    form.post('/admin/answer-checks', { preserveScroll: true });
                }}
            >
                <label>
                    <span className="font-medium">Subject</span>
                    <select
                        className="field mt-1"
                        value={form.data.subject_id}
                        onChange={(e) => {
                            form.setData('subject_id', e.target.value);
                            router.get('/admin/answer-checks', e.target.value ? { subject_id: e.target.value } : {}, {
                                preserveState: true,
                                preserveScroll: true,
                                replace: true,
                            });
                        }}
                    >
                        <option value="">All subjects</option>
                        {subjects.map((s) => (
                            <option key={s.id} value={s.id}>
                                {s.name}
                            </option>
                        ))}
                    </select>
                </label>
                <fieldset>
                    <legend className="font-medium">Which questions</legend>
                    <div className="mt-2 grid gap-2 sm:grid-cols-3">
                        {groups.map((g) => (
                            <label
                                key={g.value}
                                className="flex cursor-pointer items-start gap-2 rounded-lg border border-line p-3 has-checked:border-pri has-checked:bg-pri-soft"
                            >
                                <input
                                    type="radio"
                                    name="group"
                                    className="mt-1"
                                    checked={form.data.group === g.value}
                                    onChange={() => form.setData('group', g.value)}
                                />
                                <span>
                                    <span className="font-medium">{g.label}</span>
                                    <span className="block text-xs text-mute">
                                        {left[g.value].toLocaleString()} left. {g.hint}
                                    </span>
                                </span>
                            </label>
                        ))}
                    </div>
                </fieldset>
                <fieldset>
                    <legend className="font-medium">How many</legend>
                    <div className="mt-2 flex gap-4">
                        {([50, 100] as const).map((n) => (
                            <label key={n} className="flex cursor-pointer items-center gap-2">
                                <input
                                    type="radio"
                                    name="count"
                                    checked={form.data.count === n}
                                    onChange={() => form.setData('count', n)}
                                />
                                {n} questions
                            </label>
                        ))}
                    </div>
                </fieldset>
                <div>
                    <button className="btn-pri" disabled={form.processing || !configured || !left[form.data.group]}>
                        Send to the AI
                    </button>
                    {!configured && (
                        <p className="mt-2 text-mute">Add a Groq or Gemini key in Settings to start the check.</p>
                    )}
                    {(form.errors.count || form.errors.group) && (
                        <p className="mt-2 text-bad" role="alert">
                            {form.errors.count || form.errors.group}
                        </p>
                    )}
                </div>
            </form>

            <dl className="card mt-4 grid max-w-3xl grid-cols-2 gap-3 p-4 text-sm sm:grid-cols-4">
                <Count label="In the queue" value={waiting} />
                <Count label="Answer was right" value={counts.agreed} />
                <Count label="Answer fixed" value={counts.fixed} />
                <Count label="Sent to review" value={counts.unsure} />
            </dl>
            {queue && <QueueState queue={queue} />}

            <h2 className="mt-6 text-lg font-semibold">Changed answers</h2>
            {checks.length === 0 && <p className="mt-2 text-sm text-mute">No answer was changed yet.</p>}
            <ul className="mt-3 grid max-w-3xl gap-3">
                {checks.map((c) => (
                    <li key={c.id} className="card p-4 text-sm">
                        <p className="text-xs text-mute">
                            {c.subject_name} · {dateText(c.updated_at)}
                        </p>
                        <p className="mt-1 font-medium">
                            <MathText text={c.stem} />
                        </p>
                        <p className="mt-2 text-bad">
                            Before: <MathText text={c.old ?? 'no answer'} />
                        </p>
                        <p className={c.now === c.new ? 'text-ok' : 'text-mute'}>
                            {c.now === c.new ? 'Now' : 'The AI chose'}: <MathText text={c.new ?? 'no answer'} />
                        </p>
                        {c.now !== c.new && (
                            <p className="text-ok">
                                Now: <MathText text={c.now ?? 'no answer'} />
                            </p>
                        )}
                        {!c.live && <p className="mt-1 text-xs text-mute">Students do not see this question now.</p>}
                        {c.now === c.new && c.explanation && (
                            <p className="mt-1 text-mute">
                                <MathText text={c.explanation} />
                            </p>
                        )}
                        <div className="mt-3 flex flex-wrap items-center gap-3">
                            {c.result === 'fixed' && c.now === c.new ? (
                                <button
                                    type="button"
                                    className="btn-soft"
                                    onClick={() =>
                                        router.delete(`/admin/answer-checks/${c.id}`, { preserveScroll: true })
                                    }
                                >
                                    Put the old answer back
                                </button>
                            ) : (
                                <span className="chip bg-line text-mute">
                                    {c.now === c.old ? 'Old answer is back' : 'A person changed it since'}
                                </span>
                            )}
                            <Link href={`/admin/questions/${c.question_id}/edit`} className="text-pri hover:underline">
                                Open the question
                            </Link>
                        </div>
                    </li>
                ))}
            </ul>
        </AdminLayout>
    );
}

const states = {
    running: { title: 'Running · চলছে', chip: 'bg-ok-soft text-ok' },
    waiting: { title: 'Waiting · অপেক্ষায়', chip: 'bg-warn-soft text-warn' },
    stopped: { title: 'Stopped · বন্ধ', chip: 'bg-bad-soft text-bad' },
};

function QueueState({ queue: q }: { queue: Queue }) {
    const state = states[q.state];
    const [trying, setTrying] = useState(false);

    return (
        <section className="card mt-4 max-w-3xl p-4 text-sm" role="status" aria-label="Is the AI working?">
            <span className={`chip ${state.chip}`}>{state.title}</span>
            <p className="mt-2">
                <Why queue={q} />
            </p>
            <p className="mt-2 text-xs text-mute">
                {q.last_at ? `Last question finished: ${dateText(q.last_at)}.` : 'No question is finished yet.'}
                {q.next_at && ` Next try: ${dateText(q.next_at)}.`}
                {q.state !== 'stopped' && ' You can leave this page.'}
            </p>
            {q.state !== 'running' && q.reason !== 'no_key' && (
                <button
                    type="button"
                    className="btn-soft mt-3"
                    disabled={trying}
                    onClick={() =>
                        router.put(
                            '/admin/answer-checks',
                            {},
                            {
                                preserveScroll: true,
                                onStart: () => setTrying(true),
                                onFinish: () => setTrying(false),
                            },
                        )
                    }
                >
                    {trying ? 'Starting…' : 'Try now · এখনই চেষ্টা করো'}
                </button>
            )}
            {(q.tried_at || q.error) && (
                <details className="mt-3 text-xs text-mute">
                    <summary className="cursor-pointer">Details · বিস্তারিত</summary>
                    {q.tried_at && <p className="mt-2">Last try: {dateText(q.tried_at)}.</p>}
                    {q.error && (
                        <p className="mt-2 break-words whitespace-pre-line">What the AI services said: {q.error}</p>
                    )}
                    <p className="mt-2">
                        Two different AIs answer each question. What the first one found is kept, so a new try only asks
                        for what is missing.
                    </p>
                </details>
            )}
        </section>
    );
}

/** The service that a technical error is about. */
function blamed(error: string) {
    const names = [
        [/^gemini /m, 'Google Gemini'],
        [/^groq /m, 'Groq'],
    ] as const;
    const found = names.filter(([sign]) => sign.test(error)).map(([, name]) => name);

    return found.length === 1 ? found[0] : 'The AI service';
}

function Why({ queue: q }: { queue: Queue }) {
    if (q.state === 'running')
        return <>The AI is checking questions now. It takes 5 at a time, so the numbers above change in steps.</>;
    switch (q.reason) {
        case 'day':
            return (
                <>
                    Today&apos;s AI tokens are used up: {q.used.toLocaleString()} of {q.limit.toLocaleString()} in the
                    last 24 hours.
                    {q.free_at && ` There is room again at about ${dateText(q.free_at)}.`} To go on sooner, raise
                    &quot;Daily token limit&quot; in <Go to="/admin/question-pools">Question pools</Go>.
                </>
            );
        case 'month':
            return (
                <>
                    This month&apos;s AI tokens are used up. Raise the monthly limit in{' '}
                    <Go to="/admin/question-pools">Question pools</Go> or in{' '}
                    <Go to="/admin/ai-services">AI services</Go>.
                </>
            );
        case 'limited':
            return (
                <>
                    The AI service&apos;s own limit is used up, so it takes no more questions for now.
                    {q.free_at && ` It should have room again at about ${dateText(q.free_at)}.`}
                </>
            );
        case 'busy':
            return (
                <>
                    {blamed(q.error)} is overloaded or did not answer in time. The problem is on its side, not in your
                    settings, and usually passes by itself. To use another AI meanwhile, choose one for &quot;Fix wrong
                    answers&quot; in <Go to="/admin/ai-services">AI services</Go>.
                </>
            );
        case 'failed':
            return <>The AI service gave an error on the last try. Open the details to see what it said.</>;
        case 'cut':
            return <>The last run was cut off, such as by an update of the site. It starts again by itself.</>;
        case 'no_key':
            return (
                <>
                    No AI key works. Add a Groq or Gemini key in <Go to="/admin/ai-services">AI services</Go>.
                </>
            );
        case 'no_worker':
            return (
                <>
                    The server program that does this work has not started it. On the server, run{' '}
                    <code className="break-words">sudo systemctl restart prostuti-worker</code>
                </>
            );
        case 'no_scheduler':
            return (
                <>
                    The server program that starts waiting work is not running. On the server, run{' '}
                    <code className="break-words">sudo systemctl enable --now prostuti-scheduler.timer</code>
                </>
            );
        default:
            return <>The questions are in the queue and the AI starts on them soon.</>;
    }
}

function Go({ to, children }: { to: string; children: ReactNode }) {
    return (
        <Link href={to} className="text-pri hover:underline">
            {children}
        </Link>
    );
}

function Count({ label, value = 0 }: { label: string; value?: number }) {
    return (
        <div>
            <dt className="text-xs text-mute">{label}</dt>
            <dd className="text-lg font-semibold">{value.toLocaleString()}</dd>
        </div>
    );
}
