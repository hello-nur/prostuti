import { router, usePage } from '@inertiajs/react';
import { useState } from 'react';
import { t } from '@/lib/lang';
import type { SharedProps } from '@/types';

/** Stays at the top of every page while an admin is logged in as someone else, with the way back. */
export default function LoginAsBanner() {
    const { auth, loginAs } = usePage<SharedProps>().props;
    const [leaving, setLeaving] = useState(false);
    if (!loginAs || !auth.user) return null;

    return (
        <div
            role="status"
            data-login-as
            className="sticky top-0 z-40 flex h-(--banner) items-center gap-3 border-b border-bad bg-bad-soft px-4 text-sm text-bad print:hidden"
        >
            <p className="min-w-0 flex-1 leading-tight">
                <span className="block truncate font-semibold">{t('Logged in as {0}', auth.user.name)}</span>
                <span className="block truncate text-xs">
                    {loginAs.full
                        ? t('Full access: what you do counts as theirs')
                        : t('Look only: you cannot change anything')}
                </span>
            </p>
            <button
                type="button"
                disabled={leaving}
                className="btn-bad shrink-0 px-3 py-1.5 text-sm"
                onClick={() =>
                    router.delete('/login-as', { onStart: () => setLeaving(true), onFinish: () => setLeaving(false) })
                }
            >
                {t('Return to my account')}
            </button>
        </div>
    );
}
