export type Role = 'student' | 'teacher' | 'reviewer' | 'admin';

export interface AuthUser {
    id: number;
    name: string;
    email: string;
    avatar: string | null;
    role: Role;
    level: string | null;
    track: string | null;
    is_staff: boolean;
    can_review: boolean;
}

export interface SharedProps {
    name: string;
    auth: { user: AuthUser | null };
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
}

export interface Attempt {
    id: number;
    mode: 'practice' | 'mock';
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
