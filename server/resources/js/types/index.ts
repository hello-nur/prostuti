import { dateLocale, t } from '@/lib/lang';
export type Role = 'student' | 'teacher' | 'reviewer' | 'exam_manager' | 'content_manager' | 'admin';

export const roleText: Record<Role, string> = {
    student: t('Student'),
    teacher: t('Teacher'),
    reviewer: t('Reviewer'),
    exam_manager: t('Exam manager'),
    content_manager: t('Content manager'),
    admin: t('Admin'),
};

export interface AuthUser {
    id: ID;
    name: string;
    email: string | null;
    phone: string | null;
    avatar: string | null;
    /** The drawn picture they picked, shown before avatar. */
    avatar_icon: string | null;
    role: Role;
    /** The student's level and group slugs, or "" before they pick one. */
    level: string;
    track: string;
    /** The version of the curriculum they study in. */
    study_version: 'bn' | 'en';
    has_password: boolean;
    is_staff: boolean;
    /** An account a parent opened to follow a child. */
    is_parent: boolean;
    can_review: boolean;
    can_manage_content: boolean;
    can_manage_exams: boolean;
    is_admin: boolean;
    has_two_factor: boolean;
    unread_notices: number;
    unread_inbox: number;
    /** Private chats with something new. */
    unread_chats: number;
    /** Where their chats are: /chats, /teacher/chats or /admin/chats. */
    chat_home: string;
    experiments: string[];
    /** Named permissions the user holds in at least one scope, such as "questions.publish". */
    permissions: string[];
    is_super_admin: boolean;
    /** English names of the user's roles. */
    role_names: string[];
    /** Teaching is all their staff work, so the teacher panel is their home instead of the admin panel. */
    only_teaches: boolean;
}

/** Whether the user holds a named permission anywhere. Lists and records are narrowed to their scope on the server. */
export const can = (user: AuthUser, permission: string) => user.permissions.includes(permission);

/** A role's limits: empty lists mean everywhere. */
export interface Scope {
    levels?: string[];
    tracks?: string[];
    subjects?: string[];
    districts?: string[];
    schools?: string[];
}

export interface PermissionInfo {
    key: string;
    group: string;
    en: string;
    bn: string;
}

export interface PermissionGroup {
    key: string;
    en: string;
    bn: string;
}

/** Work waiting for a staff member, shown under the admin header's bell. */
export interface StaffAlert {
    label: string;
    count: number;
    href: string;
    /** How many came since this person last marked it read. */
    new: number;
}

/** An AI service students can add their own key for, with the admin's steps to get one. */
export interface KeyService {
    key: string;
    name: string;
    free: boolean;
    url: string;
    steps_en: string;
    steps_bn: string;
}

/** The site's name, pictures and details. The addresses are empty where the site uses the ones it came with. */
export interface Brand {
    name_en: string;
    name_bn: string;
    tagline_en: string;
    tagline_bn: string;
    show_name: boolean;
    /** The first letters of the name, drawn where there is no logo. */
    letters: string;
    logo_url: string;
    logo_dark_url: string;
    icon_url: string;
    phone_icon_url: string;
    address: string;
    facebook: string;
    youtube: string;
}

export interface SharedProps {
    name: string;
    /** The language this page is written in: 'bn' or 'en'. */
    lang: string;
    /** auto follows the phone or computer. */
    theme: 'auto' | 'light' | 'dark';
    /** The color this person picked for their panel. */
    panelColor: 'green' | 'blue' | 'purple' | 'pink' | 'orange' | 'gray';
    /** The font an admin picked for the whole site. */
    siteFont: string;
    auth: { user: AuthUser | null };
    /** Set while an admin is logged in as this user. */
    loginAs?: {
        admin: string;
        /** Whether they can use everything; otherwise they only look. */
        full: boolean;
    };
    brand: Brand;
    site: {
        notice: string;
        support_email: string;
        support_phone: string;
        support_form: boolean;
        /** Whether the public study pages and the circulars are switched on. */
        learn: boolean;
        circulars: boolean;
        contact_form: boolean;
        /** Whether visitors may use the 3D lab without an account. */
        lab: boolean;
    };
    studyAI: boolean;
    /** Whether they can use an AI for people of 18 or older once they give their birth date. */
    asksBirthDate?: boolean;
    /** For a signed-in student: AI is off for everyone, needs a key of their own first, or works. */
    aiState?: 'off' | 'needs_key' | 'on';
    /** The AI services they can add a key of their own for. */
    keyServices?: KeyService[];
    /** How many requests the AI is still working on for them. */
    aiPending?: number;
    /** Whether every student from SSC up sees IELTS in the menu. */
    ieltsForAll: boolean;
    /** Menu pages with nothing for this student's group, or hidden by an admin. */
    hiddenPages?: string[];
    [key: string]: unknown;
}

