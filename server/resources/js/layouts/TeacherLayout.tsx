import { Head, Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';
import Bell from '@/components/Bell';
import ChatBubble from '@/components/ChatBubble';
import Flash from '@/components/Flash';
import Icon from '@/components/Icon';
import LoginAsBanner from '@/components/LoginAsBanner';
import Logo from '@/components/Logo';
import { AccountMenu, focus } from '@/components/SiteNav';
import { TeacherSideMenu, TeacherTabBar } from '@/components/TeacherNav';
import { ThemeButton } from '@/components/ThemeSwitch';
import { t } from '@/lib/lang';
import type { SharedProps } from '@/types';

/** Every teacher page: six places in the menu, the page's own way back, and nothing else around it. */
export default function TeacherLayout({
    title,
    back,
    children,
}: {
    title: string;
    /** The page this one opened from. */
    back?: { href: string; label: string };
    children: ReactNode;
}) {
    const user = usePage<SharedProps>().props.auth.user!;

    return (
        <div className="student min-h-dvh pb-[var(--tabbar)] lg:pb-0 lg:pl-24 print:p-0">
            <Head title={t('{0} · Prostuti', title)} />
            <LoginAsBanner />
            <TeacherSideMenu />
            <header className="sticky top-(--banner) z-30 bg-bg/90 backdrop-blur print:hidden">
                <div className="mx-auto flex h-16 max-w-5xl items-center gap-3 px-4">
                    <Link href="/teacher" aria-label={t('Teacher panel')} className="shrink-0">
                        <Logo />
                    </Link>
                    <span className="chip hidden bg-pri-soft text-pri sm:inline-flex">{t('Teacher panel')}</span>
                    <div className="ml-auto flex items-center gap-1.5 sm:gap-2">
                        <ThemeButton className="grid size-10 place-items-center rounded-full border border-line bg-card text-mute outline-none hover:text-ink focus-visible:ring-2 focus-visible:ring-pri/40" />
                        <Bell />
                        <AccountMenu user={user} />
                    </div>
                </div>
            </header>
            <main className="mx-auto max-w-5xl px-4 pt-3 pb-10 print:max-w-none print:p-0">
                {back && (
                    <Link
                        href={back.href}
                        className={`mb-3 inline-flex items-center gap-1.5 rounded text-sm print:hidden font-semibold text-pri hover:underline ${focus}`}
                    >
                        <Icon name="arrow" className="size-4 rotate-180" />
                        {back.label}
                    </Link>
                )}
                {children}
            </main>
            <TeacherTabBar />
            <ChatBubble />
            <Flash />
        </div>
    );
}
