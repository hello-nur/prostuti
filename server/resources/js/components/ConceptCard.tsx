import type { ReactNode } from 'react';
import MathText from '@/components/MathText';
import type { ConceptCard as Card } from '@/types';

// A topic's concept card: the idea in Bangla and English, a picture and the key formula.
export default function ConceptCard({ card, title, children }: { card: Card; title?: string; children?: ReactNode }) {
    const formula = card.formula?.trim();
    const shown = formula && (formula.includes('$') ? formula : '$$' + formula + '$$');

    return (
        <div className="rounded-2xl border border-pri/30 bg-pri-soft/40 p-4">
            <p className="text-xs font-semibold uppercase tracking-wide text-pri">Concept card · ধারণা কার্ড</p>
            {title && <h3 className="mt-1 font-semibold">{title}</h3>}
            <p className="mt-2 text-sm" lang="bn">
                <MathText text={card.body_bn} />
            </p>
            <p className="mt-2 text-sm text-mute" lang="en">
                <MathText text={card.body_en} />
            </p>
            {card.image && <img src={card.image} alt="" className="mt-3 max-h-56 rounded-lg border border-line" />}
            {shown && (
                <div className="mt-3 overflow-x-auto rounded-lg bg-card p-3 text-center">
                    <MathText text={shown} />
                </div>
            )}
            {children}
        </div>
    );
}
