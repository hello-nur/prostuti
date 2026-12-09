import { router } from '@inertiajs/react';
import type { ReactNode } from 'react';

// FilterSelect reloads the page with one query value changed, keeping the others.
export function FilterSelect({
    label,
    name,
    value,
    path,
    filters,
    children,
}: {
    label: string;
    name: string;
    value: string | number;
    path: string;
    filters: Record<string, string | number>;
    children: ReactNode;
}) {
    const change = (next: string) => {
        const query: Record<string, string | number> = {};
        Object.entries({ ...filters, [name]: next }).forEach(([k, v]) => {
            if (v !== '' && v !== 0 && v !== '0') query[k] = v;
        });
        if (name === 'subject') delete query.chapter;
        router.get(path, query, { preserveState: true, preserveScroll: true, replace: true });
    };

    return (
        <label className="text-sm">
            <span className="label">{label}</span>
            <select className="field" value={value || ''} onChange={(e) => change(e.target.value)}>
                {children}
            </select>
        </label>
    );
}
