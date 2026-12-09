import { Link } from '@inertiajs/react';
import type { Paginated } from '@/types';

export default function Pager<T>({ page }: { page: Paginated<T> }) {
    if (page.last_page <= 1) return null;

    return (
        <nav className="mt-6 flex items-center justify-between text-sm print:hidden" aria-label="Pages">
            {page.prev_page_url ? (
                <Link href={page.prev_page_url} preserveScroll className="btn-soft py-2">
                    ← Previous
                </Link>
            ) : (
                <span />
            )}
            <span className="text-mute">
                Page {page.current_page} of {page.last_page}
            </span>
            {page.next_page_url ? (
                <Link href={page.next_page_url} preserveScroll className="btn-soft py-2">
                    Next →
                </Link>
            ) : (
                <span />
            )}
        </nav>
    );
}
