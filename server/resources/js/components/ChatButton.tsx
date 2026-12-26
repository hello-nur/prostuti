import { Link, usePage } from '@inertiajs/react';
import Icon from '@/components/Icon';
import { focus } from '@/components/SiteNav';
import { t } from '@/lib/lang';
import type { SharedProps } from '@/types';

/** The way to private chats beside the bell. Its number is how many chats have something new. */
export default function ChatButton() {
    const { props, url } = usePage<SharedProps & { hiddenPages?: string[] }>();
    const user = props.auth.user!;
    const student = user.chat_home === '/chats';
    if (student && (!user.track || props.hiddenPages?.includes('/chats'))) return null;
    const count = user.unread_chats;
    const label = count > 0 ? t('{0}, {1} new', t('Messages'), count) : t('Messages');

    return (
        <Link
            href={user.chat_home}
            aria-label={label}
            title={label}
            className={`relative grid size-9 place-items-center rounded-full ${focus} ${url.startsWith(user.chat_home) ? 'bg-pri-soft text-pri' : 'text-mute hover:bg-pri-soft/60 hover:text-ink'}`}
        >
            <Icon name="chat" />
            {count > 0 && (
                <span className="absolute -right-0.5 -top-0.5 grid h-4.5 min-w-4.5 place-items-center rounded-full bg-bad px-1 text-[10px] font-bold leading-none text-white">
                    {count > 99 ? '99+' : count}
                </span>
            )}
        </Link>
    );
}
