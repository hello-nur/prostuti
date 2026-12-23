import { router } from '@inertiajs/react';
import { useEffect, useState } from 'react';
import { t } from '@/lib/lang';

/**
 * useSlowVisit is true while a move to another page has taken longer than `after` ms, so a slow connection shows the
 * shape of the next page instead of the old one standing still. Quick visits and form posts never show it.
 */
export function useSlowVisit(after = 400): boolean {
    const [slow, setSlow] = useState(false);

    useEffect(() => {
        let timer: ReturnType<typeof setTimeout> | undefined;
        const stop = () => {
            clearTimeout(timer);
            setSlow(false);
        };
        const offStart = router.on('start', ({ detail }) => {
            const { visit } = detail;
            const elsewhere = visit.url.pathname !== window.location.pathname;
            if (visit.method !== 'get' || !elsewhere || visit.prefetch) return;
            clearTimeout(timer);
            timer = setTimeout(() => setSlow(true), after);
        });
        const offFinish = router.on('finish', stop);
        return () => {
            offStart();
            offFinish();
            clearTimeout(timer);
        };
    }, [after]);

    return slow;
}

/** A grey outline of a typical student page: a heading, a row of tiles and a list. */
export default function PageSkeleton() {
    const block = 'rounded-2xl bg-line/70';
    return (
        <div role="status" aria-live="polite" className="animate-pulse motion-reduce:animate-none">
            <span className="sr-only">{t('Loading…')}</span>
            <div className={`h-8 w-2/3 max-w-sm ${block}`} />
            <div className={`mt-2 h-4 w-5/6 max-w-md ${block}`} />
            <div className="mt-6 grid grid-cols-3 gap-3">
                {[0, 1, 2].map((i) => (
                    <div key={i} className={`h-20 ${block}`} />
                ))}
            </div>
            <div className="mt-6 space-y-3">
                {[0, 1, 2, 3].map((i) => (
                    <div key={i} className={`h-16 ${block}`} />
                ))}
            </div>
        </div>
    );
}
