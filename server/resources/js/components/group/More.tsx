import { useEffect, useRef, useState } from 'react';

export interface Choice {
    text: string;
    onClick: () => void;
    bad?: boolean;
}

/** The three dots: what else can be done, folded away until it is asked for. */
export default function More({ label, choices }: { label: string; choices: Choice[] }) {
    const [open, setOpen] = useState(false);
    const box = useRef<HTMLDivElement>(null);
    useEffect(() => {
        if (!open) return;
        const close = (e: Event) => {
            if (e instanceof KeyboardEvent ? e.key === 'Escape' : !box.current?.contains(e.target as Node))
                setOpen(false);
        };
        document.addEventListener('pointerdown', close);
        document.addEventListener('keydown', close);
        return () => {
            document.removeEventListener('pointerdown', close);
            document.removeEventListener('keydown', close);
        };
    }, [open]);
    if (choices.length === 0) return null;

    return (
        <div ref={box} className="relative shrink-0">
            <button
                type="button"
                aria-label={label}
                aria-expanded={open}
                className="grid size-10 place-items-center rounded-full text-lg leading-none text-mute hover:bg-pri-soft hover:text-pri"
                onClick={() => setOpen(!open)}
            >
                <span aria-hidden="true">•••</span>
            </button>
            {open && (
                <ul className="card absolute right-0 z-20 mt-1 w-60 overflow-hidden py-1 text-sm">
                    {choices.map((c) => (
                        <li key={c.text}>
                            <button
                                type="button"
                                className={`block w-full px-4 py-2.5 text-start font-medium hover:bg-pri-soft ${c.bad ? 'text-bad' : ''}`}
                                onClick={() => {
                                    setOpen(false);
                                    c.onClick();
                                }}
                            >
                                {c.text}
                            </button>
                        </li>
                    ))}
                </ul>
            )}
        </div>
    );
}
