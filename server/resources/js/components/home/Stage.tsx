import { type ReactNode, useEffect, useLayoutEffect, useRef, useState } from 'react';
import { say } from '@/lib/lang';
import type { Level } from '@/world/things';
import type { Spot, World } from '@/world/world';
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

interface Entry {
    spot: Spot;
    mood: Mood;
    right: number;
    seen: boolean;
    /** Told whether the live world is in this place now. */
    onLive: (live: boolean) => void;
}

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

/**
 * The page has one 3D world. It moves to the stage that is on the screen, so a phone never holds two.
 * three.js is large, so it loads after everything else on the page.
 */
const director = {
    entries: new Set<Entry>(),
    world: null as World | null,
    at: null as Entry | null,
    state: 'off' as 'off' | 'loading' | 'on' | 'failed',
    stop: () => {},

    add(entry: Entry) {
        this.entries.add(entry);
        if (this.state === 'off') this.start();
    },
    drop(entry: Entry) {
        this.entries.delete(entry);
        if (this.at === entry) this.at = null;
        if (this.entries.size) return;
        this.stop();
        this.world?.destroy();
        this.world = null;
        this.state = 'off';
    },
    start() {
        if (!worthLoading()) return;
        this.state = 'loading';
        let gone = false;
        const idle = window.requestIdleCallback ?? ((run: () => void) => setTimeout(run, 300));
        const begin = () =>
            idle(async () => {
                try {
                    if (gone) return;
                    const [{ makeWorld }] = await Promise.all([
                        import('@/world/world'),
                        document.fonts.load('700 40px "Anek Bangla"', 'অA'),
                    ]);
                    if (gone) return;
                    const entry = [...this.entries].find((e) => e.seen) ?? [...this.entries][0];
                    const { spot } = entry;
                    const world = await makeWorld({
                        canvas: Object.assign(document.createElement('canvas'), {
                            className: 'absolute inset-0 block size-full',
                        }),
                        spot,
                        dark: isDark(),
                        light: matchMedia('(max-width: 63.99rem), (pointer: coarse)').matches,
                        still: matchMedia('(prefers-reduced-motion: reduce)').matches,
                        onReady: () => {
                            this.state = 'on';
                            this.at?.onLive(true);
                            this.choose();
                        },
                        onLost: () => {
                            this.at?.onLive(false);
                            this.state = 'failed';
                        },
                    });
                    // The visitor may have left the page while the hill was being made.
                    if (gone) return world.destroy();
                    this.world = world;
                    this.at = entry;
                    // Or chosen another class.
                    if (entry.spot !== spot) world.show(entry.spot);
                    world.play(entry.mood, entry.right);
                } catch {
                    this.state = 'failed';
                }
            });
        if (document.readyState === 'complete') begin();
        else window.addEventListener('load', begin, { once: true });

        const themed = () => this.world?.setDark(isDark());
        const theme = new MutationObserver(themed);
        theme.observe(document.documentElement, { attributeFilter: ['data-theme'] });
        const system = matchMedia('(prefers-color-scheme: dark)');
        system.addEventListener('change', themed);
        this.stop = () => {
            gone = true;
            window.removeEventListener('load', begin);
            theme.disconnect();
            system.removeEventListener('change', themed);
        };
    },
    choose() {
        if (this.state !== 'on' || !this.world || this.at?.seen) return;
        const next = [...this.entries].find((e) => e.seen);
        if (!next || next === this.at) return;
        this.at?.onLive(false);
        this.at = next;
        this.world.show(next.spot);
        this.world.play(next.mood, next.right);
        next.onLive(true);
    },
};

/**
 * A place for the live 3D world: a tiger on a tower of the class's books, on a hill in Bangladesh. The picture under it
 * stays until the world is ready, and for good on devices that can't draw it.
 */
export default function Stage({
    current,
    level,
    base,
    mood = 'idle',
    right = 0,
    frameClass,
    children,
}: {
    current: HomeClass;
    /** Dresses the tiger for another level than the class's own. */
    level?: Level;
    base: number;
    mood?: Mood;
    right?: number;
    /** Where the tower stands inside the section. */
    frameClass: string;
    children?: ReactNode;
}) {
    const host = useRef<HTMLDivElement>(null);
    const frame = useRef<HTMLDivElement>(null);
    const entry = useRef<Entry>(null);
    const [live, setLive] = useState(false);
    const from = useRef<number>(null);

    useLayoutEffect(() => {
        const spot = {
            host: host.current!,
            frame: frame.current!,
            base,
            study: { level: level ?? levelOf(current.slug), titles: current.subjects.map((s) => subjectName(s.name)) },
        };
        if (entry.current) {
            entry.current.spot = spot;
            if (director.at === entry.current) director.world?.show(spot);
        } else entry.current = { spot, mood, right, seen: false, onLive: setLive };
    }, [current, level, base]);

    useLayoutEffect(() => {
        const mine = entry.current!;
        mine.mood = mood;
        mine.right = right;
        if (director.at === mine) director.world?.play(mood, right);
    }, [mood, right]);

    useEffect(() => {
        const mine = entry.current!;
        const near = new IntersectionObserver(([e]) => {
            mine.seen = e.isIntersecting;
            director.choose();
        });
        near.observe(host.current!);
        director.add(mine);

        return () => {
            near.disconnect();
            director.drop(mine);
        };
    }, []);

    const here = () => (director.at === entry.current ? director.world : null);

    return (
        <>
            <div ref={host} aria-hidden="true" className={`world-host absolute inset-0 ${live ? 'is-live' : ''}`} />
            <div
                ref={frame}
                aria-hidden="true"
                className={`touch-pan-y select-none ${live ? 'cursor-grab active:cursor-grabbing' : ''} ${frameClass}`}
                onPointerDown={(e) => {
                    from.current = e.clientX;
                    e.currentTarget.setPointerCapture(e.pointerId);
                }}
                onPointerMove={(e) => {
                    if (from.current === null) return;
                    here()?.turn((e.clientX - from.current) / 220);
                    from.current = e.clientX;
                }}
                onPointerUp={() => {
                    from.current = null;
                    here()?.turn(null);
                }}
                onPointerCancel={() => {
                    from.current = null;
                    here()?.turn(null);
                }}
                onClick={() => here()?.poke()}
            >
                {!live && (
                    <span className="absolute top-[84%] left-1/2 h-[200vh] w-[max(230vw,90rem)] -translate-x-1/2 rounded-t-[50%_12rem] bg-linear-to-b from-[light-dark(#7db043,#1f5a2c)] to-[light-dark(#5c9430,#143c20)] to-[30rem]" />
                )}
                <img
                    src="/images/home/tiger-books.webp"
                    alt=""
                    width={624}
                    height={802}
                    draggable={false}
                    className={`pointer-events-none relative size-full object-contain object-bottom transition-opacity duration-500 ${live ? 'opacity-0' : ''}`}
                />
                {children}
            </div>
        </>
    );
}
