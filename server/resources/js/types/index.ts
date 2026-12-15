export type Role = 'student' | 'teacher' | 'reviewer' | 'exam_manager' | 'content_manager' | 'admin';

export const roleText: Record<Role, string> = {
    student: 'Student',
    teacher: 'Teacher',
    reviewer: 'Reviewer',
    exam_manager: 'Exam manager',
    content_manager: 'Content manager',
    admin: 'Admin',
};

export interface AuthUser {
    id: number;
    name: string;
    email: string | null;
    phone: string | null;
    avatar: string | null;
    role: Role;
    /** The student's level and group slugs, or "" before they pick one. */
    level: string;
    track: string;
    has_password: boolean;
    is_staff: boolean;
    can_review: boolean;
    can_manage_content: boolean;
    is_admin: boolean;
    has_two_factor: boolean;
}

export interface SharedProps {
    name: string;
    auth: { user: AuthUser | null };
    site: { notice: string; support_email: string; support_phone: string };
    studyAI: boolean;
    [key: string]: unknown;
}

export interface Level {
    id: number;
    slug: string;
    name_en: string;
    name_bn: string;
    tracks?: Track[];
}

export interface Track {
    id: number;
    level_id: number;
    slug: string;
    name_en: string;
    name_bn: string;
    negative_mark: number;
    level?: Level;
}

export interface Subject {
    id: number;
    slug: string;
    name_en: string;
    name_bn: string;
    icon: string | null;
    questions_count?: number;
}

export interface Chapter {
    id: number;
    subject_id: number;
    number: number;
    name: string;
    questions_count?: number;
    topics?: Topic[];
}

export interface Topic {
    id: number;
    chapter_id: number;
    name: string;
    questions_count?: number;
}

export interface Attempt {
    id: number;
    mode: 'practice' | 'mock' | 'ai';
    ai_status: 'pending' | 'ready' | 'failed' | null;
    ai_error: string | null;
    title: string;
    duration_seconds: number | null;
    negative_mark: number;
    started_at: string;
    deadline_at: string | null;
    submitted_at: string | null;
    total: number;
    correct: number;
    wrong: number;
    score: number;
    created_at: string;
}

export interface Paginated<T> {
    data: T[];
    current_page: number;
    last_page: number;
    total: number;
    next_page_url: string | null;
    prev_page_url: string | null;
}

export interface CardOption {
    id: number;
    text: string;
    is_correct: boolean;
}

export interface CardPart {
    label: string;
    prompt: string;
    model_answer: string | null;
    marks: number;
}

export interface StudyCard {
    id: number;
    type: 'mcq' | 'cq';
    stem: string;
    image: string | null;
    subject: string;
    chapter: string;
    difficulty: number;
    options: CardOption[] | null;
    parts: CardPart[] | null;
    explanation: string | null;
    sources: string[] | null;
    bookmark_id: number | null;
}
