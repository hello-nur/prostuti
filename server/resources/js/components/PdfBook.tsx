import {
    getDocument,
    GlobalWorkerOptions,
    PDFDataRangeTransport,
    type PDFDocumentLoadingTask,
    type PDFDocumentProxy,
} from 'pdfjs-dist/legacy/build/pdf.mjs';
import workerUrl from 'pdfjs-dist/legacy/build/pdf.worker.min.mjs?url';
import { useEffect, useRef, useState } from 'react';
import type { Book } from '@/lib/books';
import { t } from '@/lib/lang';

GlobalWorkerOptions.workerSrc = workerUrl;

// The server hands out at most 2 MB at a time; pdf.js asks for whole chunks of this size.
const CHUNK = 64 * 1024;
const MOST = 2 * 1024 * 1024;

const placeKey = (url: string) => `prostuti.book.${url}`;

async function fetchPart(slug: string, version: string, from: number, to: number) {
    const res = await fetch(`/books/${slug}/part?version=${version}&from=${from}&to=${to}`);
    if (!res.ok) throw new Error(String(res.status));
    const total = Number(res.headers.get('X-Book-Range')?.split('/')[1]);
    return { bytes: new Uint8Array(await res.arrayBuffer()), total };
}

/** Feeds pdf.js only the parts of the file it asks for. */
class Parts extends PDFDataRangeTransport {
    constructor(
        length: number,
        first: Uint8Array,
        private readonly slug: string,
        private readonly version: string,
        private readonly failed: () => void,
    ) {
        super(length, first);
    }

    override requestDataRange(begin: number, end: number) {
        void this.load(begin, end);
    }

    private async load(begin: number, end: number) {
        try {
            const all = new Uint8Array(end - begin);
            for (let at = begin; at < end; at += MOST) {
                const part = await fetchPart(this.slug, this.version, at, Math.min(at + MOST, end) - 1);
                all.set(part.bytes, at - begin);
            }
            this.onDataRange(begin, all);
        } catch {
            this.failed();
        }
    }
}

