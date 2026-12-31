import { Link, router } from '@inertiajs/react';
import { useState } from 'react';
import AdminLayout from '@/layouts/AdminLayout';
import BookCover from '@/components/BookCover';
import type { Book } from '@/lib/books';

interface TrackRow {
    id: ID;
    slug: string;
    name_en: string;
    name_bn: string;
}

interface LevelRow {
    slug: string;
    name_en: string;
    name_bn: string;
    tracks: TrackRow[];
}

interface ShelfRow {
    slug: string;
    name_en: string;
    name_bn: string;
    icon: string | null;
    books: Book[];
    chapters: number;
}

export default function Books({
    levels,
    group,
    track,
    shelves,
}: {
    levels: LevelRow[];
    group: string;
    track: TrackRow | null;
    shelves: ShelfRow[];
}) {
    const ownerLevel = levels.find((lv) => lv.tracks.some((t) => t.slug === group));
    const [levelSlug, setLevelSlug] = useState(ownerLevel?.slug ?? levels[0]?.slug ?? '');
    const groupsForLevel = levels.find((lv) => lv.slug === levelSlug)?.tracks ?? [];

    function pickLevel(slug: string) {
        setLevelSlug(slug);
        const first = levels.find((lv) => lv.slug === slug)?.tracks[0];
        if (first) router.get('/admin/preview/books', { group: first.slug }, { preserveScroll: false });
    }

    function pickGroup(slug: string) {
        router.get('/admin/preview/books', { group: slug }, { preserveScroll: false });
    }

    return (
        <AdminLayout title="Books preview">
            <h1 className="text-2xl font-bold">Books</h1>
            <p className="mt-1 text-sm text-mute">Preview what students see.</p>

            {/* ── Two-dropdown filter ── */}
            <div className="mt-5 flex flex-wrap items-end gap-4">
                {/* Level dropdown */}
                <label className="flex flex-col gap-1">
                    <span className="text-xs font-semibold text-mute uppercase tracking-wide">Class / Exam</span>
                    <select
                        className="field min-w-48"
                        value={levelSlug}
                        onChange={(e) => pickLevel(e.target.value)}
                    >
                        {levels.map((lv) => (
                            <option key={lv.slug} value={lv.slug}>
                                {lv.name_en}
                            </option>
                        ))}
                    </select>
                </label>

                {/* Group dropdown */}
                <label className="flex flex-col gap-1">
                    <span className="text-xs font-semibold text-mute uppercase tracking-wide">Group</span>
                    <select
                        className="field min-w-56"
                        value={group}
                        onChange={(e) => pickGroup(e.target.value)}
                    >
                        {groupsForLevel.map((t) => (
                            <option key={t.slug} value={t.slug}>
                                {t.name_en}{t.name_bn ? ` · ${t.name_bn}` : ''}
                            </option>
                        ))}
                    </select>
                </label>

                {track && (
                    <p className="mb-1 text-sm text-mute">
                        <span className="font-semibold text-ink">{track.name_en}</span>
                        {' · '}{shelves.length} book{shelves.length !== 1 ? 's' : ''}
                    </p>
                )}
            </div>

            {/* ── Empty state ── */}
            {shelves.length === 0 && group && (
                <div className="card mt-6 p-10 text-center text-mute">
                    No subjects with textbooks in this group yet.
                </div>
            )}

            {/* ── Bookshelf ── */}
            {shelves.length > 0 && (
                <section className="mt-6 overflow-hidden rounded-2xl bg-shelf">
                    <ul className="grid grid-cols-2 pt-6 pb-2 sm:grid-cols-3 lg:grid-cols-5">
                        {shelves.map((s) => (
                            <li key={s.slug}>
                                <Link
                                    href={`/admin/preview/books/${s.slug}?group=${group}`}
                                    className="group block outline-none"
                                    aria-label={`${s.name_en}, ${s.chapters} chapters`}
                                >
                                    <span className="relative z-10 mx-auto block w-30 sm:w-34">
                                        <BookCover
                                            shelf={{ ...s, books: s.books, chapters: s.chapters }}
                                            className="group-focus-visible:ring-4 group-focus-visible:ring-pri motion-safe:transition-transform motion-safe:group-hover:-translate-y-2"
                                        />
                                        <span className="absolute -top-2.5 -right-3 rounded-full bg-sun px-2.5 py-0.5 text-xs font-bold text-sun-ink shadow-sm">
                                            {s.chapters}
                                        </span>
                                    </span>
                                    <span className="shelf-board" aria-hidden="true" />
                                    <span className="block px-3 pt-2 pb-7 text-center leading-snug">
                                        <span className="block font-semibold group-hover:underline">{s.name_en}</span>
                                        <span lang="bn" className="mt-0.5 block text-sm text-mute">{s.name_bn}</span>
                                    </span>
                                </Link>
                            </li>
                        ))}
                    </ul>
                </section>
            )}
        </AdminLayout>
    );
}
