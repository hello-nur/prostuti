export interface BoardAnswer {
    id: number;
    question_id: number;
    teacher: string;
    teacher_id: number;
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
    created_at: string;
    answers: BoardAnswer[];
}

export const statusText: Record<BoardItem['status'], string> = {
    pending: 'Waiting for a moderator · যাচাইয়ের অপেক্ষায়',
    approved: 'Waiting for a teacher · শিক্ষকের অপেক্ষায়',
    rejected: 'Not posted: please ask about your studies only · প্রকাশ হয়নি',
};

export function when(at: string) {
    return new Date(at).toLocaleString('en-GB', { day: 'numeric', month: 'short', hour: 'numeric', minute: '2-digit' });
}
