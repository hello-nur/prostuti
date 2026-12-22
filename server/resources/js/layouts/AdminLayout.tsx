import { Head, Link, usePage } from '@inertiajs/react';
import { useState } from 'react';
import type { ReactNode } from 'react';
import AdminHeader from '@/components/AdminHeader';
import Flash from '@/components/Flash';
import Logo from '@/components/Logo';
import Icon, { type IconName } from '@/components/Icon';
import { can, type SharedProps } from '@/types';

type MenuItem = { href: string; label: string; icon: IconName; show: boolean };

type MenuCategory = {
    key: string;
    label: string;
    labelBn: string;
    icon: IconName;
    items: MenuItem[];
    collapsed: boolean;
};

export default function AdminLayout({ title, children }: { title: string; children: ReactNode }) {
    const user = usePage<SharedProps>().props.auth.user!;
    const { url } = usePage();
    const has = (permission: string) => can(user, permission);
    const [collapsed, setCollapsed] = useState<Record<string, boolean>>({});

    const dashboard: MenuCategory = {
        key: 'dashboard',
        label: 'Dashboard',
        labelBn: 'ড্যাশবোর্ড',
        icon: 'home',
        items: [{ href: '/admin', label: 'Home', icon: 'home', show: true }],
        collapsed: false,
    };

    const categories = [
        {
            key: 'content',
            label: 'Content',
            labelBn: 'কনটেন্ট',
            icon: 'book',
            items: [
                { href: '/admin/review', label: 'Review queue', icon: 'check', show: has('questions.publish') },
                { href: '/admin/quality', label: 'Quality check', icon: 'award', show: has('questions.publish') },
                {
                    href: '/admin/questions',
                    label: 'Questions',
                    icon: 'book',
                    show: has('questions.view') || has('questions.edit'),
                },
                { href: '/admin/ai', label: 'AI questions', icon: 'sparkles', show: has('ai.drafts') },
                { href: '/admin/saved', label: 'Saved questions', icon: 'bookmark', show: has('ai.drafts') },
                { href: '/admin/imports/new', label: 'Import', icon: 'upload', show: has('questions.import') },
                {
                    href: '/admin/paper-imports/new',
                    label: 'Past paper import',
                    icon: 'upload',
                    show: has('questions.import'),
                },
                {
                    href: '/admin/question-papers',
                    label: 'Board papers',
                    icon: 'book',
                    show: has('questions.import') || has('questions.publish'),
                },
                { href: '/admin/syllabus', label: 'Syllabus', icon: 'book', show: has('syllabus.edit') },
                {
                    href: '/admin/curriculum',
                    label: 'Curriculum versions',
                    icon: 'calendar',
                    show: has('syllabus.edit'),
                },
                {
                    href: '/admin/adaptive',
                    label: 'Adaptive difficulty',
                    icon: 'chart',
                    show: has('questions.publish') || has('adaptive.manage'),
                },
            ],
        },
        {
            key: 'exams',
            label: 'Exams',
            labelBn: 'পরীক্ষা',
            icon: 'calendar',
            items: [
                { href: '/admin/exams', label: 'Exams', icon: 'calendar', show: has('exams.manage') },
                { href: '/admin/routines', label: 'Exam routines', icon: 'calendar', show: has('exams.manage') },
                { href: '/admin/mock-templates', label: 'Mock templates', icon: 'timer', show: has('syllabus.edit') },
                {
                    href: '/admin/current-affairs',
                    label: 'Current affairs',
                    icon: 'megaphone',
                    show: has('syllabus.edit'),
                },
            ],
        },
        {
            key: 'results',
            label: 'Results',
            labelBn: 'ফলাফল',
            icon: 'award',
            items: [
                { href: '/admin/results', label: 'Results', icon: 'award', show: has('results.manage') },
                { href: '/admin/coverage', label: 'Coverage', icon: 'chart', show: has('questions.view') },
                { href: '/admin/success', label: 'Success measures', icon: 'chart', show: has('analytics.view') },
                { href: '/admin/costs', label: 'Costs and sponsors', icon: 'chart', show: has('analytics.view') },
            ],
        },
        {
            key: 'communication',
            label: 'Communication',
            labelBn: 'যোগাযোগ',
            icon: 'megaphone',
            items: [
                { href: '/admin/notices', label: 'Notices', icon: 'megaphone', show: has('notices.manage') },
                { href: '/admin/tickets', label: 'Problem reports', icon: 'chat', show: has('support.handle') },
                {
                    href: '/admin/board',
                    label: 'Ask a teacher',
                    icon: 'chat',
                    show: has('support.handle') || has('classes.teach'),
                },
                { href: '/admin/circulars', label: 'Circulars', icon: 'calendar', show: has('circulars.manage') },
                { href: '/admin/help-articles', label: 'Help articles', icon: 'book', show: has('help.manage') },
                { href: '/admin/campaigns', label: 'Campaigns', icon: 'megaphone', show: has('notices.manage') },
                { href: '/admin/notifications', label: 'Notifications', icon: 'bell', show: has('notices.manage') },
            ],
        },
        {
            key: 'people',
            label: 'People',
            labelBn: 'লোক',
            icon: 'user',
            items: [
                {
                    href: '/admin/users',
                    label: 'Users',
                    icon: 'user',
                    show: has('students.view') || has('staff.manage'),
                },
                {
                    href: '/admin/student-profile-changes',
                    label: 'Study change requests',
                    icon: 'book',
                    show: has('students.edit'),
                },
                { href: '/admin/teachers', label: 'Teachers', icon: 'user', show: has('teachers.approve') },
                {
                    href: '/admin/classes',
                    label: 'Classes',
                    icon: 'book',
                    show: has('classes.teach') || has('teachers.approve'),
                },
                { href: '/admin/schools', label: 'Schools', icon: 'book', show: has('schools.manage') },
                { href: '/admin/study-groups', label: 'Community', icon: 'user', show: has('students.edit') },
                { href: '/admin/roles', label: 'Roles', icon: 'lock', show: has('roles.manage') },
            ],
        },
        {
            key: 'cq',
            label: 'Creative questions',
            labelBn: 'সৃজনশীল প্রশ্ন',
            icon: 'pen',
            items: [
                { href: '/admin/cq-answers', label: 'Written answers', icon: 'pen', show: has('classes.teach') },
                { href: '/admin/cq-marking', label: 'Answer marking', icon: 'pen', show: has('ai.settings') },
            ],
        },
        {
            key: 'quests',
            label: 'Quests and badges',
            labelBn: 'কোয়েস্ট ও ব্যাজ',
            icon: 'award',
            items: [{ href: '/admin/quests', label: 'Quests and badges', icon: 'award', show: has('quests.manage') }],
        },
        {
            key: 'system',
            label: 'System',
            labelBn: 'সিস্টেম',
            icon: 'lock',
            items: [
                { href: '/admin/settings', label: 'Settings', icon: 'lock', show: has('settings.edit') },
                { href: '/admin/study-settings', label: 'Study settings', icon: 'timer', show: has('settings.edit') },
                { href: '/admin/leagues', label: 'Leagues', icon: 'award', show: has('settings.edit') },
                { href: '/admin/public-pages', label: 'Public pages', icon: 'book', show: has('settings.edit') },
                { href: '/admin/parents', label: 'Parents', icon: 'user', show: has('settings.edit') },
                { href: '/admin/app', label: 'Android app', icon: 'upload', show: has('settings.edit') },
                { href: '/admin/audit', label: 'Audit log', icon: 'check', show: has('audit.view') },
            ],
        },
    ].map((c) => ({
        ...c,
        collapsed: true,
        items: c.items.filter((i): i is MenuItem => i.show),
    })) as MenuCategory[];

    const categoryItems = categories.filter((c) => c.items.length > 0);

    const active = (href: string) => {
        if (!href) return false;
        if (href === '/admin') return url === '/admin';
        return url.startsWith(href.split('?')[0]);
    };

    const isCategoryActive = (category: MenuCategory) => category.items.some((i) => active(i.href));

    const toggleCategory = (key: string) => {
        setCollapsed((prev) => {
            const next: Record<string, boolean> = {};
            const wasOpen = !prev[key];

            for (const c of categoryItems) {
                next[c.key] = true;
            }

            if (!wasOpen) {
                next[key] = false;
            }

            return next;
        });
    };

    const isDashboardActive = active('/admin');

    return (
        <div className="min-h-dvh lg:grid lg:grid-cols-[240px_1fr] print:block">
            <Head title={`${title} · Prostuti admin`} />
            <aside className="print:hidden border-r border-line bg-card lg:sticky lg:top-0 lg:h-dvh lg:self-start lg:overflow-y-auto">
                <div className="flex items-center gap-2 p-5 border-b border-line">
                    <Link href="/admin" className="flex items-center gap-2">
                        <Logo className="text-sm" />
                    </Link>
                </div>
                <nav className="px-2 pb-6 lg:flex-col lg:overflow-visible">
                    {/* Dashboard — always visible standalone, never a child */}
                    <Link
                        href="/admin"
                        className={`flex w-full items-center gap-3 rounded-xl px-3 py-3 text-sm font-medium transition-colors ${
                            isDashboardActive
                                ? 'bg-pri text-pri-ink shadow-sm'
                                : 'text-mute hover:bg-pri-soft hover:text-pri'
                        }`}
                    >
                        <Icon
                            name="home"
                            className={`size-5 shrink-0 ${isDashboardActive ? 'text-pri-ink' : 'text-mute'}`}
                        />
                        <span className="flex-1 truncate">{dashboard.label}</span>
                        <span className="text-xs font-medium text-mute">{dashboard.labelBn}</span>
                    </Link>

                    {/* Collapsible categories */}
                    {categoryItems.map((category) => {
                        const isCatCollapsed = collapsed[category.key] ?? true;
                        const catActive = isCategoryActive(category);
                        const showItems = !isCatCollapsed || catActive;
                        return (
                            <div key={category.key} className="my-1">
                                <button
                                    type="button"
                                    onClick={() => toggleCategory(category.key)}
                                    className={`flex w-full items-center gap-3 rounded-xl px-3 py-2.5 text-sm font-medium transition-all ${
                                        catActive || showItems
                                            ? 'bg-pri-soft text-pri shadow-sm'
                                            : 'text-mute hover:bg-pri-soft/50 hover:text-pri'
                                    }`}
                                >
                                    <Icon
                                        name={category.icon}
                                        className={`size-5 shrink-0 ${catActive || showItems ? 'text-pri' : 'text-mute'}`}
                                    />
                                    <span className="flex-1 truncate">{category.label}</span>
                                    <span className="text-xs font-medium opacity-60">{category.labelBn}</span>
                                    <Icon
                                        name="chevron"
                                        className={`size-4 shrink-0 text-mute transition-transform duration-200 ${
                                            isCatCollapsed && !catActive ? '' : 'rotate-180'
                                        }`}
                                    />
                                </button>
                                {showItems && (
                                    <div className="ml-10 space-y-0.5 py-1">
                                        {category.items.map((i) => {
                                            const isActive = active(i.href);
                                            return (
                                                <Link
                                                    key={i.href}
                                                    href={i.href}
                                                    className={`flex items-center gap-3 rounded-xl px-3 py-2.5 text-sm transition-all ${
                                                        isActive
                                                            ? 'bg-pri text-pri-ink shadow-sm'
                                                            : 'text-mute hover:bg-pri-soft/40 hover:text-pri'
                                                    }`}
                                                >
                                                    <Icon
                                                        name={i.icon}
                                                        className={`size-4 shrink-0 ${isActive ? 'text-pri-ink' : 'text-mute'}`}
                                                    />
                                                    <span className="flex-1 truncate">{i.label}</span>
                                                </Link>
                                            );
                                        })}
                                    </div>
                                )}
                            </div>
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
