import { Head, Link, usePage } from '@inertiajs/react';
import { useState } from 'react';
import type { ReactNode } from 'react';
import AdminHeader from '@/components/AdminHeader';
import Flash from '@/components/Flash';
import Logo from '@/components/Logo';
import Icon from '@/components/Icon';
import { type AdminCategory, adminMenu, findPages } from '@/lib/adminMenu';
import type { SharedProps } from '@/types';

export default function AdminLayout({ title, children }: { title: string; children: ReactNode }) {
    const user = usePage<SharedProps>().props.auth.user!;
    const { url } = usePage();
    const [collapsed, setCollapsed] = useState<Record<string, boolean>>({});
    const [search, setSearch] = useState('');
    const categoryItems = adminMenu(user);
    const found = findPages(categoryItems, search);

    const active = (href: string) => {
        if (!href) return false;
        const path = url.split('?')[0];
        if (href === '/admin') return path === '/admin';
        return path === href || path.startsWith(href + '/');
    };

    const isCategoryActive = (category: AdminCategory) => category.items.some((i) => active(i.href));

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
                        <span className="flex-1 truncate">Dashboard</span>
                        <span className="text-xs font-medium opacity-70">ড্যাশবোর্ড</span>
                    </Link>
                    <Link
                        href="/admin/menu"
                        className={`mt-1 flex w-full items-center gap-3 rounded-xl px-3 py-3 text-sm font-medium transition-colors ${
                            active('/admin/menu')
                                ? 'bg-pri text-pri-ink shadow-sm'
                                : 'text-mute hover:bg-pri-soft hover:text-pri'
                        }`}
                    >
                        <Icon name="grid" className="size-5 shrink-0" />
                        <span className="flex-1 truncate">All pages</span>
                        <span className="text-xs font-medium opacity-70">সব পাতা</span>
                    </Link>
                    <input
                        type="search"
                        value={search}
                        onChange={(e) => setSearch(e.target.value)}
                        placeholder="Find a page · পাতা খুঁজুন"
                        aria-label="Find an admin page"
                        className="field my-2 h-9 w-full text-sm"
                    />
                    {search.trim() !== '' && (
                        <div className="space-y-0.5 pb-2">
                            {found.length === 0 && <p className="px-3 py-2 text-sm text-mute">No page found.</p>}
                            {found.map((i) => (
                                <Link
                                    key={i.href}
                                    href={i.href}
                                    className="flex items-start gap-3 rounded-xl px-3 py-2 text-sm hover:bg-pri-soft/60"
                                >
                                    <Icon name={i.icon} className="mt-0.5 size-4 shrink-0 text-mute" />
                                    <span>
                                        {i.label}
                                        <span className="block text-xs text-mute">{i.hint}</span>
                                    </span>
                                </Link>
                            ))}
                        </div>
                    )}

                    {/* Collapsible categories; the search results take their place */}
                    {(search.trim() ? [] : categoryItems).map((category) => {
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
                                                    title={i.hint}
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
