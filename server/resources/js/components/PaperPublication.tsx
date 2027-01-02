import { router } from '@inertiajs/react';
import { useState } from 'react';

/** rightsText is a rights status as staff read it. */
export const rightsText = (status: string) => status.replaceAll('_', ' ');

/** PaperPublication opens a past paper to students, or takes it down again. */
export default function PaperPublication({
    id,
    name,
    rights,
    published,
    ready,
    small = false,
}: {
    id: ID;
    name: string;
    rights: string;
    published: boolean;
    /** Whether the paper has questions to show. */
    ready: boolean;
    small?: boolean;
}) {
    const [busy, setBusy] = useState(false);
    const url = `/admin/question-papers/${id}/publication`;
    const options = { preserveScroll: true, onStart: () => setBusy(true), onFinish: () => setBusy(false) };
    const look = (button: string, link: string) => (small ? `${link} hover:underline disabled:opacity-50` : button);

    if (published) {
        return (
            <button
                type="button"
                className={look('btn-soft text-bad', 'text-bad')}
                disabled={busy}
                onClick={() => router.delete(url, options)}
            >
                Hide from students
            </button>
        );
    }

    const refused = rights === 'denied';
    const warning =
        rights === 'authorized'
            ? ''
            : '\n\nNobody has given permission to use this paper, and its record will say so. Naming the source is not permission, so the risk is yours.';

    return (
        <button
            type="button"
            className={look('btn-pri', 'font-semibold text-pri')}
            disabled={busy || refused || !ready}
            title={refused ? 'Its owner refused' : ready ? undefined : 'It has no questions yet'}
            onClick={() =>
                confirm(
                    `Publish ${name}?\n\nEveryone can read its questions and answers at once, also those nobody checked one by one. A question whose answer is in doubt stays hidden until you approve it.${warning}\n\nYou can hide the paper again at any time.`,
                ) && router.post(url, {}, options)
            }
        >
            {small ? 'Publish' : 'Publish the paper'}
        </button>
    );
}
