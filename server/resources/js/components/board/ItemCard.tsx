import { Link } from '@inertiajs/react';
import { type BoardItem, statusText, when } from './types';

/** One question on the board with its teachers' answers. */
export default function ItemCard({ item, link = true }: { item: BoardItem; link?: boolean }) {
    const visible = item.answers.filter((a) => !a.hidden);

    return (
        <article className="card p-4">
            <p className="text-xs text-mute">
                {item.subject} · {item.subject_bn}
                {item.chapter_no !== null && ` · Chapter ${item.chapter_no}: ${item.chapter}`} · {item.asker}
                {item.mine && ' (you)'} · {when(item.created_at)}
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
                    {statusText[item.status]}
                </p>
            ) : (
                <div className="mt-3 space-y-2">
                    {visible.map((a) => (
                        <div key={a.id} className="rounded-lg bg-pri-soft/40 p-3 text-sm">
                            <p className="text-xs font-semibold text-pri">
                                {a.teacher} · Teacher · শিক্ষক · {when(a.created_at)}
                            </p>
                            <p className="mt-1 whitespace-pre-line">{a.body}</p>
                        </div>
                    ))}
                </div>
            )}
        </article>
    );
}
