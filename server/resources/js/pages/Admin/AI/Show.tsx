import { Link, router } from '@inertiajs/react';
import { usePages } from '@/components/Pager';
import { useEffect, useState } from 'react';
import {
    batchFocus,
    batchSeconds,
    batchTitle,
    CallTable,
    isShort,
    isWorking,
    Spinner,
    StatusChip,
} from '@/components/AIBatchParts';
import { dateText } from '@/components/format';
import StudyCardView from '@/components/StudyCardView';
import AdminLayout from '@/layouts/AdminLayout';
import type { AIBatch, AIRequest, StudyCard } from '@/types';

const difficulties: Record<number, string> = { 2: 'Easy', 3: 'Board standard', 5: 'Admission level' };

export default function Show({
    batch,
    calls,
    questions,
}: {
    batch: AIBatch;
    calls: AIRequest[];
    questions: StudyCard[];
}) {
    const { shown, start, pager } = usePages(questions, 20);
    const [busy, setBusy] = useState(false);
    const working = isWorking(batch);
    const allSaved = questions.length > 0 && questions.every((q) => q.bookmark_id !== null);
    const tokens = calls.reduce((n, c) => n + c.tokens, 0);

    useEffect(() => {
        if (!working) return;
        const id = setInterval(() => router.reload({ only: ['batch', 'calls', 'questions', 'alerts'] }), 5000);
        return () => clearInterval(id);
    }, [working]);

    const toggleAll = () => {
        setBusy(true);
        const options = { preserveScroll: true, onFinish: () => setBusy(false) };
        if (allSaved) router.delete(`/admin/ai/${batch.id}/bookmarks`, options);
        else router.post(`/admin/ai/${batch.id}/bookmarks`, {}, options);
    };

    return (
        <AdminLayout title={`AI request #${batch.id}`}>
            <Link href="/admin/ai" className="text-sm text-pri hover:underline print:hidden">
                ← All requests
            </Link>

            <div className="mt-2 flex flex-wrap items-start justify-between gap-3">
                <div>
                    <h1 className="text-2xl font-bold">{batchTitle(batch)}</h1>
                    <p className="mt-1 text-sm text-mute">
                        AI request #{batch.id} · asked {dateText(batch.created_at)}
                    </p>
                </div>
                {questions.length > 0 && (
                    <div className="flex flex-wrap gap-2 print:hidden">
                        <button
                            type="button"
                            className={allSaved ? 'btn-soft py-2' : 'btn-pri py-2'}
                            onClick={toggleAll}
                            disabled={busy}
                        >
                            {allSaved ? '★ All saved · remove' : `☆ Save all ${questions.length}`}
                        </button>
                        <button type="button" className="btn-soft py-2" onClick={() => window.print()}>
                            Print or save as PDF
                        </button>
                    </div>
                )}
            </div>

            <dl className="card mt-4 grid gap-4 p-4 text-sm sm:grid-cols-3 lg:grid-cols-7 print:hidden">
                <Fact label="Status">
                    <StatusChip batch={batch} calls={calls} />
                </Fact>
                <Fact label="Questions saved">
                    {batch.saved} of {batch.count}
                </Fact>
                <Fact label="Difficulty">{difficulties[batch.difficulty] ?? batch.difficulty}</Fact>
                <Fact label="Kind">{batchFocus(batch)}</Fact>
                <Fact label="Language">{batch.language === 'bn' ? 'বাংলা' : 'English'}</Fact>
                <Fact label="Time">{batchSeconds(batch)}</Fact>
                <Fact label="Tokens">{tokens.toLocaleString()}</Fact>
            </dl>

            {isShort(batch) && <ShortNotice batch={batch} />}

            {batch.error && !isShort(batch) && (
                <p className="card mt-4 border-bad bg-bad-soft p-4 text-sm break-words text-bad print:hidden">
                    {batch.error}
                </p>
            )}

            <h2 className="mt-8 mb-2 font-semibold print:hidden">Questions</h2>
            {questions.length === 0 ? (
                <p className="card flex items-center justify-center gap-2 p-6 text-sm text-mute">
                    {working && <Spinner />}
                    {working ? 'The AI is still writing. This page updates by itself.' : 'No questions were saved.'}
                </p>
            ) : (
                <div className="space-y-4" data-list>
                    {shown.map((q, i) => (
                        <StudyCardView key={q.id} card={q} number={start + i + 1} open />
                    ))}
                    {pager}
                </div>
            )}
            {questions.length > 0 && (
                <p className="mt-3 text-sm text-mute print:hidden">
                    They are waiting in the{' '}
                    <Link href="/admin/questions?status=review" className="text-pri hover:underline">
                        review queue
                    </Link>{' '}
                    to be checked and published.
                </p>
            )}

            <h2 className="mt-8 font-semibold print:hidden">AI calls</h2>
            <p className="mt-1 mb-2 text-sm text-mute print:hidden">
                A red call does not mean the request failed: when one model fails, the job tries the next one. Hover a
                red result to see the provider's full message.
            </p>
            <div className="card overflow-x-auto print:hidden">
                <CallTable calls={calls} />
            </div>
        </AdminLayout>
    );
}

function Fact({ label, children }: { label: string; children: React.ReactNode }) {
    return (
        <div>
            <dt className="text-xs text-mute">{label}</dt>
            <dd className="mt-1 font-medium">{children}</dd>
        </div>
    );
}

function ShortNotice({ batch }: { batch: AIBatch }) {
    const missing = batch.count - batch.saved;
    const [sending, setSending] = useState(false);

    const writeMore = () => {
        setSending(true);
        router.post(
            '/admin/ai',
            {
                chapter_id: batch.chapter_id,
                count: missing,
                difficulty: batch.difficulty,
                language: batch.language,
                focus: batch.focus,
                year_from: batch.year_from ?? 0,
                year_to: batch.year_to ?? 0,
            },
            { onSuccess: () => router.visit('/admin/ai'), onFinish: () => setSending(false) },
        );
    };

    return (
        <div className="card mt-4 flex flex-wrap items-center justify-between gap-3 border-warn bg-warn-soft p-4 text-sm print:hidden">
            <p className="max-w-2xl text-warn">
                The AI saved only {batch.saved} of the {batch.count} questions you asked for.{' '}
                {batch.error ??
                    'A second AI solves every question and drops any where it gets a different answer, and some answers came back unusable.'}{' '}
                The AI calls below show what happened.
            </p>
            <button type="button" className="btn-pri py-2" onClick={writeMore} disabled={sending}>
                Write the other {missing}
            </button>
        </div>
    );
}
