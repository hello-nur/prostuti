import { useForm } from '@inertiajs/react';
import { useEffect, useRef } from 'react';
import { t } from '@/lib/lang';
import type { Privacy } from './types';

/** Where someone chooses what the people they chat with see, and who may write to them. */
export default function PrivacyDialog({
    privacy,
    base,
    teamReads,
    onClose,
}: {
    privacy: Privacy;
    base: string;
    /** Whether admins can read every chat. */
    teamReads: boolean;
    onClose: () => void;
}) {
    const form = useForm({ presence: privacy.presence, receipts: privacy.receipts, writes: privacy.writes });
    const dialog = useRef<HTMLDialogElement>(null);
    useEffect(() => dialog.current?.showModal(), []);
    const tick = (key: 'presence' | 'receipts' | 'writes', label: string, hint: string) => (
        <label className="flex items-start gap-3">
            <input
                type="checkbox"
                className="mt-1 size-5 shrink-0"
                checked={form.data[key]}
                onChange={(e) => form.setData(key, e.target.checked)}
            />
            <span>
                <span className="font-medium">{label}</span>
                <span className="block text-sm text-mute">{hint}</span>
            </span>
        </label>
    );

    return (
        <dialog
            ref={dialog}
            onClose={onClose}
            aria-labelledby="privacy-title"
            className="card m-auto w-[calc(100%-2rem)] max-w-md p-5 text-ink backdrop:bg-black/50"
        >
            <form
                className="space-y-4"
                onSubmit={(e) => {
                    e.preventDefault();
                    form.put(base.replace(/chats$/, 'chat-privacy'), {
                        preserveScroll: true,
                        preserveState: true,
                        onSuccess: onClose,
                    });
                }}
            >
                <h2 id="privacy-title" className="text-lg font-semibold">
                    {t('My chat privacy')}
                </h2>
                {tick(
                    'presence',
                    t('Show when I am online'),
                    t('Off: people you chat with do not see Online or your last seen time.'),
                )}
                {tick(
                    'receipts',
                    t('Show when I have read a message'),
                    t('Off: people you chat with do not see the two ticks.'),
                )}
                {privacy.whom === 'friends' &&
                    tick(
                        'writes',
                        t('Friends can chat with me'),
                        t('Off: you and your friends cannot write to each other.'),
                    )}
                {privacy.whom === 'students' &&
                    tick(
                        'writes',
                        t('Students of my classes can chat with me'),
                        t('Off: you and your students cannot write to each other.'),
                    )}
                <p className="rounded-xl bg-warn-soft px-3 py-2 text-sm">
                    {t('Prostuti admins always see these.')}{' '}
                    {teamReads && t('To keep everyone safe, they can also read chats.')}
                </p>
                <div className="flex justify-end gap-2">
                    <button type="button" className="btn-soft" onClick={onClose}>
                        {t('Cancel')}
                    </button>
                    <button className="btn-pri" disabled={form.processing}>
                        {t('Save')}
                    </button>
                </div>
            </form>
        </dialog>
    );
}
