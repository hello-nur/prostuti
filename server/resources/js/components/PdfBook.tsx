import {
    getDocument,
    GlobalWorkerOptions,
    PDFDataRangeTransport,
    PDFWorker,
    type PDFDocumentLoadingTask,
    type PDFPageProxy,
} from 'pdfjs-dist/legacy/build/pdf.mjs';
import workerUrl from 'pdfjs-dist/legacy/build/pdf.worker.min.mjs?url';
import { useCallback, useEffect, useEffectEvent, useLayoutEffect, useRef, useState, type TouchEvent } from 'react';
import { driveId, tooLarge, type Book } from '@/lib/books';
import { t } from '@/lib/lang';

GlobalWorkerOptions.workerSrc = workerUrl;

// pdf.js asks for whole chunks of CHUNK bytes. Google Drive refuses large parts from someone who read a lot, so no part
// is larger than MOST.
const CHUNK = 64 * 1024;
const MOST = 256 * 1024;

/** Google Drive holds a file back for a while when too many people opened it. */
class Refused extends Error {}

/** A part passed on by our own server, which also says how large the file is. */
async function partFromUs(slug: string, { version, copy }: Book, from: number, to: number, signal: AbortSignal) {
    // The copy's name is only there so that a browser forgets the parts of a file that was replaced.
    const res = await fetch(`/books/${slug}/part?version=${version}&from=${from}&to=${to}&copy=${copy ?? ''}`, {
        signal,
    });
    if (res.status === 502) throw new Refused();
    if (!res.ok) throw new Error(String(res.status));
    const total = Number(res.headers.get('X-Book-Range')?.split('/')[1]);
    return { bytes: new Uint8Array(await res.arrayBuffer()), total };
}

const driveFile = (url: string) =>
    `https://drive.usercontent.google.com/download?id=${driveId(url)}&export=download&confirm=t`;

/** A part straight from Google Drive, so that students do not share the limit Google sets on our one server. */
async function partFromDrive(url: string, from: number, to: number, signal: AbortSignal) {
    const res = await fetch(driveFile(url), {
        headers: { Range: `bytes=${from}-${to}` },
        credentials: 'omit',
        signal,
    });
    const bytes = res.status === 206 ? new Uint8Array(await res.arrayBuffer()) : null;
    if (bytes?.length !== to - from + 1) throw new Error(String(res.status));
    return bytes;
}

/** The start of the file and the size of all of it, straight from Google Drive. */
async function startFromDrive(url: string) {
    const stop = new AbortController();
    const res = await fetch(driveFile(url), {
        headers: { Range: 'bytes=0-' },
        credentials: 'omit',
        signal: stop.signal,
    });
    const total = Number(res.headers.get('Content-Length'));
    const reader = res.status === 206 && total >= CHUNK ? res.body?.getReader() : null;
    if (!reader) throw new Error(String(res.status));
    const bytes = new Uint8Array(CHUNK);
    let have = 0;
    while (have < CHUNK) {
        const { done, value } = await reader.read();
        if (done) throw new Error('short');
        bytes.set(value.subarray(0, CHUNK - have), have);
        have += value.length;
    }
    stop.abort();
    return { bytes, total };
}

/** Feeds pdf.js only the parts of the file it asks for. */
class Parts extends PDFDataRangeTransport {
    constructor(
        length: number,
        first: Uint8Array,
        private readonly slug: string,
        private readonly book: Book,
        private readonly signal: AbortSignal,
        private readonly failed: (why: unknown) => void,
    ) {
        super(length, first);
    }

    override requestDataRange(begin: number, end: number) {
        void this.load(begin, end);
    }

    private async load(begin: number, end: number) {
        try {
            const all = new Uint8Array(end - begin);
            const starts: number[] = [];
            for (let at = begin; at < end; at += MOST) starts.push(at);
            await Promise.all(
                starts.map(async (at) => {
                    const last = Math.min(at + MOST, end) - 1;
                    const ours = async () => (await partFromUs(this.slug, this.book, at, last, this.signal)).bytes;
                    const bytes = await (this.book.copy
                        ? ours()
                        : partFromDrive(this.book.url, at, last, this.signal).catch(ours));
                    all.set(bytes, at - begin);
                }),
            );
            this.onDataRange(begin, all);
        } catch (why) {
            this.failed(why);
        }
    }
}

