import { Link, router } from '@inertiajs/react';
import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import BookPaper, { BookFont } from '@/components/BookPaper';
import ConceptCard from '@/components/ConceptCard';
import Icon from '@/components/Icon';
import VersionSwitch, { useVersion } from '@/components/VersionSwitch';
import AppLayout from '@/layouts/AppLayout';
import { bookPages, drivePreview } from '@/lib/bookText';
import { say, t } from '@/lib/lang';
import type { Chapter, Subject, SubjectCard } from '@/types';

interface Neighbour {
    id: number;
    number: number;
    name: string;
    has_reading: boolean;
}

const banglaDigits = (n: number) => String(n).replace(/\d/g, (d) => '০১২৩৪৫৬৭৮৯'[Number(d)]);
const sizes = [16, 18, 20, 23];
const placeKey = (chapter: number, version: string) => `prostuti.read.${chapter}.${version}`;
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
    text,
    book,
    cards,
    questions,
    before,
    after,
}: {
    chapter: Chapter & { subject: Subject };
    /** The chapter's text, in the student's version when it is ready; null while it is being written. */
    text: { version: 'bn' | 'en'; body: string } | null;
    /** The official textbook's web address, or "". */
    book: string;
    cards: SubjectCard[];
    questions: number;
    before: Neighbour | null;
    after: Neighbour | null;
}) {
    const version = useVersion();
    const subject = chapter.subject;
    const [tab, setTab] = useState<'chapter' | 'book'>(text ? 'chapter' : 'book');
    const title = `${chapter.number}. ${chapter.name}`;
    const [busy, setBusy] = useState(false);
    const start = (data: Record<string, string | number | number[]>) =>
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
                <Link href={`/subjects/${subject.slug}`} className="text-sm font-semibold text-pri hover:underline">
                    ← {say(subject.name_en, subject.name_bn)}
                </Link>
                {!subject.one_version && <VersionSwitch />}
            </div>

            {text && book && (
                <div className="mt-4 flex gap-1 rounded-xl bg-line/60 p-1 sm:max-w-md" role="tablist">
                    {(['chapter', 'book'] as const).map((k) => (
                        <button
                            key={k}
                            type="button"
                            role="tab"
                            aria-selected={tab === k}
                            onClick={() => setTab(k)}
                            className={`flex-1 rounded-lg px-3 py-2 text-sm font-semibold outline-none focus-visible:ring-2 focus-visible:ring-pri/40 ${
                                tab === k ? 'bg-card text-pri shadow-sm' : 'text-mute hover:text-ink'
                            }`}
                        >
                            {k === 'chapter' ? t('Read the chapter') : t('NCTB textbook')}
                        </button>
                    ))}
                </div>
            )}

            {text && tab === 'chapter' ? (
                <>
                    {text.version !== version && !subject.one_version && (
                        <p className="mt-4 rounded-lg bg-warn-soft px-4 py-2 text-sm text-warn">
                            {version === 'bn'
                                ? t('This chapter is only in English for now. The Bangla version is being written.')
                                : t('This chapter is only in Bangla for now. The English version is being written.')}
                        </p>
                    )}
                    <Reader key={`${chapter.id}-${text.version}`} chapter={chapter} text={text} />
                </>
            ) : (
                <Textbook title={title} book={book} written={text !== null} />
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
                {before ? <ChapterLink to={before} label={t('Previous chapter')} /> : <span />}
                {after && <ChapterLink to={after} label={t('Next chapter')} end />}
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

/** The chapter as an open book: one page on a phone, two side by side on a computer. */
function Reader({
    chapter,
    text,
}: {
    chapter: Chapter & { subject: Subject };
    text: { version: 'bn' | 'en'; body: string };
}) {
    const pages = useMemo(() => bookPages(text.body), [text.body]);
    const key = placeKey(chapter.id, text.version);
    const [at, setAt] = useState(() => Math.min(remembered(key, 0), Math.max(0, pages.length - 1)));
    const [size, setSize] = useState(() => Math.min(remembered(SIZE_KEY, 1), sizes.length - 1));
    const [contents, setContents] = useState(false);
    const spread = useSpread();
    const top = useRef<HTMLDivElement>(null);
    const step = spread ? 2 : 1;
    const left = spread ? at - (at % 2) : at;
    const bangla = text.version === 'bn';
    const digits = (n: number) => (bangla ? banglaDigits(n) : String(n));
    const head = `${bangla ? 'অধ্যায়' : 'Chapter'} ${digits(chapter.number)} · ${chapter.name}`;

    const go = useCallback(
        (to: number) => {
            const page = Math.max(0, Math.min(pages.length - 1, to));
            setAt(page);
            remember(key, page);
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

/** NCTB's own book, shown from its official address. Prostuti keeps no copy of it. */
function Textbook({ title, book, written }: { title: string; book: string; written: boolean }) {
    const preview = drivePreview(book);

    return (
        <section className="card mt-4 p-5">
            <h1 className="text-2xl font-bold">{title}</h1>
            {!written && (
                <p className="mt-1 text-mute">
                    {book
                        ? t(
                              'Our own pages for this chapter are being written. Until then, read it in the NCTB textbook.',
                          )
                        : t('Notes for this chapter are coming soon.')}
                </p>
            )}
            {book && (
                <>
                    <div className="mt-3 flex flex-wrap items-center gap-3">
                        <a href={book} target="_blank" rel="noreferrer" className="btn-soft">
                            {t('Open in a new tab')} ↗
                        </a>
                        <p className="text-sm text-mute">
                            {t('This is the whole book. Scroll to the chapter you want.')}
                        </p>
                    </div>
                    {preview && (
                        <iframe
                            src={preview}
                            title={t('NCTB textbook')}
                            className="mt-4 h-[75dvh] w-full rounded-lg border border-line bg-paper"
                            allow="fullscreen"
                            allowFullScreen
                        />
                    )}
                    <p className="mt-2 text-xs text-mute">
                        {t(
                            'Published by the National Curriculum and Textbook Board (NCTB), from its official address.',
                        )}
                    </p>
                </>
            )}
        </section>
    );
}
