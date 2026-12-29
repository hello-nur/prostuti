import '@/lab/engine.css';
import { useEffect, useEffectEvent, useRef, useState } from 'react';
import type { LabLeft, LabOptions } from '@/lab/engine';
import { language, t } from '@/lib/lang';

/** The 3D lab. Its engine and three.js are large, so they load only here. */
export default function LabView({
    stage,
    subjects,
    negative = 0,
    readings,
    onTry,
    onMore,
    moreText,
}: Pick<LabOptions, 'stage' | 'subjects' | 'readings' | 'onMore' | 'moreText'> & {
    negative?: number;
    onTry?: (subject: string, experiment: string) => Promise<LabLeft | null>;
}) {
    const host = useRef<HTMLDivElement>(null);
    const [failed, setFailed] = useState(false);

    const start = useEffectEvent((three: unknown) =>
        window.ProstutiLab(three).mount(host.current!, {
            lang: language,
            stage,
            subjects,
            negative,
            readings,
            onTry: async (subject, experiment) => (await onTry?.(subject, experiment)) ?? {},
            onMore,
            moreText,
        }),
    );

    useEffect(() => {
        let gone = false;
        let lab: { destroy: () => void } | undefined;
        Promise.all([import('three'), import('@/lab/engine.js'), import('@/lab/measure.js')]).then(
            ([three]) => {
                if (!gone) lab = start(three);
            },
            () => setFailed(true),
        );
        return () => {
            gone = true;
            lab?.destroy();
        };
    }, []);

    if (failed) {
        return (
            <p className="card p-5" role="alert">
                {t('The lab did not load. Check your internet and open this page again.')}
            </p>
        );
    }
    return (
        <div ref={host} className="[--lab-top:calc(var(--banner,0px)+4rem)]">
            <p className="card grid min-h-96 place-items-center p-5 text-mute" role="status">
                {t('Setting up the lab…')}
            </p>
        </div>
    );
}
