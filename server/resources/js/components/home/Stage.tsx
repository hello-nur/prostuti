import { useEffect, useLayoutEffect, useRef, useState } from 'react';
import Icon from '@/components/Icon';
import { say, t } from '@/lib/lang';
import type { LiveScene, MakeScene } from '@/world/studio';

/** A subject's name without the class, which the page says already. */
export const subjectName = (name: { en: string; bn: string }) =>
    say(name.en, name.bn).replace(/ \((?:SSC|HSC|এসএসসি|এইচএসসি|Class \d|\S+ শ্রেণি)\)$/, '');

/** Whether the device has a graphics chip to draw with. Some browsers imitate one, which is far too slow for this. */
let draws: boolean | undefined;
function canDraw() {
    return (draws ??= hasChip());
}

function hasChip() {
    const gl = document.createElement('canvas').getContext('webgl2');
    if (!gl) return false;
    const chip = gl.getExtension('WEBGL_debug_renderer_info');
    const name = String(gl.getParameter(chip ? chip.UNMASKED_RENDERER_WEBGL : gl.RENDERER));
    gl.getExtension('WEBGL_lose_context')?.loseContext();

    return !/swiftshader|llvmpipe|softpipe|software|basic render/i.test(name);
}

/** One yes to 3D counts for every scene of the page. */
let agreed = false;
const agreement = 'prostuti-3d';

/** On a data saver or a very slow line the visitor decides whether to load it. */
function shouldAsk() {
    const { connection } = navigator as Navigator & { connection?: { saveData?: boolean; effectiveType?: string } };

    return !!connection?.saveData || /2g/.test(connection?.effectiveType ?? '');
}

function isDark() {
    const { theme } = document.documentElement.dataset;

    return theme === 'dark' || (theme !== 'light' && matchMedia('(prefers-color-scheme: dark)').matches);
}

/** The scenes, each in a file of its own that loads when its section comes near. */
const scenes = {
    desk: () => import('@/world/desk'),
    lab: () => import('@/world/lab'),
    hall: () => import('@/world/hall'),
    chess: () => import('@/world/chess'),
    book: () => import('@/world/book'),
    earth: () => import('@/world/earth'),
};
type Scenes = typeof scenes;
type Input<K extends keyof Scenes> = Awaited<ReturnType<Scenes[K]>>['makeScene'] extends MakeScene<infer T> ? T : never;

/**
 * A live 3D scene behind a section of the front page. It is made when the section comes near and freed when it is far,
 * so that a phone never holds more than two. Until it runs, and where it can't, a picture of the same scene stands.
 */
