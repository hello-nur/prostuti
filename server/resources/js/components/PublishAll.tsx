import { router } from '@inertiajs/react';
import { useState } from 'react';
import { Spinner } from '@/components/AIBatchParts';
import { useLive } from '@/lib/live';

export interface Publishable {
    total: number;
    /** Neither the AI nor a person checked the answer of these. */
    unchecked: number;
    /** The AI or the import had a doubt about these. */
    doubted: number;
}

export interface Publish {
    id: ID;
    status: 'running' | 'done' | 'undoing' | 'undone';
    from_status: string;
    total: number;
    waiting: number;
    published: number;
    skipped: number;
    undone: number;
    created_at: string;
}

interface Props {
    publishable: Publishable | null;
    publishes: Publish[];
    filters: Record<string, unknown>;
}

const active = (p: Publish) => p.status === 'running' || p.status === 'undoing';
const plural = (n: number) => `${n.toLocaleString()} ${n === 1 ? 'question' : 'questions'}`;

/** Publishes every question that matches the filters in the background, shows how far it is, and undoes it. */
export default function PublishAll({ publishable, publishes, filters }: Props) {
    const [asking, setAsking] = useState(false);
    const [sending, setSending] = useState(false);
    const [error, setError] = useState('');
    const busy = publishes.some(active);
    useLive(busy, busy ? ['publishes', 'publishable', 'questions'] : ['publishes']);

    const publish = () =>
        router.post('/admin/question-publishes', filters as Record<string, string>, {
            preserveScroll: true,
            onStart: () => setSending(true),
            onFinish: () => setSending(false),
            onSuccess: () => setAsking(false),
            onError: (errors) => setError(Object.values(errors)[0] ?? ''),
        });
    const older = publishes.filter((p) => !active(p));

    return (
        <>
            {publishes.filter(active).map((p) => (
                <Going key={p.id} publish={p} />
            ))}

            {publishable && !busy && !asking && (
                <button
                    type="button"
                    className="btn-soft mt-3"
                    onClick={() => {
                        setError('');
                        setAsking(true);
                    }}
                >
                    Publish all {publishable.total.toLocaleString()} · সব প্রকাশ করো
                </button>
            )}
            {publishable && !busy && asking && (
                <div className="card mt-3 max-w-2xl p-4 text-sm" role="group" aria-label="Publish all">
                    <h2 className="text-base font-semibold">Publish {plural(publishable.total)}?</h2>
                    <p className="mt-1">
                        These are all the questions that match your filters, on every page. Students can see them at
                        once.
                    </p>
                    {publishable.unchecked > 0 && (
                        <p className="mt-2 rounded-lg bg-warn-soft px-3 py-2 text-warn">
                            Nobody has checked the answers of {publishable.unchecked.toLocaleString()} of them yet, not
                            the AI either, so some may be wrong. After this, the AI no longer checks pack questions by
                            itself. You can send them to it in Fix wrong answers.
                        </p>
                    )}
                    {publishable.doubted > 0 && (
                        <p className="mt-2 rounded-lg bg-warn-soft px-3 py-2 text-warn">
                            {plural(publishable.doubted)} {publishable.doubted === 1 ? 'has' : 'have'} a note from a
                            check, such as that the AI found another answer.
                        </p>
                    )}
                    <p className="mt-2 text-mute">It runs in the background, and you can undo it afterwards.</p>
                    {error && (
                        <p className="mt-2 text-bad" role="alert">
                            {error}
                        </p>
                    )}
                    <div className="mt-3 flex flex-wrap gap-2">
                        <button type="button" className="btn-pri" disabled={sending} onClick={publish}>
                            Yes, publish all
                        </button>
                        <button type="button" className="btn-soft" onClick={() => setAsking(false)}>
                            Cancel
                        </button>
                    </div>
                </div>
            )}

            {older.length > 0 && (
                <details className="mt-3 text-sm" open={older[0].status === 'done' && !asking}>
                    <summary className="inline-flex min-h-9 items-center font-semibold text-pri">
                        Published all at once ({older.length})
                    </summary>
                    <ul className="mt-1 max-w-2xl space-y-2">
                        {older.map((p) => (
                            <Finished key={p.id} publish={p} busy={busy} />
                        ))}
                    </ul>
                </details>
            )}
        </>
    );
}

function Going({ publish: p }: { publish: Publish }) {
    const undoing = p.status === 'undoing';
    const whole = undoing ? p.published + p.undone : p.total;
    const done = undoing ? p.undone : p.total - p.waiting;

    return (
        <div className="card mt-3 max-w-2xl p-4 text-sm" role="status">
            <p className="flex items-center gap-2 font-semibold text-pri">
                <Spinner />
                {undoing ? 'Taking back' : 'Publishing'}: {done.toLocaleString()} of {whole.toLocaleString()}
            </p>
            <div className="mt-2 h-2 overflow-hidden rounded-full bg-line">
                <div
                    className="h-full bg-pri transition-[width]"
                    style={{ width: `${whole > 0 ? Math.round((done / whole) * 100) : 0}%` }}
                />
            </div>
            <p className="mt-2 text-mute">You can leave this page. It goes on by itself.</p>
            {!undoing && <Undo publish={p} label="Stop and undo" />}
        </div>
    );
}

function Finished({ publish: p, busy }: { publish: Publish; busy: boolean }) {
    const time = new Date(p.created_at).toLocaleString('en-GB', {
        day: 'numeric',
        month: 'short',
        hour: 'numeric',
        minute: '2-digit',
        hour12: true,
    });

    return (
        <li className="card p-3">
            <p>
                {time}: {p.status === 'done' ? `${plural(p.published)} published.` : `${plural(p.undone)} taken back.`}
            </p>
            {p.skipped > 0 && (
                <p className="text-mute">
                    {p.status === 'done'
                        ? `${plural(p.skipped)} left out, because someone changed them meanwhile.`
                        : `${plural(p.skipped)} left as they are, because they were checked or changed since.`}
                </p>
            )}
            {p.status === 'done' && p.published > 0 && !busy && <Undo publish={p} label="Undo" />}
        </li>
    );
}

function Undo({ publish: p, label }: { publish: Publish; label: string }) {
    const before = p.from_status === 'review' ? 'questions in review' : 'drafts';

    return (
        <button
            type="button"
            className="btn-soft mt-2 py-1.5"
            onClick={() =>
                window.confirm(`Take these questions back from students? They become ${before} again.`) &&
                router.delete(`/admin/question-publishes/${p.id}`, { preserveScroll: true })
            }
        >
            {label}
        </button>
    );
}
