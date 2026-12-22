import { useState } from 'react';
import BookmarkButton from '@/components/BookmarkButton';
import { t } from '@/lib/lang';
import MathText from '@/components/MathText';
import type { StudyCard } from '@/types';

const letters = ['ক', 'খ', 'গ', 'ঘ'];

// StudyCardView shows a question whose answer the student reveals when ready.
export default function StudyCardView({
    card,
    number,
    open,
    children,
}: {
    card: StudyCard;
    /** The question’s place in the list, or its name on a paper, such as "MCQ 12". */
    number?: number | string;
    open?: boolean;
    children?: React.ReactNode;
}) {
    const [shown, setShown] = useState(!!open);

    return (
        <article className="card break-inside-avoid p-5">
            <div className="flex flex-wrap items-center gap-2 text-xs text-mute">
                {number !== undefined && (
                    <span className="font-semibold text-pri">{typeof number === 'number' ? `${number}.` : number}</span>
                )}
                <span>
                    {card.subject} · {card.chapter}
                </span>
                {card.sources?.map((s) => (
                    <span key={s} className="chip bg-warn-soft text-warn">
                        {s}
                    </span>
                ))}
                <span className="ml-auto">
                    <BookmarkButton questionId={card.id} bookmarkId={card.bookmark_id} />
                </span>
            </div>

            <p className="mt-3 leading-relaxed">
                <MathText text={card.stem} />
            </p>
            {card.image && (
                <img
                    src={card.image}
                    alt={t('Picture for this question')}
                    className="mt-3 max-h-72 rounded-lg border border-line"
                />
            )}

            {(card.type === 'mcq' || card.type === 'truefalse') && card.options && (
                <ol className="mt-3 grid gap-2 text-sm sm:grid-cols-2">
                    {card.options.map((o, i) => (
                        <li
                            key={o.id}
                            className={`rounded-lg border px-3 py-2 ${
                                shown && o.is_correct ? 'border-ok bg-ok-soft font-medium' : 'border-line'
                            }`}
                        >
                            <span className="mr-2 font-semibold text-mute">{letters[i]}</span>
                            <MathText text={o.text} />
                            {shown && o.is_correct && <span className="ml-1 text-ok">✓</span>}
                        </li>
                    ))}
                </ol>
            )}

            {(card.type === 'cq' || card.type === 'structured') && card.parts && (
                <ol className="mt-3 space-y-3 text-sm">
                    {card.parts.map((p) => (
                        <li key={p.label}>
                            <p>
                                <span className="mr-2 font-semibold">{p.label})</span>
                                <MathText text={p.prompt} />
                                <span className="ml-2 text-xs text-mute">[{p.marks}]</span>
                            </p>
                            {shown && p.model_answer && (
                                <p className="mt-1 ml-6 rounded-lg bg-ok-soft p-2">
                                    <MathText text={p.model_answer} />
                                </p>
                            )}
                        </li>
                    ))}
                </ol>
            )}

            {shown && card.explanation && (
                <p className="mt-3 text-sm text-mute">
                    💡 <MathText text={card.explanation} />
                </p>
            )}

            <div className="mt-3 flex items-center gap-3 print:hidden">
                <button
                    type="button"
                    className="text-sm font-medium text-pri hover:underline"
                    onClick={() => setShown(!shown)}
                >
                    {shown ? t('Hide answer') : card.parts?.length ? t('Show model answers') : t('Show answer')}
                </button>
                {children}
            </div>
        </article>
    );
}