export default function Stage<K extends keyof Scenes>({
    scene,
    input,
    themed = false,
    className = '',
}: {
    scene: K;
    input: Input<K>;
    /** Whether it has a day and a night. */
    themed?: boolean;
    className?: string;
}) {
    const host = useRef<HTMLDivElement>(null);
    const live = useRef<LiveScene<Input<K>>>(null);
    const [near, setNear] = useState(false);
    const [state, setState] = useState<'wait' | 'ask' | 'load' | 'live' | 'none'>('wait');
    const wanted = useRef(input);
    const from = useRef<{ x: number; y: number; moved: number }>(null);

    useLayoutEffect(() => {
        if (wanted.current !== input) live.current?.set(input);
        wanted.current = input;
    }, [input]);

    useEffect(() => {
        const watch = new IntersectionObserver(([entry]) => setNear(entry.isIntersecting), { rootMargin: '45% 0px' });
        watch.observe(host.current!);

        return () => watch.disconnect();
    }, []);

    useEffect(() => {
        if (!near) return;
        if (!canDraw()) return setState('none');
        const yes = () => {
            agreed = true;
            setState('load');
        };
        window.addEventListener(agreement, yes);
        const idle = window.requestIdleCallback ?? ((run: () => void) => setTimeout(run, 200));
        const begin = () => idle(() => setState('load'), { timeout: 1200 });
        if (shouldAsk() && !agreed) setState('ask');
        else if (document.readyState === 'complete') begin();
        else window.addEventListener('load', begin, { once: true });

        return () => {
            window.removeEventListener(agreement, yes);
            window.removeEventListener('load', begin);
        };
    }, [near]);

    const wants = near && (state === 'load' || state === 'live');
    useEffect(() => {
        if (!wants) return;
        let gone = false;
        const canvas = Object.assign(document.createElement('canvas'), { className: 'absolute inset-0 size-full' });
        const stop = () => {
            live.current?.destroy();
            live.current = null;
            canvas.remove();
        };
        const load = async () => {
            const [module] = await Promise.all([scenes[scene](), document.fonts.load('700 40px "Anek Bangla"', 'অA')]);
            if (gone) return;
            host.current!.append(canvas);
            const first = wanted.current;
            const make = module.makeScene as unknown as MakeScene<Input<K>>;
            const made = await make({
                canvas,
                host: host.current!,
                dark: isDark(),
                light: matchMedia('(max-width: 63.99rem), (pointer: coarse)').matches,
                still: matchMedia('(prefers-reduced-motion: reduce)').matches,
                input: first,
                onReady: () => !gone && setState('live'),
                onLost: () => {
                    setState('ask');
                    setTimeout(stop);
                },
            });
            if (gone) return made.destroy();
            live.current = made;
            // The visitor may have chosen another class or theme while it loaded.
            if (wanted.current !== first) made.set(wanted.current);
            void made.setDark?.(isDark());
        };
        void load().catch(() => {
            canvas.remove();
            if (!gone) setState('ask');
        });

        const themed = () => void live.current?.setDark?.(isDark()).catch(() => undefined);
        const theme = new MutationObserver(themed);
        theme.observe(document.documentElement, { attributeFilter: ['data-theme'] });
        const system = matchMedia('(prefers-color-scheme: dark)');
        system.addEventListener('change', themed);

        return () => {
            gone = true;
            theme.disconnect();
            system.removeEventListener('change', themed);
            stop();
            setState((now) => (now === 'live' ? 'load' : now));
        };
    }, [wants, scene]);

    const release = () => {
        from.current = null;
        live.current?.turn(null);
    };

    return (
        <div
            ref={host}
            className={`desk-stage touch-pan-y overflow-hidden select-none print:hidden ${state === 'live' ? 'is-live cursor-grab active:cursor-grabbing' : ''} ${className}`}
            onPointerDown={(e) => {
                from.current = { x: e.clientX, y: e.clientY, moved: 0 };
                e.currentTarget.setPointerCapture(e.pointerId);
            }}
            onPointerMove={(e) => {
                const last = from.current;
                if (!last) return;
                const [x, y] = [e.clientX - last.x, e.clientY - last.y];
                from.current = { x: e.clientX, y: e.clientY, moved: last.moved + Math.abs(x) + Math.abs(y) };
                live.current?.turn({ x: x / e.currentTarget.clientWidth, y: y / e.currentTarget.clientHeight });
            }}
            onPointerUp={() => {
                if (from.current && from.current.moved < 6) live.current?.tap?.();
                release();
            }}
            onPointerCancel={release}
        >
            {(themed ? ['day', 'night'] : ['']).map((time) => (
                <picture key={time} className={{ day: 'on-light', night: 'on-dark' }[time]}>
                    <source
                        media="(min-width: 64rem)"
                        srcSet={`/images/home/${scene}/${['wide', time].filter(Boolean).join('-')}.webp`}
                    />
                    <img
                        src={`/images/home/${scene}/${['tall', time].filter(Boolean).join('-')}.webp`}
                        alt=""
                        loading="lazy"
                        draggable={false}
                        className="absolute inset-0 size-full object-cover"
                    />
                </picture>
            ))}
            {state === 'ask' && (
                <button
                    type="button"
                    onPointerDown={(e) => e.stopPropagation()}
                    onClick={() => window.dispatchEvent(new Event(agreement))}
                    className="btn absolute top-[56svh] left-1/2 z-10 -translate-x-1/2 bg-sun px-5 py-3 text-base text-sun-ink"
                >
                    {t('See this in 3D')}
                    <Icon name="arrow" className="size-4" />
                </button>
            )}
        </div>
    );
}
