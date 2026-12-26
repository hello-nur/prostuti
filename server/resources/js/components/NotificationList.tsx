import { focus } from '@/components/SiteNav';
import { dateLocale, say, t } from '@/lib/lang';
import type { Message } from '@/lib/notifications';

const kinds: Record<string, string> = {
    reminder: '⏰',
    news: '📣',
    social: '🤝',
    classes: '🧑‍🏫',
    account: '🔒',
    support: '💬',
    staff: '💬',
    ai: '✨',
    chat: '💬',
};

const when = (iso: string) =>
    new Date(iso).toLocaleString(dateLocale, {
        timeZone: 'Asia/Dhaka',
        day: 'numeric',
        month: 'short',
        hour: 'numeric',
        minute: '2-digit',
    });

/** Messages with their read state. Opening one goes through /inbox/{id}, which marks it read. */
export default function NotificationList({
    messages,
    onMark,
    small = false,
}: {
    messages: Message[];
    onMark: (message: Message, read: boolean) => void;
    /** Shortens each message, for the bell. */
    small?: boolean;
}) {
    return (
        <ul className="divide-y divide-line">
            {messages.map((m) => {
                const unread = !m.read_at;
                const action = unread ? t('Mark as read') : t('Mark as unread');
                const text = (
                    <>
                        <span className={`block text-sm ${unread ? 'font-bold' : 'font-medium'}`}>
                            {unread && <span className="sr-only">{t('Unread')}: </span>}
                            {say(m.title_en, m.title_bn)}
                        </span>
                        <span className={`block text-sm whitespace-pre-line ${small ? 'line-clamp-2' : ''}`}>
                            {say(m.body_en, m.body_bn)}
                        </span>
                        <span className="mt-1 block text-xs text-mute">{when(m.created_at)}</span>
                    </>
                );
                return (
                    <li key={m.id} className={`flex gap-3 ${small ? 'p-3' : 'p-4'} ${unread ? 'bg-pri-soft/40' : ''}`}>
                        <span aria-hidden className="text-xl">
                            {kinds[m.kind] ?? '✉️'}
                        </span>
                        {m.url ? (
                            <a href={`/inbox/${m.id}`} className={`min-w-0 flex-1 rounded hover:text-pri ${focus}`}>
                                {text}
                            </a>
                        ) : (
                            <div className="min-w-0 flex-1">{text}</div>
                        )}
                        <button
                            type="button"
                            title={action}
                            aria-label={action}
                            onClick={() => onMark(m, unread)}
                            className={`grid size-9 shrink-0 place-items-center rounded-full hover:bg-pri-soft pointer-coarse:size-11 ${focus}`}
                        >
                            <span
                                className={`size-3 rounded-full border-2 ${unread ? 'border-pri bg-pri' : 'border-mute'}`}
                            />
                        </button>
                    </li>
                );
            })}
        </ul>
    );
}