/** One request the AI is working on, or will when its turn comes. */
export interface AITask {
    kind: string;
    title: string;
    url: string;
    started: boolean;
    /** Requests of any student that start before this one. */
    ahead: number;
    ready: number;
    count: number;
    seconds_left: number;
}

export interface Level {
    id: ID;
    slug: string;
    name_en: string;
    name_bn: string;
    tracks?: Track[];
}

export interface Track {
    id: ID;
    level_id: ID;
    slug: string;
    name_en: string;
    name_bn: string;
    negative_mark: number;
    level?: Level;
}

export interface Subject {
    id: ID;
    slug: string;
    name_en: string;
    name_bn: string;
    icon: string | null;
    /** NCTB curriculum year, such as "2012" or "2027". */
    curriculum?: string;
    /** The Bangla and the English version share this subject as it is, such as English. */
    one_version: boolean;
    /** The official textbook's web address in each version. */
    book_bn?: string | null;
    book_en?: string | null;
    questions_count?: number;
}

export interface Chapter {
    id: ID;
    subject_id: ID;
    number: number;
    name: string;
    /** What each version calls the chapter, when that is not name. */
    name_bn?: string | null;
    name_en?: string | null;
    curriculum?: string;
    /** What to study first: 1 is important, 2 most important. */
    importance: 0 | 1 | 2;
    questions_count?: number;
    sheet_updated_at?: string | null;
    /** Whether the reader has a text to open for the chapter. */
    has_reading?: boolean;
    topics?: Topic[];
}

/** What a picker needs of a subject, a chapter and a topic. */
export type SubjectChoice = Pick<Subject, 'id' | 'slug' | 'name_en' | 'name_bn'> & { one_version?: boolean };
export type ChapterChoice = Pick<Chapter, 'id' | 'subject_id' | 'number' | 'name'>;
export type TopicChoice = Pick<Topic, 'id' | 'chapter_id' | 'name'>;

export interface Topic {
    card?: ConceptCard | null;
    id: ID;
    chapter_id: ID;
    name: string;
    questions_count?: number;
    video_url?: string | null;
    video?: Video | null;
}

/** A topic's short video explainer: YouTube, played without tracking cookies, or an uploaded file. */
export interface Video {
    kind: 'youtube' | 'file';
    url: string;
    embed?: string;
}

export interface Attempt {
    id: ID;
    mode: 'practice' | 'mock' | 'exam' | 'ai' | 'daily' | 'placement' | 'battle';
    ai_status: 'pending' | 'ready' | 'failed' | null;
    ai_error: string | null;
    title: string;
    settings?: { count: number; difficulty: number };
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
    exam_id?: ID | null;
    paper_id?: ID | null;
}

export interface Exam {
    id: ID;
    title: string;
    description: string | null;
    kind: 'mock' | 'live';
    track_id: ID | null;
    duration_minutes: number;
    negative_mark: number;
    starts_at: string | null;
    ends_at: string | null;
    status: 'draft' | 'published';
    shuffle_questions?: boolean;
    shuffle_options?: boolean;
    entry_minutes?: number | null;
    one_device?: boolean;
    merit_published_at?: string | null;
    created_at: string;
    questions_count?: number;
    track?: Track | null;
}

export interface RankRow {
    rank: number;
    user_id: ID;
    name: string;
    district: string | null;
    score: number;
    correct: number;
    wrong: number;
    seconds: number;
    avatar_icon?: string | null;
}

/** The place above a student and how many more points take it. */
export interface NextPlace {
    rank: number;
    gap: number;
}

export interface Notice {
    id: ID;
    title: string;
    body: string;
    link: string | null;
    level: string | null;
    pinned: boolean;
    published_at: string | null;
    created_at: string;
}

