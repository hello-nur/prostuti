import { router } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';
import { t } from '@/lib/lang';

/** Puts a question the student has answered into one of their study groups. */
export default function ShareQuestion({
    questionId,
    groups,
    onClose,
}: {
    questionId: number;
    groups: { id: number; name: string }[];
    onClose: () => void;
}) {
    const dialog = useRef<HTMLDialogElement>(null);
    const [error, setError] = useState('');
    useEffect(() => dialog.current?.showModal(), []);

    return (
        <dialog
            ref={dialog}
            onClose={onClose}
            aria-labelledby="share-title"
            className="card m-auto w-[calc(100%-2rem)] max-w-md p-5 text-ink backdrop:bg-black/50"
        >
            <h2 id="share-title" className="font-semibold">
                {t('Share this question with a group')}
            </h2>
            <ul className="mt-3 space-y-2">
                {groups.map((g) => (
                    <li key={g.id}>
                        <button
                            className="btn-soft w-full"
                            onClick={() =>
                                router.post(
                                    `/groups/${g.id}/posts`,
                                    { question_id: questionId },
                                    {
                                        preserveScroll: true,
                                        preserveState: true,
                                        onSuccess: onClose,
                                        onError: (errors) => setError(Object.values(errors).join(' ')),
                                    },
                                )
                            }
                        >
                            {g.name}
                        </button>
                    </li>
                ))}
            </ul>
            {error && (
                <p className="mt-2 text-sm text-bad" role="alert">
                    {error}
                </p>
            )}
            <button className="btn-soft mt-3" onClick={onClose}>
                {t('Cancel')}
            </button>
        </dialog>
    );
}
