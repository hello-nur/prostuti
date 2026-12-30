import { type ReactNode, useEffect, useState } from 'react';
import AvatarArt from '@/components/AvatarArt';
import Icon from '@/components/Icon';
import { say, t } from '@/lib/lang';

function Tile({
    title,
    text,
    tone,
    className = '',
    children,
}: {
    title: string;
    text: string;
    tone: string;
    className?: string;
    children: ReactNode;
}) {
    return (
        <article className={`flex flex-col gap-6 rounded-[28px] p-6 sm:p-7 ${tone} ${className}`}>
            <div>
                <h3 className="font-display text-2xl leading-tight font-bold sm:text-[1.75rem]">{title}</h3>
                <p className="mt-1.5 max-w-md leading-relaxed opacity-85">{text}</p>
            </div>
            <div className="mt-auto">{children}</div>
        </article>
    );
}

const Example = () => <p className="mt-4 text-xs opacity-70">{t('Example')}</p>;

function Battle() {
    const racers = [
        { icon: 'tiger', name: t('You'), run: 'animate-race', bar: 'bg-sun', end: 'scale-x-90' },
        { icon: 'owl', name: say('Rafi', 'রাফি'), run: 'animate-race-close', bar: 'bg-[#86b4ff]', end: 'scale-x-[.8]' },
        {
            icon: 'cat',
            name: say('Mim', 'মিম'),
            run: 'animate-race-close [animation-delay:-.6s]',
            bar: 'bg-[#f79ac3]',
            end: 'scale-x-[.7]',
        },
    ];

    return (
        <>
            <ul className="space-y-3">
                {racers.map((r) => (
                    <li key={r.icon} className="flex items-center gap-3">
                        <AvatarArt icon={r.icon} className="size-11" />
                        <span className="w-12 shrink-0 truncate font-semibold">{r.name}</span>
                        <span className="h-5 flex-1 overflow-hidden rounded-full bg-white/12">
                            <span className={`block h-full origin-left rounded-full ${r.bar} ${r.end} ${r.run}`} />
                        </span>
                    </li>
                ))}
            </ul>
            <Example />
        </>
    );
}

function Streak() {
    const days = [t('Sat'), t('Sun'), t('Mon'), t('Tue'), t('Wed'), t('Thu'), t('Fri')];

    return (
        <>
            <ol className="flex justify-between gap-1">
                {days.map((day, i) => (
                    <li key={day} className="flex flex-col items-center gap-1.5 text-xs font-semibold">
                        <span
                            className={`grid size-8 place-items-center rounded-full border-2 border-sun-ink sm:size-9 ${i < 5 ? 'bg-sun-ink text-sun' : ''}`}
                        >
                            {i < 5 && <Icon name="check" className="size-4" />}
                        </span>
                        {day}
                    </li>
                ))}
            </ol>
            <Example />
        </>
    );
}

function Group() {
    const lines = [
        { icon: 'panda', text: say('Can anyone explain vectors?', 'ভেক্টর কেউ বুঝিয়ে দেবে?') },
        { icon: 'elephant', text: say('Join the arrows head to tail!', 'তীরগুলো মাথা থেকে লেজে জোড়া দাও!') },
    ];

    return (
        <>
            <ul className="space-y-2.5">
                {lines.map((line, i) => (
                    <li key={line.icon} className={`flex items-end gap-2 ${i ? 'flex-row-reverse' : ''}`}>
                        <AvatarArt icon={line.icon} className="size-9" />
                        <span
                            className={`max-w-[80%] rounded-2xl bg-card px-4 py-2.5 text-ink ${i ? 'rounded-br-md' : 'rounded-bl-md'}`}
                        >
                            {line.text}
                        </span>
                    </li>
                ))}
            </ul>
            <Example />
        </>
    );
}

const asks = [
    {
        q: say('What is acceleration?', 'ত্বরণ কী?'),
        a: say(
            'How fast velocity changes. A bus that goes from 0 to 20 m/s in 10 seconds has an acceleration of 20 ÷ 10 = 2 m/s².',
            'সময়ের সাথে বেগ কত দ্রুত বদলায়, সেটাই ত্বরণ। একটা বাস 10 সেকেন্ডে 0 থেকে 20 m/s বেগে উঠলে ত্বরণ 20 ÷ 10 = 2 m/s²।',
        ),
    },
    {
        q: say('Why are leaves green?', 'পাতা সবুজ কেন?'),
        a: say(
            'Leaves hold chlorophyll. It takes in red and blue light to make food and sends green light back to your eyes.',
            'পাতায় ক্লোরোফিল থাকে। এটি লাল ও নীল আলো শুষে খাবার বানায়, আর সবুজ আলো ফিরিয়ে দেয়। তাই পাতা সবুজ দেখায়।',
        ),
    },
    {
        q: say('What is 15% of 80?', '80-এর 15% কত?'),
        a: say(
            '10% of 80 is 8, and 5% is half of that, 4. Together: 8 + 4 = 12.',
            '80-এর 10% হলো 8, আর 5% তার অর্ধেক, 4। দুটো মিলে 8 + 4 = 12।',
        ),
    },
];

