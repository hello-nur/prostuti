import { Link, router } from '@inertiajs/react';
import { useState } from 'react';
import EmptyState from '@/components/EmptyState';
import NotificationList from '@/components/NotificationList';
import Pager from '@/components/Pager';
import { focus } from '@/components/SiteNav';
import { t } from '@/lib/lang';
import { markMessage, type Message, send } from '@/lib/notifications';
import type { Paginated } from '@/types';

export interface NotificationPageProps {
    messages: Paginated<Message>;
    unread: number;
    /** "unread", or empty for every message. */
    show: string;
}

/** Every notification, all or only the unread ones, the same on the student site and in the admin panel. */
export default function NotificationPage({
    messages,
    unread,
    show,
    home,
}: NotificationPageProps & { home: '/dashboard' | '/admin' }) {
    const [failed, setFailed] = useState(false);
    const [base, bell] = home === '/admin' ? ['/admin/inbox', '/admin/bell'] : ['/inbox', '/bell'];
    const after = (done: unknown) => {
        setFailed(!done);
        if (done) router.reload();
    };
    const tab = (value: string, label: string) => (
        <Link
            href={value ? `${base}?show=${value}` : base}
            preserveScroll
            aria-current={show === value ? 'page' : undefined}
            className={`rounded-full px-4 py-2 text-sm font-medium ${focus} ${show === value ? 'bg-pri text-pri-ink' : 'border border-line bg-card hover:bg-pri-soft'}`}
        >
            {label}
        </Link>
    );

    return (
        <>
            <h1 className="text-2xl font-bold">{t('Notifications')}</h1>
            <div className="mt-3 flex flex-wrap items-center gap-2">
                {tab('', t('All'))}
                {tab('unread', unread > 0 ? `${t('Unread')} (${unread})` : t('Unread'))}
                {unread > 0 && (
                    <button
                        type="button"
                        className="btn-soft ml-auto"
                        onClick={async () => after(await send('PUT', bell))}
                    >
                        {t('Mark all as read')}
                    </button>
                )}
            </div>
            {failed && (
                <p role="alert" className="mt-3 text-sm text-bad">
                    {t('That did not work. Check your internet and try again.')}
                </p>
            )}
            {messages.data.length === 0 ? (
                <EmptyState
                    icon="mail"
                    text={show ? t('You have read everything.') : t('No notifications yet.')}
                    href={show ? base : home}
                    action={show ? t('All') : t('Go to Home')}
                    className="mt-4"
                />
            ) : (
                <div className="card mt-4 overflow-hidden">
                    <NotificationList
                        messages={messages.data}
                        onMark={async (m, read) => after(await markMessage(m.id, read))}
                    />
                </div>
            )}
            <Pager page={messages} />
        </>
    );
}
