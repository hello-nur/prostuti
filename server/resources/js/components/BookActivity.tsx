import { useId, useState, type ReactNode } from 'react';
import { Inline } from '@/components/AIText';
import { drawnAt, pictureOf, type BookActivity as Activity, type Picture } from '@/lib/bookText';
import { bookDigits } from '@/lib/books';
import { t } from '@/lib/lang';

const button =
    'min-h-11 rounded-full border px-4 py-1.5 text-[0.88em] leading-snug font-semibold outline-none focus-visible:ring-2 focus-visible:ring-paper-ink/40 disabled:opacity-40';
const on = 'border-[#0b5d45] bg-[#0b5d45] text-white';
const off = 'border-paper-ink/25 bg-paper hover:border-[#0b5d45]';

/** An activity beside the idea it explains: something to follow, try, change or tap. */
export default function BookActivity({ activity }: { activity: Activity }) {
    switch (activity.kind) {
        case 'steps':
            return <Steps {...activity} />;
        case 'try':
            return <Try {...activity} />;
        case 'slider':
            return <Slider {...activity} />;
        case 'tap':
            return <Tap {...activity} />;
    }
}

function Frame({ label, question = '', children }: { label: string; question?: string; children: ReactNode }) {
    return (
        <section
            className="my-6 overflow-hidden rounded-2xl border-2 border-[#0b5d45]/25 bg-white shadow-sm"
            aria-label={label}
        >
            <p className="bg-[#0b5d45]/8 px-4 py-2 text-[0.82em] font-bold text-[#0b5d45]">{label}</p>
            <div className="p-3 sm:p-4">
                {question && (
                    <p className="mb-3 font-bold">
                        <Inline text={question} />
                    </p>
                )}
                {children}
            </div>
        </section>
    );
}

function Drawing({ picture, alt }: { picture: Picture; alt: string }) {
    const src = pictureOf(picture);
    return src ? (
        <img
            src={src}
            alt={alt}
            className="aspect-8/5 w-full rounded-lg border border-paper-ink/15 bg-white object-contain"
        />
    ) : null;
}

/** What the student sees happen, read out when it changes. It keeps its height, so the page does not jump. */
function Explained({ name, text }: { name?: string; text: string }) {
    return (
        <div className="mt-3 min-h-[5.25em]" aria-live="polite">
            {name && (
                <p className="font-bold text-[#0b5d45]">
                    <Inline text={name} />
                </p>
            )}
            <Inline text={text} />
        </div>
    );
}

function Steps({ steps }: Extract<Activity, { kind: 'steps' }>) {
    const [at, setAt] = useState(0);
    const now = Math.min(at, steps.length - 1);

    return (
        <Frame label={t('Step by step')}>
            <div className="mb-3 flex flex-wrap gap-2">
                {steps.map((s, i) => (
                    <button
                        key={i}
                        type="button"
                        aria-pressed={i === now}
                        onClick={() => setAt(i)}
                        className={`${button} ${i === now ? on : off}`}
                    >
                        {s.name}
                    </button>
                ))}
            </div>
            <Drawing key={now} picture={steps[now]} alt={steps[now].name} />
            <Explained text={steps[now].text} />
            <div className="mt-2 flex justify-between gap-2">
                <button
                    type="button"
                    className={`${button} ${off}`}
                    disabled={now === 0}
                    onClick={() => setAt(now - 1)}
                >
                    ← {t('Step before')}
                </button>
                <button
                    type="button"
                    className={`${button} ${off}`}
                    disabled={now === steps.length - 1}
                    onClick={() => setAt(now + 1)}
                >
                    {t('Next step')} →
                </button>
            </div>
        </Frame>
    );
}

