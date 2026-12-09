import { Head, Link, router, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';
import Flash from '@/components/Flash';
import Logo from '@/components/Logo';
import type { SharedProps } from '@/types';

const allLinks = [
    { href: '/dashboard', label: 'Home' },
    { href: '/tests/new', label: 'Mock test' },
    { href: '/bank', label: 'Board questions' },
    { href: '/creative', label: 'Creative' },
    { href: '/ai-practice', label: 'AI practice', ai: true },
    { href: '/tutor', label: 'Tutor', ai: true },
    { href: '/bookmarks', label: 'Saved' },
    { href: '/progress', label: 'Progress' },
    { href: '/tests', label: 'My tests' },
];

export default function AppLayout({ title, children }: { title: string; children: ReactNode }) {
    const { auth, site, studyAI } = usePage<SharedProps>().props;
    const { url } = usePage();
    const user = auth.user;
    const links = allLinks.filter((l) => !l.ai || studyAI);

    return (
        <div className="min-h-dvh">
            <Head title={`${title} · Prostuti`} />
            {site.notice && (
                <p className="bg-warn-soft px-4 py-2 text-center text-sm text-warn print:hidden">{site.notice}</p>
            )}
            <header className="sticky top-0 z-40 border-b border-line bg-bg/90 backdrop-blur print:hidden">
                <div className="mx-auto flex max-w-6xl items-center gap-4 px-4 py-3">
                    <Link href="/dashboard" aria-label="Prostuti home">
                        <Logo />
                    </Link>
                    <nav className="ml-2 hidden items-center gap-1 lg:flex">
                        {links.map((l) => (
                            <Link
                                key={l.href}
                                href={l.href}
                                className={`rounded-lg px-3 py-1.5 text-sm font-medium ${
                                    url.split('?')[0] === l.href ? 'bg-pri-soft text-pri' : 'text-mute hover:text-ink'
                                }`}
                            >
                                {l.label}
                            </Link>
                        ))}
                        {user?.is_staff && (
                            <Link
                                href="/admin"
                                className="rounded-lg px-3 py-1.5 text-sm font-medium text-warn hover:underline"
                            >
                                Admin
                            </Link>
                        )}
                    </nav>
                    {user && (
                        <div className="ml-auto flex items-center gap-3">
                            <Link href="/profile" className="flex items-center gap-2 text-sm text-mute hover:text-ink">
                                {user.avatar ? (
                                    <img
                                        src={user.avatar}
                                        alt=""
                                        className="size-8 rounded-full"
                                        referrerPolicy="no-referrer"
                                    />
                                ) : (
                                    <span className="grid size-8 place-items-center rounded-full bg-pri-soft font-semibold text-pri">
                                        {user.name.slice(0, 1)}
                                    </span>
                                )}
                                <span className="hidden md:inline">{user.name}</span>
                            </Link>
                            <button className="text-sm text-mute hover:text-bad" onClick={() => router.post('/logout')}>
                                Sign out
                            </button>
                        </div>
                    )}
                </div>
                <nav className="mx-auto flex max-w-6xl gap-1 overflow-x-auto px-4 pb-2 lg:hidden">
                    {links.map((l) => (
                        <Link
                            key={l.href}
                            href={l.href}
                            className={`shrink-0 rounded-lg px-3 py-1.5 text-sm font-medium ${
                                url.split('?')[0] === l.href ? 'bg-pri-soft text-pri' : 'text-mute'
                            }`}
                        >
                            {l.label}
                        </Link>
                    ))}
                    {user?.is_staff && (
                        <Link href="/admin" className="shrink-0 rounded-lg px-3 py-1.5 text-sm font-medium text-warn">
                            Admin
                        </Link>
                    )}
                </nav>
            </header>
            <main className="mx-auto max-w-5xl px-4 py-6">{children}</main>
            {(site.support_email || site.support_phone) && (
                <footer className="mx-auto max-w-5xl px-4 pb-8 text-xs text-mute print:hidden">
                    Need help? {site.support_phone && <a href={`tel:${site.support_phone}`}>{site.support_phone}</a>}
                    {site.support_phone && site.support_email && ' · '}
                    {site.support_email && <a href={`mailto:${site.support_email}`}>{site.support_email}</a>}
                </footer>
            )}
            <Flash />
        </div>
    );
}
