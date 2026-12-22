import { say, t } from '@/lib/lang';
import { Link } from '@inertiajs/react';
import { type BoardItem, waitingText, when } from './types';

/** One question on the board with its answers from the AI tutor and teachers. */
export default function ItemCard({ item, link = true }: { item: BoardItem; link?: boolean }) {
    const visible = item.answers.filter((a) => !a.hidden);

    return (
        <article className="card p-4">
            <p className="text-xs text-mute">
                {say(item.subject, item.subject_bn)}
                {item.chapter_no !== null && ' ' + t('· Chapter {0}: {1}', item.chapter_no, item.chapter)} ·{' '}
                {item.asker}
                {item.mine && ` ${t('(you)')}`} · {when(item.created_at)}
            </p>
            <p className="mt-2 whitespace-pre-line">
                {link ? (
                    <Link href={`/ask/${item.id}`} className="hover:underline">
                        {item.body}
                    </Link>
                ) : (
                    item.body
                )}
            </p>
            {visible.length === 0 ? (
                <p className={`mt-2 text-xs ${item.status === 'rejected' ? 'text-bad' : 'text-mute'}`}>
                    {waitingText(item)}
                </p>
            ) : (
                <div className="mt-3 space-y-2">
                    {visible.map((a) => (
                        <div key={a.id} className="rounded-lg bg-pri-soft/40 p-3 text-sm">
                            <p className="text-xs font-semibold text-pri">
                                {a.by_ai ? t('AI tutor') : t('{0} · Teacher', a.teacher)} · {when(a.created_at)}
                            </p>
                            <p className="mt-1 whitespace-pre-line">{a.body}</p>
                            {a.by_ai && (
                                <p className={`mt-2 text-xs ${a.checked_by ? 'font-semibold text-ok' : 'text-mute'}`}>
                                    {a.checked_by
                                        ? t('✓ Checked by {0}, teacher', a.checked_by)
                                        : t(
                                              'Written by AI and checked by a second AI reading. It can still be wrong, so compare with your textbook.',
                                          )}
                                </p>
                            )}
                        </div>
                    ))}
                </div>
            )}
        </article>
    );
}
