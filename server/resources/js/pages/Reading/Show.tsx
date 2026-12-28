import { Link, router, usePage } from '@inertiajs/react';
import { lazy, Suspense, useCallback, useEffect, useMemo, useRef, useState } from 'react';
import BookPaper, { BookFont } from '@/components/BookPaper';
import ConceptCard from '@/components/ConceptCard';
import Icon from '@/components/Icon';
import VersionSwitch, { useVersion } from '@/components/VersionSwitch';
import AppLayout from '@/layouts/AppLayout';
import { bookPages, type BookPage } from '@/lib/bookText';
import { bookDigits, type BookPages } from '@/lib/books';
import { say, t } from '@/lib/lang';
import type { Chapter, Subject, SubjectCard } from '@/types';

const PdfBook = lazy(() => import('@/components/PdfBook'));

interface Neighbour {
    id: ID;
    number: number;
    name: string;
    has_reading: boolean;
}

const sizes = [16, 18, 20, 23];
// The page count is part of the key, so a place kept for an older text is forgotten when the text changes.
const placeKey = (chapter: ID, version: string, pages: number) => `prostuti.read.${chapter}.${version}.${pages}`;
const SIZE_KEY = 'prostuti.read.size';

function remembered(key: string, fallback: number): number {
    try {
        const n = Number(localStorage.getItem(key) ?? fallback);
        return Number.isInteger(n) && n >= 0 ? n : fallback;
    } catch {
        return fallback;
    }
}

function remember(key: string, value: number) {
    try {
        localStorage.setItem(key, String(value));
    } catch {
        // Private windows may refuse storage; the book still opens at its first page.
    }
}

/** Whether there is room for two pages side by side, like an open book. */
function useSpread(): boolean {
    const [wide, setWide] = useState(() => window.matchMedia('(min-width: 64rem)').matches);
    useEffect(() => {
        const media = window.matchMedia('(min-width: 64rem)');
        const change = () => setWide(media.matches);
        media.addEventListener('change', change);
        return () => media.removeEventListener('change', change);
    }, []);

    return wide;
}

export default function Show({
    chapter,
    book,
    text,
    textFirst,
    cards,
    questions,
    before,
    after,
}: {
    chapter: Chapter & { subject: Subject };
    /** The chapter's pages in the NCTB textbook; null while they are not known. */
    book: BookPages | null;
    /** Our own text, lesson by lesson. */
    text: { version: 'bn' | 'en'; body: string } | null;
    /** Whether the text opens before the textbook's pages, when the chapter has both. */
    textFirst: boolean;
    cards: SubjectCard[];
    questions: number;
    before: Neighbour | null;
    after: Neighbour | null;
}) {
    const version = useVersion();
    const subject = chapter.subject;
    const title = `${chapter.number}. ${chapter.name}`;
    const [asText, setAsText] = useState(textFirst);
    const lesson = Number(new URLSearchParams(usePage().url.split('?')[1]).get('lesson'));
    const [busy, setBusy] = useState(false);
    const start = (data: Record<string, string | number | ID[]>) =>
        router.post(
            '/tests',
            { subject_ids: [subject.id], chapter_ids: [chapter.id], ...data },
            { onStart: () => setBusy(true), onFinish: () => setBusy(false) },
        );
    const testSize = Math.max(5, Math.min(20, questions));

    return (
        <AppLayout title={title}>
            <BookFont />
            <div className="flex flex-wrap items-center justify-between gap-x-4 gap-y-2">
                <Link href={`/books/${subject.slug}`} className="text-sm font-semibold text-pri hover:underline">
                    ← {say(subject.name_en, subject.name_bn)}
                </Link>
                <div className="flex flex-wrap items-center gap-2">
                    {book && text && (
                        <button type="button" className="btn-soft" onClick={() => setAsText(!asText)}>
                            {asText ? t('See the NCTB pages') : t('Read the lessons')}
                        </button>
                    )}
                    {!subject.one_version && <VersionSwitch short />}
                </div>
            </div>

            {book && !(asText && text) ? (
                <>
                    <h1 className="mt-2 text-xl font-bold sm:mt-4 sm:text-2xl short:mt-2">{title}</h1>
                    {book.version !== version && !subject.one_version && (
                        <p className="mt-4 rounded-lg bg-warn-soft px-4 py-2 text-sm text-warn">
                            {version === 'bn'
                                ? t('This chapter opens from the English book for now.')
                                : t('This chapter opens from the Bangla book for now.')}
                        </p>
                    )}
                    <Suspense fallback={<p className="mt-6 text-mute">{t('Opening the book…')}</p>}>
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
                <>
                    {text.version !== version && !subject.one_version && (
                        <p className="mt-4 rounded-lg bg-warn-soft px-4 py-2 text-sm text-warn">
                            {version === 'bn'
                                ? t('This chapter is only in English for now. The Bangla version is being written.')
                                : t('This chapter is only in Bangla for now. The English version will come later.')}
                        </p>
                    )}
                    <Reader
                        key={`${chapter.id}-${text.version}-${lesson}`}
                        chapter={chapter}
                        text={text}
                        lesson={lesson}
                    />
                </>
            ) : (
                <section className="card mt-4 p-8 text-center">
                    <h1 className="text-2xl font-bold">{title}</h1>
                    <p className="mt-2 text-mute">
                        {t('This chapter cannot be read here yet. You can practise its questions now.')}
                    </p>
                    {(subject.book_bn || subject.book_en) && (
                        <Link href={`/books/${subject.slug}`} className="btn-soft mt-4">
                            {t('Open the full NCTB textbook')}
                        </Link>
                    )}
                </section>
            )}

            <section className="mt-8 grid gap-3 sm:grid-cols-3" aria-label={t('After reading')}>
                <button
                    type="button"
                    className="btn-pri py-3"
                    disabled={busy || questions === 0}
                    onClick={() => start({ mode: 'practice', count: 10 })}
                >
                    {t('Practise this chapter')}
                </button>
                <button
                    type="button"
                    className="btn-soft py-3"
                    disabled={busy || questions === 0}
                    onClick={() => start({ mode: 'mock', count: testSize, minutes: testSize })}
                >
                    {t('Take a chapter test')}
                </button>
                {chapter.sheet_updated_at && (
                    <a href={`/sheets/${chapter.id}`} target="_blank" rel="noreferrer" className="btn-soft py-3">
                        {t('📄 Formula and summary sheet (PDF)')}
                    </a>
                )}
            </section>

            {cards.length > 0 && (
                <section className="mt-8 grid gap-3 sm:grid-cols-2">
                    {cards.map((k) => (
                        <ConceptCard key={k.id} card={k} title={k.topic} />
                    ))}
                </section>
            )}

            <nav className="mt-8 grid grid-cols-2 gap-3" aria-label={t('Other chapters')}>
                {before?.has_reading ? <ChapterLink to={before} label={t('Previous chapter')} /> : <span />}
                {after?.has_reading && <ChapterLink to={after} label={t('Next chapter')} end />}
            </nav>
        </AppLayout>
    );
}

