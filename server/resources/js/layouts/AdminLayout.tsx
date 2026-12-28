import { siteName } from '@/lib/brand';
import { Head, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';
import AdminHeader from '@/components/AdminHeader';
import { AdminSideMenu, AdminTabBar, AdminTrail } from '@/components/AdminNav';
import ChatBubble from '@/components/ChatBubble';
import Flash from '@/components/Flash';
import LoginAsBanner from '@/components/LoginAsBanner';
import TeacherLayout from '@/layouts/TeacherLayout';
import type { SharedProps } from '@/types';

/**
 * Every admin page: the same menu, header and headings as the student pages, with the page's place above it. Someone who
 * only teaches keeps the teacher panel's menu around the few admin pages they use, such as the question editor.
 */
export default function AdminLayout({ title, children }: { title: string; children: ReactNode }) {
    const user = usePage<SharedProps>().props.auth.user;
    if (user?.only_teaches) return <TeacherLayout title={title}>{children}</TeacherLayout>;

    return (
        <div className="student min-h-dvh pb-[var(--tabbar)] lg:pb-0 lg:pl-24 print:p-0">
            <Head title={`${title} · ${siteName} admin`} />
            <LoginAsBanner />
            <AdminSideMenu />
            <AdminHeader />
            <main className="mx-auto max-w-6xl px-4 pt-3 pb-10 print:max-w-none print:p-0">
                <AdminTrail />
                {children}
            </main>
            <AdminTabBar />
            <ChatBubble />
            <Flash />
        </div>
    );
}
