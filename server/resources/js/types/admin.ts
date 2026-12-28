import type { Chapter, Subject } from '@/types';

export interface AdminOption {
    id: ID;
    position: number;
    text: string;
    is_correct: boolean;
    image_path?: string | null;
    match_text?: string | null;
}

export type QuestionKind =
    | 'mcq'
    | 'cq'
    | 'structured'
    | 'picture'
    | 'match'
    | 'fill'
    | 'truefalse'
    | 'order'
    | 'listening'
    | 'writing'
    | 'speaking';

export const kindText: Record<QuestionKind, string> = {
    mcq: 'MCQ (4 options)',
    cq: 'Creative question (CQ)',
    structured: 'Structured, past-paper style (O/A Level)',
    picture: 'Picture options',
    match: 'Match two lists',
    fill: 'Fill in the blank',
    truefalse: 'True or false',
    order: 'Put in order',
    listening: 'Listening (sound + MCQ)',
    writing: 'IELTS Writing prompt',
    speaking: 'IELTS Speaking question',
};

export interface AdminPart {
    id: ID;
    part: number;
    prompt: string;
    model_answer: string | null;
    marks: number;
}

export interface AdminSource {
    id: ID;
    exam: string;
    board: string | null;
    year: number | null;
    institution: string | null;
    unit: string | null;
    paper_id: ID | null;
    paper_item: string | null;
}

/** A question's text in the other version, Bangla or English. */
export interface QuestionVersion {
    stem: string;
    options: string[];
    pairs: string[];
    parts: { prompt: string; model_answer: string }[];
    explanation: string | null;
}

export interface AdminQuestion {
    id: ID;
    type: QuestionKind;
    subject_id: ID;
    chapter_id: ID;
    topic_id: ID | null;
    stem: string;
    image_url: string | null;
    audio_url?: string | null;
    audio_path?: string | null;
    option_images?: (string | null)[];
    stats_flag: 'too_easy' | 'too_hard' | 'strong_wrong' | null;
    difficulty_logit?: number | null;
    discrimination?: number | null;
    explanation: string | null;
    difficulty: number;
    /** Whether a person chose the difficulty. */
    difficulty_set: boolean;
    language: string;
    status: string;
    origin: string;
    source_note: string | null;
    examiner_note: string | null;
    report_count: number;
    answered_count: number;
    correct_count: number;
    created_at: string;
    updated_at: string;
    options: AdminOption[] | null;
    parts?: AdminPart[] | null;
    sources?: AdminSource[] | null;
    translation?: QuestionVersion | null;
    subject?: Subject;
    chapter?: Chapter;
    creator?: { id: ID; name: string } | null;
    reviewed_at?: string | null;
    merged_into?: ID | null;
}

export interface Duplicate {
    id: ID;
    stem: string;
    status: string;
    score: number;
}

export interface Report {
    id: ID;
    question_id: ID;
    reason: string;
    note: string | null;
    status: string;
    created_at: string;
    question?: AdminQuestion;
    user?: { id: ID; name: string; email: string } | null;
}

export const statusTone: Record<string, string> = {
    published: 'bg-ok-soft text-ok',
    review: 'bg-warn-soft text-warn',
    draft: 'bg-line text-mute',
    hidden: 'bg-bad-soft text-bad',
    rejected: 'bg-bad-soft text-bad',
};

export const reasonText: Record<string, string> = {
    wrong_answer: 'Marked answer is wrong',
    no_correct_option: 'No option is correct',
    unclear: 'Unclear question',
    typo: 'Spelling or typing mistake',
    out_of_syllabus: 'Not in the syllabus',
    other: 'Something else',
};

export const flagText: Record<string, string> = {
    too_easy: 'Almost everyone gets this right',
    too_hard: 'Almost everyone gets this wrong',
    strong_wrong: 'Strong students get this wrong',
};
