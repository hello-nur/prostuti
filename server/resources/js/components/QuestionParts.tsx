import type { ReactNode } from 'react';
import Icon from '@/components/Icon';
import MathText from '@/components/MathText';
import { t } from '@/lib/lang';

export const optionLetters = ['ক', 'খ', 'গ', 'ঘ', 'ঙ', 'চ'];

export type BubbleState = 'empty' | 'filled' | 'right' | 'wrong';

const bubbleTone: Record<BubbleState, string> = {
    empty: 'border-omr text-omr',
    filled: 'border-ink bg-ink text-card',
    right: 'border-ok bg-ok text-card',
    wrong: 'border-bad bg-bad text-card',
};

/** A round answer bubble like the ones on a board exam's OMR sheet. */
export function Bubble({
    state = 'empty',
    className = 'size-9 text-base',
    children,
}: {
    state?: BubbleState;
    className?: string;
    children: ReactNode;
}) {
    return (
        <span
            className={`grid shrink-0 place-items-center rounded-full border-2 leading-none font-semibold transition-colors ${bubbleTone[state]} ${className}`}
        >
            {state === 'right' ? (
                <Icon name="check" className="size-[55%] stroke-3" />
            ) : state === 'wrong' ? (
                <Icon name="close" className="size-[55%] stroke-3" />
            ) : (
                children
            )}
        </span>
    );
}

/** The card a question sits on: an answer sheet with timing marks down its edge. */
export function QuestionSheetCard({ className = '', children }: { className?: string; children: ReactNode }) {
    return (
        <div className={`card relative break-inside-avoid overflow-hidden p-4 sm:py-6 sm:pr-6 sm:pl-10 ${className}`}>
            <span
                aria-hidden="true"
                className="timing-marks absolute inset-y-5 left-3.5 hidden w-2.5 opacity-70 sm:block print:hidden dark:invert"
            />
            {children}
        </div>
    );
}

/** The question's number, where it comes from, and its bookmark. */
export function QuestionTop({
    number,
    children,
    action,
}: {
    number?: number | string;
    children?: ReactNode;
    action?: ReactNode;
}) {
    return (
        <div className="flex items-start gap-2">
            <div className="flex min-h-11 min-w-0 flex-1 flex-wrap items-center gap-2 text-xs text-mute">
                {number !== undefined && (
                    <span className="rounded-lg bg-sun px-3 py-1 font-display text-base font-bold text-sun-ink">
                        {typeof number === 'number' ? t('Question {0}', number) : number}
                    </span>
                )}
                {children}
            </div>
            {action}
        </div>
    );
}

export function QuestionStem({ text, image, alt }: { text: string; image?: string | null; alt: string }) {
    return (
        <>
            <div className="mt-3 overflow-x-auto overflow-y-hidden py-0.5 text-base leading-relaxed font-medium sm:text-lg">
                <MathText text={text} />
            </div>
            {image && (
                <img
                    src={image}
                    alt={alt}
                    loading="lazy"
                    className="mt-3 max-h-72 max-w-full rounded-xl border border-line bg-white"
                />
            )}
        </>
    );
}

/** Short options sit two in a row; long ones, formulas and pictures get a row each. */
export function optionColumns(options: { text: string; image?: string | null }[]): string {
    return options.every((o) => !o.image && !o.text.includes('$') && o.text.length <= 32) ? 'sm:grid-cols-2' : '';
}

export function optionTone(state: BubbleState, shown: boolean): string {
    if (state === 'right') return 'border-ok bg-ok-soft';
    if (state === 'wrong') return 'border-bad bg-bad-soft';
    if (state === 'filled') return 'border-ink bg-card';
    return shown ? 'border-line opacity-75' : 'border-line bg-card';
}
