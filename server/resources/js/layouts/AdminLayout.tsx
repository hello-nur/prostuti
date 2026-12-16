import { Head, Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';
import Flash from '@/components/Flash';
import Logo from '@/components/Logo';
import { roleText, type SharedProps } from '@/types';

export default function AdminLayout({ title, children }: { title: string; children: ReactNode }) {
    const user = usePage<SharedProps>().props.auth.user!;
    const { url } = usePage();
    const items = [
        { href: '/admin', label: 'Overview', show: true },
        { href: '/admin/questions?status=review', label: 'Review queue', show: user.can_review },
        { href: '/admin/questions', label: 'Questions', show: true },
        { href: '/admin/reports', label: 'Reports', show: user.can_review },
        { href: '/admin/ai', label: 'AI questions', show: user.can_review },
        { href: '/admin/imports/new', label: 'Import', show: user.can_manage_content },
        { href: '/admin/syllabus', label: 'Syllabus', show: user.can_manage_content },
        { href: '/admin/exams', label: 'Exams', show: user.can_manage_exams },
        { href: '/admin/results', label: 'Results', show: user.can_manage_exams },
        { href: '/admin/notices', label: 'Notices', show: user.can_manage_exams },
        { href: '/admin/students', label: 'Students', show: user.is_admin },
        { href: '/admin/staff', label: 'Staff', show: user.is_admin },
        { href: '/admin/settings', label: 'Settings', show: user.is_admin },
        { href: '/admin/audit', label: 'Audit log', show: user.is_admin },
    ].filter((i) => i.show);
    const active = (href: string) => {
        if (href === '/admin') return url === '/admin';
        if (href.includes('status=review')) return url.includes('status=review');
        return url.startsWith(href.split('?')[0]) && !url.includes('status=review');
    };

    return (
        <div className="min-h-dvh lg:grid lg:grid-cols-[230px_1fr]">
            <Head title={`${title} · Prostuti admin`} />
            <aside className="border-b border-line bg-card lg:sticky lg:top-0 lg:h-dvh lg:self-start lg:overflow-y-auto lg:border-r lg:border-b-0">
                <div className="flex items-center justify-between p-4">
                    <Link href="/admin">
                        <Logo />
                    </Link>
                </div>
                <nav className="flex gap-1 overflow-x-auto px-3 pb-3 lg:flex-col lg:overflow-visible">
                    {items.map((i) => (
                        <Link
                            key={i.href}
                            href={i.href}
                            className={`shrink-0 rounded-lg px-3 py-2 text-sm font-medium ${
                                active(i.href) ? 'bg-pri-soft text-pri' : 'text-mute hover:text-ink'
                            }`}
                        >
                            {i.label}
                        </Link>
                    ))}
                    <Link
                        href="/two-factor"
                        className="shrink-0 rounded-lg px-3 py-2 text-sm text-mute hover:text-ink lg:mt-4"
                    >
                        {user.has_two_factor ? 'Two-factor: on' : 'Set up two-factor'}
                    </Link>
                    <Link href="/password" className="shrink-0 rounded-lg px-3 py-2 text-sm text-mute hover:text-ink">
                        {user.has_password ? 'Change password' : 'Add a password'}
                    </Link>
                    <Link
                        href={user.track ? '/dashboard' : '/profile'}
                        className="shrink-0 rounded-lg px-3 py-2 text-sm text-mute hover:text-ink"
                    >
                        ← Student site
                    </Link>
                </nav>
                <p className="hidden px-6 pb-6 text-xs text-mute lg:block">
                    Signed in as {user.name} ({roleText[user.role]})
                </p>
            </aside>
            <main className="min-w-0 p-4 lg:p-8">{children}</main>
            <Flash />
        </div>
    );
}
