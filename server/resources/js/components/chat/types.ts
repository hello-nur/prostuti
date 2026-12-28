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
    online: boolean;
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
    online: boolean;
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
