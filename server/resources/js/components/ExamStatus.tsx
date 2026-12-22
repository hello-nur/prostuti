import type { Exam } from '@/types';

export function examStage(exam: Pick<Exam, 'status' | 'kind' | 'starts_at' | 'ends_at'>, now: string) {
    if (exam.status === 'draft') return { text: 'Draft', tone: 'bg-line text-mute' };
    if (exam.kind === 'mock') return { text: 'Open', tone: 'bg-ok-soft text-ok' };
    if (exam.starts_at && Date.parse(now) < Date.parse(exam.starts_at))
        return { text: 'Waiting', tone: 'bg-warn-soft text-warn' };
    if (exam.ends_at && Date.parse(now) >= Date.parse(exam.ends_at))
        return { text: 'Completed', tone: 'bg-line text-mute' };
    return { text: 'Running', tone: 'bg-bad-soft text-bad' };
}

export default function ExamStatus({
    exam,
    now,
}: {
    exam: Pick<Exam, 'status' | 'kind' | 'starts_at' | 'ends_at'>;
    now: string;
}) {
    const state = examStage(exam, now);
    return <span className={`chip ${state.tone}`}>{state.text}</span>;
}
