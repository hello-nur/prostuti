import { Link, router } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';
import { t } from '@/lib/lang';
import type { Paginated } from '@/types';

/** The start of a list is the nearest [data-list], or the whole page when the page has one list. */
const lists = () => [...document.querySelectorAll('[data-list], main')];

const placeOf = (pager: HTMLElement | null) => lists().indexOf(pager!.closest('[data-list], main')!);

/** Brings the start of a list into view, below the header that stays on top of the page. */
function scrollToList(index: number) {
    const list = lists()[index];
    if (list)
        window.scrollTo({
            top: list.getBoundingClientRect().top + window.scrollY - 80,
        });
}

/** Previous and Next under a list the server sends in pages. keepState keeps what the reader typed or opened. */
export default function Pager({
    page,
    keepState = false,
}: {
    page: Omit<Paginated<unknown>, 'data' | 'total'>;
    keepState?: boolean;
}) {
    const nav = useRef<HTMLElement>(null);
    const at = useRef(0);
    const { current_page, last_page, prev_page_url, next_page_url } = page;

    // Clearing the last page of a list, such as a review queue, leaves the reader past its end.
    useEffect(() => {
        if (current_page > last_page && prev_page_url)
            router.visit(prev_page_url.replace(/\d+$/, String(last_page)), {
                replace: true,
                preserveScroll: true,
            });
    }, [current_page, last_page, prev_page_url]);

    if (last_page <= 1) return null;

    const link = (url: string | null, text: string) =>
        url ? (
            <Link
                href={url}
                preserveScroll
                preserveState={keepState}
                className="btn-soft py-2"
                // Turning the page draws it anew, so the list is found again by its place among the lists.
                onStart={() => (at.current = placeOf(nav.current))}
                onSuccess={() => setTimeout(() => scrollToList(at.current))}
            >
                {text}
            </Link>
        ) : (
            <span />
        );

    return (
        <nav ref={nav} className="mt-6 flex items-center justify-between text-sm print:hidden" aria-label={t('Pages')}>
            {link(prev_page_url, t('← Previous'))}
            <span className="text-mute">{t('Page {0} of {1}', current_page, last_page)}</span>
            {link(next_page_url, t('Next →'))}
        </nav>
    );
}

/** Shows a list the page already holds a few at a time. A change of `key`, such as a filter, starts again at page 1. */
export function usePages<T>(items: T[], size: number, key = '') {
    const [at, setAt] = useState({ key, page: 1 });
    const nav = useRef<HTMLElement>(null);
    const last = Math.max(1, Math.ceil(items.length / size));
    const page = at.key === key ? Math.min(at.page, last) : 1;
    const turn = (to: number) => {
        setAt({ key, page: to });
        const list = placeOf(nav.current);
        setTimeout(() => scrollToList(list));
    };

    return {
        shown: items.slice((page - 1) * size, page * size),
        pager: last > 1 && (
            <nav
                ref={nav}
                className="mt-6 flex items-center justify-between text-sm print:hidden"
                aria-label={t('Pages')}
            >
                <button type="button" className="btn-soft py-2" disabled={page === 1} onClick={() => turn(page - 1)}>
                    {t('← Previous')}
                </button>
                <span className="text-mute">{t('Page {0} of {1}', page, last)}</span>
                <button type="button" className="btn-soft py-2" disabled={page === last} onClick={() => turn(page + 1)}>
                    {t('Next →')}
                </button>
            </nav>
        ),
    };
}
