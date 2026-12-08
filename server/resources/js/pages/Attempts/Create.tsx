import { useForm } from '@inertiajs/react';
import { useMemo, useState } from 'react';
import AppLayout from '@/layouts/AppLayout';
import type { Chapter, Subject, Track } from '@/types';

export default function Create({
    track,
    subjects,
    chapters,
}: {
    track: Track;
    subjects: Subject[];
    chapters: Chapter[];
}) {
    const form = useForm({
        mode: 'mock',
        subject_ids: [] as number[],
        chapter_ids: [] as number[],
        count: 25,
        minutes: 25,
        negative: track.negative_mark > 0,
    });
    const [open, setOpen] = useState<number | null>(null);
    const bySubject = useMemo(() => {
        const map = new Map<number, Chapter[]>();
        chapters.forEach((c) => map.set(c.subject_id, [...(map.get(c.subject_id) ?? []), c]));
        return map;
    }, [chapters]);

    const toggleSubject = (id: number) => {
        const on = form.data.subject_ids.includes(id);
        const own = (bySubject.get(id) ?? []).map((c) => c.id);
        form.setData({
            ...form.data,
            subject_ids: on ? form.data.subject_ids.filter((x) => x !== id) : [...form.data.subject_ids, id],
            chapter_ids: on ? form.data.chapter_ids.filter((x) => !own.includes(x)) : form.data.chapter_ids,
        });
    };
    const toggleChapter = (c: Chapter) => {
        const on = form.data.chapter_ids.includes(c.id);
        form.setData({
            ...form.data,
            subject_ids: form.data.subject_ids.includes(c.subject_id)
                ? form.data.subject_ids
                : [...form.data.subject_ids, c.subject_id],
            chapter_ids: on ? form.data.chapter_ids.filter((x) => x !== c.id) : [...form.data.chapter_ids, c.id],
        });
    };
    const pool = form.data.subject_ids.reduce((n, id) => {
        const own = bySubject.get(id) ?? [];
        const chosen = own.filter((c) => form.data.chapter_ids.includes(c.id));
        return n + (chosen.length ? chosen : own).reduce((m, c) => m + (c.questions_count ?? 0), 0);
    }, 0);

    return (
        <AppLayout title="New mock test">
            <form
                onSubmit={(e) => {
                    e.preventDefault();
                    form.post('/tests');
                }}
                className="grid gap-6 lg:grid-cols-[1fr_320px]"
            >
                <section>
                    <h1 className="text-2xl font-bold">New mock test</h1>
                    <p className="mt-1 text-sm text-mute">
                        Pick subjects. Open a subject to choose only some chapters; otherwise the whole subject is used.
                    </p>
                    {form.errors.subject_ids && <p className="mt-3 text-sm text-bad">{form.errors.subject_ids}</p>}
                    <ul className="card mt-4 divide-y divide-line">
                        {subjects.map((s) => {
                            const own = bySubject.get(s.id) ?? [];
                            const chosen = own.filter((c) => form.data.chapter_ids.includes(c.id)).length;
                            return (
                                <li key={s.id}>
                                    <div className="flex items-center gap-3 p-3">
                                        <input
                                            type="checkbox"
                                            aria-label={`Use ${s.name_en}`}
                                            checked={form.data.subject_ids.includes(s.id)}
                                            onChange={() => toggleSubject(s.id)}
                                            className="size-4 accent-[var(--color-pri)]"
                                        />
                                        <span className="min-w-0 flex-1">
                                            <span className="block text-sm font-medium">{s.name_en}</span>
                                            <span className="block text-xs text-mute">
                                                {s.questions_count ?? 0} questions ·{' '}
                                                {chosen ? `${chosen} chapters chosen` : 'all chapters'}
                                            </span>
                                        </span>
                                        <button
                                            type="button"
                                            className="text-sm text-pri hover:underline"
                                            onClick={() => setOpen(open === s.id ? null : s.id)}
                                        >
                                            {open === s.id ? 'Hide chapters' : 'Chapters'}
                                        </button>
                                    </div>
                                    {open === s.id && (
                                        <div className="grid gap-1 bg-bg/60 px-10 pb-3 sm:grid-cols-2">
                                            {own.map((c) => (
                                                <label key={c.id} className="flex items-center gap-2 py-1 text-sm">
                                                    <input
                                                        type="checkbox"
                                                        checked={form.data.chapter_ids.includes(c.id)}
                                                        onChange={() => toggleChapter(c)}
                                                        className="accent-[var(--color-pri)]"
                                                    />
                                                    <span className="truncate">
                                                        {c.number}. {c.name}
                                                    </span>
                                                    <span className="ml-auto text-xs text-mute">
                                                        {c.questions_count ?? 0}
                                                    </span>
                                                </label>
                                            ))}
                                        </div>
                                    )}
                                </li>
                            );
                        })}
                    </ul>
                </section>

                <aside className="card h-fit space-y-4 p-5 lg:sticky lg:top-24">
                    <h2 className="font-semibold">Settings</h2>
                    <div>
                        <label className="label" htmlFor="count">
                            Questions: {form.data.count}
                        </label>
                        <input
                            id="count"
                            type="range"
                            min={5}
                            max={100}
                            step={5}
                            value={form.data.count}
                            onChange={(e) => form.setData('count', Number(e.target.value))}
                            className="w-full accent-[var(--color-pri)]"
                        />
                        {form.errors.count && <p className="text-sm text-bad">{form.errors.count}</p>}
                    </div>
                    <div>
                        <label className="label" htmlFor="minutes">
                            Time: {form.data.minutes} minutes
                        </label>
                        <input
                            id="minutes"
                            type="range"
                            min={5}
                            max={180}
                            step={5}
                            value={form.data.minutes}
                            onChange={(e) => form.setData('minutes', Number(e.target.value))}
                            className="w-full accent-[var(--color-pri)]"
                        />
                        {form.errors.minutes && <p className="text-sm text-bad">{form.errors.minutes}</p>}
                    </div>
                    <label className="flex items-center gap-2 text-sm">
                        <input
                            type="checkbox"
                            checked={form.data.negative}
                            onChange={(e) => form.setData('negative', e.target.checked)}
                            className="accent-[var(--color-pri)]"
                        />
                        Negative marking ({track.negative_mark || 0.25} per wrong answer)
                    </label>
                    <p className="text-xs text-mute">
                        {form.data.subject_ids.length
                            ? `${pool} questions available${pool < form.data.count ? ', so the test will have fewer' : ''}.`
                            : 'No subject chosen yet.'}
                    </p>
                    <button className="btn-pri w-full" disabled={form.processing || form.data.subject_ids.length === 0}>
                        Start test
                    </button>
                </aside>
            </form>
        </AppLayout>
    );
}