/** A large textbook, one page at a time. Only the parts of the file that a page needs are loaded. */
export default function PdfBook({ slug, book }: { slug: string; book: Book }) {
    const [pdf, setPdf] = useState<PDFDocumentProxy | null>(null);
    const [failed, setFailed] = useState(false);
    const [attempt, setAttempt] = useState(0);
    const [busy, setBusy] = useState(true);
    const [zoom, setZoom] = useState(1);
    const [page, setPage] = useState(() => {
        try {
            return Math.max(1, Number(localStorage.getItem(placeKey(book.url))) || 1);
        } catch {
            return 1;
        }
    });
    const canvas = useRef<HTMLCanvasElement>(null);
    const frame = useRef<HTMLDivElement>(null);

    useEffect(() => {
        let task: PDFDocumentLoadingTask | null = null;
        let gone = false;
        const fail = () => {
            if (!gone) setFailed(true);
        };
        const open = async () => {
            const first = await fetchPart(slug, book.version, 0, CHUNK - 1);
            if (gone) return;
            task = getDocument({
                range: new Parts(first.total, first.bytes, slug, book.version, fail),
                rangeChunkSize: CHUNK,
                disableAutoFetch: true,
                disableStream: true,
                wasmUrl: '/build/pdf-wasm/',
            });
            const doc = await task.promise;
            if (gone) return;
            setPage((p) => Math.min(p, doc.numPages));
            setPdf(doc);
        };
        open().catch(fail);

        return () => {
            gone = true;
            void task?.destroy();
        };
    }, [slug, book.version, attempt]);

    useEffect(() => {
        if (!pdf) return;
        let gone = false;
        let stop: (() => void) | null = null;
        const draw = async () => {
            setBusy(true);
            const sheet = await pdf.getPage(page);
            if (gone || !canvas.current || !frame.current) return;
            const plain = sheet.getViewport({ scale: 1 });
            const width = Math.min(frame.current.clientWidth, 900) * zoom;
            const sharp = Math.min(window.devicePixelRatio || 1, 2);
            const viewport = sheet.getViewport({ scale: (width / plain.width) * sharp });
            const target = canvas.current;
            target.width = viewport.width;
            target.height = viewport.height;
            target.style.width = `${width}px`;
            const work = sheet.render({ canvas: target, viewport });
            stop = () => work.cancel();
            await work.promise;
            if (!gone) setBusy(false);
        };
        draw().catch(() => {
            if (!gone) setFailed(true);
        });
        try {
            localStorage.setItem(placeKey(book.url), String(page));
        } catch {
            // Private windows may refuse storage; the book then opens at its first page.
        }

        return () => {
            gone = true;
            stop?.();
        };
    }, [pdf, page, zoom, book.url]);

    const go = (to: number) => {
        if (!pdf) return;
        setPage(Math.max(1, Math.min(pdf.numPages, to)));
        frame.current?.scrollIntoView({ block: 'start' });
    };

    if (failed) {
        return (
            <div className="card mt-4 p-6 text-center" role="alert">
                <p>{t('This page could not be loaded. Check your internet and try again.')}</p>
                <div className="mt-4 flex flex-wrap justify-center gap-2">
                    <button
                        type="button"
                        className="btn-pri"
                        onClick={() => {
                            setPdf(null);
                            setFailed(false);
                            setAttempt(attempt + 1);
                        }}
                    >
                        {t('Try again')}
                    </button>
                    <a href={book.url} target="_blank" rel="noreferrer" className="btn-soft">
                        {t('Open in Google Drive')} ↗
                    </a>
                </div>
            </div>
        );
    }

    return (
        <section className="mt-4">
            <div className="flex flex-wrap items-center justify-between gap-2">
                <form
                    key={page}
                    className="flex items-center gap-2 text-sm"
                    onSubmit={(e) => {
                        e.preventDefault();
                        go(Number(new FormData(e.currentTarget).get('page')) || page);
                    }}
                >
                    <label htmlFor="book-page">{t('Go to page')}</label>
                    <input
                        id="book-page"
                        name="page"
                        type="number"
                        min={1}
                        max={pdf?.numPages}
                        defaultValue={page}
                        disabled={!pdf}
                        className="field w-20"
                    />
                    {pdf && <span className="text-mute">{t('of {0}', pdf.numPages)}</span>}
                </form>
                <div className="flex gap-1">
                    <button
                        type="button"
                        className="btn-soft"
                        aria-label={t('Smaller')}
                        disabled={zoom <= 1}
                        onClick={() => setZoom(zoom - 0.5)}
                    >
                        −
                    </button>
                    <button
                        type="button"
                        className="btn-soft"
                        aria-label={t('Larger')}
                        disabled={zoom >= 3}
                        onClick={() => setZoom(zoom + 0.5)}
                    >
                        +
                    </button>
                </div>
            </div>
            <div
                ref={frame}
                className="relative mt-3 min-h-[60dvh] scroll-mt-20 overflow-x-auto rounded-lg bg-line/50 ring-1 ring-line"
            >
                {busy && (
                    <p
                        className="absolute inset-x-0 top-6 z-10 mx-auto w-fit rounded-lg bg-card px-4 py-2 text-sm shadow"
                        role="status"
                    >
                        {t('Opening the book…')}
                    </p>
                )}
                <canvas ref={canvas} className="mx-auto block bg-white" aria-label={`${t('Go to page')} ${page}`} />
            </div>
            <div className="mt-3 flex items-center justify-between gap-3">
                <button
                    type="button"
                    className="btn-soft py-3"
                    disabled={!pdf || page <= 1}
                    onClick={() => go(page - 1)}
                >
                    ← {t('Previous page')}
                </button>
                <button
                    type="button"
                    className="btn-pri py-3"
                    disabled={!pdf || page >= pdf.numPages}
                    onClick={() => go(page + 1)}
                >
                    {t('Next page')} →
                </button>
            </div>
            <p className="mt-2 text-sm text-mute">
                {t('From the National Curriculum and Textbook Board (NCTB). Only the pages you open are loaded.')}
            </p>
        </section>
    );
}
