import { useState } from 'react';
import BookmarkButton from '@/components/BookmarkButton';
import Icon from '@/components/Icon';
import MathText from '@/components/MathText';
import {
    Bubble,
    optionColumns,
    optionLetters,
    optionTone,
    QuestionSheetCard,
    QuestionStem,
    QuestionTop,
} from '@/components/QuestionParts';
import { say, t } from '@/lib/lang';
import type { CardPart, StudyCard } from '@/types';

// StudyCardView shows a question whose answer the student reveals when ready.
export default function StudyCardView({
    card,
    number,
    open,
    onReport,
    children,
}: {
    card: StudyCard;
    /** The question’s place in the list, or its name on a paper, such as "MCQ 12". */
    number?: number | string;
    open?: boolean;
    onReport?: () => void;
    children?: React.ReactNode;
}) {
    const [shown, setShown] = useState(!!open);
    // A written question opens its model answers one part at a time.
    const [parts, setParts] = useState<string[]>([]);
    const written = card.type === 'cq' || card.type === 'structured';
    const answers = (card.parts ?? []).filter((p) => p.model_answer);
    const everyPart = written && answers.length > 0 && answers.every((p) => shown || parts.includes(p.label));
    const visible = written && answers.length > 0 ? everyPart : shown;
    const toggleAll = () => {
        setShown(!visible);
        setParts([]);
    };
    const togglePart = (label: string) => {
        const now = shown ? answers.map((p) => p.label) : parts;
        setShown(false);
        setParts(now.includes(label) ? now.filter((l) => l !== label) : [...now, label]);
    };

    return (
        <article>
            <QuestionSheetCard>
                <QuestionTop
                    number={number}
                    action={<BookmarkButton round questionId={card.id} bookmarkId={card.bookmark_id} />}
                >
                    <span>
                        {say(card.subject, card.subject_bn)} · {card.chapter}
                    </span>
                    {card.sources?.map((s) => (
                        <span key={s} className="chip bg-warn-soft text-warn">
                            {s}
                        </span>
                    ))}
                </QuestionTop>

                <QuestionStem text={card.stem} image={card.image} alt={t('Picture for this question')} />

                {(card.type === 'mcq' || card.type === 'truefalse') && card.options && (
                    <ol className={`mt-4 grid gap-2.5 ${optionColumns(card.options)}`}>
                        {card.options.map((o, i) => {
                            const state = shown && o.is_correct ? 'right' : 'empty';
                            return (
                                <li
                                    key={o.id}
                                    className={`flex items-center gap-3 rounded-2xl border-2 p-2.5 ${optionTone(state, shown)}`}
                                >
                                    <Bubble state={state}>{optionLetters[i]}</Bubble>
                                    <span className="min-w-0 flex-1 overflow-x-auto overflow-y-hidden py-0.5">
                                        <MathText text={o.text} />
                                    </span>
                                </li>
                            );
                        })}
                    </ol>
                )}

                {written && card.parts && (
                    <ol className="mt-4 divide-y divide-line border-t border-line">
                        {card.parts.map((p) => (
                            <WrittenPart
                                key={p.label}
                                part={p}
                                shown={shown || parts.includes(p.label)}
                                onToggle={() => togglePart(p.label)}
                            />
                        ))}
                    </ol>
                )}

                {visible && card.explanation && (
                    <div className="mt-4 overflow-x-auto overflow-y-hidden rounded-2xl bg-pri-soft p-4 leading-relaxed">
                        <p className="mb-1 text-sm font-semibold text-pri">{t('Explanation')}</p>
                        <MathText text={card.explanation} />
                    </div>
                )}

                <div className="mt-4 flex flex-wrap items-center gap-3 border-t border-line pt-4 print:hidden">
                    <button type="button" className={children ? 'btn-soft' : 'btn-pri'} onClick={toggleAll}>
                        <Icon name={visible ? 'eyeOff' : 'eye'} className="size-4" />
                        {visible ? t('Hide answer') : written ? t('Show model answers') : t('Show answer')}
                    </button>
                    {children}
                    {onReport && <ReportButton onClick={onReport} />}
                </div>
            </QuestionSheetCard>
        </article>
    );
}

export function ReportButton({ onClick }: { onClick: () => void }) {
    return (
        <button
            type="button"
            className="ml-auto inline-flex min-h-11 items-center gap-1.5 text-sm text-mute hover:text-bad print:hidden"
            onClick={onClick}
        >
            <Icon name="flag" className="size-4" />
            {t('Report a mistake')}
        </button>
    );
}

function WrittenPart({ part, shown, onToggle }: { part: CardPart; shown: boolean; onToggle: () => void }) {
    return (
        <li className="py-4">
            <div className="flex items-start gap-3">
                <Bubble>{part.label}</Bubble>
                <div className="min-w-0 flex-1 overflow-x-auto overflow-y-hidden pt-1.5 leading-relaxed">
                    <MathText text={part.prompt} />
                </div>
                <span className="chip mt-1.5 shrink-0 bg-line text-ink">
                    {part.marks === 1 ? t('1 mark') : t('{0} marks', part.marks)}
                </span>
            </div>
            {part.model_answer && (
                <div className="sm:pl-12">
                    <button
                        type="button"
                        aria-expanded={shown}
                        className="mt-1 inline-flex min-h-11 items-center gap-1 text-sm font-semibold text-pri hover:underline print:hidden"
                        onClick={onToggle}
                    >
                        {shown ? t('Hide answer') : t('Show answer')}
                        <Icon name="chevron" className={`size-4 transition-transform ${shown ? 'rotate-180' : ''}`} />
                    </button>
                    {shown && (
                        <div className="overflow-x-auto overflow-y-hidden rounded-2xl bg-ok-soft p-4 leading-relaxed">
                            <p className="mb-1 text-sm font-semibold text-ok">{t('Model answer')}</p>
                            <MathText text={part.model_answer} />
                        </div>
                    )}
                </div>
            )}
        </li>
    );
}
