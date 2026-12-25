import { Link, usePage } from '@inertiajs/react';
import { t } from '@/lib/lang';
import type { SharedProps } from '@/types';

/**
 * Tells students these are practice questions, not real board questions, and where the real papers are.
 * Left out once the group has real board questions on Prostuti, or when it has no papers to open.
 */
export default function PracticeNote() {
    const { hiddenPages = [] } = usePage<SharedProps>().props;
    if (hiddenPages.includes('/papers') || !hiddenPages.includes('/bank')) return null;

    return (
        <p className="mt-2 text-sm text-mute print:hidden">
            {t('These are practice questions, not real board questions.')}{' '}
            <Link href="/papers" className="font-semibold text-pri hover:underline">
                {t('Open the real board papers')}
            </Link>
        </p>
    );
}
