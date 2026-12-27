export interface Member {
    id: number;
    name: string;
    avatar_icon: string | null;
    online: boolean;
    moderator: boolean;
    silenced: boolean;
}

export interface Practice {
    id: number;
    subject_en: string;
    subject_bn: string;
    chapter: string | null;
    questions: number;
    created_at: string;
    attempt_id: number | null;
    finished: boolean;
    /** How many members finished. */
    done: number;
    top: {
        rank: number;
        user_id: number;
        name: string;
        correct: number;
        me: boolean;
    }[];
}

export interface Task {
    id: number;
    subject_en: string;
    subject_bn: string;
    number: number;
    chapter: string;
    mine: boolean;
    done: number;
}

export interface WeakChapter {
    chapter_id: number;
    subject_id: number;
    subject_en: string;
    subject_bn: string;
    chapter: string;
    wrong: number;
}

export interface GroupFile {
    id: number;
    post_id: number;
    name: string;
    size: number;
    width: number;
    height: number;
    image: boolean;
    by: string;
    /** Null for a file that stays. */
    expires_at: string | null;
    gone: boolean;
}

export interface Post {
    id: number;
    user_id: number;
    name: string;
    avatar_icon: string | null;
    mine: boolean;
    kind: 'text' | 'ready' | 'share';
    body: string;
    body_bn: string | null;
    chapter_id: number | null;
    chapter: string | null;
    subject_en: string | null;
    subject_bn: string | null;
    best_id: number | null;
    asked: boolean;
    pinned: boolean;
    edited: boolean;
    hidden: boolean;
    /** The leader or a moderator has not approved it yet. */
    waiting: boolean;
    worry: boolean;
    created_at: string;
    helpful: number;
    well_done: number;
    reaction: 'helpful' | 'well_done' | null;
    question: {
        stem: string;
        options: { text: string; is_correct: boolean }[];
        explanation: string | null;
    } | null;
    files: GroupFile[] | null;
    comments: Post[];
}

export interface Feed {
    /** Whether this member may write, and see what others wrote. */
    typed: boolean;
    /** Whether they may share a chapter or a question. */
    share: boolean;
    /** What they may attach; missing where photos and files are off. */
    attach?: { types: string[]; mb: number; most: number; days: number };
    silenced: boolean;
    ready: { en: string; bn: string }[];
    help_en?: string;
    help_bn?: string;
    posts: Post[];
    more: boolean;
}

export interface Group {
    id: number;
    name: string;
    key: string;
    invite_code: string;
    public: boolean;
    approve_posts: boolean;
    about: string;
    rules: string;
    cover: string;
    emblem: string;
    created_at: string;
    weekly_goal: number;
    week_xp: number;
    exam_name: string | null;
    exam_on: string | null;
    exam_days: number | null;
    is_owner: boolean;
    /** The leader or a moderator. */
    runs: boolean;
    /** False while the member still has to agree to the rules. */
    agreed: boolean;
    can_open: boolean;
    owner_id: number;
    muted: boolean;
    people: Member[];
    asking: Member[];
    friends: { user_id: number; name: string; online: boolean }[];
    practices: Practice[];
    tasks: Task[];
    weak: WeakChapter[];
    feed: Feed;
    /** Posts waiting for those who run the group. */
    queue: Post[];
    files: GroupFile[];
}

export interface SubjectOption {
    id: number;
    slug: string;
    name_en: string;
    name_bn: string;
    chapters: { id: number; number: number; name: string }[];
}

/** A public group as students outside it see it. */
export interface OpenGroup {
    id: number;
    name: string;
    key: string;
    about: string;
    rules: string;
    cover: string;
    emblem: string;
    exam_name: string | null;
    leader: string;
    members: number;
    week_xp: number;
    full: boolean;
}