/** An open book, whichever way its pages are loaded. */
interface Source {
    pages: number;
    page: (n: number) => Promise<PDFPageProxy>;
}

/** The whole file on Google Drive or on our server, read in parts. */
async function wholeFile(
    slug: string,
    book: Book,
    signal: AbortSignal,
    closing: (() => void)[],
    failed: (why: unknown) => void,
): Promise<Source> {
    const start = await partFromUs(slug, book, 0, CHUNK - 1, signal).catch((why: unknown) => {
        if (book.copy) throw why;
        return startFromDrive(book.url).catch(() => {
            throw why;
        });
    });
    signal.throwIfAborted();
    const task = getDocument({
        range: new Parts(start.total, start.bytes, slug, book, signal, failed),
        rangeChunkSize: CHUNK,
        disableAutoFetch: true,
        disableStream: true,
        wasmUrl: '/build/pdf-wasm/',
    });
    closing.push(() => void task.destroy());
    const doc = await task.promise;

    return { pages: doc.numPages, page: (n) => doc.getPage(n) };
}

interface NearPage {
    page?: Promise<PDFPageProxy>;
    task?: PDFDocumentLoadingTask;
}

/** Our copy cut into pages: each page is one small file, so nothing else of the book is loaded. */
function cutPages(slug: string, book: Book, pages: number, signal: AbortSignal, closing: (() => void)[]): Source {
    // Started now, so that it loads together with the first page.
    const worker = PDFWorker.create({});
    const near = new Map<number, NearPage>();
    const drop = (n: number) => {
        void near.get(n)?.task?.destroy();
        near.delete(n);
    };
    closing.push(() => {
        [...near.keys()].forEach(drop);
        worker.destroy();
    });
    const load = async (n: number, entry: NearPage) => {
        const query = `version=${book.version}&copy=${book.copy ?? ''}`;
        const res = await fetch(`/books/${slug}/pages/${n}?${query}`, { signal });
        if (!res.ok) throw new Error(String(res.status));
        const data = new Uint8Array(await res.arrayBuffer());
        if (near.get(n) !== entry) throw new Error('The student went on to another page.');
        entry.task = getDocument({ data, worker, wasmUrl: '/build/pdf-wasm/' });
        return (await entry.task.promise).getPage(1);
    };

    return {
        pages,
        page: (n) => {
            [...near.keys()].filter((k) => Math.abs(k - n) > 2).forEach(drop);
            const known = near.get(n)?.page;
            if (known) return known;
            const entry: NearPage = {};
            near.set(n, entry);
            // A page that failed is asked for again the next time.
            entry.page = load(n, entry).catch((why: unknown) => {
                if (near.get(n) === entry) near.delete(n);
                throw why;
            });
            return entry.page;
        },
    };
}

/** At 1 the page fits the screen. The first step takes a book's margins off a phone's screen, so its text fills it. */
const zooms = [1, 1.25, 1.5, 2, 2.5, 3];
/** The widest a page is shown at 1, in CSS pixels. */
const WIDEST = 900;
/** The most pixels across that a page is drawn with. Phones cannot hold a much larger picture. */
const FINEST = 2800;

/**
 * A textbook, one page at a time, or only its pages from and to. Only what a page needs is loaded. A chapter opens at
 * its first page; a whole book opens where the student left it.
 */
