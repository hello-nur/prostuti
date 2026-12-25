import { Link } from '@inertiajs/react';
import { useEffect, useRef } from 'react';
import SubjectArt from '@/components/SubjectArt';
import { say, t } from '@/lib/lang';

interface Item {
    slug: string;
    name_en: string;
    name_bn: string;
    icon: string | null;
}

/** The student's subjects in one row, to go from one subject's page straight to the same page of another. */
export default function SubjectBar({ subjects, current, base }: { subjects: Item[]; current: string; base: string }) {
    const row = useRef<HTMLUListElement>(null);
    // The row scrolls on a phone, so start where the open subject is seen.
    useEffect(() => {
        const list = row.current;
        if (!list) return;
        const show = () => {
            const on = list.querySelector<HTMLElement>('[aria-current]');
            if (on) list.scrollLeft = on.offsetLeft - (list.clientWidth - on.offsetWidth) / 2;
        };
        show();
        // Again when the letters get their own width, and when the phone is turned.
        void document.fonts.ready.then(show);
        const size = new ResizeObserver(show);
        size.observe(list);
        return () => size.disconnect();
    }, [current]);
    if (!subjects.some((s) => s.slug !== current)) return null;

    return (
        <nav aria-label={t('Change subject')} className="-mx-4 mb-2 sm:mx-0 sm:mb-4 short:mb-2">
            <ul
                ref={row}
                className="relative flex gap-2 overflow-x-auto px-4 py-1 [scrollbar-width:none] sm:px-0 lg:flex-wrap"
            >
                {subjects.map((s) => {
                    const on = s.slug === current;
                    return (
                        <li key={s.slug} className="shrink-0">
                            <Link
                                href={`${base}/${s.slug}`}
                                aria-current={on ? 'page' : undefined}
                                className={`flex min-h-11 items-center gap-2 rounded-xl border py-1 pr-4 pl-2 text-sm font-semibold outline-none focus-visible:ring-2 focus-visible:ring-pri/40 ${on ? 'border-pri bg-pri-soft text-pri' : 'border-line bg-card hover:border-pri/60'}`}
                            >
                                <SubjectArt slug={s.slug} icon={s.icon} className="h-7 w-9 shrink-0" />
                                {say(s.name_en, s.name_bn)}
                            </Link>
                        </li>
                    );
                })}
            </ul>
        </nav>
    );
}
