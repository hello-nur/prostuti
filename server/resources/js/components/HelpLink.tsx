import { Link } from '@inertiajs/react';
import { t } from '@/lib/lang';

/** A small "?" beside a page heading that opens the Help article about that page. */
export default function HelpLink({ article, className = '' }: { article: string; className?: string }) {
    return (
        <Link
            href={`/help#${article}`}
            aria-label={t('Help with this page')}
            title={t('Help with this page')}
            className={`inline-grid size-11 shrink-0 place-items-center rounded-full align-middle text-mute hover:text-pri focus-visible:outline-2 focus-visible:outline-pri print:hidden ${className}`}
        >
            <span className="grid size-7 place-items-center rounded-full border-2 border-current text-sm font-bold">
                ?
            </span>
        </Link>
    );
}