function Try({ question, before, options }: Extract<Activity, { kind: 'try' }>) {
    const [chosen, setChosen] = useState<number | null>(null);
    const [tried, setTried] = useState<number[]>([]);
    const result = chosen === null ? undefined : options[chosen];

    return (
        <Frame label={t('Try it')} question={question}>
            <Drawing
                key={chosen}
                picture={result && pictureOf(result) ? result : before}
                alt={result?.name ?? question}
            />
            <div className="mt-3 flex flex-wrap gap-2">
                {options.map((o, i) => (
                    <button
                        key={i}
                        type="button"
                        aria-pressed={i === chosen}
                        onClick={() => {
                            setChosen(i);
                            setTried([...new Set([...tried, i])]);
                        }}
                        className={`${button} ${i === chosen ? on : off}`}
                    >
                        {tried.includes(i) && <span aria-hidden="true">✓ </span>}
                        {o.name}
                    </button>
                ))}
            </div>
            {result ? (
                <Explained text={result.text} />
            ) : (
                <Explained text={t('Choose one and see what happens. Then try the others.')} />
            )}
        </Frame>
    );
}

function Slider({ question, picture, range, bands }: Extract<Activity, { kind: 'slider' }>) {
    const [value, setValue] = useState(range.from);
    const id = useId();
    const now = Math.min(Math.max(value, range.from), range.to);
    const band = bands.findLast((b) => b.from <= now) ?? bands[0];
    // The text's own language decides the digits: a Bangla book has Bangla ones whatever language the menus are in.
    const bangla = /[\u0980-\u09ff]/.test(question + band.text);
    const shown =
        `${String(now).replace(/\d/g, (d) => bookDigits(Number(d), bangla ? 'bn' : 'en'))} ${range.unit}`.trim();

    return (
        <Frame label={t('Change it and see')} question={question}>
            <Drawing picture={pictureOf(band) ? band : drawnAt(picture, now, range)} alt={band.name} />
            <label htmlFor={id} className="mt-3 flex items-center gap-4">
                <span className="min-w-20 shrink-0 text-center text-[1.15em] font-bold text-[#0b5d45]">{shown}</span>
                <input
                    id={id}
                    type="range"
                    min={range.from}
                    max={range.to}
                    step={range.by}
                    value={now}
                    aria-valuetext={shown}
                    aria-label={question || t('Change it and see')}
                    onChange={(e) => setValue(Number(e.target.value))}
                    className="h-11 min-w-0 flex-1 cursor-pointer rounded-lg accent-[#0b5d45] outline-none focus-visible:ring-2 focus-visible:ring-[#0b5d45]/50"
                />
            </label>
            <Explained name={band.name} text={band.text} />
        </Frame>
    );
}

function Tap({ question, picture, spots }: Extract<Activity, { kind: 'tap' }>) {
    const [at, setAt] = useState<number | null>(null);
    const spot = at === null ? undefined : spots[at];

    return (
        <Frame label={t('Tap the picture')} question={question}>
            <div className="relative">
                <img
                    src={pictureOf(spot && pictureOf(spot) ? spot : picture)}
                    alt={spot?.name ?? question}
                    className="h-auto w-full rounded-lg border border-paper-ink/15"
                />
                {spots.map((s, i) => (
                    <button
                        key={i}
                        type="button"
                        aria-label={s.name}
                        aria-pressed={i === at}
                        onClick={() => setAt(i)}
                        style={{ left: `${s.x}%`, top: `${s.y}%` }}
                        className="group absolute grid size-11 -translate-1/2 place-items-center rounded-full outline-none"
                    >
                        {i !== at && (
                            <span
                                aria-hidden="true"
                                className="absolute size-7 rounded-full bg-[#0b5d45]/50 motion-safe:animate-ping"
                            />
                        )}
                        <span
                            aria-hidden="true"
                            className={`relative grid size-7 place-items-center rounded-full border-2 text-sm leading-none font-bold shadow-md group-focus-visible:ring-4 group-focus-visible:ring-sun ${i === at ? 'border-white bg-[#0b5d45] text-white' : 'border-[#0b5d45] bg-white text-[#0b5d45]'}`}
                        >
                            {i === at ? '✓' : '+'}
                        </span>
                    </button>
                ))}
            </div>
            {spot ? (
                <Explained name={spot.name} text={spot.text} />
            ) : (
                <Explained text={t('Tap a + in the picture to learn about it.')} />
            )}
        </Frame>
    );
}
