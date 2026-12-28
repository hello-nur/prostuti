import { Link, router, useForm } from '@inertiajs/react';
import { Spinner } from '@/components/AIBatchParts';
import { dateText } from '@/components/format';
import AdminLayout from '@/layouts/AdminLayout';
import { useLive } from '@/lib/live';

interface Pack {
    id: ID;
    title: string;
    credit: string;
    url: string;
    status: 'queued' | 'running' | 'done' | 'failed';
    /** How many questions the file holds, and how many of them were looked at. */
    total: number;
    read: number;
    added: number;
    repeats: number;
    unfit: number;
    explained: number;
    corrected: number;
    error: string | null;
    hidden_at: string | null;
    created_at: string;
    /** How the questions stand now: with students, waiting for the AI's check, or for a reviewer. */
    counts: { published: number; waiting: number; doubtful: number };
}

const adding = (p: Pack) => p.status === 'queued' || p.status === 'running';

export default function Packs({ packs, maxMB, configured }: { packs: Pack[]; maxMB: number; configured: boolean }) {
    const form = useForm<{ file: File | null }>({ file: null });
    useLive(packs.some(adding), ['packs']);

    return (
        <AdminLayout title="Question packs">
            <h1 className="text-2xl font-bold">Question packs · প্রশ্নের প্যাকেট</h1>
            <p className="mt-1 max-w-3xl text-sm text-mute">
                A pack is a large collection of questions that others made and we may use. Questions we already have are
                left out, and each one remembers its pack, so you can hide them all at once.
            </p>

            <form
                className="card mt-4 flex max-w-3xl flex-wrap items-center gap-3 p-4"
                onSubmit={(e) => {
                    e.preventDefault();
                    form.post('/admin/question-packs', { preserveScroll: true, onSuccess: () => form.reset() });
                }}
            >
                <label className="min-w-0 flex-1 text-sm">
                    <span className="font-medium">Pack file (.jsonl.gz, up to {maxMB} MB)</span>
                    <input
                        type="file"
                        accept=".gz"
                        className="field mt-1"
                        onChange={(e) => form.setData('file', e.target.files?.[0] ?? null)}
                    />
                </label>
                <button className="btn-pri self-end" disabled={form.processing || !form.data.file}>
                    {form.processing ? `Uploading ${form.progress?.percentage ?? 0}%` : 'Add the questions'}
                </button>
                {form.errors.file && (
                    <p className="w-full text-sm text-bad" role="alert">
                        {form.errors.file}
                    </p>
                )}
            </form>

            {packs.length === 0 && <p className="mt-6 text-sm text-mute">No packs yet.</p>}
            <ul className="mt-4 grid max-w-3xl gap-4">
                {packs.map((p) => (
                    <PackCard key={p.id} pack={p} configured={configured} />
                ))}
            </ul>
        </AdminLayout>
    );
}

function PackCard({ pack: p, configured }: { pack: Pack; configured: boolean }) {
    const hidden = p.hidden_at !== null;
    const done = p.total > 0 ? Math.round((p.read / p.total) * 100) : 0;

    return (
        <li className="card p-4 text-sm">
            <div className="flex flex-wrap items-start justify-between gap-3">
                <div className="min-w-0">
                    <h2 className="text-base font-semibold">
                        {p.title} {hidden && <span className="chip bg-warn-soft text-warn">Hidden from students</span>}
                    </h2>
                    <p className="mt-1 text-mute">
                        {p.credit}{' '}
                        <a href={p.url} target="_blank" rel="noreferrer" className="text-pri hover:underline">
                            Source
                        </a>
                        {' · added '}
                        {dateText(p.created_at)}
                    </p>
                </div>
                <button
                    type="button"
                    className={hidden ? 'btn-pri' : 'btn-soft'}
                    onClick={() =>
                        router.put(`/admin/question-packs/${p.id}`, { hidden: !hidden }, { preserveScroll: true })
                    }
                >
                    {hidden ? 'Show to students' : 'Hide all from students'}
                </button>
            </div>

            {adding(p) && (
                <div className="mt-3" role="status">
                    <p className="flex items-center gap-2 text-pri">
                        <Spinner />
                        {p.status === 'queued'
                            ? 'Waiting to start'
                            : `Adding: ${p.read.toLocaleString()} of ${p.total.toLocaleString()} looked at`}
                    </p>
                    <div className="mt-2 h-2 overflow-hidden rounded-full bg-line">
                        <div className="h-full bg-pri transition-[width]" style={{ width: `${done}%` }} />
                    </div>
                </div>
            )}
            {p.status === 'failed' && (
                <p className="mt-3 rounded-lg bg-bad-soft px-3 py-2 text-bad" role="alert">
                    It stopped after {p.read.toLocaleString()} of {p.total.toLocaleString()} questions: {p.error}.
                    Upload the file again to go on.
                </p>
            )}

            <dl className="mt-3 grid grid-cols-2 gap-3 sm:grid-cols-4">
                <Count label="Students see" value={p.counts.published} to={`status=published&pack_id=${p.id}`} />
                <Count label="Waiting for the AI" value={p.counts.waiting} to={`status=draft&pack_id=${p.id}`} />
                <Count label="AI disagrees" value={p.counts.doubtful} to={`status=review&pack_id=${p.id}`} />
                <Count label="We already had" value={p.repeats} />
            </dl>
            {p.explained > 0 && (
                <p className="mt-2 text-xs text-mute">
                    {p.explained.toLocaleString()} got their explanation from the last file.
                </p>
            )}
            {p.corrected > 0 && (
                <p className="mt-2 text-xs text-mute">
                    {p.corrected.toLocaleString()} got their corrected text or answer from the last file.
                </p>
            )}
            {p.unfit > 0 && (
                <p className="mt-2 text-xs text-mute">
                    {p.unfit.toLocaleString()} more had no chapter here or no four options.
                </p>
            )}
            {p.counts.waiting > 0 && (
                <p className="mt-3 text-xs text-mute">
                    {configured
                        ? 'Students see a waiting question once the AI solves it by itself and gets the same answer. This goes on every ten minutes within the daily limit of Question pools, chapters with the fewest questions first.'
                        : 'Waiting questions need the AI. Add a Groq or Gemini key in Settings to start the check.'}
                </p>
            )}
        </li>
    );
}

function Count({ label, value, to }: { label: string; value: number; to?: string }) {
    const number = value.toLocaleString();

    return (
        <div>
            <dt className="text-xs text-mute">{label}</dt>
            <dd className="text-lg font-semibold">
                {to && value > 0 ? (
                    <Link href={`/admin/questions?${to}`} className="text-pri hover:underline">
                        {number}
                    </Link>
                ) : (
                    number
                )}
            </dd>
        </div>
    );
}
