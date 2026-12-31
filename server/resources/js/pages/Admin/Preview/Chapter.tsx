import { Link, router, usePage } from '@inertiajs/react';
import { lazy, Suspense, useEffect, useMemo, useState } from 'react';
import BookPaper, { BookFont } from '@/components/BookPaper';
import AdminLayout from '@/layouts/AdminLayout';
import { bookLessons } from '@/lib/bookText';
import { bookDigits, type BookPages } from '@/lib/books';
import type { Chapter as ChapterRow, Subject } from '@/types';

const PdfBook = lazy(() => import('@/components/PdfBook'));

interface Neighbour {
    id: ID;
    number: number;
    name: string;
    has_reading: boolean;
}

export default function Chapter({
    chapter,
    book,
    text,
    textFirst,
    before,
    after,
    group,
}: {
    chapter: ChapterRow & { subject: Subject };
    book: BookPages | null;
    text: { version: 'bn' | 'en'; body: string } | null;
    textFirst: boolean;
    before: Neighbour | null;
    after: Neighbour | null;
    group: string;
}) {
    const subject = chapter.subject;
    const title = `${chapter.number}. ${chapter.name}`;
    const [asText, setAsText] = useState(textFirst);
    const textShown = !!text && (asText || !book);
    const query = (extra = '') => `?group=${group}&subject=${subject.slug}${extra}`;

    return (
        <AdminLayout title={`${title} — Books preview`}>
            <BookFont />
            <div className="flex flex-wrap items-center justify-between gap-x-4 gap-y-2">
                <Link
                    href={`/admin/preview/books/${subject.slug}?group=${group}`}
                    className="text-sm font-semibold text-pri hover:underline"
                >
                    ← {subject.name_en}
                </Link>
                <div className="flex flex-wrap items-center gap-2">
                    <span className="rounded-full bg-pri-soft px-3 py-1 text-xs font-semibold text-pri">
                        Preview — what a student sees
                    </span>
                    {book && text && (
                        <button type="button" className="btn-soft" onClick={() => setAsText(!asText)}>
                            {asText ? 'See the NCTB pages' : 'Read the lessons'}
                        </button>
                    )}
                </div>
            </div>

            {book && !textShown ? (
                <>
                    <h1 className="mt-4 text-2xl font-bold">{title}</h1>
                    <Suspense fallback={<p className="mt-6 text-mute">Opening the book…</p>}>
                        <PdfBook
                            key={`${chapter.id}-${book.url}`}
                            slug={subject.slug}
                            book={book}
                            from={book.from}
                            to={book.to}
                        />
                    </Suspense>
                </>
            ) : text ? (
                <Reader key={`${chapter.id}-${text.version}`} chapter={chapter} text={text} query={query} />
            ) : (
                <section className="card mt-4 p-8 text-center">
                    <h1 className="text-2xl font-bold">{title}</h1>
                    <p className="mt-2 text-mute">This chapter has no text or textbook pages yet.</p>
                    <Link href={`/admin/chapters/${chapter.id}/reading`} className="btn-soft mt-4">
                        Write its reading
                    </Link>
                </section>
            )}

            <nav className="mt-8 grid grid-cols-2 gap-2" aria-label="Other chapters">
                {before?.has_reading ? <ChapterLink to={before} label="Previous chapter" query={query()} /> : <span />}
                {after?.has_reading && <ChapterLink to={after} label="Next chapter" query={query()} end />}
            </nav>
        </AdminLayout>
    );
}

function ChapterLink({
    to,
    label,
    query,
    end = false,
}: {
    to: Neighbour;
    label: string;
    query: string;
    end?: boolean;
}) {
    return (
        <Link
            href={`/admin/preview/chapter/${to.id}${query}`}
            className={`card px-3 py-2 hover:border-pri/60 ${end ? 'text-right' : ''}`}
        >
            <span className="block text-xs text-mute">{label}</span>
            <span className="mt-0.5 block truncate text-sm font-semibold">
                {to.number}. {to.name}
            </span>
        </Link>
    );
}

