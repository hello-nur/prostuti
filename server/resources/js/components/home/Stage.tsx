import { useEffect, useLayoutEffect, useRef, useState } from 'react';
import { say } from '@/lib/lang';
import type { Level } from '@/world/things';
import type { Study, World } from '@/world/world';
import type { HomeClass } from './ClassPicker';

/** idle and think wait for an answer; happy and oops follow one; proud ends a good round. */
export type Mood = 'idle' | 'think' | 'happy' | 'oops' | 'proud';

/** A subject's name without the class, which the page says already. */
export const subjectName = (name: { en: string; bn: string }) =>
    say(name.en, name.bn).replace(/ \((?:SSC|HSC|এসএসসি|এইচএসসি|Class \d|\S+ শ্রেণি)\)$/, '');

const levelOf = (slug: string): Level => {
    const number = Number(slug.match(/^class-(\d+)$/)?.[1]);
    if (number) return number < 6 ? 'primary' : 'middle';

    return slug === 'ssc' || slug === 'hsc' || slug === 'admission' ? slug : 'jobs';
};

/** Whether the device has a graphics chip to draw with. Some browsers imitate one, which is far too slow for this. */
function canDraw() {
    const gl = document.createElement('canvas').getContext('webgl2', { failIfMajorPerformanceCaveat: true });
    if (!gl) return false;
    const chip = gl.getExtension('WEBGL_debug_renderer_info');
    const name = String(gl.getParameter(chip ? chip.UNMASKED_RENDERER_WEBGL : gl.RENDERER));
    gl.getExtension('WEBGL_lose_context')?.loseContext();

    return !/swiftshader|llvmpipe|softpipe|software|basic render/i.test(name);
}

/** Phones on a saver plan or a very slow line, and very small ones, keep the picture. */
function worthLoading() {
    const { connection, deviceMemory } = navigator as Navigator & {
        connection?: { saveData?: boolean; effectiveType?: string };
        deviceMemory?: number;
    };

    return !connection?.saveData && !/2g/.test(connection?.effectiveType ?? '') && (deviceMemory ?? 4) > 1 && canDraw();
}

function isDark() {
    const { theme } = document.documentElement.dataset;

    return theme === 'dark' || (theme !== 'light' && matchMedia('(prefers-color-scheme: dark)').matches);
}

/** The live world, once it runs. The page has at most one. */
let world: World | null = null;

/**
 * The live 3D world behind the whole front page: a tiger on a tower of the class's books, on a hill in Bangladesh. The
 * camera flies from place to place as the page scrolls; see data-look in WorldOptions. three.js is large, so it loads
 * after everything else on the page. Until then, and for good on devices that can't draw it, a picture of the hill
 * stays.
 */
export default function Stage({ current, mood, right }: { current?: HomeClass; mood: Mood; right: number }) {
    const host = useRef<HTMLDivElement>(null);
    const [live, setLive] = useState(false);
    const wanted = useRef({ mood, right });
    const study = useRef<Study>({ level: 'ssc', titles: [] });

    useLayoutEffect(() => {
        if (!current) return;
        study.current = { level: levelOf(current.slug), titles: current.subjects.map((s) => subjectName(s.name)) };
        world?.setStudy(study.current);
    }, [current]);

    useLayoutEffect(() => {
        wanted.current = { mood, right };
        world?.play(mood, right);
    }, [mood, right]);

    useEffect(() => {
        if (!worthLoading()) return;
        const page = host.current!.parentElement!;
        let gone = false;
        const show = (on: boolean) => {
            page.toggleAttribute('data-live', on);
            setLive(on);
        };
        const stop = () => {
            world?.destroy();
            world = null;
        };
        const load = async () => {
            if (gone) return;
            const [{ makeWorld }] = await Promise.all([
                import('@/world/world'),
                document.fonts.load('700 40px "Anek Bangla"', 'অA'),
            ]);
            if (gone) return;
            const first = study.current;
            const made = await makeWorld({
                canvas: Object.assign(document.createElement('canvas'), {
                    className: 'absolute inset-0 block size-full',
                }),
                host: host.current!,
                page,
                study: first,
                dark: isDark(),
                light: matchMedia('(max-width: 63.99rem), (pointer: coarse)').matches,
                still: matchMedia('(prefers-reduced-motion: reduce)').matches,
                onReady: () => show(true),
                onLost: () => {
                    show(false);
                    // Not from inside the world's own drawing.
                    setTimeout(stop);
                },
            });
            // The visitor may have left the page while the hill was being made, or chosen another class.
            if (gone) return made.destroy();
            world = made;
            if (study.current !== first) made.setStudy(study.current);
            made.play(wanted.current.mood, wanted.current.right);
        };
        const idle = window.requestIdleCallback ?? ((run: () => void) => setTimeout(run, 300));
        // The picture stays if anything of this fails.
        const begin = () => idle(() => void load().catch(() => undefined));
        if (document.readyState === 'complete') begin();
        else window.addEventListener('load', begin, { once: true });

        const themed = () => world?.setDark(isDark());
        const theme = new MutationObserver(themed);
        theme.observe(document.documentElement, { attributeFilter: ['data-theme'] });
        const system = matchMedia('(prefers-color-scheme: dark)');
        system.addEventListener('change', themed);

        return () => {
            gone = true;
            window.removeEventListener('load', begin);
            theme.disconnect();
            system.removeEventListener('change', themed);
            stop();
        };
    }, []);

    const hill = 'absolute inset-x-0 bottom-0 h-[48%] lg:h-[70%] w-full object-cover object-bottom';

    return (
        <div
            ref={host}
            aria-hidden="true"
            className={`stage-sky pointer-events-none fixed inset-x-0 top-0 -z-10 h-lvh overflow-hidden print:hidden ${live ? 'is-live' : ''}`}
        >
            {!live && (
                <>
                    <img
                        src="/images/home/hill-day.webp"
                        alt=""
                        width={900}
                        height={339}
                        loading="lazy"
                        className={`on-light ${hill}`}
                    />
                    <img
                        src="/images/home/hill-night.webp"
                        alt=""
                        width={900}
                        height={339}
                        loading="lazy"
                        className={`on-dark ${hill}`}
                    />
                </>
            )}
        </div>
    );
}

/** The box the tower stands in. Its picture stands there until the live one does. */
export function Tower({ className }: { className: string }) {
    const from = useRef<number>(null);
    const release = () => {
        from.current = null;
        world?.turn(null);
    };

    return (
        <div
            data-frame
            aria-hidden="true"
            className={`touch-pan-y select-none group-data-live:cursor-grab group-data-live:active:cursor-grabbing ${className}`}
            onPointerDown={(e) => {
                from.current = e.clientX;
                e.currentTarget.setPointerCapture(e.pointerId);
            }}
            onPointerMove={(e) => {
                if (from.current === null) return;
                world?.turn((e.clientX - from.current) / 220);
                from.current = e.clientX;
            }}
            onPointerUp={release}
            onPointerCancel={release}
            onClick={() => world?.poke()}
        >
            <img
                src="/images/home/tiger-books.webp"
                alt=""
                width={468}
                height={601}
                draggable={false}
                className="pointer-events-none size-full object-contain object-bottom transition-opacity duration-500 group-data-live:opacity-0"
            />
        </div>
    );
}
