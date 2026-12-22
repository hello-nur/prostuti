import { Head, Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';
import Flash from '@/components/Flash';
import { t } from '@/lib/lang';
import Logo from '@/components/Logo';
import { AccountMenu, DesktopNav, NoticeBell, TabBar } from '@/components/SiteNav';
import type { SharedProps } from '@/types';

export default function AppLayout({
    title,
    children,
    focus = false,
}: {
    title: string;
    children: ReactNode;
    /** Hides the header, menu and footer, for a running test. */
    focus?: boolean;
}) {
    const { auth, site } = usePage<SharedProps>().props;
    const user = auth.user;

    if (focus) {
        return (
            <div className="min-h-dvh">
                <Head title={t('{0} · Prostuti', title)} />
                <main className="mx-auto max-w-3xl px-4 pb-10">{children}</main>
                <Flash />
            </div>
        );
    }

    return (
        <div className="min-h-dvh pb-[var(--tabbar)] lg:pb-0">
            <Head title={t('{0} · Prostuti', title)} />
            {site.notice && (
                <p className="bg-warn-soft px-4 py-2 text-center text-sm text-warn print:hidden">{site.notice}</p>
            )}
            <header className="sticky top-0 z-40 border-b border-line bg-bg/90 backdrop-blur print:hidden">
                <div className="mx-auto flex h-14 max-w-6xl items-center gap-6 px-4">
                    <Link href="/dashboard" aria-label={t('Prostuti home')} className="shrink-0">
                        <Logo />
                    </Link>
                    {user && <DesktopNav />}
                    {user && (
                        <div className="ml-auto flex items-center gap-2">
                            <NoticeBell count={user.unread_inbox} href="/inbox" name={t('Inbox')} icon="mail" />
                            <NoticeBell count={user.unread_notices} />
                            <AccountMenu user={user} />
                        </div>
                    )}
                </div>
            </header>
            <main className="mx-auto max-w-5xl px-4 py-6">{children}</main>
            <footer className="mx-auto flex max-w-5xl flex-wrap gap-x-4 gap-y-1 px-4 pb-8 text-xs text-mute print:hidden">
                {(site.support_email || site.support_phone) && (
                    <span>
                        {t('Need help?')}{' '}
                        {site.support_phone && <a href={`tel:${site.support_phone}`}>{site.support_phone}</a>}
                        {site.support_phone && site.support_email && ' · '}
                        {site.support_email && <a href={`mailto:${site.support_email}`}>{site.support_email}</a>}
                    </span>
                )}
                <Link href="/help" className="hover:text-ink">
                    {t('Help')}
                </Link>
                {user && (
                    <Link
                        href={`/support?page=${encodeURIComponent(typeof window === 'undefined' ? '' : window.location.pathname)}`}
                        className="font-medium text-pri hover:underline"
                    >
                        {t('Report a problem')}
                    </Link>
                )}
                <Link href="/privacy" className="hover:text-ink">
                    {t('Privacy policy')}
                </Link>
                <Link href="/terms" className="hover:text-ink">
                    {t('Terms of use')}
                </Link>
            </footer>
            {user && <TabBar />}
            <Flash />
        </div>
    );
}
