import type { ReactNode } from 'react';
import ChatFile, { type ChatFileInfo } from '@/components/ChatFile';
import Icon from '@/components/Icon';
import { dateLocale, language, say, t } from '@/lib/lang';
import type { Message, Ready } from './types';
import type { Pending } from './outbox';

export const timeText = (iso: string) =>
    new Date(iso).toLocaleTimeString(dateLocale, { hour: 'numeric', minute: '2-digit', hour12: true }).toUpperCase();

/** The day a message came: Today, Yesterday or its date. */
export function dayText(iso: string): string {
    const day = new Date(iso);
    const now = new Date();
    const ago = Math.round((new Date(now).setHours(0, 0, 0, 0) - new Date(day).setHours(0, 0, 0, 0)) / 86400000);
    if (ago === 0) return t('Today');
    if (ago === 1) return t('Yesterday');
    return day.toLocaleDateString(dateLocale, {
        day: 'numeric',
        month: 'long',
        year: day.getFullYear() === now.getFullYear() ? undefined : 'numeric',
    });
}

/** Online, when they were last here, or that they do not show it. */
export function presenceText(who: { shown: boolean; online: boolean; last_seen_at: string | null }): string {
    if (!who.shown) return t('Last seen is hidden');
    if (who.online) return t('Online');
    if (!who.last_seen_at) return t('Offline');
    return t('Offline · last seen {0}, {1}', dayText(who.last_seen_at), timeText(who.last_seen_at));
}

const minutes = 60000;

/** Whether two messages belong together: the same writer, the same day and little time between them. */
export function together(a: Message | undefined, b: Message | undefined): boolean {
    if (!a || !b || a.mine !== b.mine) return false;
    const [x, y] = [new Date(a.created_at), new Date(b.created_at)];
    return y.getTime() - x.getTime() < 5 * minutes && x.getDate() === y.getDate();
}

/** The colored shape around a message. The last of a group has a corner that points to its writer. */
function Shape({
    mine,
    end,
    picture,
    faded = false,
    onClick,
    children,
}: {
    mine: boolean;
    end: boolean;
    picture: boolean;
    faded?: boolean;
    onClick?: () => void;
    children: ReactNode;
}) {
    return (
        <div
            onClick={onClick}
            className={`flow-root min-w-0 rounded-2xl text-[15px] leading-snug break-words whitespace-pre-line shadow-sm ${picture ? 'p-1' : 'px-3 py-2'} ${
                mine
                    ? `bg-pri text-pri-ink ${end ? 'rounded-br-sm' : ''}`
                    : `bg-card text-ink ${end ? 'rounded-bl-sm' : ''}`
            } ${faded ? 'opacity-70' : ''} ${onClick ? 'cursor-pointer' : ''}`}
        >
            {children}
        </div>
    );
}

const stamp = 'float-right mt-1.5 -mb-0.5 ml-3 flex items-center gap-1 text-[11px] leading-none opacity-80';

