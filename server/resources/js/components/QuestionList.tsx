import { type ReactNode, useEffect, useRef, useState } from 'react';
import BookmarkButton from '@/components/BookmarkButton';
import Icon from '@/components/Icon';
import MathText from '@/components/MathText';
import { Bubble, type BubbleState } from '@/components/QuestionParts';
import { t } from '@/lib/lang';

export type Mark = 'open' | 'answered' | 'right' | 'wrong';

export interface ListedQuestion {
    id: ID;
    number: number;
    stem: string;
    mark: Mark;
    bookmark_id: ID | null;
    /** A few words under the preview, such as the marks an answer got. */
    note?: string;
}

const markBubble: Record<Mark, BubbleState> = { open: 'empty', answered: 'filled', right: 'right', wrong: 'wrong' };
const markText: Record<Mark, string> = {
    open: t('not answered'),
    answered: t('answered'),
    right: t('correct'),
    wrong: t('wrong'),
};
const markBar: Record<Mark, string> = { open: 'bg-line', answered: 'bg-ink', right: 'bg-ok', wrong: 'bg-bad' };

type Show = 'all' | 'open' | 'wrong' | 'saved';

const shows: { key: Show; label: string; has: (q: ListedQuestion) => boolean }[] = [
    { key: 'all', label: t('All'), has: () => true },
    { key: 'open', label: t('Left'), has: (q) => q.mark === 'open' },
    { key: 'wrong', label: t('Wrong'), has: (q) => q.mark === 'wrong' },
    { key: 'saved', label: t('Saved'), has: (q) => q.bookmark_id !== null },
];

// A preview keeps its formulas, but on the line of the text and in its size.
const preview = (stem: string) => stem.replace(/\$\$/g, '$').replace(/\s+/g, ' ').trim();

/** Every question of a set with its state, a preview and its bookmark. A tap on one goes there. */
export default function QuestionList({
    questions,
    current,
    onPick,
    footer,
    graded = true,
    onClose,
}: {
    questions: ListedQuestion[];
    /** The ID of the question on screen. */
    current?: ID;
    onPick: (id: ID) => void;
    footer?: ReactNode;
    /** Whether answers show as right or wrong. A running test and written questions only count what is answered. */
    graded?: boolean;
    onClose?: () => void;
}) {
    const [show, setShow] = useState<Show>('all');
    const rows = useRef<HTMLUListElement>(null);
    const count = (mark: Mark) => questions.filter((q) => q.mark === mark).length;
    const chips = shows
        .map((s) => ({ ...s, count: questions.filter(s.has).length }))
        .filter((s) => s.key === 'all' || s.key === show || (s.count > 0 && s.count < questions.length));
    const listed = questions.filter(shows.find((s) => s.key === show)!.has);

    // Keeps the current question in view by scrolling the list only, never the page.
    useEffect(() => {
        const list = rows.current;
        const row = list?.querySelector<HTMLElement>('[aria-current]')?.parentElement;
        if (!list || !row) return;
        const top = row.offsetTop - list.offsetTop;
        if (top < list.scrollTop || top + row.offsetHeight > list.scrollTop + list.clientHeight)
            list.scrollTop = top - list.clientHeight / 3;
    }, [current]);

    return (
        <div className="student flex min-h-0 flex-1 flex-col">
            <div className="flex items-start gap-3 px-4 pt-4">
                <div className="min-w-0 flex-1">
                    <h2 className="text-xl font-bold">{t('All questions')}</h2>
                    <p className="mt-0.5 flex flex-wrap gap-x-3 text-sm text-mute">
                        {graded ? (
                            <>
                                <span className="text-ok">{t('{0} right', count('right'))}</span>
                                <span className="text-bad">{t('{0} wrong', count('wrong'))}</span>
                            </>
                        ) : (
                            <span className="text-ink">{t('{0} answered', count('answered'))}</span>
                        )}
                        <span>{t('{0} left', count('open'))}</span>
                    </p>
                </div>
                {onClose && (
                    <button
                        type="button"
                        aria-label={t('Close')}
                        onClick={onClose}
                        className="grid size-11 place-items-center rounded-full border border-line text-mute hover:text-ink"
                    >
                        <Icon name="close" />
                    </button>
                )}
            </div>
            {chips.length > 1 && (
                <div className="flex flex-wrap gap-1.5 px-4 pt-3">
                    {chips.map((s) => (
                        <button
                            key={s.key}
                            type="button"
                            aria-pressed={show === s.key}
                            onClick={() => setShow(s.key)}
                            className={`rounded-full px-3 py-1.5 text-sm font-medium pointer-coarse:py-2.5 ${
                                show === s.key ? 'bg-pri text-pri-ink' : 'bg-pri-soft text-pri'
                            }`}
                        >
                            {s.label} {s.count}
                        </button>
                    ))}
                </div>
            )}
            <ul ref={rows} className="mt-3 min-h-0 flex-1 overflow-y-auto overscroll-contain border-t border-line p-2">
                {listed.map((q) => (
                    <li
                        key={q.id}
                        className={`flex items-center rounded-xl ${q.id === current ? 'bg-pri-soft' : 'hover:bg-bg'}`}
                    >
                        <button
                            type="button"
                            aria-current={q.id === current || undefined}
                            aria-label={t('Question {0}, {1}', q.number, markText[q.mark])}
                            onClick={() => onPick(q.id)}
                            className="flex min-w-0 flex-1 items-center gap-3 rounded-xl p-2 text-left outline-none focus-visible:ring-2 focus-visible:ring-pri/40"
                        >
                            <span className="grid w-9 shrink-0 justify-items-center gap-1">
                                <Bubble state={markBubble[q.mark]} className="size-8 text-sm">
                                    {q.number}
                                </Bubble>
                                {(q.mark === 'right' || q.mark === 'wrong') && (
                                    <span className="text-xs leading-none font-semibold text-mute">{q.number}</span>
                                )}
                            </span>
                            <span className="min-w-0 flex-1">
                                <span className="line-clamp-2 text-sm leading-relaxed [&_.katex]:text-[0.95em]">
                                    <MathText text={preview(q.stem)} className="whitespace-normal!" />
                                </span>
                                {q.note && <span className="block text-xs font-medium text-pri">{q.note}</span>}
                            </span>
                        </button>
                        <BookmarkButton round questionId={q.id} bookmarkId={q.bookmark_id} />
                    </li>
                ))}
            </ul>
            {footer && <div className="border-t border-line p-3">{footer}</div>}
        </div>
    );
}

