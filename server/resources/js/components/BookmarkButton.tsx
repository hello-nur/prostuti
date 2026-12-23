import { t } from '@/lib/lang';
import { router } from '@inertiajs/react';
import { useState } from 'react';
import Icon from '@/components/Icon';

export default function BookmarkButton({
    questionId,
    bookmarkId,
    round = false,
}: {
    questionId: number;
    bookmarkId: number | null;
    /** A round picture button, for a question's corner and the question list. */
    round?: boolean;
}) {
    const [busy, setBusy] = useState(false);
    const saved = bookmarkId !== null;
    const options = { async: true, preserveScroll: true, preserveState: true, onFinish: () => setBusy(false) };

    const toggle = () => {
        setBusy(true);
        if (saved) router.delete(`/bookmarks/${bookmarkId}`, options);
        else router.post('/bookmarks', { question_id: questionId }, options);
    };

    if (round) {
        return (
            <button
                type="button"
                onClick={toggle}
                disabled={busy}
                aria-pressed={saved}
                aria-label={saved ? t('★ Saved') : t('☆ Save')}
                title={saved ? t('★ Saved') : t('☆ Save')}
                className={`grid size-11 shrink-0 place-items-center rounded-full transition outline-none focus-visible:ring-2 focus-visible:ring-pri/40 print:hidden ${
                    saved ? 'text-warn' : 'text-mute hover:bg-warn-soft hover:text-warn'
                }`}
            >
                <Icon name="bookmark" className={`size-5 ${saved ? 'fill-current' : ''}`} />
            </button>
        );
    }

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
