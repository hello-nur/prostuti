import { router } from '@inertiajs/react';
import { confirmAction } from '@/components/confirm';
import CopyText from '@/components/group/CopyText';
import type { Group } from '@/components/group/types';
import { t } from '@/lib/lang';

const quiet = { preserveScroll: true, preserveState: true };

/** How more students come in: friends to ask, and the key or the secret code to share. */
export default function Invite({ group }: { group: Group }) {
    const url = `/groups/${group.id}`;

    return (
        <section className="card p-4 text-sm">
            <h2 className="text-lg font-semibold">{t('Invite friends')}</h2>
            {group.runs && (
                <ul className="divide-y divide-line">
                    {group.friends.map((f) => (
                        <li key={f.user_id} className="flex items-center gap-2 py-2">
                            <span className="min-w-0 flex-1 truncate">{f.name}</span>
                            <button
                                className="btn-soft px-3 py-1.5"
                                onClick={() => router.post(`${url}/invites`, { user_id: f.user_id }, quiet)}
                            >
                                {t('Invite')}
                            </button>
                        </li>
                    ))}
                    {group.friends.length === 0 && (
                        <li className="py-2 text-mute">{t('All your friends are here or already invited.')}</li>
                    )}
                </ul>
            )}
            {group.public ? (
                <>
                    <p className="mt-2 text-mute">{t('Share the key. Anyone of a suitable age joins with it.')}</p>
                    <CopyText text={group.key} className="mt-1 text-xl tracking-widest" />
                </>
            ) : (
                <>
                    <p className="mt-2 text-mute">{t('Or share this code. You let each one in.')}</p>
                    <p className="mt-1 flex items-center justify-between gap-2">
                        <CopyText text={group.invite_code} className="text-xl tracking-widest" />
                        {group.is_owner && (
                            <button
                                className="btn-soft px-3 py-1.5"
                                onClick={async () => {
                                    const sure = await confirmAction({
                                        title: t('Make a new code?'),
                                        text: t('The old code stops working.'),
                                        confirm: t('New code'),
                                    });
                                    if (sure) router.post(`${url}/code`, {}, quiet);
                                }}
                            >
                                {t('New code')}
                            </button>
                        )}
                    </p>
                </>
            )}
        </section>
    );
}
