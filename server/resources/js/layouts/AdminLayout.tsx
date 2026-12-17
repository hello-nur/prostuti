import { Head, Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';
import AdminHeader from '@/components/AdminHeader';
import Flash from '@/components/Flash';
import Logo from '@/components/Logo';
import Icon, { type IconName } from '@/components/Icon';
import type { SharedProps } from '@/types';

type MenuItem = { href: string; label: string; icon: IconName; show: boolean };

export default function AdminLayout({ title, children }: { title: string; children: ReactNode }) {
    const user = usePage<SharedProps>().props.auth.user!;
    const { url } = usePage();
    const items: MenuItem[] = [
        { href: '/admin', label: 'Overview', icon: 'home', show: true },
        { href: '/admin/questions?status=review', label: 'Review queue', icon: 'check', show: user.can_review },
        { href: '/admin/questions', label: 'Questions', icon: 'book', show: true },
        { href: '/admin/reports', label: 'Reports', icon: 'chart', show: user.can_review },
        { href: '/admin/ai', label: 'AI questions', icon: 'sparkles', show: user.can_review },
        { href: '/admin/saved', label: 'Saved questions', icon: 'bookmark', show: user.can_review },
        { href: '/admin/imports/new', label: 'Import', icon: 'upload', show: user.can_manage_content },
        { href: '/admin/syllabus', label: 'Syllabus', icon: 'book', show: user.can_manage_content },
        { href: '/admin/exams', label: 'Exams', icon: 'calendar', show: user.can_manage_exams },
        { href: '/admin/results', label: 'Results', icon: 'award', show: user.can_manage_exams },
        { href: '/admin/notices', label: 'Notices', icon: 'megaphone', show: user.can_manage_exams },
        { href: '/admin/students', label: 'Students', icon: 'user', show: user.is_admin },
        { href: '/admin/staff', label: 'Staff', icon: 'user', show: user.is_admin },
        { href: '/admin/settings', label: 'Settings', icon: 'lock', show: user.is_admin },
        { href: '/admin/audit', label: 'Audit log', icon: 'check', show: user.is_admin },
    ].filter((i): i is MenuItem => i.show);

    const active = (href: string) => {
        if (href === '/admin') return url === '/admin';
        if (href.includes('status=review')) return url.includes('status=review');
        return url.startsWith(href.split('?')[0]) && !url.includes('status=review');
    };

    return (
        <div className="min-h-dvh lg:grid lg:grid-cols-[240px_1fr] print:block">
            <Head title={`${title} · Prostuti admin`} />
            <aside className="print:hidden border-b border-line bg-card lg:sticky lg:top-0 lg:h-dvh lg:self-start lg:overflow-y-auto lg:border-r lg:border-b-0">
                <div className="flex items-center gap-2 p-5">
                    <Link href="/admin" className="flex items-center gap-2">
                        <Logo className="text-sm" />
                    </Link>
                </div>
                <nav className="px-2 pb-4 lg:flex-col lg:overflow-visible gap-0.5">
                    {items.map((i) => {
                        const isActive = active(i.href);
                        return (
                            <Link
                                key={i.href}
                                href={i.href}
                                className={`flex items-center gap-2.5 shrink-0 rounded-xl px-3 py-2.5 text-sm font-medium transition-colors ${
                                    isActive ? 'bg-pri-soft text-pri' : 'text-mute hover:bg-pri-soft/60 hover:text-ink'
                                }`}
                            >
                                <Icon
                                    name={i.icon}
                                    className={`size-5 shrink-0 ${isActive ? 'text-pri' : 'text-mute'}`}
                                />
                                {i.label}
                            </Link>
                        );
                    })}
                </nav>
            </aside>
            <div className="min-w-0">
                <AdminHeader />
                <main className="p-4 lg:p-8 print:p-0">{children}</main>
            </div>
            <Flash />
        </div>
    );
}
