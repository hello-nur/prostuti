import { useEffect, useRef } from 'react';
import { language, say, t } from '@/lib/lang';

export interface Name {
    en: string;
    bn: string;
}

export interface HomeClass {
    slug: string;
    level: string;
    name: Name;
    questions: number;
    chapters: number;
    subjects: { slug: string; icon: string | null; name: Name; questions: number; href: string }[];
}

const digits = ['০', '১', '২', '৩', '৪', '৫', '৬', '৭', '৮', '৯'];
const short: Record<string, Name> = {
    admission: { en: 'Admission', bn: 'ভর্তি' },
    jobs: { en: 'BCS & jobs', bn: 'চাকরি' },
};

/** What the bubble says: only the number for a school class, and a short name for an exam. */
function mark(c: HomeClass) {
    const number = c.slug.match(/^class-(\d)$/)?.[1];
    if (number) return language === 'bn' ? digits[Number(number)] : number;

    return short[c.slug] ? say(short[c.slug].en, short[c.slug].bn) : say(c.name.en, c.name.bn);
}

/** The visitor's class, filled in like a bubble on a board exam's answer sheet. */
export default function ClassPicker({
    classes,
    chosen,
    onChoose,
    onText,
    className = '',
}: {
    classes: HomeClass[];
    chosen: string;
    onChoose: (slug: string) => void;
    /** The color of the chosen name on its filled bubble. */
    onText: string;
    className?: string;
}) {
    const row = useRef<HTMLDivElement>(null);
    // On phones the classes are one row that slides, so the chosen one is brought into sight.
    useEffect(() => {
        const on = row.current?.querySelector<HTMLElement>('[aria-pressed=true]');
        if (on) row.current!.scrollTo({ left: on.offsetLeft - (row.current!.clientWidth - on.offsetWidth) / 2 });
    }, [chosen]);

    return (
        <div
            ref={row}
            role="group"
            aria-label={t('Your class or exam')}
            className={`relative flex flex-wrap gap-1.5 sm:gap-2 ${className}`}
        >
            {classes.map((c) => {
                const on = c.slug === chosen;

                return (
                    <button
                        key={c.slug}
                        type="button"
                        aria-pressed={on}
                        aria-label={say(c.name.en, c.name.bn)}
                        onClick={() => onChoose(c.slug)}
                        className={`relative grid h-11 shrink-0 place-items-center overflow-hidden rounded-full border-2 font-display text-lg leading-none font-bold transition focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-current active:scale-95 ${c.slug.startsWith('class-') ? 'w-[calc((100%-2.75rem)/8)] max-w-11 sm:w-[calc((100%-3.6rem)/8)]' : 'px-2.5 sm:px-3.5'} ${
                            on ? 'border-current' : 'border-current bg-card/90 hover:bg-card'
                        }`}
                    >
                        {on && <span className="absolute inset-0 animate-pencil bg-current" />}
                        <span className={`relative translate-y-px ${on ? onText : ''}`}>{mark(c)}</span>
                    </button>
                );
            })}
        </div>
    );
}
