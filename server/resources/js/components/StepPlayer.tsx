import { useState } from 'react';
import { Inline } from '@/components/AIText';
import type { BookStep } from '@/lib/bookText';
import { t } from '@/lib/lang';

/** Drawings open as pictures, where a browser plays their motion but never runs a script inside them. */
const address = (step: BookStep) => step.src || (step.svg ? `data:image/svg+xml,${encodeURIComponent(step.svg)}` : '');

/** A process step by step: a tab for each step, with its moving picture and what happens in it. */
export default function StepPlayer({ steps }: { steps: BookStep[] }) {
    const [at, setAt] = useState(0);
    const now = Math.min(at, steps.length - 1);
    const step = steps[now];
    if (!step) return null;
    const src = address(step);
    const button =
        'min-h-11 rounded-full border px-4 text-[0.88em] font-semibold outline-none focus-visible:ring-2 focus-visible:ring-paper-ink/40 disabled:opacity-40';

    return (
        <section
            className="my-5 rounded-xl border border-paper-ink/20 bg-white p-3 sm:p-4"
            aria-label={t('Step by step')}
        >
            <div className="flex flex-wrap gap-2">
                {steps.map((s, i) => (
                    <button
                        key={i}
                        type="button"
                        aria-pressed={i === now}
                        onClick={() => setAt(i)}
                        className={`${button} ${i === now ? 'border-[#0b5d45] bg-[#0b5d45] text-white' : 'border-paper-ink/25 bg-paper hover:border-[#0b5d45]'}`}
                    >
                        {s.name}
                    </button>
                ))}
            </div>
            {src && (
                <img
                    key={now}
                    src={src}
                    alt={step.name}
                    className="mt-3 aspect-8/5 w-full rounded-lg border border-paper-ink/15 object-contain"
                />
            )}
            <div className="mt-3 min-h-[5.25em]" aria-live="polite">
                <Inline text={step.text} />
            </div>
            <div className="mt-2 flex justify-between gap-2">
                <button
                    type="button"
                    className={`${button} border-paper-ink/25`}
                    disabled={now === 0}
                    onClick={() => setAt(now - 1)}
                >
                    ← {t('Step before')}
                </button>
                <button
                    type="button"
                    className={`${button} border-paper-ink/25`}
                    disabled={now === steps.length - 1}
                    onClick={() => setAt(now + 1)}
                >
                    {t('Next step')} →
                </button>
            </div>
        </section>
    );
}