export interface ResultSource {
    id: ID;
    title: string;
    kind: string;
    official_url: string | null;
    result_date: string | null;
    note: string | null;
    rolls_count: number;
    status: 'draft' | 'published';
    created_at: string;
}

export interface SavedResult {
    id: ID;
    result_source_id: ID | null;
    title: string;
    roll: string;
    outcome: string;
    created_at: string;
}

export const resultKindText: Record<string, string> = {
    board: t('Board exam'),
    bpsc: t('BCS'),
    job: t('Government job'),
    admission: t('University admission'),
    other: t('Other'),
};

/** Dhaka time for exam windows, whatever the reader's device is set to. */
export function dhakaTime(iso: string, withDate = true): string {
    return new Date(iso).toLocaleString(dateLocale, {
        timeZone: 'Asia/Dhaka',
        ...(withDate ? { weekday: 'short', day: 'numeric', month: 'short' } : {}),
        hour: 'numeric',
        minute: '2-digit',
    });
}

/** An admission or job exam with its dates. Days are midnight UTC of the day in Bangladesh; exam_time is like "10:00". */
export interface ExamDates {
    id: ID;
    kind: 'admission' | 'job';
    title_en: string;
    title_bn: string;
    organisation: string;
    slug: string;
    apply_from: string | null;
    deadline: string;
    admit_card_on: string | null;
    exam_on: string | null;
    exam_time: string | null;
    result_on: string | null;
    dates_tentative: boolean;
    link: string;
}

export interface AIRequest {
    id: ID;
    purpose: string;
    provider: string;
    model: string;
    ok: boolean;
    millis: number;
    tokens: number;
    error: string | null;
    created_at: string;
}

export type AIBatchStatus = 'queued' | 'running' | 'done' | 'failed';

export interface AIBatch {
    id: ID;
    user_id: ID | null;
    chapter_id: ID;
    type?: string;
    count: number;
    difficulty: number;
    language: string;
    focus: string;
    year_from: number | null;
    year_to: number | null;
    status: AIBatchStatus;
    saved: number;
    error: string | null;
    started_at: string | null;
    finished_at: string | null;
    created_at: string;
    chapter?: Chapter & { subject?: Subject };
    requests?: AIRequest[];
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
    id: ID;
    text: string;
    is_correct: boolean;
}

export interface CardPart {
    label: string;
    prompt: string;
    model_answer: string | null;
    marks: number;
}

/** PastExam is a real exam that a question came in. */
export interface PastExam {
    exam: string;
    board: string | null;
    institution: string | null;
    unit: string | null;
    year: number | null;
}

export interface StudyCard {
    id: ID;
    type: 'mcq' | 'cq' | 'structured' | 'truefalse';
    stem: string;
    image: string | null;
    subject: string;
    subject_bn: string;
    chapter: string;
    difficulty: number;
    options: CardOption[] | null;
    parts: CardPart[] | null;
    explanation: string | null;
    past_exams?: PastExam[] | null;
    bookmark_id: ID | null;
}

/** PastPaper is a whole past paper that students can read, practise or sit. */
export interface PastPaper {
    id: ID;
    title_en: string;
    title_bn: string;
    exam: string;
    board: string | null;
    institution: string | null;
    unit: string | null;
    year: number | null;
    subject: Subject | null;
    minutes: number;
    negative_mark: number;
    counts: { mcq: number; written: number };
    best: { score: number; total: number } | null;
}

export interface HelpArticle {
    id: ID;
    slug: string;
    category: string;
    title_en: string;
    title_bn: string;
    body_en: string;
    body_bn: string;
    published: boolean;
    sort: number;
}

export type TicketStatus = 'open' | 'waiting' | 'closed';

export interface TicketCategory {
    key: string;
    en: string;
    bn: string;
}

export interface TicketMessage {
    id: ID;
    from_staff: boolean;
    body: string;
    created_at: string;
    user?: { id: ID; name: string };
}

