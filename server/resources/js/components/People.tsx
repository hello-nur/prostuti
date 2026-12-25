import { router } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';
import { say, t } from '@/lib/lang';

/** A friend or another student, with what helps to recognise a classmate. */
export interface Person {
    user_id: number;
    name: string;
    online: boolean;
    asked?: boolean;
    track_en?: string;
    track_bn?: string;
    school_en?: string;
    school_bn?: string;
}

/** One student: a green dot when online, their name, class and school, and what can be done. */
export function PersonRow({ person, children }: { person: Person; children?: React.ReactNode }) {
    const group = say(person.track_en, person.track_bn);
    const school = say(person.school_en, person.school_bn);
    return (
        <li className="flex items-center gap-3 py-2.5">
            <span className="relative grid size-10 shrink-0 place-items-center rounded-full bg-pri-soft font-bold text-pri">
                <span aria-hidden="true">{Array.from(person.name)[0]?.toUpperCase()}</span>
                {person.online && (
                    <span className="absolute right-0 bottom-0 size-3 rounded-full bg-ok ring-2 ring-card" />
                )}
            </span>
            <span className="min-w-0 flex-1">
                <span className="block truncate font-medium">{person.name}</span>
                <span className="block truncate text-xs text-mute">
                    {person.online && <span className="font-semibold text-ok">{t('Online')}</span>}
                    {person.online && group && ' · '}
                    {group}
                </span>
                {school && <span className="block text-xs text-mute">{school}</span>}
            </span>
            {children}
        </li>
    );
}

/** The search box: it looks while the student types, and keeps the words in the address so the page can refresh. */
export function PeopleSearch({ url, search, only }: { url: string; search: string; only: string[] }) {
    const [text, setText] = useState(search);
    const asked = useRef(search);
    useEffect(() => {
        if (text.trim() === asked.current) return;
        const id = setTimeout(() => {
            asked.current = text.trim();
            router.get(url, asked.current ? { q: asked.current } : {}, {
                only,
                preserveState: true,
                preserveScroll: true,
                replace: true,
            });
        }, 400);
        return () => clearTimeout(id);
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [text]);
    return (
        <input
            type="search"
            className="field mt-2"
            aria-label={t('Search by name, school or college')}
            placeholder={t('Search by name, school or college')}
            maxLength={100}
            value={text}
            onChange={(e) => setText(e.target.value)}
        />
    );
}

export function MorePeople({
    url,
    search,
    shown,
    only,
}: {
    url: string;
    search: string;
    shown: number;
    only: string[];
}) {
    return (
        <button
            className="btn-soft mt-2 w-full"
            onClick={() =>
                router.get(
                    url,
                    { ...(search && { q: search }), shown },
                    { only, preserveState: true, preserveScroll: true, replace: true },
                )
            }
        >
            {t('Show more')}
        </button>
    );
}
