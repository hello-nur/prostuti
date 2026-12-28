import { Head, Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';
import AIQueue from '@/components/AIQueue';
import Bell from '@/components/Bell';
import ChatBubble from '@/components/ChatBubble';
import Flash from '@/components/Flash';
import { t } from '@/lib/lang';
import LoginAsBanner from '@/components/LoginAsBanner';
import Logo from '@/components/Logo';
import PageSkeleton, { useSlowVisit } from '@/components/PageSkeleton';
import { SiteFooter, SiteHeader } from '@/components/SiteChrome';
import { AccountMenu, ParentNav, SideMenu, TabBar, useHasMenu } from '@/components/SiteNav';
import { ThemeButton } from '@/components/ThemeSwitch';
import type { SharedProps } from '@/types';

export default function AppLayout({
    title,
    children,
    focus = false,
    wide = false,
}: {
    title: string;
    children: ReactNode;
    /** Hides the header, menu and footer, for a running test. */
    focus?: boolean;
    /** Uses the header's full width, for Home. */
    wide?: boolean;
}) {
    const { auth, site } = usePage<SharedProps>().props;
    const user = auth.user;
    const menu = useHasMenu();
    const slow = useSlowVisit();
    const width = wide ? 'max-w-6xl' : 'max-w-5xl';

    if (focus) {
        return (
            <div className="student min-h-dvh">
                <Head title={t('{0} · Prostuti', title)} />
                <LoginAsBanner />
                <main className="mx-auto max-w-3xl px-4 pb-10">{children}</main>
                <Flash />
            </div>
        );
    }

    // Visitors keep the public site's header and footer on the pages that are open to everyone.
    if (!user) {
        return (
            <div className="student flex min-h-dvh flex-col">
                <Head title={t('{0} · Prostuti', title)} />
                <SiteHeader />
                {site.notice && (
                    <p className="bg-warn-soft px-4 py-2 text-center text-sm text-warn print:hidden">{site.notice}</p>
                )}
                <main className={`mx-auto w-full flex-1 px-4 pt-6 pb-12 ${width}`}>
                    {slow ? <PageSkeleton /> : children}
                </main>
                <SiteFooter />
                <Flash />
            </div>
        );
    }

    return (
        <div className={`student min-h-dvh pb-[var(--tabbar)] lg:pb-0 print:pl-0 ${menu ? 'lg:pl-24' : ''}`}>
            <Head title={t('{0} · Prostuti', title)} />
            <LoginAsBanner />
            {site.notice && (
                <p className="bg-warn-soft px-4 py-2 text-center text-sm text-warn print:hidden">{site.notice}</p>
            )}
            <SideMenu />
            <header className="sticky top-(--banner) z-30 bg-bg/90 backdrop-blur short:static print:hidden">
                <div className={`mx-auto flex h-16 items-center gap-3 px-4 ${width}`}>
                    <Link href="/dashboard" aria-label={t('Prostuti home')} className="shrink-0">
                        <Logo />
                    </Link>
                    <ParentNav />
                    <div className="ml-auto flex items-center gap-1.5 sm:gap-2">
                        <ThemeButton className="grid size-10 place-items-center rounded-full border border-line bg-card text-mute outline-none hover:text-ink focus-visible:ring-2 focus-visible:ring-pri/40" />
                        <Bell />
                        <AccountMenu user={user} />
                    </div>
                </div>
            </header>
            <main className={`mx-auto px-4 pt-3 pb-8 ${width}`}>{slow ? <PageSkeleton /> : children}</main>
            <footer
                className={`mx-auto flex flex-wrap gap-x-4 gap-y-1 px-4 pb-8 text-xs text-mute print:hidden ${width}`}
            >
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
                {site.support_form && (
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
            <TabBar />
            <ChatBubble />
            <AIQueue />
            <Flash />
        </div>
    );
}
