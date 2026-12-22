import { dateLocale, t } from '@/lib/lang';

export interface BoardAnswer {
    id: number;
    question_id: number;
    teacher: string;
    teacher_id: number;
    /** The AI tutor wrote this answer; checked_by names the teacher who confirmed it. */
    by_ai: boolean;
    checked_by: string | null;
    body: string;
    hidden: boolean;
    card_topic_id: number | null;
    created_at: string;
}

export interface BoardItem {
    id: number;
    asker: string;
    mine: boolean;
    subject_id: number;
    subject: string;
    subject_slug: string;
    subject_bn: string;
    chapter_id: number | null;
    chapter: string | null;
    chapter_no: number | null;
    body: string;
    status: 'pending' | 'approved' | 'rejected';
    ai_status: 'waiting' | 'answered' | 'unsure' | 'failed' | null;
    /** Staff only: why the AI tutor did not answer. */
    ai_note?: string | null;
    created_at: string;
    answers: BoardAnswer[];
}

const statusText: Record<BoardItem['status'], string> = {
    pending: t('Waiting for a moderator'),
    approved: t('Waiting for a teacher'),
    rejected: t('Not posted: please ask about your studies only'),
};

/** Whether the AI tutor is still writing the answer. */
export const isWriting = (item: BoardItem) => item.ai_status === 'waiting' && item.status !== 'rejected';

/** What a student reads under a question with no answer yet. */
export function waitingText(item: BoardItem) {
    if (isWriting(item)) return t('The AI tutor is writing and checking your answer. It takes a minute or two.');
    if (item.status === 'pending' && item.ai_status === 'unsure')
        return t('The AI tutor was not sure, so a person will look at it.');

    return statusText[item.status];
}

export function when(at: string) {
    return new Date(at).toLocaleString(dateLocale, {
        day: 'numeric',
        month: 'short',
        hour: 'numeric',
        minute: '2-digit',
    });
}
