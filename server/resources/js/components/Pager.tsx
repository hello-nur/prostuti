import { Link } from '@inertiajs/react';
import type { Paginated } from '@/types';
import { t } from '@/lib/lang';

export default function Pager<T>({ page }: { page: Paginated<T> }) {
    if (page.last_page <= 1) return null;

    return (
        <nav className="mt-6 flex items-center justify-between text-sm print:hidden" aria-label={t('Pages')}>
            {page.prev_page_url ? (
                <Link href={page.prev_page_url} preserveScroll className="btn-soft py-2">
                    {t('← Previous')}
                </Link>
            ) : (
                <span />
            )}
            <span className="text-mute">{t('Page {0} of {1}', page.current_page, page.last_page)}</span>
            {page.next_page_url ? (
                <Link href={page.next_page_url} preserveScroll className="btn-soft py-2">
                    {t('Next →')}
                </Link>
            ) : (
                <span />
            )}
        </nav>
    );
}
