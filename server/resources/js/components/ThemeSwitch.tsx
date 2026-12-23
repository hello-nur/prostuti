import { router, usePage } from '@inertiajs/react';
import { useEffect, useState } from 'react';
import Icon from '@/components/Icon';
import { t } from '@/lib/lang';
import type { SharedProps } from '@/types';

type Theme = SharedProps['theme'];

const phoneIsDark = '(prefers-color-scheme: dark)';

/** Shows the theme at once, then saves it on the account and in this browser. */
function choose(theme: Theme) {
    document.documentElement.dataset.theme = theme;
    router.put('/theme', { theme }, { preserveScroll: true, preserveState: true });
}

/** Whether the page is dark now, which for auto depends on the phone or computer. */
function useDark() {
    const { theme } = usePage<SharedProps>().props;
    const [phone, setPhone] = useState(false);
    useEffect(() => {
        const query = window.matchMedia(phoneIsDark);
        const read = () => setPhone(query.matches);
        read();
        query.addEventListener('change', read);
        return () => query.removeEventListener('change', read);
    }, []);

    return theme === 'dark' || (theme === 'auto' && phone);
}

/** The sun or moon in the header. */
export function ThemeButton({ className = '' }: { className?: string }) {
    const dark = useDark();
    const label = dark ? t('Switch to light') : t('Switch to dark');

    return (
        <button
            type="button"
            aria-label={label}
            title={label}
            onClick={() => choose(dark ? 'light' : 'dark')}
            className={className}
        >
            <Icon name={dark ? 'sun' : 'moon'} />
        </button>
    );
}

/** All three choices, for the profile. */
export function ThemeChoice() {
    const { theme } = usePage<SharedProps>().props;
    const choices = [
        ['light', t('Light'), 'sun'],
        ['dark', t('Dark'), 'moon'],
        ['auto', t('Same as my phone'), 'phone'],
    ] as const;

    return (
        <div role="group" aria-label={t('Light or dark')} className="flex flex-wrap gap-1 rounded-2xl bg-line/60 p-1">
            {choices.map(([key, name, icon]) => (
                <button
                    key={key}
                    type="button"
                    aria-pressed={key === theme}
                    onClick={() => key !== theme && choose(key)}
                    className={`flex min-h-11 flex-1 items-center justify-center gap-2 rounded-xl px-4 text-sm font-semibold whitespace-nowrap outline-none focus-visible:ring-2 focus-visible:ring-pri/40 ${
                        key === theme ? 'bg-pri text-pri-ink' : 'text-mute hover:text-ink'
                    }`}
                >
                    <Icon name={icon} />
                    {name}
                </button>
            ))}
        </div>
    );
}
