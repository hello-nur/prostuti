import { type ReactNode, useState } from 'react';
import MathText from '@/components/MathText';
import { say, t } from '@/lib/lang';
import type { ConceptCard as Card, Video } from '@/types';

// A topic's concept card: the idea, a picture and the key formula.
export default function ConceptCard({ card, title, children }: { card: Card; title?: string; children?: ReactNode }) {
    const formula = card.formula?.trim();
    const shown = formula && (formula.includes('$') ? formula : '$$' + formula + '$$');

    return (
        <div className="rounded-2xl border border-pri/30 bg-pri-soft/40 p-4">
            <p className="text-xs font-semibold uppercase tracking-wide text-pri">{t('Concept card')}</p>
            {title && <h3 className="mt-1 font-semibold">{title}</h3>}
            <p className="mt-2 text-sm">
                <MathText text={say(card.body_en, card.body_bn)} />
            </p>
            {card.image && <img src={card.image} alt="" className="mt-3 max-h-56 rounded-lg border border-line" />}
            {shown && (
                <div className="mt-3 overflow-x-auto rounded-lg bg-card p-3 text-center">
                    <MathText text={shown} />
                </div>
            )}
            {card.video && <VideoExplainer video={card.video} />}
            {children}
        </div>
    );
}

// The topic's video explainer under the card. YouTube loads only when the student asks, which saves mobile data.
export function VideoExplainer({ video }: { video: Video }) {
    const [open, setOpen] = useState(false);

    if (video.kind === 'file') {
        return (
            <div className="mt-3">
                <p className="mb-1 text-xs font-semibold text-pri">{t('Video explainer')}</p>
                <video
                    src={video.url}
                    controls
                    preload="none"
                    className="w-full rounded-lg border border-line bg-black"
                />
            </div>
        );
    }

    return (
        <div className="mt-3">
            {open && video.embed ? (
                <div className="aspect-video overflow-hidden rounded-lg border border-line">
                    <iframe
                        src={video.embed + '?autoplay=1&rel=0'}
                        title={t('Video explainer')}
                        className="h-full w-full"
                        allow="autoplay; encrypted-media; picture-in-picture"
                        allowFullScreen
                    />
                </div>
            ) : (
                <button type="button" className="btn-soft py-1.5 text-sm" onClick={() => setOpen(true)}>
                    {t('▶ Watch the video explainer')}
                </button>
            )}
        </div>
    );
}