/** The person who sent a report, for the staff who answer it. */
export interface Reporter {
    id: ID;
    name: string;
    email: string | null;
    email_verified: boolean;
    phone: string | null;
    phone_verified: boolean;
    avatar: string | null;
    avatar_icon: string | null;
    roles: string[];
    is_parent: boolean;
    blocked: boolean;
    joined_at: string;
    last_login_at: string | null;
    reports: number;
    others:
        | {
              id: ID;
              message: string;
              status: TicketStatus;
              created_at: string;
          }[]
        | null;
    /** Null for someone who does not study, or a student this staff member may not see. */
    study: {
        level_en: string | null;
        level_bn: string | null;
        track_en: string | null;
        track_bn: string | null;
        school: string | null;
        district: string | null;
        target_exam: string | null;
        version: 'bn' | 'en';
        /** Which AI keys they saved, such as "Groq, Gemini"; empty for none. */
        own_ai_key: string;
        tests: number;
        xp: number;
        streak: number;
        last_studied: string | null;
    } | null;
    can_open: boolean;
}

export interface SupportTicket {
    id: ID;
    /** Null for a visitor who used the contact form and left guest_name and guest_contact. */
    user_id: ID | null;
    guest_name?: string;
    guest_contact?: string;
    category: string;
    message: string;
    page: string | null;
    app_version: string | null;
    status: TicketStatus;
    assigned_to: ID | null;
    closed_at: string | null;
    created_at: string;
    updated_at: string;
    user?: {
        id: ID;
        name: string;
        email: string | null;
        phone: string | null;
    };
    assignee?: { id: ID; name: string };
    messages?: TicketMessage[];
}

export const ticketStatusText: Record<TicketStatus, string> = {
    open: t('Waiting for Prostuti'),
    waiting: t('Replied'),
    closed: t('Closed'),
};

export interface TemplatePart {
    subject_id: ID;
    count: number;
    /** Only these chapters of the subject, such as those of an HSC 1st paper. */
    chapter_ids?: ID[];
}

/** A ready-made mock test that matches a real paper's subject weights, such as the BCS preliminary. */
export interface MockTemplate {
    id: ID;
    slug: string | null;
    track_id: ID | null;
    name_en: string;
    name_bn: string;
    duration_minutes: number;
    negative_mark: number;
    distribution: TemplatePart[];
    active: boolean;
    sort: number;
    track?: Track;
}

export interface ConceptCard {
    id: ID;
    topic_id: ID;
    body_en: string;
    body_bn: string;
    formula: string | null;
    image: string | null;
    video?: Video | null;
    updated_at?: string;
}

/** A concept card with its topic and chapter, as subject pages list them. */
export interface SubjectCard extends ConceptCard {
    topic: string;
    chapter_id: ID;
    chapter: number;
}

export interface StreakState {
    current: number;
    best: number;
    freezes: number;
    last_active_on: string | null;
    done_today: boolean;
}

export interface XPState {
    total: number;
    today: number;
    week: number;
}

export interface ChapterMastery {
    chapter_id: ID;
    topic_id: ID | null;
    answered: number;
    correct: number;
    accuracy: number;
    score: number;
    days: number;
    level: number;
    last_on: string | null;
}

export interface Badge {
    id: ID;
    name_en: string;
    name_bn: string;
    description_en: string | null;
    description_bn: string | null;
    icon: string;
}

export interface EarnedBadge {
    badge_id: ID;
    awarded_at: string;
    badge?: Badge;
}

export type OfficialKind = 'notice' | 'routine' | 'question';

/** A page where an education board or NCTB lists its notices or question papers. */
export interface OfficialSource {
    id: ID;
    name_en: string;
    name_bn: string;
    url: string;
    kind: '' | OfficialKind;
    collect: boolean;
    active: boolean;
    hide_guides: boolean;
    checked_at: string | null;
    problem: string | null;
}

/** A page on another site with one subject's board question papers of one year. */
export interface PaperLink {
    id: ID;
    level: 'ssc' | 'hsc';
    /** The groups that sit the subject; empty means every group. */
    tracks: string[];
    subject_en: string;
    subject_bn: string;
    year: number;
    mcq_boards: string[];
    cq_boards: string[];
    source_name: string;
    link: string;
    hidden: boolean;
}

/** A notice, exam routine or question paper on an official site. */
export interface OfficialItem {
    id: ID;
    kind: OfficialKind;
    title: string;
    link: string;
    levels: string[];
    year: number | null;
    published_on: string | null;
    hidden: boolean;
    source?: OfficialSource;
}
