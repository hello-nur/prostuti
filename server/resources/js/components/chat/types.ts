import type { ChatFileInfo } from '@/components/ChatFile';
import type { FileRules } from '@/lib/chatFiles';

export type Kind = 'friends' | 'class' | 'staff';

export interface Row {
    id: ID;
    kind: Kind;
    name: string;
    /** Whether this person wrote the last message. */
    mine: boolean;
    type: 'text' | 'ready' | 'file';
    body: string;
    body_bn: string | null;
    last_at: string;
    unread: number;
    muted: boolean;
    /** Whether this person may know when the other one is here. */
    shown: boolean;
    online: boolean;
    last_seen_at: string | null;
}

/** What someone shows and allows in their chats. */
export interface Privacy {
    presence: boolean;
    receipts: boolean;
    writes: boolean;
    /** Who writes to them; empty when they cannot close it. */
    whom: 'friends' | 'students' | '';
}

export interface Contact {
    user_id: ID;
    name: string;
    kind: Kind;
    about: string;
}

export interface Message {
    id: ID;
    mine: boolean;
    body: string;
    body_bn: string | null;
    /** True only for its writer: the other person does not see the message. */
    hidden: boolean;
    worry: boolean;
    file: ChatFileInfo | null;
    /** Whether the other person has seen it; only for their own messages. */
    seen: boolean;
    edited: boolean;
    /** Whether its writer can still change it. */
    editable: boolean;
    created_at: string;
}

export interface Ready {
    en: string;
    bn: string;
}

export interface Chat {
    id: ID;
    kind: Kind;
    name: string;
    open: boolean;
    stopped: boolean;
    muted: boolean;
    /** Whether a student is writing with an admin of Prostuti who is not their teacher. */
    team: boolean;
    /** Whether admins can read this chat. */
    team_reads: boolean;
    /** Whether this person may know when the other one is here. */
    shown: boolean;
    online: boolean;
    last_seen_at: string | null;
    /** Whether the other person is writing right now. */
    typing: boolean;
    typed: boolean;
    ready: Ready[];
    /** Missing where photos and files are off. */
    files: FileRules | null;
    help_en?: string;
    help_bn?: string;
    messages: Message[];
    more: boolean;
}
