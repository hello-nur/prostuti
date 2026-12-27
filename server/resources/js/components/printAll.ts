import { router } from '@inertiajs/react';
import type { Paginated } from '@/types';

/** Prints a list that comes in pages: loads it whole first, then opens the print window. */
export function printAll(page: Paginated<unknown>) {
    if (page.last_page === 1) return window.print();
    router.visit(`${window.location.pathname}?print=1`, {
        preserveScroll: true,
        onSuccess: () => setTimeout(() => window.print(), 300),
    });
}