function Tutor() {
    const [ask, setAsk] = useState(0);
    const [length, setLength] = useState(asks[0].a.length);
    const answer = asks[ask].a;

    useEffect(() => {
        if (length >= answer.length) return;
        const timer = setTimeout(() => setLength(length + 3), 24);

        return () => clearTimeout(timer);
    }, [length, answer]);

    const choose = (i: number) => {
        setAsk(i);
        setLength(window.matchMedia('(prefers-reduced-motion: reduce)').matches ? asks[i].a.length : 0);
    };

    return (
        <>
            <div className="flex flex-wrap gap-2">
                {asks.map((item, i) => (
                    <button
                        key={item.q}
                        type="button"
                        aria-pressed={i === ask}
                        onClick={() => choose(i)}
                        className={`min-h-11 rounded-full border-2 px-4 font-semibold transition ${
                            i === ask ? 'border-grape bg-grape text-card' : 'border-grape/35 hover:border-grape'
                        }`}
                    >
                        {item.q}
                    </button>
                ))}
            </div>
            {/* The whole answer holds the box's height, so nothing jumps while it is written out. */}
            <p className="relative mt-4 rounded-2xl rounded-tl-md bg-card p-4 leading-relaxed text-ink">
                <span className="invisible">{answer}</span>
                <span aria-hidden="true" className="absolute inset-0 p-4">
                    {answer.slice(0, length)}
                </span>
                <span className="sr-only" aria-live="polite">
                    {answer}
                </span>
            </p>
            <p className="mt-4 text-xs opacity-70">
                {t('Example answers. With an account you ask your own questions.')}
            </p>
        </>
    );
}

function Mock() {
    return (
        <>
            <div className="flex items-end justify-between gap-4">
                <p className="font-display text-6xl leading-none font-extrabold tabular-nums">24:51</p>
                <p className="text-right text-sm font-semibold">{t('17 of 30 answered')}</p>
            </div>
            <div aria-hidden="true" className="mt-4 grid grid-cols-10 gap-1.5">
                {Array.from({ length: 30 }, (_, i) => (
                    <span
                        key={i}
                        className={`aspect-square rounded-full border-2 border-current ${i < 17 ? 'bg-current' : 'opacity-40'}`}
                    />
                ))}
            </div>
            <Example />
        </>
    );
}

/** What a free account adds, each shown doing its job. */
export default function AccountTiles({ battles, tutor }: { battles: boolean; tutor: boolean }) {
    return (
        <div className="grid grid-cols-1 gap-4 lg:grid-cols-6">
            {battles && (
                <Tile
                    title={t('Battle your friends, live')}
                    text={t('Same questions, same time. See who gets there first.')}
                    tone="bg-board text-white"
                    className="lg:col-span-3"
                >
                    <Battle />
                </Tile>
            )}
            <Tile
                title={t('A little every day')}
                text={t('Finish the Daily Dose, keep your streak and earn XP.')}
                tone="bg-sun text-sun-ink"
                className={battles ? 'lg:col-span-3' : 'lg:col-span-6'}
            >
                <Streak />
            </Tile>
            <Tile
                title={t('Study groups')}
                text={t('Open a group with your classmates. Post, share chapters and practise together.')}
                tone="bg-sky-soft text-ink"
                className={'lg:col-span-3'}
            >
                <Group />
            </Tile>
            <Tile
                title={t('Mock tests like the real exam')}
                text={t('Set the time and negative marking, then see every right answer.')}
                tone="bg-omr-soft text-ink"
                className={'lg:col-span-3'}
            >
                <Mock />
            </Tile>
            {tutor && (
                <Tile
                    title={t('An AI tutor that explains')}
                    text={t('Stuck on something? Ask in your own words. Tap a question to see.')}
                    tone="bg-grape-soft text-ink"
                    className="lg:col-span-6"
                >
                    <Tutor />
                </Tile>
            )}
        </div>
    );
}
