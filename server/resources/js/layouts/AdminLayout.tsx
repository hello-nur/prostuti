import { Head } from '@inertiajs/react';
import type { ReactNode } from 'react';
import AdminHeader from '@/components/AdminHeader';
import { AdminSideMenu, AdminTabBar, AdminTrail } from '@/components/AdminNav';
import Flash from '@/components/Flash';

/** Every admin page: the same menu, header and headings as the student pages, with the page's place above it. */
export default function AdminLayout({ title, children }: { title: string; children: ReactNode }) {
    return (
        <div className="student min-h-dvh pb-[var(--tabbar)] lg:pb-0 lg:pl-24 print:p-0">
            <Head title={`${title} · Prostuti admin`} />
            <AdminSideMenu />
            <AdminHeader />
            <main className="mx-auto max-w-6xl px-4 pt-3 pb-10 print:max-w-none print:p-0">
                <AdminTrail />
                {children}
            </main>
            <AdminTabBar />
            <Flash />
        </div>
    );
}