/** The chapter's own text, one lesson on a page, turned without asking the server again. */
function Reader({
    chapter,
    text,
    query,
}: {
    chapter: ChapterRow & { subject: Subject };
    text: { version: 'bn' | 'en'; body: string };
    query: (extra?: string) => string;
}) {
    const [opening, lessons] = useMemo(() => {
        const all = bookLessons(text.body);
        return [all.find((l) => !l.name) ?? { name: '', blocks: [] }, all.filter((l) => l.name)];
    }, [text.body]);
    const asked = Number(new URLSearchParams(usePage().url.split('?')[1]).get('lesson'));
    const [at, setAt] = useState(Number.isInteger(asked) && asked > 0 && asked <= lessons.length ? asked : 0);
    const bangla = text.version === 'bn';
    const chapterLabel = `${bangla ? 'অধ্যায়' : 'Chapter'} ${bookDigits(chapter.number, text.version)}`;
    const address = (n: number) => `/admin/preview/chapter/${chapter.id}${query(n ? `&lesson=${n}` : '')}`;

    const go = (to: number) => {
        setAt(to);
        router.push({ url: address(to), preserveState: true, preserveScroll: true });
        window.scrollTo({ top: 0 });
    };
    useEffect(() => {
        const turn = (e: KeyboardEvent) => {
            if (e.altKey || e.ctrlKey || e.metaKey) return;
            if (e.target instanceof HTMLElement && e.target.closest('input, textarea, select')) return;
            if (e.key === 'ArrowRight' && at < lessons.length) go(at + 1);
            if (e.key === 'ArrowLeft' && at > 0) go(at - 1);
        };
        window.addEventListener('keydown', turn);
        return () => window.removeEventListener('keydown', turn);
    });

    return (
        <div className="mt-4 lg:grid lg:grid-cols-[17rem_minmax(0,1fr)] lg:gap-6">
            <aside className="mb-4 lg:mb-0">
                <nav className="card p-4 lg:sticky lg:top-20" aria-label="Lessons">
                    <p className="text-sm font-semibold text-omr-ink">{chapterLabel}</p>
                    <p className="mb-3 text-lg leading-snug font-bold">{chapter.name}</p>
                    <ol className="space-y-0.5">
                        {[opening, ...lessons].map((l, i) => (
                            <li key={i}>
                                <button
                                    type="button"
                                    onClick={() => go(i)}
                                    aria-current={i === at ? 'page' : undefined}
                                    className={`flex min-h-11 w-full items-center gap-3 rounded-lg px-2 py-1.5 text-left leading-snug hover:bg-line/60 ${i === at ? 'bg-pri-soft font-semibold text-pri' : ''}`}
                                >
                                    <span className="grid size-7 shrink-0 place-items-center rounded-full bg-line text-sm font-bold text-mute">
                                        {bookDigits(i, text.version)}
                                    </span>
                                    <span className="min-w-0 flex-1">{l.name || 'Start of the chapter'}</span>
                                </button>
                            </li>
                        ))}
                    </ol>
                </nav>
            </aside>
            <div className="mx-auto w-full max-w-3xl min-w-0">
                <div
                    lang={text.version}
                    className="rounded-2xl shadow-[0_1px_2px_rgb(0_0_0/0.2),0_12px_32px_-12px_rgb(0_0_0/0.35)] ring-1 ring-black/10"
                    style={{
                        fontFamily: "'Noto Serif', 'Noto Serif Bengali', 'Hind Siliguri', serif",
                        fontSize: 18,
                        lineHeight: 1.75,
                    }}
                >
                    <BookPaper
                        key={at}
                        lesson={at ? lessons[at - 1] : opening}
                        head={at ? `${chapterLabel} · ${chapter.name}` : chapter.subject.name_en}
                        opening={
                            at === 0 && (
                                <div className="mb-6 border-b-4 border-double border-paper-ink/40 pb-5 text-center">
                                    <p className="font-semibold text-omr-ink">{chapterLabel}</p>
                                    <h1 className="mt-1 text-[2em] leading-tight font-bold">{chapter.name}</h1>
                                </div>
                            )
                        }
                    />
                </div>
                <nav className="mt-4 grid grid-cols-2 gap-2" aria-label="Lessons">
                    {at > 0 ? (
                        <button
                            type="button"
                            onClick={() => go(at - 1)}
                            className="card px-3 py-2 text-left hover:border-pri/60"
                        >
                            <span className="block text-xs text-mute">← Previous lesson</span>
                            <span className="mt-0.5 block truncate text-sm font-semibold">
                                {lessons[at - 2]?.name ?? 'Start of the chapter'}
                            </span>
                        </button>
                    ) : (
                        <span />
                    )}
                    {at < lessons.length && (
                        <button
                            type="button"
                            onClick={() => go(at + 1)}
                            className="rounded-2xl bg-pri px-3 py-2 text-right text-pri-ink hover:brightness-110"
                        >
                            <span className="block text-xs opacity-90">Next lesson →</span>
                            <span className="mt-0.5 block truncate text-sm font-semibold">{lessons[at].name}</span>
                        </button>
                    )}
                </nav>
            </div>
        </div>
    );
}
