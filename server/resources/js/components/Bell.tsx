import { Link, router, usePage } from '@inertiajs/react';
import { useCallback, useEffect, useId, useState } from 'react';
import Icon from '@/components/Icon';
import NotificationList from '@/components/NotificationList';
import { focus, usePopover } from '@/components/SiteNav';
import { t } from '@/lib/lang';
import { type BellData, markMessage, type Message, send } from '@/lib/notifications';
import type { SharedProps, StaffAlert } from '@/types';

/**
 * The one bell for everyone: students, parents and teachers on the site, and staff in the admin panel, who also see the
 * work waiting for them. Its number is what the person has not read yet.
 */
export default function Bell({ staff = false }: { staff?: boolean }) {
    const { component, props } = usePage<SharedProps & { alerts?: StaffAlert[] }>();
    const user = props.auth.user!;
    const { open, setOpen, ref } = usePopover();
    const id = useId();
    const [data, setData] = useState<BellData | null>(null);
    const [failed, setFailed] = useState(false);
    const url = staff ? '/admin/bell' : '/bell';

    const load = useCallback(async () => {
        const fresh = await send<BellData>('GET', url);
        setFailed(!fresh);
        if (fresh) setData(fresh);
    }, [url]);

    // A page visit brings newer numbers than the ones fetched before it.
    useEffect(() => setData(null), [props.auth, props.alerts]);
    useEffect(() => {
        if (open && !data) void load();
    }, [open, data, load]);
    // What arrived while the person was in another tab or app shows when they come back.
    useEffect(() => {
        const back = () => document.visibilityState === 'visible' && void load();
        document.addEventListener('visibilitychange', back);
        return () => document.removeEventListener('visibilitychange', back);
    }, [load]);

    const alerts = data?.alerts ?? props.alerts ?? [];
    // The notice board needs a class or group, so an account without one has no notices to read.
    const notices = staff || !user.track ? 0 : (data?.notices ?? user.unread_notices);
    const count = (data?.unread ?? user.unread_inbox) + notices + (staff ? alerts.reduce((n, a) => n + a.new, 0) : 0);
    const label = count > 0 ? t('{0}, {1} new', t('Notifications'), count) : t('Notifications');

    const changed = (fresh: BellData | null) => {
        setFailed(!fresh);
        if (!fresh) return;
        setData(fresh);
        // The full list shows the same messages.
        if (component === 'Inbox' || component === 'Admin/Inbox') router.reload();
    };
    const mark = async (m: Message, read: boolean) => {
        const done = await markMessage(m.id, read);
        changed(
            done &&
                data && {
                    ...data,
                    unread: done.unread,
                    messages: data.messages.map((x) =>
                        x.id === m.id ? { ...x, read_at: read ? new Date().toISOString() : null } : x,
                    ),
                },
        );
    };
    const row = `flex items-center justify-between gap-3 rounded-lg px-3 py-2.5 text-sm hover:bg-pri-soft/60 ${focus}`;
    const pill = (n: number) => (
        <span className="shrink-0 rounded-full bg-bad-soft px-2 py-0.5 text-xs font-bold text-bad">
            {t('{0} new', n)}
        </span>
    );
    const heading = 'px-3 pb-1 pt-3 text-xs font-semibold uppercase tracking-wide text-mute';

    return (
        <div ref={ref} className="sm:relative">
            <button
                type="button"
                aria-expanded={open}
                aria-controls={id}
                aria-label={label}
                title={label}
                onClick={() => setOpen(!open)}
                className={`relative grid size-9 place-items-center rounded-full ${focus} ${open ? 'bg-pri-soft text-pri' : 'text-mute hover:bg-pri-soft/60 hover:text-ink'}`}
            >
                <Icon name="bell" />
                {count > 0 && (
                    <span className="absolute -right-0.5 -top-0.5 grid h-4.5 min-w-4.5 place-items-center rounded-full bg-bad px-1 text-[10px] font-bold leading-none text-white">
                        {count > 99 ? '99+' : count}
                    </span>
                )}
            </button>
            {open && (
                <div
                    id={id}
                    className="card absolute inset-x-2 top-full z-50 mt-1 flex max-h-[75dvh] flex-col p-1.5 sm:inset-x-auto sm:right-0 sm:mt-2 sm:w-96"
                >
                    <div className="flex items-center justify-between gap-3 px-3 py-1.5">
                        <h2 className="font-semibold">{t('Notifications')}</h2>
                        {count > 0 && (
                            <button
                                type="button"
                                onClick={async () => changed(await send<BellData>('PUT', url))}
                                className={`rounded text-sm font-medium text-pri hover:underline ${focus}`}
                            >
                                {t('Mark all as read')}
                            </button>
                        )}
                    </div>
                    <div className="min-h-0 flex-1 overflow-y-auto">
                        {failed && (
                            <p role="alert" className="px-3 py-2 text-sm text-bad">
                                {t('That did not work. Check your internet and try again.')}
                            </p>
                        )}
                        {data ? (
                            data.messages.length > 0 ? (
                                <NotificationList messages={data.messages} onMark={mark} small />
                            ) : (
                                <p className="px-3 py-3 text-sm text-mute">{t('No notifications yet.')}</p>
                            )
                        ) : (
                            !failed && <p className="px-3 py-3 text-sm text-mute">{t('Loading…')}</p>
                        )}
                        {staff && alerts.length > 0 && (
                            <>
                                <h3 className={heading}>{t('Waiting for you')}</h3>
                                {alerts.map((a) => (
                                    <Link key={a.href} href={a.href} className={row}>
                                        <span className={a.new > 0 ? 'font-semibold' : ''}>
                                            {a.label} <span className="text-mute">({a.count})</span>
                                        </span>
                                        {a.new > 0 && pill(a.new)}
                                    </Link>
                                ))}
                            </>
                        )}
                    </div>
                    <div className="mt-1 border-t border-line pt-1">
                        {!staff && user.track && (
                            <Link href="/notices" className={row}>
                                {t('Notices')}
                                {notices > 0 && pill(notices)}
                            </Link>
                        )}
                        <Link href={staff ? '/admin/inbox' : '/inbox'} className={`${row} font-medium text-pri`}>
                            {t('See all notifications')}
                        </Link>
                    </div>
                </div>
            )}
        </div>
    );
}