export default function PdfBook({ slug, book, from, to }: { slug: string; book: Book; from?: number; to?: number }) {
    const { url, version, copy, cut } = book;
    const chapter = from !== undefined;
    const first = from ?? 1;
    const placeKey = `prostuti.book.${url}${chapter ? `#${from}-${to}` : ''}`;
    const [place] = useState(() => {
        try {
            return Number(localStorage.getItem(placeKey)) || first;
        } catch {
            return first;
        }
    });
    const [kept, setKept] = useState(chapter && place > first && place <= (to ?? place) ? place : 0);
    const [pdf, setPdf] = useState<Source | null>(null);
    const [failed, setFailed] = useState<'refused' | 'offline' | null>(null);
    const [attempt, setAttempt] = useState(0);
    const [busy, setBusy] = useState(true);
    const [zoom, setZoom] = useState(1);
    /** The room a page has, and how far the student pinched the screen. */
    const [room, setRoom] = useState({ width: 0, pinch: 1 });
    const [page, setPage] = useState(chapter ? first : Math.max(1, place));
    const canvas = useRef<HTMLCanvasElement>(null);
    const frame = useRef<HTMLDivElement>(null);
    const drawn = useRef(0);
    const middle = useRef<number | null>(null);
    const finger = useRef<{ x: number; y: number; atStart: boolean; atEnd: boolean } | null>(null);

    // Turning the phone gives the page other room. The browser fits it at once, and then it is drawn again to be sharp.
    const watch = useCallback((box: HTMLDivElement) => {
        frame.current = box;
        const measure = () => {
            const width = box.clientWidth;
            const pinch = Math.min(3, Math.ceil((window.visualViewport?.scale ?? 1) * 2 - 0.1) / 2);
            setRoom((r) => (r.width === width && r.pinch === pinch ? r : { width, pinch }));
        };
        let soon = 0;
        const later = () => {
            window.clearTimeout(soon);
            soon = window.setTimeout(measure, 150);
        };
        measure();
        const size = new ResizeObserver(later);
        size.observe(box);
        window.visualViewport?.addEventListener('resize', later);

        return () => {
            window.clearTimeout(soon);
            size.disconnect();
            window.visualViewport?.removeEventListener('resize', later);
            frame.current = null;
            drawn.current = 0;
        };
    }, []);

    useEffect(() => {
        const leave = new AbortController();
        const closing: (() => void)[] = [];
        const fail = (why: unknown) => {
            if (!leave.signal.aborted) setFailed(why instanceof Refused ? 'refused' : 'offline');
        };
        const source: Book = { url, version, copy, mb: 0 };
        const open = async () => {
            const opened = cut
                ? cutPages(slug, source, cut, leave.signal, closing)
                : await wholeFile(slug, source, leave.signal, closing, fail);
            if (leave.signal.aborted) return;
            setPage((p) => Math.min(p, opened.pages));
            setPdf(opened);
        };
        open().catch(fail);

        return () => {
            // What is still loading would hold up the page the student goes to.
            leave.abort();
            closing.forEach((close) => close());
        };
    }, [slug, url, version, copy, cut, attempt]);

    useEffect(() => {
        if (!pdf || !room.width) return;
        let gone = false;
        let stop: (() => void) | null = null;
        const draw = async () => {
            if (drawn.current !== page) setBusy(true);
            const sheet = await pdf.page(page);
            if (gone) return;
            const width = Math.min(room.width, WIDEST) * zoom;
            const pixels = Math.min(width * Math.min(window.devicePixelRatio || 1, 3) * room.pinch, FINEST);
            const viewport = sheet.getViewport({ scale: pixels / sheet.getViewport({ scale: 1 }).width });
            // Drawn aside first, so that what is on the screen stays until the new page is whole.
            const aside = document.createElement('canvas');
            aside.width = viewport.width;
            aside.height = viewport.height;
            const work = sheet.render({ canvas: aside, viewport });
            stop = () => work.cancel();
            await work.promise;
            if (gone || !canvas.current) return;
            canvas.current.width = aside.width;
            canvas.current.height = aside.height;
            canvas.current.getContext('2d')?.drawImage(aside, 0, 0);
            // Safari keeps the memory of a canvas until it is empty.
            aside.width = 0;
            drawn.current = page;
            setBusy(false);
            // Have the next page ready before the student turns to it.
            if (page < Math.min(to ?? pdf.pages, pdf.pages)) {
                const next = await pdf.page(page + 1).catch(() => null);
                if (!gone) await next?.getOperatorList().catch(() => null);
            }
        };
        draw().catch(() => {
            if (!gone) setFailed((why) => why ?? 'offline');
        });

        return () => {
            gone = true;
            stop?.();
        };
    }, [pdf, page, zoom, room, to]);

    // The middle of the page stays in the middle, so the margins go first and not the end of every line.
    const zoomTo = (next: number) => {
        const box = frame.current;
        middle.current = box && (box.scrollLeft + box.clientWidth / 2) / box.scrollWidth;
        setZoom(next);
    };
    useLayoutEffect(() => {
        const box = frame.current;
        if (box && middle.current !== null) box.scrollLeft = middle.current * box.scrollWidth - box.clientWidth / 2;
        middle.current = null;
    }, [zoom]);

    const last = pdf ? Math.max(first, Math.min(to ?? pdf.pages, pdf.pages)) : first;
    const go = (wanted: number) => {
        if (!pdf) return;
        const next = Math.max(first, Math.min(last, wanted));
        if (next === page) return;
        setPage(next);
        setKept(0);
        try {
            localStorage.setItem(placeKey, String(next));
        } catch {
            // Private windows may refuse storage; the book then opens at its first page.
        }
        frame.current?.scrollIntoView({ block: 'start' });
    };
    // Pages are counted from the start of what is shown, so a chapter runs from 1.
    const count = (n: number) => n - first + 1;
    const turn = useEffectEvent((e: KeyboardEvent) => {
        if (e.altKey || e.ctrlKey || e.metaKey) return;
        if (e.target instanceof HTMLElement && e.target.closest('input, textarea, select')) return;
        if (e.key === 'ArrowRight') go(page + 1);
        if (e.key === 'ArrowLeft') go(page - 1);
    });
    // A swipe turns the page, unless it moves a zoomed page that has more to show on that side.
    const touch = (e: TouchEvent<HTMLDivElement>) => {
        const box = e.currentTarget;
        const { clientX: x, clientY: y } = e.touches[0];
        const alone = e.touches.length === 1 && (window.visualViewport?.scale ?? 1) < 1.05;
        const right = box.scrollLeft + box.clientWidth;
        finger.current = alone ? { x, y, atStart: box.scrollLeft <= 1, atEnd: right >= box.scrollWidth - 1 } : null;
    };
    const lift = (e: TouchEvent<HTMLDivElement>) => {
        const from = finger.current;
        finger.current = null;
        if (!from) return;
        const x = e.changedTouches[0].clientX - from.x;
        const y = e.changedTouches[0].clientY - from.y;
        if (Math.abs(x) < 60 || Math.abs(x) < 2 * Math.abs(y)) return;
        if (x < 0 && from.atEnd) go(page + 1);
        if (x > 0 && from.atStart) go(page - 1);
    };
    useEffect(() => {
        const listen = (e: KeyboardEvent) => turn(e);
        window.addEventListener('keydown', listen);
        return () => window.removeEventListener('keydown', listen);
    }, []);

    if (failed) {
        return (
            <div className="card mt-4 p-6 text-center" role="alert">
                <p>
                    {failed === 'refused'
                        ? t('Too many people are reading this book on Google Drive right now. Try again in a while.')
                        : t('This page could not be loaded. Check your internet and try again.')}
                </p>
                {to !== undefined && (
                    <p className="mt-2 text-sm text-mute">
                        {t('In the full book, this chapter is on pages {0} to {1} of the PDF.', first, to)}
                    </p>
                )}
                <div className="mt-4 flex flex-wrap justify-center gap-2">
                    <button
                        type="button"
                        className="btn-pri"
                        onClick={() => {
                            setPdf(null);
                            setFailed(null);
                            setAttempt(attempt + 1);
                        }}
                    >
                        {t('Try again')}
                    </button>
                    <a href={book.url} target="_blank" rel="noreferrer" className="btn-soft">
                        {tooLarge(book)
                            ? t('Download the full book ({0} MB)', book.mb)
                            : t('Open the full book in Google Drive')}{' '}
                        ↗
                    </a>
                </div>
            </div>
        );
    }

    return (
        <section className="mt-3 sm:mt-4 short:mt-2">
            {kept > 0 && pdf && (
                <button type="button" className="btn-soft mb-3 w-full py-3 sm:w-auto" onClick={() => go(kept)}>
                    {t('Continue from page {0}', count(kept))}
                </button>
            )}
            <div className="flex flex-wrap items-center justify-between gap-2">
                <form
                    key={page}
                    className="flex items-center gap-2 text-sm"
                    onSubmit={(e) => {
                        e.preventDefault();
                        go((Number(new FormData(e.currentTarget).get('page')) || count(page)) + first - 1);
                    }}
                >
                    <label htmlFor="book-page">{t('Go to page')}</label>
                    <input
                        id="book-page"
                        name="page"
                        type="number"
                        min={1}
                        max={pdf ? count(last) : undefined}
                        defaultValue={count(page)}
                        disabled={!pdf}
                        className="field w-16 sm:w-20"
                    />
                    {pdf && <span className="text-mute">{t('of {0}', count(last))}</span>}
                </form>
                <div className="flex gap-1">
                    <button
                        type="button"
                        className="btn-soft"
                        aria-label={t('Smaller')}
                        disabled={zoom === zooms[0]}
                        onClick={() => zoomTo(zooms[zooms.indexOf(zoom) - 1])}
                    >
                        −
                    </button>
                    <button
                        type="button"
                        className="btn-soft"
                        aria-label={t('Larger')}
                        disabled={zoom === zooms[zooms.length - 1]}
                        onClick={() => zoomTo(zooms[zooms.indexOf(zoom) + 1])}
                    >
                        +
                    </button>
                </div>
            </div>
            <div
                ref={watch}
                onTouchStart={touch}
                onTouchEnd={lift}
                onTouchCancel={() => (finger.current = null)}
                style={{ touchAction: zoom === 1 && room.pinch === 1 ? 'pan-y pinch-zoom' : undefined }}
                className="relative mt-3 scroll-mt-18 overflow-x-auto rounded-lg bg-line/50 ring-1 ring-line short:scroll-mt-2"
            >
                {busy && (
                    <p
                        className="absolute inset-x-0 top-6 z-10 mx-auto w-fit rounded-lg bg-card px-4 py-2 text-sm shadow"
                        role="status"
                    >
                        {t('Opening the book…')}
                    </p>
                )}
                <canvas
                    ref={canvas}
                    // The shape of a page until the first one is drawn.
                    width={3}
                    height={4}
                    style={{ width: `calc(min(100%, ${WIDEST}px) * ${zoom})` }}
                    className="mx-auto block h-auto bg-white"
                    role="img"
                    aria-label={t('Page {0}', count(page))}
                />
            </div>
            <div className="mt-3 flex items-center justify-between gap-3">
                <button
                    type="button"
                    className="btn-soft py-3"
                    disabled={!pdf || page <= first}
                    onClick={() => go(page - 1)}
                >
                    ← {t('Previous page')}
                </button>
                <button
                    type="button"
                    className="btn-pri py-3"
                    disabled={!pdf || page >= last}
                    onClick={() => go(page + 1)}
                >
                    {t('Next page')} →
                </button>
            </div>
            {chapter && pdf && page >= last && (
                <p className="mt-3 text-center text-sm font-semibold text-ok">
                    {t('You reached the end of this chapter. Try some questions now.')}
                </p>
            )}
            <p className="mt-2 text-sm text-mute">
                {t('From the National Curriculum and Textbook Board (NCTB). Only the pages you open are loaded.')}{' '}
                <a href={url} target="_blank" rel="noreferrer" className="font-semibold text-pri hover:underline">
                    {t("NCTB's original file")} ↗
                </a>
            </p>
        </section>
    );
}