export function MessageBubble({
    message: m,
    src,
    end,
    help,
    open,
    onToggle,
    onPicture,
    onEdit,
    onDelete,
    onReport,
}: {
    message: Message;
    src: string;
    /** Whether it is the last of its group. */
    end: boolean;
    help: string;
    /** Whether what can be done with it is shown. */
    open: boolean;
    onToggle: () => void;
    onPicture: (file: ChatFileInfo, src: string) => void;
    onEdit?: () => void;
    onDelete?: () => void;
    onReport?: () => void;
}) {
    const picture = !!m.file?.image && !m.file.gone;
    const text = say(m.body, m.body_bn);
    const act = 'btn-soft gap-1.5 px-3 py-1.5 text-xs';
    return (
        <li className={`flex flex-col ${end ? 'mb-2.5' : 'mb-0.5'} ${m.mine ? 'items-end' : 'items-start'}`}>
            <div
                className={`group flex max-w-[82%] items-center gap-1 lg:max-w-[70%] ${m.mine ? 'flex-row-reverse' : ''}`}
            >
                <Shape mine={m.mine} end={end} picture={picture} onClick={onToggle}>
                    {m.file && <ChatFile file={m.file} src={src} onPicture={onPicture} />}
                    <div className={picture ? 'flow-root px-2 pb-1' : ''}>
                        <span>{text}</span>
                        <span className={stamp}>
                            {m.edited && `${t('edited')} · `}
                            {timeText(m.created_at)}
                            {m.mine && (
                                <span title={m.seen ? t('Seen') : t('Sent')}>
                                    <Icon name={m.seen ? 'checks' : 'check'} className="size-3.5" />
                                    <span className="sr-only">{m.seen ? t('Seen') : t('Sent')}</span>
                                </span>
                            )}
                        </span>
                    </div>
                </Shape>
                <button
                    type="button"
                    aria-label={t('Message options')}
                    aria-expanded={open}
                    onClick={onToggle}
                    className="grid size-8 shrink-0 place-items-center rounded-full text-mute opacity-0 outline-none group-hover:opacity-100 hover:bg-card focus-visible:opacity-100 focus-visible:ring-2 focus-visible:ring-pri/40 pointer-coarse:sr-only"
                >
                    <Icon name="more" className="size-4" />
                </button>
            </div>
            {open && (
                <div className="mt-1.5 mb-1 flex flex-wrap gap-2">
                    {text && (
                        <button
                            type="button"
                            className={act}
                            onClick={() => {
                                void navigator.clipboard?.writeText(text);
                                onToggle();
                            }}
                        >
                            <Icon name="copy" className="size-4" /> {t('Copy')}
                        </button>
                    )}
                    {onEdit && (
                        <button type="button" className={act} onClick={onEdit}>
                            <Icon name="pen" className="size-4" /> {t('Edit')}
                        </button>
                    )}
                    {onDelete && (
                        <button type="button" className={`${act} text-bad`} onClick={onDelete}>
                            <Icon name="close" className="size-4" /> {t('Delete')}
                        </button>
                    )}
                    {onReport && (
                        <button type="button" className={`${act} text-bad`} onClick={onReport}>
                            <Icon name="flag" className="size-4" /> {t('Report')}
                        </button>
                    )}
                </div>
            )}
            {m.hidden && (
                <p className="mt-1 max-w-[82%] text-xs text-warn">
                    {t('Only you can see this. Our team is checking it.')}
                </p>
            )}
            {m.worry && <p className="mt-1 max-w-[82%] rounded-xl bg-warn-soft p-3 text-sm">{help}</p>}
        </li>
    );
}

/** A message on its way: shown at once, with a clock until the server has it. */
export function Outgoing({
    item,
    ready,
    percent,
    onRetry,
    onDrop,
}: {
    item: Pending;
    ready: Ready[];
    percent: number;
    onRetry: () => void;
    onDrop: () => void;
}) {
    const m = item.ready === undefined ? null : ready[item.ready];
    return (
        <li className="mb-1 flex flex-col items-end">
            <div className="max-w-[82%] lg:max-w-[70%]">
                <Shape mine end picture={!!item.preview} faded>
                    {item.preview && <img src={item.preview} alt="" className="max-h-80 max-w-full rounded-xl" />}
                    {item.file && !item.preview && (
                        <span className="flex items-center gap-2">
                            <Icon name="paper" /> {item.file.name}
                        </span>
                    )}
                    <div className={item.preview ? 'flow-root px-2 pb-1' : ''}>
                        {m ? say(m.en, m.bn) : item.body}
                        {!item.failed && (
                            <span className={stamp}>
                                {item.file && percent > 0 && `${Math.round(percent)}%`}
                                <Icon name="timer" className="size-3.5" />
                                <span className="sr-only">{t('Sending…')}</span>
                            </span>
                        )}
                    </div>
                </Shape>
            </div>
            {item.failed && (
                <span className="mt-1 flex items-center gap-3 text-xs">
                    <span className="text-bad">{t('Not sent')}</span>
                    <button type="button" className="font-semibold text-pri" onClick={onRetry}>
                        {t('Send again')}
                    </button>
                    <button type="button" className="text-mute hover:text-bad" onClick={onDrop}>
                        {t('Remove')}
                    </button>
                </span>
            )}
        </li>
    );
}

/** Three dots that move while the other person writes. */
export function TypingBubble() {
    return (
        <div className="mb-2 flex w-fit items-center gap-1 rounded-2xl rounded-bl-sm bg-card px-3.5 py-3 shadow-sm">
            <span className="sr-only" lang={language}>
                {t('typing…')}
            </span>
            {[0, 150, 300].map((delay) => (
                <span
                    key={delay}
                    className="size-2 rounded-full bg-mute motion-safe:animate-bounce"
                    style={{ animationDelay: `${delay}ms` }}
                />
            ))}
        </div>
    );
}
