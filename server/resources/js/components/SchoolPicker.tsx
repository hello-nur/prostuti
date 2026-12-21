import { router } from '@inertiajs/react';
import { useEffect, useState } from 'react';

interface School {
    id: number;
    name_en: string;
    name_bn: string;
    district: string;
    eiin: string | null;
}

/** Search the schools list and save the student's pick. */
export default function SchoolPicker({ current }: { current: School | null }) {
    const [q, setQ] = useState('');
    const [found, setFound] = useState<School[]>([]);

    useEffect(() => {
        if (q.trim().length < 2) {
            setFound([]);
            return;
        }
        const timer = setTimeout(() => {
            fetch(`/school-search?q=${encodeURIComponent(q)}`, { headers: { Accept: 'application/json' } })
                .then((r) => r.json())
                .then((d) => setFound(d.schools ?? []))
                .catch(() => setFound([]));
        }, 250);
        return () => clearTimeout(timer);
    }, [q]);

    const pick = (id: number | null) => {
        router.put('/profile/school', { school_id: id }, { preserveScroll: true, onSuccess: () => setQ('') });
    };

    return (
        <div>
            <p className="text-sm">
                {current ? (
                    <>
                        <b>{current.name_en}</b> · {current.name_bn}{' '}
                        <span className="text-mute">({current.district})</span>{' '}
                        <button type="button" className="text-xs text-mute hover:text-bad" onClick={() => pick(null)}>
                            Clear
                        </button>
                    </>
                ) : (
                    <span className="text-mute">Pick your school to join the weekly school battle.</span>
                )}
            </p>
            <input
                className="field mt-2"
                placeholder="Search by name or EIIN · নাম বা EIIN"
                value={q}
                onChange={(e) => setQ(e.target.value)}
                // The picker sits inside the profile form: Enter here searches, it must not save the profile.
                onKeyDown={(e) => e.key === 'Enter' && e.preventDefault()}
                aria-label="Search schools"
            />
            {found.length > 0 && (
                <ul className="card mt-1 max-h-60 divide-y divide-line overflow-auto text-sm">
                    {found.map((s) => (
                        <li key={s.id}>
                            <button
                                type="button"
                                className="w-full p-2 text-left hover:bg-pri-soft"
                                onClick={() => pick(s.id)}
                            >
                                {s.name_en} · {s.name_bn} <span className="text-xs text-mute">{s.district}</span>
                            </button>
                        </li>
                    ))}
                </ul>
            )}
        </div>
    );
}
