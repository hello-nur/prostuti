import { type ReactNode, useEffect, useLayoutEffect, useRef, useState } from 'react';
import Icon from '@/components/Icon';
import { say, t } from '@/lib/lang';
import type { Desk, Paper } from '@/world/desk';

/** A subject's name without the class, which the page says already. */
export const subjectName = (name: { en: string; bn: string }) =>
    say(name.en, name.bn).replace(/ \((?:SSC|HSC|এসএসসি|এইচএসসি|Class \d|\S+ শ্রেণি)\)$/, '');

/** Whether the device has a graphics chip to draw with. Some browsers imitate one, which is far too slow for this. */
function canDraw() {
    const gl = document.createElement('canvas').getContext('webgl2');
    if (!gl) return false;
    const chip = gl.getExtension('WEBGL_debug_renderer_info');
    const name = String(gl.getParameter(chip ? chip.UNMASKED_RENDERER_WEBGL : gl.RENDERER));
    gl.getExtension('WEBGL_lose_context')?.loseContext();

    return !/swiftshader|llvmpipe|softpipe|software|basic render/i.test(name);
}

/** On a data saver or a very slow line the visitor decides whether to load it. */
function shouldAsk() {
    const { connection } = navigator as Navigator & { connection?: { saveData?: boolean; effectiveType?: string } };

    return !!connection?.saveData || /2g/.test(connection?.effectiveType ?? '');
}

function isDark() {
    const { theme } = document.documentElement.dataset;

    return theme === 'dark' || (theme !== 'light' && matchMedia('(prefers-color-scheme: dark)').matches);
}

/**
 * The first section of the front page: a real desk by a window, live in 3D, behind the words and the quiz. It loads
 * after everything else on the page; until then a picture of the same desk stands there.
 */
export default function Stage({ paper, titles, children }: { paper: Paper; titles: string[]; children: ReactNode }) {
    const host = useRef<HTMLDivElement>(null);
    const desk = useRef<Desk>(null);
    const [state, setState] = useState<'wait' | 'ask' | 'load' | 'live' | 'none'>('wait');
    const wanted = useRef({ paper, titles });
    const from = useRef<{ x: number; y: number }>(null);

    useLayoutEffect(() => {
        if (wanted.current.paper !== paper) desk.current?.setPaper(paper);
        if (wanted.current.titles !== titles) desk.current?.setTitles(titles);
        wanted.current = { paper, titles };
    }, [paper, titles]);

    useEffect(() => {
        if (!canDraw()) return setState('none');
        if (shouldAsk()) return setState('ask');
        const idle = window.requestIdleCallback ?? ((run: () => void) => setTimeout(run, 200));
        const begin = () => idle(() => setState('load'), { timeout: 1500 });
        if (document.readyState === 'complete') begin();
        else window.addEventListener('load', begin, { once: true });

        return () => window.removeEventListener('load', begin);
    }, []);

    const wants = state === 'load' || state === 'live';
    useEffect(() => {
        if (!wants) return;
        let gone = false;
        const canvas = Object.assign(document.createElement('canvas'), { className: 'absolute inset-0 size-full' });
        const stop = () => {
            desk.current?.destroy();
            desk.current = null;
            canvas.remove();
        };
        const load = async () => {
            const [{ makeDesk }] = await Promise.all([
                import('@/world/desk'),
                document.fonts.load('700 40px "Anek Bangla"', 'অA'),
            ]);
            if (gone) return;
            host.current!.append(canvas);
            const first = wanted.current;
            const made = await makeDesk({
                canvas,
                host: host.current!,
                dark: isDark(),
                light: matchMedia('(max-width: 63.99rem), (pointer: coarse)').matches,
                still: matchMedia('(prefers-reduced-motion: reduce)').matches,
                ...first,
                onReady: () => setState('live'),
                onLost: () => {
                    setState('ask');
                    setTimeout(stop);
                },
            });
            if (gone) return made.destroy();
            desk.current = made;
            // The visitor may have chosen another class or theme while it loaded.
            if (wanted.current.paper !== first.paper) made.setPaper(wanted.current.paper);
            if (wanted.current.titles !== first.titles) made.setTitles(wanted.current.titles);
            void made.setDark(isDark());
        };
        void load().catch(() => {
            canvas.remove();
            if (!gone) setState('ask');
        });

        const themed = () => void desk.current?.setDark(isDark()).catch(() => undefined);
        const theme = new MutationObserver(themed);
        theme.observe(document.documentElement, { attributeFilter: ['data-theme'] });
        const system = matchMedia('(prefers-color-scheme: dark)');
        system.addEventListener('change', themed);

        return () => {
            gone = true;
            theme.disconnect();
            system.removeEventListener('change', themed);
            stop();
        };
    }, [wants]);

    const release = () => {
        from.current = null;
        desk.current?.turn(null);
    };
    const picture = 'absolute inset-0 size-full object-cover object-bottom';

    return (
        <div className="relative isolate">
            <div className="absolute inset-0 -z-10 print:hidden">
                <div
                    ref={host}
                    className={`desk-stage sticky top-0 h-svh touch-pan-y overflow-hidden select-none ${state === 'live' ? 'is-live cursor-grab active:cursor-grabbing' : ''}`}
                    onPointerDown={(e) => {
                        from.current = { x: e.clientX, y: e.clientY };
                        e.currentTarget.setPointerCapture(e.pointerId);
                    }}
                    onPointerMove={(e) => {
                        if (!from.current) return;
                        desk.current?.turn({
                            x: (e.clientX - from.current.x) / e.currentTarget.clientWidth,
                            y: (e.clientY - from.current.y) / e.currentTarget.clientHeight,
                        });
                        from.current = { x: e.clientX, y: e.clientY };
                    }}
                    onPointerUp={release}
                    onPointerCancel={release}
                >
                    {(['day', 'night'] as const).map((time) => (
                        <picture key={time} className={time === 'day' ? 'on-light' : 'on-dark'}>
                            <source media="(min-width: 64rem)" srcSet={`/images/home/desk/wide-${time}.webp`} />
                            <img
                                src={`/images/home/desk/tall-${time}.webp`}
                                alt=""
                                loading="lazy"
                                draggable={false}
                                className={picture}
                            />
                        </picture>
                    ))}
                    {/* Keeps the words readable next to the lit lamp. */}
                    <div className="on-dark pointer-events-none absolute inset-0 z-10 bg-[linear-gradient(100deg,rgb(12_7_3/.72),transparent_62%)] lg:bg-[linear-gradient(100deg,rgb(12_7_3/.45),transparent_45%)]" />
                </div>
            </div>
            {children}
            {state === 'ask' && (
                <button
                    type="button"
                    onClick={() => setState('load')}
                    className="btn absolute top-[56svh] left-1/2 z-10 -translate-x-1/2 bg-sun px-5 py-3 text-base text-sun-ink"
                >
                    {t('See this desk in 3D')}
                    <Icon name="arrow" className="size-4" />
                </button>
            )}
        </div>
    );
}
