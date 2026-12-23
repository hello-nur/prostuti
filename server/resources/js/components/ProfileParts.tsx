import type { ReactNode } from 'react';
import { t } from '@/lib/lang';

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
