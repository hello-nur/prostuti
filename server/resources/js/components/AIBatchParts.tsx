import { dateText } from '@/components/format';
import type { AIBatch, AIRequest } from '@/types';

export const isWorking = (b: AIBatch) => b.status === 'queued' || b.status === 'running';

export const isShort = (b: AIBatch) => b.status === 'done' && b.saved < b.count;

export function batchTitle(b: AIBatch): string {
    if (!b.chapter) return `Request #${b.id}`;
    const subject = b.chapter.subject ? `${b.chapter.subject.name_en} · ` : '';
    return `${subject}${b.chapter.number}. ${b.chapter.name}`;
}

export const focusNames: Record<string, string> = {
    mixed: 'Whole chapter',
    past: 'Like past papers',
    important: 'Important topics',
    most: 'Most important topics',
};

/** What staff asked the questions to be like, such as "Like past papers · 2022–2024". */
export function batchFocus(b: AIBatch): string {
    const name = focusNames[b.focus] ?? b.focus;
    if (!b.year_from || !b.year_to) return name;
    return `${name} · ${b.year_from === b.year_to ? b.year_from : `${b.year_from}–${b.year_to}`}`;
}

export function batchSeconds(b: AIBatch): string {
    if (!b.started_at) return '–';
    const end = b.finished_at ? new Date(b.finished_at) : new Date();
    return `${Math.max(0, (end.getTime() - new Date(b.started_at).getTime()) / 1000).toFixed(0)}s`;
}

const looks: Record<AIBatch['status'], { text: string; className: string }> = {
    queued: { text: 'Waiting', className: 'bg-line text-mute' },
    running: { text: 'Writing', className: 'bg-pri-soft text-pri' },
    done: { text: 'Done', className: 'bg-ok-soft text-ok' },
    failed: { text: 'Failed', className: 'bg-bad-soft text-bad' },
};

const partly = { text: 'Partly done', className: 'bg-warn-soft text-warn' };

const limited = { text: 'Waiting for the AI limit', className: 'bg-warn-soft text-warn' };

/** Whether the AI refused the batch's latest call because too much was asked of it, so the job is waiting or about to stop. */
export function isLimited(b: AIBatch, calls: AIRequest[] = b.requests ?? []): boolean {
    const last = calls[calls.length - 1];
    return b.status === 'running' && !!last && !last.ok && /^rate limited|status 429/.test(last.error ?? '');
}

export function StatusChip({ batch, calls }: { batch: AIBatch; calls?: AIRequest[] }) {
    const look = isShort(batch) ? partly : isLimited(batch, calls) ? limited : looks[batch.status];

    return (
        <span className={`chip inline-flex items-center gap-1.5 ${look.className}`}>
            {isWorking(batch) && <Spinner />}
            {look.text}
        </span>
    );
}

export function Spinner({ className = 'size-3.5' }: { className?: string }) {
    return (
        <svg className={`animate-spin ${className}`} viewBox="0 0 24 24" fill="none" aria-hidden="true">
            <circle className="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" strokeWidth="4" />
            <path className="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 2 5.373 2 12h4z" />
        </svg>
    );
}

export function CallTable({ calls }: { calls: AIRequest[] }) {
    return (
        <table className="w-full text-left text-sm">
            <thead className="text-mute">
                <tr>
                    <th className="p-3">Time</th>
                    <th className="p-3">Step</th>
                    <th className="p-3">Model</th>
                    <th className="p-3">Tokens</th>
                    <th className="p-3">Seconds</th>
                    <th className="p-3">Result</th>
                </tr>
            </thead>
            <tbody className="divide-y divide-line">
                {calls.map((c) => (
                    <tr key={c.id}>
                        <td className="p-3 whitespace-nowrap">{dateText(c.created_at)}</td>
                        <td className="p-3">{c.purpose}</td>
                        <td className="p-3 whitespace-nowrap">
                            {c.provider} · {c.model}
                        </td>
                        <td className="p-3">{c.tokens.toLocaleString()}</td>
                        <td className="p-3">{(c.millis / 1000).toFixed(1)}</td>
                        <td className={`p-3 ${c.ok ? 'text-ok' : 'text-bad'}`} title={c.error ?? undefined}>
                            {c.ok ? 'OK' : callProblem(c.error)}
                        </td>
                    </tr>
                ))}
                {calls.length === 0 && (
                    <tr>
                        <td colSpan={6} className="p-4 text-center text-mute">
                            No AI calls yet. They show here as the job makes them.
                        </td>
                    </tr>
                )}
            </tbody>
        </table>
    );
}

// callProblem turns a provider's error into a short reason; the full text stays in the row's tooltip.
export function callProblem(error: string | null): string {
    if (!error) return 'Failed';
    if (error.includes('json_validate_failed') || error.includes('Failed to validate JSON'))
        return 'Answer was not valid JSON';
    // Groq's message about a limit also links to its billing page, so this comes before the check for credit.
    if (error.startsWith('rate limited')) return /per day/i.test(error) ? "Today's limit is used up" : 'Rate limited';
    if (/prepayment credits|credits are depleted|quota|billing/i.test(error)) return 'Out of credit on this key';
    if (error.includes('status 429')) return 'Rate limited';
    if (/status 401|status 403|API key/i.test(error)) return 'Key rejected';
    if (/deadline|timeout/i.test(error)) return 'Took too long';
    const message = error.match(/"message"\s*:\s*"([^"]+)"/)?.[1] ?? error.replace(/^status \d+:\s*/, '');
    return message.length > 90 ? `${message.slice(0, 90)}…` : message;
}
