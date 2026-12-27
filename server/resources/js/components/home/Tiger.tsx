export type Mood = 'idle' | 'think' | 'happy' | 'oops' | 'proud';

const mouths: Record<Mood, string> = {
    idle: 'M88 113c5 6 19 6 24 0',
    think: 'M90 114c5 5 14 4 19-1',
    happy: 'M84 111c4 16 28 16 32 0z',
    oops: 'M90 119c5-7 15-7 20 0',
    proud: 'M82 110c4 19 32 19 36 0z',
};

/** The tiger that sits on the question card and reacts to every answer. */
export default function Tiger({ mood, className = '' }: { mood: Mood; className?: string }) {
    const open = mood === 'happy' || mood === 'proud';
    const look = mood === 'think' ? 'translate(-3 4)' : mood === 'oops' ? 'translate(0 3)' : 'translate(0 2)';

    return (
        <svg viewBox="0 0 200 150" aria-hidden="true" className={`overflow-visible ${className}`}>
            <g key={mood} className={open ? 'animate-hop' : mood === 'oops' ? 'animate-shake' : ''}>
                <circle cx="48" cy="36" r="20" fill="#e8741a" />
                <circle cx="152" cy="36" r="20" fill="#e8741a" />
                <circle cx="48" cy="37" r="10" fill="#ffe3c2" />
                <circle cx="152" cy="37" r="10" fill="#ffe3c2" />
                <path d="M30 160V84c0-42 30-66 70-66s70 24 70 66v76z" fill="#f78f2e" />
                <g fill="none" stroke="#3a2415" strokeWidth="8" strokeLinecap="round">
                    <path d="M100 19v21M80 23l5 15M120 23l-5 15" />
                    <path d="M32 78l17 4M31 97l16-1M168 78l-17 4M169 97l-16-1" />
                </g>
                <ellipse cx="100" cy="112" rx="34" ry="25" fill="#fff6e8" />
                <g className="animate-blink [transform-box:fill-box] [transform-origin:center]">
                    <circle cx="71" cy="75" r="13" fill="#fff" />
                    <circle cx="129" cy="75" r="13" fill="#fff" />
                    <g transform={look}>
                        <circle cx="72" cy="75" r="7.5" fill="#2a1a10" />
                        <circle cx="128" cy="75" r="7.5" fill="#2a1a10" />
                        <circle cx="75" cy="72" r="2.5" fill="#fff" />
                        <circle cx="131" cy="72" r="2.5" fill="#fff" />
                    </g>
                </g>
                {mood === 'oops' && (
                    <path
                        d="M58 58l20-5M142 58l-20-5"
                        stroke="#3a2415"
                        strokeWidth="5"
                        strokeLinecap="round"
                        fill="none"
                    />
                )}
                <path d="M91 95h18l-9 10z" fill="#3a2415" />
                <path
                    d={mouths[mood]}
                    fill={open ? '#8c2417' : 'none'}
                    stroke="#3a2415"
                    strokeWidth="4.5"
                    strokeLinecap="round"
                    strokeLinejoin="round"
                />
            </g>
        </svg>
    );
}

/** Its paws, drawn over the card's top edge so it seems to hold on to it. */
export function Paws({ className = '' }: { className?: string }) {
    const paw = (x: number) => (
        <g key={x}>
            <rect x={x} y="2" width="40" height="28" rx="14" fill="#f78f2e" />
            <path d={`M${x + 14} 20v8M${x + 26} 20v8`} stroke="#3a2415" strokeWidth="3.5" strokeLinecap="round" />
        </g>
    );

    return (
        <svg viewBox="0 0 200 32" aria-hidden="true" className={className}>
            {[14, 146].map(paw)}
        </svg>
    );
}