/** The list beside the question on a computer. */
export function QuestionSide(props: Parameters<typeof QuestionList>[0]) {
    return (
        <aside className="card sticky top-20 hidden h-fit max-h-[calc(100dvh-6rem)] flex-col overflow-hidden lg:flex print:hidden">
            <QuestionList {...props} />
        </aside>
    );
}

/** The list over the page: from the bottom on a phone, at the right on a bigger screen. */
export function QuestionDrawer({ onClose, ...props }: Parameters<typeof QuestionList>[0] & { onClose: () => void }) {
    const dialog = useRef<HTMLDialogElement>(null);
    useEffect(() => dialog.current?.showModal(), []);

    return (
        <dialog
            ref={dialog}
            onClose={onClose}
            onClick={(e) => e.target === e.currentTarget && onClose()}
            aria-label={t('All questions')}
            className="fixed inset-x-0 top-auto bottom-0 m-0 h-[80dvh] max-h-none w-full max-w-none overflow-hidden rounded-t-3xl bg-card pb-[env(safe-area-inset-bottom)] text-ink backdrop:bg-black/50 open:flex sm:inset-y-0 sm:right-0 sm:left-auto sm:h-dvh sm:w-96 sm:rounded-l-3xl sm:rounded-tr-none"
        >
            <QuestionList {...props} onClose={onClose} />
        </dialog>
    );
}

/** Opens the list where it does not stand beside the question. */
export function QuestionListButton({ onClick, className = '' }: { onClick: () => void; className?: string }) {
    return (
        <button
            type="button"
            className={`btn-soft px-3 py-2 print:hidden ${className}`}
            aria-haspopup="dialog"
            aria-label={t('All questions')}
            title={t('All questions')}
            onClick={onClick}
        >
            <Icon name="list" />
        </button>
    );
}

/** One small bar for each question, coloured by its answer. */
export function MarkStrip({ questions, current }: { questions: ListedQuestion[]; current?: ID }) {
    return (
        <div aria-hidden="true" className={`flex h-2 flex-1 ${questions.length > 40 ? 'gap-px' : 'gap-1'}`}>
            {questions.map((q) => (
                <span
                    key={q.id}
                    className={`min-w-0 flex-1 rounded-full ${q.id === current && q.mark === 'open' ? 'bg-sun' : markBar[q.mark]} ${
                        q.id === current ? '-my-0.5' : ''
                    }`}
                />
            ))}
        </div>
    );
}

/** Previous and next, always in reach on a phone. The left and right arrow keys do the same. */
export function QuestionSteps({
    onPrevious,
    onNext,
    next = t('Next question'),
}: {
    onPrevious?: () => void;
    onNext?: () => void;
    next?: string;
}) {
    useEffect(() => {
        const press = (e: KeyboardEvent) => {
            if (e.altKey || e.ctrlKey || e.metaKey || e.shiftKey || document.querySelector('dialog[open]')) return;
            if (
                e.target instanceof HTMLElement &&
                e.target.closest('input, select, textarea, audio, video, [role=dialog]')
            )
                return;
            if (e.key === 'ArrowLeft') onPrevious?.();
            if (e.key === 'ArrowRight') onNext?.();
        };
        window.addEventListener('keydown', press);
        return () => window.removeEventListener('keydown', press);
    }, [onPrevious, onNext]);

    return (
        <div
            data-bottom-bar
            data-question-steps
            className="sticky bottom-[var(--tabbar)] z-20 -mx-4 mt-3 flex gap-3 bg-bg/95 px-4 py-3 backdrop-blur lg:static lg:mx-0 lg:bg-transparent lg:px-0 print:hidden"
        >
            <button type="button" className="btn-soft px-5" disabled={!onPrevious} onClick={onPrevious}>
                <Icon name="arrow" className="size-4 rotate-180" />
                {t('Previous')}
            </button>
            <button type="button" className="btn-pri flex-1 sm:ml-auto sm:max-w-72" disabled={!onNext} onClick={onNext}>
                {next}
                <Icon name="arrow" className="size-4" />
            </button>
        </div>
    );
}
