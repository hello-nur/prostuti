import { Link, usePage } from '@inertiajs/react';
import { useEffect, useState } from 'react';
import { focus } from '@/components/SiteNav';
import { t } from '@/lib/lang';
import { send } from '@/lib/notifications';
import type { SharedProps } from '@/types';

const every = 30_000;

/**
 * The way to private chats: a round button that floats in the bottom corner of every page but the chats themselves. Its
 * number is how many chats have something new, and it changes by itself while the page is in view.
 */
export default function ChatBubble() {
    const { props, url } = usePage<SharedProps & { hiddenPages?: string[] }>();
    const user = props.auth.user;
    const home = user?.chat_home ?? '';
    const shown =
        !!user &&
        (!props.loginAs || props.loginAs.full) &&
        !url.startsWith(home) &&
        (home !== '/chats' || (!!user.track && !props.hiddenPages?.includes('/chats')));
    const [fresh, setFresh] = useState<number | null>(null);

    // A page visit brings a newer number than the one fetched before it.
    useEffect(() => setFresh(null), [props.auth]);
    useEffect(() => {
        if (!shown) return;
        const look = async () => {
            if (document.visibilityState !== 'visible') return;
            const got = await send<{ unread: number }>('GET', home.replace(/chats$/, 'unread-chats'));
            if (got) setFresh(got.unread);
        };
        const id = setInterval(look, every);
        document.addEventListener('visibilitychange', look);
        return () => {
            clearInterval(id);
            document.removeEventListener('visibilitychange', look);
        };
    }, [shown, home]);

    if (!shown) return null;
    const count = fresh ?? user.unread_chats;
    const label = count > 0 ? t('{0}, {1} new', t('Messages'), count) : t('Messages');

    return (
        <Link
            href={home}
            aria-label={label}
            title={label}
            className={`chat-bubble fixed right-4 bottom-(--floor) z-30 grid size-14 place-items-center rounded-full bg-pri text-pri-ink shadow-[0_6px_20px_rgb(0_0_0/.28)] transition-transform hover:scale-105 motion-reduce:transition-none lg:right-6 print:hidden ${focus} focus-visible:ring-offset-2`}
        >
            <svg viewBox="0 0 24 24" className="size-7" aria-hidden="true">
                <path
                    d="M12 3C6.800 3 3 6.700 3 11.400c0 2.500 1.100 4.700 2.900 6.200V21l3.100-1.700c.9.300 1.900.4 3 .4 5.200 0 9-3.700 9-8.300S17.200 3 12 3Z"
                    fill="currentColor"
                />
                <path
                    d="M8 11.500h.01M12 11.500h.01M16 11.500h.01"
                    className="stroke-pri"
                    strokeWidth="2.4"
                    strokeLinecap="round"
                />
            </svg>
            {count > 0 && (
                <span className="absolute -top-1 -right-1 grid h-6 min-w-6 place-items-center rounded-full border-2 border-bg bg-bad px-1 text-xs leading-none font-bold text-white">
                    {count > 99 ? '99+' : count}
                </span>
            )}
        </Link>
    );
}
