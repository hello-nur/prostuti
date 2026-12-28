import { Link, router } from '@inertiajs/react';
import { type ReactNode, type RefObject, useEffect, useRef, useState } from 'react';
import { flushSync } from 'react-dom';
import { t } from '@/lib/lang';
import type { Paginated } from '@/types';

/** The start of a list is the nearest [data-list], or the whole page when the page has one list. */
const lists = () => [...document.querySelectorAll('[data-list], main')];

const placeOf = (pager: HTMLElement | null) => lists().indexOf(pager!.closest('[data-list], main')!);

/** Brings the start of a list into view, below the header that stays on top of the page. */
function scrollTo(list?: Element | null) {
    if (list)
        window.scrollTo({
            top: list.getBoundingClientRect().top + window.scrollY - 80,
        });
}

/** The page numbers to show: the first, the last and those around the current one. 0 stands for a gap. */
function numbers(current: number, last: number): number[] {
    const near = [...new Set([1, current - 1, current, current + 1, last])].filter((n) => n >= 1 && n <= last);

    // A gap of one page shows that page instead of dots.
    return near.flatMap((n, i) => {
        const missing = i > 0 ? n - near[i - 1] - 1 : 0;
        return missing === 0 ? [n] : [missing === 1 ? n - 1 : 0, n];
    });
}

const box = 'grid h-10 min-w-8 place-items-center rounded-lg px-1 font-semibold tabular-nums sm:min-w-10 sm:px-1.5';

/** Previous, the page numbers and Next. `link` draws what turns to a page. */
function PageBar({
    nav,
    current,
    last,
    className = 'mt-6',
    link,
}: {
    nav: RefObject<HTMLElement | null>;
    current: number;
    last: number;
    className?: string;
    link: (page: number, className: string, label: string, text: ReactNode) => ReactNode;
}) {
    const step = `${box} border border-line bg-card hover:border-pri`;
    const arrow = (page: number, label: string, sign: string) =>
        page >= 1 && page <= last ? (
            link(page, step, label, sign)
        ) : (
            <span aria-hidden="true" className={`${box} border border-line text-mute opacity-50`}>
                {sign}
            </span>
        );

    return (
        <nav
            ref={nav}
            className={`${className} flex flex-wrap items-center justify-center gap-0.5 text-sm sm:gap-1 print:hidden`}
            aria-label={t('Pages')}
        >
            {arrow(current - 1, t('Previous page'), '←')}
            {numbers(current, last).map((n, i) =>
                n === 0 ? (
                    <span key={`gap-${i}`} aria-hidden="true" className="text-mute sm:px-0.5">
                        …
                    </span>
                ) : n === current ? (
                    <span key={n} aria-current="page" className={`${box} bg-pri text-pri-ink`}>
                        {n}
                    </span>
                ) : (
                    <span key={n}>{link(n, step, t('Page {0} of {1}', n, last), n)}</span>
                ),
            )}
            {arrow(current + 1, t('Next page'), '→')}
        </nav>
    );
}

/** The page numbers of a list the server sends in pages. keepState keeps what the reader typed or opened. */
export default function Pager({
    page,
    keepState = false,
    className,
    always = false,
}: {
    page: Omit<Paginated<unknown>, 'data' | 'total'>;
    keepState?: boolean;
    className?: string;
    /** Shows page 1 even when there is no other page. */
    always?: boolean;
}) {
    const nav = useRef<HTMLElement>(null);
    const at = useRef(0);
    const { current_page, last_page } = page;
    // Page links end with the number of the page.
    const url = (n: number) => (page.next_page_url ?? page.prev_page_url ?? '').replace(/\d+$/, String(n));

    // Clearing the last page of a list, such as a review queue, leaves the reader past its end.
    useEffect(() => {
        if (current_page > last_page && page.prev_page_url)
            router.visit(url(last_page), { replace: true, preserveScroll: true });
    }, [current_page, last_page, page.prev_page_url]);

    if (last_page <= 1 && !always) return null;

    return (
        <PageBar
            nav={nav}
            current={current_page}
            last={last_page}
            className={className}
            link={(n, look, label, text) => (
                <Link
                    href={url(n)}
                    preserveScroll
                    preserveState={keepState}
                    className={look}
                    aria-label={label}
                    // Turning the page draws it anew, so the list is found again by its place among the lists.
                    onStart={() => (at.current = placeOf(nav.current))}
                    onSuccess={() => setTimeout(() => scrollTo(lists()[at.current]))}
                >
                    {text}
                </Link>
            )}
        />
    );
}

/**
 * Shows a list the page already holds a few at a time, and all of it on paper. A change of `key`, such as a filter,
 * starts again at page 1.
 */
export function usePages<T>(items: T[], size: number, key = '') {
    const [at, setAt] = useState({ key, page: 1 });
    const [printing, setPrinting] = useState(false);
    const nav = useRef<HTMLElement>(null);
    const last = Math.max(1, Math.ceil(items.length / size));
    const page = at.key === key ? Math.min(at.page, last) : 1;
    const start = printing ? 0 : (page - 1) * size;

    useEffect(() => {
        // The browser takes its picture of the page as soon as the event ends.
        const before = () => flushSync(() => setPrinting(true));
        const after = () => setPrinting(false);
        window.addEventListener('beforeprint', before);
        window.addEventListener('afterprint', after);
        return () => {
            window.removeEventListener('beforeprint', before);
            window.removeEventListener('afterprint', after);
        };
    }, []);

    return {
        shown: printing ? items : items.slice(start, start + size),
        /** How many items come before the first one shown. */
        start,
        /** Turns to the page that holds the item at this place of the list with this key. */
        showItem: (index: number, inKey = key) => setAt({ key: inKey, page: Math.floor(index / size) + 1 }),
        pager: last > 1 && (
            <PageBar
                nav={nav}
                current={page}
                last={last}
                link={(n, look, label, text) => (
                    <button
                        type="button"
                        className={look}
                        aria-label={label}
                        onClick={() => {
                            // Without a [data-list] around it, the list is what stands right above the page numbers.
                            const list = nav.current?.closest('[data-list]') ?? nav.current?.previousElementSibling;
                            setAt({ key, page: n });
                            setTimeout(() => scrollTo(list));
                        }}
                    >
                        {text}
                    </button>
                )}
            />
        ),
    };
}
