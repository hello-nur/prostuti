import { useState } from 'react';

/** The colours of the charts, checked for colour-blind readers on the light and the dark card. */
export const chartInk = {
    right: 'light-dark(#1f5fc4, #3987e5)',
    wrong: 'light-dark(#c2412a, #d95926)',
    rest: 'var(--color-line)',
};

export interface Part {
    label: string;
    value: number;
    ink: string;
}

export interface Bar {
    key: string;
    /** What the bar is about, in full, such as "Monday 21 December". */
    title: string;
    /** The short name under the bar, shown for some bars only. */
    tick: string;
    parts: Part[];
    /** More to say about the bar when it is pointed at. */
    notes?: string[];
}

/** A round number at or above the highest bar, that halves without a fraction. */
function top(most: number) {
    if (most <= 2) return 2;
    const step = 10 ** Math.floor(Math.log10(most));
    return [1, 2, 4, 6, 8, 10].map((n) => n * step).find((n) => n >= most && n % 2 === 0) ?? 10 * step;
}

/** Bars side by side, each of one or more parts. Pointing at a bar, or moving to it with Tab, shows its numbers. */
export function Bars({
    bars,
    label,
    unit = '',
    ticks = 7,
    chosen,
    onChoose,
}: {
    bars: Bar[];
    label: string;
    unit?: string;
    /** About how many names to show under the bars. */
    ticks?: number;
    chosen?: string;
    onChoose?: (key: string) => void;
}) {
    const [at, setAt] = useState<number | null>(null);
    const sum = (b: Bar) => b.parts.reduce((n, p) => n + p.value, 0);
    const high = top(Math.max(0, ...bars.map(sum)));
    const every = Math.max(1, Math.ceil(bars.length / ticks));
    const shown = at === null ? null : bars[at];

    return (
        <div className="relative mt-3" role="group" aria-label={label}>
            <div className="flex gap-2">
                <div className="flex h-40 w-8 flex-col justify-between text-right text-xs text-mute tabular-nums">
                    {[high, high / 2, 0].map((n) => (
                        <span key={n} className="-my-2">
                            {n.toLocaleString()}
                        </span>
                    ))}
                </div>
                <div className="relative h-40 min-w-0 flex-1">
                    {[0, 50, 100].map((y) => (
                        <div key={y} className="absolute inset-x-0 border-t border-line" style={{ top: `${y}%` }} />
                    ))}
                    <div className="absolute inset-0 flex" onPointerLeave={() => setAt(null)}>
                        {bars.map((b, i) => {
                            const words = [
                                b.title,
                                ...b.parts.map((p) => `${p.label} ${p.value}${unit}`),
                                ...(b.notes ?? []),
                            ].join(', ');
                            const hit = `group flex h-full min-w-0 flex-1 flex-col justify-end px-px ${
                                b.key === chosen ? 'bg-pri-soft' : ''
                            }`;
                            const stack = (
                                <span
                                    className="mx-auto flex w-full max-w-6 flex-col-reverse gap-0.5 group-hover:opacity-75"
                                    style={{ height: `${(sum(b) / high) * 100}%` }}
                                >
                                    {b.parts
                                        .filter((p) => p.value > 0)
                                        .map((p, n, all) => (
                                            <span
                                                key={p.label}
                                                className={n === all.length - 1 ? 'rounded-t' : ''}
                                                style={{ flex: `${p.value} 1 0`, background: p.ink, minHeight: 1 }}
                                            />
                                        ))}
                                </span>
                            );
                            return onChoose ? (
                                <button
                                    key={b.key}
                                    type="button"
                                    className={hit}
                                    aria-label={words}
                                    aria-pressed={b.key === chosen}
                                    onPointerEnter={() => setAt(i)}
                                    onFocus={() => setAt(i)}
                                    onBlur={() => setAt(null)}
                                    onClick={() => onChoose(b.key)}
                                >
                                    {stack}
                                </button>
                            ) : (
                                <span
                                    key={b.key}
                                    role="img"
                                    className={hit}
                                    aria-label={words}
                                    onPointerEnter={() => setAt(i)}
                                >
                                    {stack}
                                </span>
                            );
                        })}
                    </div>
                    {shown && at !== null && (
                        <div
                            className="card pointer-events-none absolute bottom-full z-10 mb-1 w-max max-w-52 p-2 text-xs shadow-lg"
                            style={
                                at < bars.length / 2
                                    ? { left: `${(at / bars.length) * 100}%` }
                                    : { right: `${((bars.length - 1 - at) / bars.length) * 100}%` }
                            }
                        >
                            <p className="font-medium">{shown.title}</p>
                            {shown.parts.map((p) => (
                                <p key={p.label} className="mt-0.5 flex items-center gap-1.5">
                                    <span className="h-0.5 w-3" style={{ background: p.ink }} />
                                    <strong className="tabular-nums">
                                        {p.value.toLocaleString()}
                                        {unit}
                                    </strong>
                                    <span className="text-mute">{p.label}</span>
                                </p>
                            ))}
                            {shown.notes?.map((n) => (
                                <p key={n} className="mt-0.5 text-mute">
                                    {n}
                                </p>
                            ))}
                        </div>
                    )}
                </div>
            </div>
            <div className="mt-2 ml-10 flex text-xs text-mute" aria-hidden="true">
                {bars.map((b, i) => (
                    <span key={b.key} className="relative h-4 min-w-0 flex-1">
                        {i % every === 0 && (
                            <span
                                className={`absolute whitespace-nowrap ${
                                    bars.length > ticks ? 'left-0' : 'left-1/2 -translate-x-1/2'
                                }`}
                            >
                                {b.tick}
                            </span>
                        )}
                    </span>
                ))}
            </div>
        </div>
    );
}

/** What each colour of a chart stands for. */
export function Legend({ parts }: { parts: Omit<Part, 'value'>[] }) {
    return (
        <ul className="mt-1 flex flex-wrap gap-x-4 gap-y-1 text-xs text-mute">
            {parts.map((p) => (
                <li key={p.label} className="flex items-center gap-1.5">
                    <span className="size-2.5 rounded-sm" style={{ background: p.ink }} />
                    {p.label}
                </li>
            ))}
        </ul>
    );
}

/** A share of right answers as a short line, with its number beside it. */
export function Share({ right, of }: { right: number; of: number }) {
    if (of === 0) return <span className="text-mute">–</span>;
    const percent = Math.round((right / of) * 100);
    return (
        <span className="flex items-center gap-2">
            <span className="h-2 w-20 overflow-hidden rounded-full bg-line">
                <span
                    className="block h-full rounded-full"
                    style={{ width: `${percent}%`, background: chartInk.right }}
                />
            </span>
            <span className="tabular-nums">{percent}%</span>
        </span>
    );
}
