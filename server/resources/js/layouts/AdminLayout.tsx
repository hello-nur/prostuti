import { Head, Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';
import AdminHeader from '@/components/AdminHeader';
import Flash from '@/components/Flash';
import Logo from '@/components/Logo';
import Icon, { type IconName } from '@/components/Icon';
import { can, type SharedProps } from '@/types';

type MenuItem = { href: string; label: string; icon: IconName; show: boolean };

export default function AdminLayout({ title, children }: { title: string; children: ReactNode }) {
    const user = usePage<SharedProps>().props.auth.user!;
    const { url } = usePage();
    const has = (permission: string) => can(user, permission);
    const items: MenuItem[] = [
        { href: '/admin', label: 'Overview', icon: 'home', show: true },
        { href: '/admin/review', label: 'Review queue', icon: 'check', show: has('questions.publish') },
        { href: '/admin/quality', label: 'Quality check', icon: 'award', show: has('questions.publish') },
        {
            href: '/admin/questions',
            label: 'Questions',
            icon: 'book',
            show: has('questions.view') || has('questions.edit'),
        },
        { href: '/admin/reports', label: 'Reports', icon: 'chart', show: has('reports.handle') },
        { href: '/admin/ai', label: 'AI questions', icon: 'sparkles', show: has('ai.drafts') },
        { href: '/admin/saved', label: 'Saved questions', icon: 'bookmark', show: has('ai.drafts') },
        { href: '/admin/imports/new', label: 'Import', icon: 'upload', show: has('questions.import') },
        {
            href: '/admin/paper-imports/new',
            label: 'Past paper import',
            icon: 'upload',
            show: has('questions.import'),
        },
        { href: '/admin/syllabus', label: 'Syllabus', icon: 'book', show: has('syllabus.edit') },
        { href: '/admin/curriculum', label: 'Curriculum versions', icon: 'calendar', show: has('syllabus.edit') },
        { href: '/admin/mock-templates', label: 'Mock templates', icon: 'timer', show: has('syllabus.edit') },
        { href: '/admin/current-affairs', label: 'Current affairs', icon: 'megaphone', show: has('syllabus.edit') },
        { href: '/admin/coverage', label: 'Coverage', icon: 'chart', show: has('questions.view') },
        {
            href: '/admin/adaptive',
            label: 'Adaptive difficulty',
            icon: 'chart',
            show: has('questions.publish') || has('adaptive.manage'),
        },
        { href: '/admin/success', label: 'Success measures', icon: 'chart', show: has('analytics.view') },
        { href: '/admin/costs', label: 'Costs and sponsors', icon: 'chart', show: has('analytics.view') },
        { href: '/admin/exams', label: 'Exams', icon: 'calendar', show: has('exams.manage') },
        { href: '/admin/routines', label: 'Exam routines', icon: 'calendar', show: has('exams.manage') },
        { href: '/admin/results', label: 'Results', icon: 'award', show: has('results.manage') },
        { href: '/admin/notices', label: 'Notices', icon: 'megaphone', show: has('notices.manage') },
        { href: '/admin/tickets', label: 'Problem reports', icon: 'chat', show: has('support.handle') },
        {
            href: '/admin/board',
            label: 'Ask a teacher',
            icon: 'chat',
            show: has('support.handle') || has('classes.teach'),
        },
        { href: '/admin/help-articles', label: 'Help articles', icon: 'book', show: has('help.manage') },
        { href: '/admin/quests', label: 'Quests and badges', icon: 'award', show: has('quests.manage') },
        { href: '/admin/users', label: 'Users', icon: 'user', show: has('students.view') || has('staff.manage') },
        {
            href: '/admin/classes',
            label: 'Classes',
            icon: 'book',
            show: has('classes.teach') || has('teachers.approve'),
        },
        { href: '/admin/circulars', label: 'Circulars', icon: 'calendar', show: has('circulars.manage') },
        { href: '/admin/campaigns', label: 'Campaigns', icon: 'megaphone', show: has('notices.manage') },
        { href: '/admin/notifications', label: 'Notifications', icon: 'bell', show: has('notices.manage') },
        { href: '/admin/cq-answers', label: 'Written answers', icon: 'pen', show: has('classes.teach') },
        { href: '/admin/cq-marking', label: 'Answer marking', icon: 'pen', show: has('ai.settings') },
        { href: '/admin/teachers', label: 'Teachers', icon: 'user', show: has('teachers.approve') },
        { href: '/admin/schools', label: 'Schools', icon: 'book', show: has('schools.manage') },
        { href: '/admin/study-groups', label: 'Community', icon: 'user', show: has('students.edit') },
        { href: '/admin/roles', label: 'Roles', icon: 'lock', show: has('roles.manage') },
        { href: '/admin/settings', label: 'Settings', icon: 'lock', show: has('settings.edit') },
        { href: '/admin/study-settings', label: 'Study settings', icon: 'timer', show: has('settings.edit') },
        { href: '/admin/leagues', label: 'Leagues', icon: 'award', show: has('settings.edit') },
        { href: '/admin/public-pages', label: 'Public pages', icon: 'book', show: has('settings.edit') },
        { href: '/admin/parents', label: 'Parents', icon: 'user', show: has('settings.edit') },
        { href: '/admin/app', label: 'Android app', icon: 'upload', show: has('settings.edit') },
        { href: '/admin/audit', label: 'Audit log', icon: 'check', show: has('audit.view') },
    ].filter((i): i is MenuItem => i.show);

    const active = (href: string) => {
        if (href === '/admin') return url === '/admin';
        return url.startsWith(href.split('?')[0]);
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
