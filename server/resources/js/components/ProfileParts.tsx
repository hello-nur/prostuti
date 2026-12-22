import { Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';
import Icon from '@/components/Icon';
import { t } from '@/lib/lang';

const tabs = [
    { href: '/profile', icon: 'user', label: t('Profile') },
    { href: '/profile/class', icon: 'book', label: t('Class and group') },
] as const;

/** Switches between the profile page and the class and group page. */
export function ProfileTabs() {
    const path = usePage().url.split(/[?#]/)[0];

    return (
        <nav className="mb-6 flex gap-1 overflow-x-auto border-b border-line" aria-label={t('Profile pages')}>
            {tabs.map((tab) => {
                const on = path === tab.href;
                return (
                    <Link
                        key={tab.href}
                        href={tab.href}
                        aria-current={on ? 'page' : undefined}
                        className={`relative flex shrink-0 items-center gap-2 px-3.5 pt-1 pb-3 text-sm font-medium transition-colors ${
                            on ? 'text-pri' : 'text-mute hover:text-ink'
                        }`}
                    >
                        <Icon name={tab.icon} className="size-4" />
                        {tab.label}
                        {on && <span className="absolute inset-x-2 bottom-0 h-0.5 rounded-full bg-pri" />}
                    </Link>
                );
            })}
        </nav>
    );
}

export function Field({
    id,
    label,
    optional,
    error,
    wide,
    children,
}: {
    id: string;
    label: string;
    optional?: boolean;
    error?: string;
    wide?: boolean;
    children: ReactNode;
}) {
    return (
        <div className={wide ? 'sm:col-span-2' : ''}>
            <label className="label" htmlFor={id}>
                {label} {optional && <span className="font-normal text-mute">{t('(optional)')}</span>}
            </label>
            {children}
            {error && <p className="mt-1 text-sm text-bad">{error}</p>}
        </div>
    );
}

// "Primary (Class 1–5)" reads well in the panel and "Bangla (Class 3)" in a subject list, but a tab or a small label
// only needs the first part.
export function shortName(name: string) {
    return name.replace(/\s*\(.*\)\s*$/, '');
}
