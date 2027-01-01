import { Link, router, usePage } from '@inertiajs/react';
import { lazy, Suspense, useCallback, useEffect, useMemo, useRef, useState, type ReactNode } from 'react';
import BookPaper, { BookFont } from '@/components/BookPaper';
import ConceptCard from '@/components/ConceptCard';
import Icon from '@/components/Icon';
import VersionSwitch, { useVersion } from '@/components/VersionSwitch';
import AppLayout from '@/layouts/AppLayout';
import { bookLessons } from '@/lib/bookText';
import { bookDigits, type BookPages } from '@/lib/books';
import { say, t } from '@/lib/lang';
import { finishLesson, useFinished } from '@/lib/readProgress';
import type { Chapter, Subject, SubjectCard } from '@/types';

const PdfBook = lazy(() => import('@/components/PdfBook'));

interface Neighbour {
    id: ID;
    number: number;
    name: string;
    has_reading: boolean;
}

const sizes = [16, 18, 20, 23];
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
    const textShown = !!text && (asText || !book);
    const [busy, setBusy] = useState(false);
    const start = (data: Record<string, string | number | ID[]>) =>
        router.post(
            '/tests',
            { subject_ids: [subject.id], chapter_ids: [chapter.id], ...data },
            { onStart: () => setBusy(true), onFinish: () => setBusy(false) },
        );
    const testSize = Math.max(5, Math.min(20, questions));

    return (
        <AppLayout title={title} wide={textShown}>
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

            {book && !textShown ? (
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
                    <Reader key={`${chapter.id}-${text.version}`} chapter={chapter} text={text} lesson={lesson} />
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

            <nav className="mt-8 grid grid-cols-2 gap-2" aria-label={t('Other chapters')}>
                {before?.has_reading ? <ChapterLink to={before} label={t('Previous chapter')} /> : <span />}
                {after?.has_reading && <ChapterLink to={after} label={t('Next chapter')} end />}
            </nav>
        </AppLayout>
    );
}

function ChapterLink({ to, label, end = false }: { to: Neighbour; label: string; end?: boolean }) {
    return (
        <Link href={`/read/${to.id}`} className={`card px-3 py-2 hover:border-pri/60 ${end ? 'text-right' : ''}`}>
            <span className="block text-xs text-mute">{label}</span>
            <span className="mt-0.5 block truncate text-sm font-semibold">
                {to.number}. {to.name}
            </span>
        </Link>
    );
}

/**
 * The chapter's own text, one lesson on a page: the list of lessons beside it on a computer and behind a button on a phone.
 */
function Reader({
    chapter,
    text,
    lesson,
}: {
    chapter: Chapter & { subject: Subject };
    text: { version: 'bn' | 'en'; body: string };
    /** The lesson in the address, counted from 1; anything else opens the chapter's opening. */
    lesson: number;
}) {
    const [opening, lessons] = useMemo(() => {
        const all = bookLessons(text.body);
        return [all.find((l) => !l.name) ?? { name: '', blocks: [] }, all.filter((l) => l.name)];
    }, [text.body]);
    const at = Number.isInteger(lesson) && lesson > 0 && lesson <= lessons.length ? lesson : 0;
    const finished = useFinished(chapter.id);
    const [size, setSize] = useState(() => Math.min(remembered(SIZE_KEY, 1), sizes.length - 1));
    const [contents, setContents] = useState(false);
    const top = useRef<HTMLDivElement>(null);
    const bangla = text.version === 'bn';
    const digits = (n: number) => bookDigits(n, text.version);
    const chapterLabel = `${bangla ? 'অধ্যায়' : 'Chapter'} ${digits(chapter.number)}`;
    const address = (n: number) => `/read/${chapter.id}${n ? `?lesson=${n}` : ''}`;
    const done = lessons.filter((l) => finished.includes(l.name)).length;
    const unread = lessons.findIndex((l) => !finished.includes(l.name)) + 1;

    const go = useCallback(
        (to: number) => {
            setContents(false);
            router.push({ url: address(to), preserveState: true, preserveScroll: true });
            top.current?.scrollIntoView({ block: 'start' });
        },
        // eslint-disable-next-line react-hooks/exhaustive-deps -- address only depends on the chapter
        [chapter.id],
    );
    useEffect(() => {
        const turn = (e: KeyboardEvent) => {
            if (e.altKey || e.ctrlKey || e.metaKey) return;
            if (e.target instanceof HTMLElement && e.target.closest('input, textarea, select')) return;
            if (e.key === 'ArrowRight' && at < lessons.length) go(at + 1);
            if (e.key === 'ArrowLeft' && at > 0) go(at - 1);
        };
        window.addEventListener('keydown', turn);
        return () => window.removeEventListener('keydown', turn);
    }, [go, at, lessons.length]);

    const resize = (by: number) => {
        const next = Math.max(0, Math.min(sizes.length - 1, size + by));
        setSize(next);
        remember(SIZE_KEY, next);
    };
    const tool =
        'grid h-11 min-w-11 place-items-center rounded-lg px-2 font-semibold outline-none hover:bg-line/60 focus-visible:ring-2 focus-visible:ring-pri/40 disabled:opacity-40';
    const list = (
        <ol className="space-y-0.5">
            {[opening, ...lessons].map((l, i) => (
                <li key={i}>
                    <LessonLink
                        href={address(i)}
                        onOpen={() => go(i)}
                        current={i === at}
                        className={`flex min-h-11 items-center gap-3 rounded-lg px-2 py-1.5 leading-snug outline-none hover:bg-line/60 focus-visible:ring-2 focus-visible:ring-pri/40 ${i === at ? 'bg-pri-soft font-semibold text-pri' : ''}`}
                    >
                        <LessonMark done={i > 0 && finished.includes(l.name)} current={i === at}>
                            {i ? digits(i) : <Icon name="book" className="size-4" />}
                        </LessonMark>
                        <span className="min-w-0 flex-1">{l.name || t('Start of the chapter')}</span>
                    </LessonLink>
                </li>
            ))}
        </ol>
    );
    const progress = lessons.length > 0 && (
        <div>
            <p className="text-sm text-mute">{t('{0} of {1} lessons read', digits(done), digits(lessons.length))}</p>
            <div className="mt-1.5 h-2 overflow-hidden rounded-full bg-line" aria-hidden="true">
                <div
                    className="h-full rounded-full bg-ok motion-safe:transition-[width]"
                    style={{ width: `${(done / lessons.length) * 100}%` }}
                />
            </div>
        </div>
    );

    return (
        <div ref={top} className="mt-4 scroll-mt-20 lg:grid lg:grid-cols-[17rem_minmax(0,1fr)] lg:gap-6">
            <aside className="hidden lg:block">
                <nav
                    className="card sticky top-20 max-h-[calc(100dvh-6rem)] overflow-y-auto p-4"
                    aria-label={t('Lessons')}
                >
                    <p className="text-sm font-semibold text-omr-ink">{chapterLabel}</p>
                    <p className="mb-3 text-lg leading-snug font-bold">{chapter.name}</p>
                    {progress}
                    <div className="mt-3">{list}</div>
                </nav>
            </aside>
            <div className="mx-auto w-full max-w-3xl min-w-0">
                <div className="lg:hidden">{progress}</div>
                <div className="relative flex items-center justify-between gap-2 text-sm">
                    <button
                        type="button"
                        className={`${tool} flex! items-center gap-2 lg:invisible`}
                        aria-expanded={contents}
                        onClick={() => setContents(!contents)}
                    >
                        <Icon name="book" className="size-5" />
                        {t('Lessons')}
                        <span aria-hidden="true">▾</span>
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
                        <div className="card absolute top-full left-0 z-20 mt-1 max-h-96 w-full overflow-y-auto p-2 shadow-lg lg:hidden">
                            {list}
                        </div>
                    )}
                </div>
                <div
                    lang={text.version}
                    className="mt-1 rounded-2xl shadow-[0_1px_2px_rgb(0_0_0/0.2),0_12px_32px_-12px_rgb(0_0_0/0.35)] ring-1 ring-black/10"
                    style={{
                        fontFamily: "'Noto Serif', 'Noto Serif Bengali', 'Hind Siliguri', serif",
                        fontSize: sizes[size],
                        lineHeight: 1.75,
                    }}
                >
                    <BookPaper
                        key={at}
                        lesson={at ? lessons[at - 1] : opening}
                        head={
                            at
                                ? `${chapterLabel} · ${chapter.name}`
                                : say(chapter.subject.name_en, chapter.subject.name_bn)
                        }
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
                {at === 0 ? (
                    lessons.length > 0 && (
                        <button type="button" className="btn-pri mt-4 w-full py-3" onClick={() => go(unread || 1)}>
                            {done && unread
                                ? t('Continue: {0}', lessons[unread - 1].name)
                                : t('Start: {0}', lessons[0].name)}{' '}
                            →
                        </button>
                    )
                ) : (
                    <nav className="mt-4 grid grid-cols-2 gap-2" aria-label={t('Lessons')}>
                        <LessonLink
                            href={address(at - 1)}
                            onOpen={() => go(at - 1)}
                            className="card px-3 py-2 hover:border-pri/60"
                        >
                            <span className="block text-xs text-mute">← {t('Previous lesson')}</span>
                            <span className="mt-0.5 block truncate text-sm font-semibold">
                                {lessons[at - 2]?.name ?? t('Start of the chapter')}
                            </span>
                        </LessonLink>
                        {at < lessons.length ? (
                            <LessonLink
                                href={address(at + 1)}
                                onOpen={() => {
                                    finishLesson(chapter.id, lessons[at - 1].name);
                                    go(at + 1);
                                }}
                                className="rounded-2xl bg-pri px-3 py-2 text-right text-pri-ink hover:brightness-110"
                            >
                                <span className="block text-xs opacity-90">{t('Next lesson')} →</span>
                                <span className="mt-0.5 block truncate text-sm font-semibold">{lessons[at].name}</span>
                            </LessonLink>
                        ) : (
                            <button
                                type="button"
                                disabled={finished.includes(lessons[at - 1].name)}
                                onClick={() => finishLesson(chapter.id, lessons[at - 1].name)}
                                className="btn-pri px-3 py-2 text-sm"
                            >
                                ✓ {t('I have read this lesson')}
                            </button>
                        )}
                    </nav>
                )}
                {at === lessons.length && finished.includes(lessons[at - 1]?.name) && (
                    <p className="mt-3 text-center text-sm font-semibold text-ok" role="status">
                        {t('You reached the end of this chapter. Try some questions now.')}
                    </p>
                )}
            </div>
        </div>
    );
}

/** Opens a lesson without asking the server again, and still works as a link in a new tab. */
function LessonLink({
    href,
    onOpen,
    current = false,
    className,
    children,
}: {
    href: string;
    onOpen: () => void;
    current?: boolean;
    className: string;
    children: ReactNode;
}) {
    return (
        <a
            href={href}
            aria-current={current ? 'page' : undefined}
            className={className}
            onClick={(e) => {
                if (e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return;
                e.preventDefault();
                onOpen();
            }}
        >
            {children}
        </a>
    );
}

function LessonMark({ done, current, children }: { done: boolean; current: boolean; children: ReactNode }) {
    return (
        <span
            className={`grid size-7 shrink-0 place-items-center rounded-full text-sm font-bold ${done ? 'bg-ok text-white' : current ? 'bg-pri text-pri-ink' : 'bg-line text-mute'}`}
        >
            {done ? <span aria-label={t('Read before')}>✓</span> : children}
        </span>
    );
}