function ChapterLink({ to, label, end = false }: { to: Neighbour; label: string; end?: boolean }) {
    return (
        <Link href={`/read/${to.id}`} className={`card p-4 hover:border-pri/60 ${end ? 'text-right' : ''}`}>
            <span className="block text-sm text-mute">{label}</span>
            <span className="font-semibold">
                {to.number}. {to.name}
            </span>
        </Link>
    );
}

/** The page a lesson starts on, or the first page when there is no such lesson. */
function lessonPage(pages: BookPage[], lesson: number): number {
    const starts = pages.flatMap((p, i) => (p.first && p.section ? [i] : []));
    return starts[lesson - 1] ?? 0;
}

/** The chapter as an open book: one page on a phone, two side by side on a computer. */
function Reader({
    chapter,
    text,
    lesson,
}: {
    chapter: Chapter & { subject: Subject };
    text: { version: 'bn' | 'en'; body: string };
    /** The lesson to open at, counted from 1; 0 or NaN opens the chapter's first page. */
    lesson: number;
}) {
    const pages = useMemo(() => bookPages(text.body), [text.body]);
    const key = placeKey(chapter.id, text.version, pages.length);
    const [at, setAt] = useState(() => lessonPage(pages, lesson));
    const [kept, setKept] = useState(() => (at > 0 ? 0 : Math.min(remembered(key, 0), Math.max(0, pages.length - 1))));
    const [size, setSize] = useState(() => Math.min(remembered(SIZE_KEY, 1), sizes.length - 1));
    const [contents, setContents] = useState(false);
    const spread = useSpread();
    const top = useRef<HTMLDivElement>(null);
    const step = spread ? 2 : 1;
    const left = spread ? at - (at % 2) : at;
    const bangla = text.version === 'bn';
    const digits = (n: number) => bookDigits(n, text.version);
    const head = `${bangla ? 'অধ্যায়' : 'Chapter'} ${digits(chapter.number)} · ${chapter.name}`;

    const go = useCallback(
        (to: number) => {
            const page = Math.max(0, Math.min(pages.length - 1, to));
            setAt(page);
            remember(key, page);
            setKept(0);
            setContents(false);
            top.current?.scrollIntoView({ block: 'start' });
        },
        [key, pages.length],
    );
    useEffect(() => {
        const turn = (e: KeyboardEvent) => {
            if (e.altKey || e.ctrlKey || e.metaKey) return;
            if (e.target instanceof HTMLElement && e.target.closest('input, textarea, select')) return;
            if (e.key === 'ArrowRight' && left + step < pages.length) go(left + step);
            if (e.key === 'ArrowLeft' && left > 0) go(left - step);
        };
        window.addEventListener('keydown', turn);
        return () => window.removeEventListener('keydown', turn);
    }, [go, left, step, pages.length]);

    const sections = pages.map((p, i) => ({ ...p, i })).filter((p) => p.first && p.section);
    const now = pages[left]?.section;
    const shown = spread ? [left, left + 1] : [left];
    const resize = (by: number) => {
        const next = Math.max(0, Math.min(sizes.length - 1, size + by));
        setSize(next);
        remember(SIZE_KEY, next);
    };
    const tool =
        'grid h-11 min-w-11 place-items-center rounded-lg px-2 font-semibold outline-none hover:bg-line/60 focus-visible:ring-2 focus-visible:ring-pri/40 disabled:opacity-40';
    const turners = (
        <div className="flex items-center justify-between gap-3">
            <button type="button" className="btn-soft py-3" disabled={left === 0} onClick={() => go(left - step)}>
                ← {t('Previous page')}
            </button>
            <button
                type="button"
                className="btn-pri py-3"
                disabled={left + step >= pages.length}
                onClick={() => go(left + step)}
            >
                {t('Next page')} →
            </button>
        </div>
    );

    return (
        <div ref={top} className="mt-4 scroll-mt-16" lang={text.version}>
            {kept >= step && (
                <button type="button" className="btn-soft mb-3 w-full py-3 sm:w-auto" onClick={() => go(kept)}>
                    {t('Continue from page {0}', digits(kept + 1))}
                </button>
            )}
            <div className="relative flex items-center justify-between gap-2 text-sm">
                <button
                    type="button"
                    className={`${tool} flex! items-center gap-2`}
                    aria-expanded={contents}
                    onClick={() => setContents(!contents)}
                >
                    <Icon name="book" className="size-5" />
                    {t('Contents')}
                </button>
                <div className="flex items-center" role="group" aria-label={t('Text size')}>
                    <button
                        type="button"
                        className={tool}
                        aria-label={t('Smaller text')}
                        disabled={size === 0}
                        onClick={() => resize(-1)}
                    >
                        <span className="text-sm">A−</span>
                    </button>
                    <button
                        type="button"
                        className={tool}
                        aria-label={t('Larger text')}
                        disabled={size === sizes.length - 1}
                        onClick={() => resize(1)}
                    >
                        <span className="text-lg">A+</span>
                    </button>
                </div>
                {contents && (
                    <ol className="card absolute top-full left-0 z-30 mt-1 max-h-96 w-80 max-w-full overflow-y-auto p-2 shadow-lg">
                        <li>
                            <ContentsRow name={chapter.name} page={digits(1)} on={!now} onClick={() => go(0)} />
                        </li>
                        {sections.map((s) => (
                            <li key={s.i}>
                                <ContentsRow
                                    name={s.section}
                                    page={digits(s.i + 1)}
                                    on={s.section === now}
                                    onClick={() => go(s.i)}
                                />
                            </li>
                        ))}
                    </ol>
                )}
            </div>
            <div
                className="mt-1 grid rounded-lg shadow-[0_1px_2px_rgb(0_0_0/0.2),0_12px_32px_-12px_rgb(0_0_0/0.35)] ring-1 ring-black/10 lg:grid-cols-2"
                style={{
                    fontFamily: "'Noto Serif', 'Noto Serif Bengali', 'Hind Siliguri', serif",
                    fontSize: sizes[size],
                    lineHeight: 1.75,
                }}
            >
                {shown.map((i, k) =>
                    pages[i] ? (
                        <BookPaper
                            key={i}
                            page={pages[i]}
                            number={digits(i + 1)}
                            total={digits(pages.length)}
                            head={head}
                            side={spread ? (k === 0 ? 'left' : 'right') : 'single'}
                            opening={
                                i === 0 && (
                                    <div className="mb-6 border-b-4 border-double border-paper-ink/40 pb-5 text-center">
                                        <p className="font-semibold text-omr-ink">
                                            {bangla ? 'অধ্যায়' : 'Chapter'} {digits(chapter.number)}
                                        </p>
                                        <h1 className="mt-1 text-[2em] leading-tight font-bold">{chapter.name}</h1>
                                    </div>
                                )
                            }
                        />
                    ) : (
                        <div key={i} className="rounded-r-lg bg-paper" aria-hidden="true" />
                    ),
                )}
            </div>
            <div className="mt-4">{turners}</div>
            {left + step >= pages.length && (
                <p className="mt-3 text-center text-sm font-semibold text-ok">
                    {t('You reached the end of this chapter. Try some questions now.')}
                </p>
            )}
        </div>
    );
}

function ContentsRow({ name, page, on, onClick }: { name: string; page: string; on: boolean; onClick: () => void }) {
    return (
        <button
            type="button"
            onClick={onClick}
            aria-current={on ? 'true' : undefined}
            className={`flex w-full justify-between gap-3 rounded-lg px-3 py-2.5 text-left outline-none hover:bg-line/60 focus-visible:ring-2 focus-visible:ring-pri/40 ${on ? 'font-semibold text-pri' : ''}`}
        >
            <span>{name}</span>
            <span className="text-mute">{page}</span>
        </button>
    );
}
