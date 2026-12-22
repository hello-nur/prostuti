import { t } from '@/lib/lang';
import { router } from '@inertiajs/react';
import { useState } from 'react';

export default function BookmarkButton({ questionId, bookmarkId }: { questionId: number; bookmarkId: number | null }) {
    const [busy, setBusy] = useState(false);
    const saved = bookmarkId !== null;
    const options = { preserveScroll: true, preserveState: true, onFinish: () => setBusy(false) };

    const toggle = () => {
        setBusy(true);
        if (saved) router.delete(`/bookmarks/${bookmarkId}`, options);
        else router.post('/bookmarks', { question_id: questionId }, options);
    };

    return (
        <button
            type="button"
            onClick={toggle}
            disabled={busy}
            aria-pressed={saved}
            className={`text-xs font-medium print:hidden ${saved ? 'text-warn' : 'text-mute hover:text-warn'}`}
        >
            {saved ? t('★ Saved') : t('☆ Save')}
        </button>
    );
}
