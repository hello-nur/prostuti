import { router, useForm } from '@inertiajs/react';
import { useRef, useState } from 'react';
import { Spinner } from '@/components/AIBatchParts';
import AdminLayout from '@/layouts/AdminLayout';
import { useLive } from '@/lib/live';

interface Row {
    subject_id: number;
    name_en: string;
    name_bn: string;
    slug: string;
    version: 'bn' | 'en';
    shared: boolean;
    url: string;
    /** The size of NCTB's file in megabytes, 0 when it is not known. */
    mb: number;
    file: string;
    chapters: number;
    /** The size of our copy in bytes, 0 without one. */
    size: number;
    copied_at: string | null;
    /** How many pages our copy was cut into, 0 while it was not. */
    cut: number;
    cut_error: string;
}

const FOLDER = 'storage/app/private/books';
const megabytes = (bytes: number) => Math.max(1, Math.round(bytes / 1e6));
const PER_PAGE = 20;
const filters = {
    all: { name: 'All', has: () => true },
    missing: { name: 'Not on this server', has: (b: Row) => b.size === 0 },
    here: { name: 'On this server', has: (b: Row) => b.size > 0 },
    uncut: { name: 'Not cut into pages', has: (b: Row) => b.size > 0 && b.cut === 0 },
};

/** Every textbook file of the site: where to get it, what to call it, and whether this server keeps a copy. */
export default function Textbooks({
    books,
    maxMB,
    cutProblem,
    cutting,
}: {
    books: Row[];
    maxMB: number;
    /** What stopped the server from cutting a book the last time, or "". */
    cutProblem: string;
    /** The file name of the copy that is being cut now, or "". */
    cutting: string;
}) {
    const [search, setSearch] = useState('');
    const [filter, setFilter] = useState<keyof typeof filters>('all');
    const [wantedPage, setPage] = useState(1);
    const list = useRef<HTMLDivElement>(null);
    const here = books.filter((b) => b.size > 0);
    const waiting = here.filter((b) => b.cut === 0 && !b.cut_error).length;
    // After a problem the server tries again only every 5 minutes, so there is no hurry.
    useLive(cutting !== '' || (waiting > 0 && !cutProblem), ['books', 'cutProblem', 'cutting']);
    const wanted = search.trim().toLowerCase();
    const found = books
        .filter((b) => `${b.name_en} ${b.name_bn} ${b.slug} ${b.file}`.toLowerCase().includes(wanted))
        .filter(filters[filter].has);
    // The books with chapters come first, and the pages run on over both groups.
    const ordered = [...found.filter((b) => b.chapters > 0), ...found.filter((b) => b.chapters === 0)];
    const lastPage = Math.max(1, Math.ceil(ordered.length / PER_PAGE));
    // A book that leaves the filter, such as an uploaded one, can empty the last page.
    const page = Math.min(wantedPage, lastPage);
    const start = (page - 1) * PER_PAGE;
    const shown = ordered.slice(start, start + PER_PAGE);
    const turn = (to: number) => {
        setPage(to);
        list.current?.scrollIntoView({ block: 'start' });
    };

    return (
        <AdminLayout title="Textbook files">
            <h1 className="text-2xl font-bold">Textbook files · পাঠ্যবইয়ের ফাইল</h1>
            <p className="mt-1 max-w-3xl text-sm text-mute">
                Google Drive stops showing a book for a while when many people open it, and never shows files over 100
                MB. A book kept on this server always opens. Students still see NCTB as the source.
            </p>
            <ol className="card mt-4 max-w-3xl list-decimal space-y-1 p-4 pl-9 text-sm">
                <li>Press Get from NCTB and download the PDF from Google Drive.</li>
                <li>
                    Press Upload here and pick the file, up to {maxMB} MB. Or, for many files, give each one the name
                    shown and put them in <code>{FOLDER}</code> on the server.
                </li>
                <li>
                    The book opens from this server at once. Within some minutes the server also cuts it into single
                    pages, and from then on Read loads only the pages a student opens.
                </li>
            </ol>
            <p className="mt-4 text-sm">
                <b>{here.length}</b> of {books.length} files are on this server
                {here.length > 0 && <>, {megabytes(here.reduce((n, b) => n + b.size, 0))} MB in total</>}.{' '}
                {here.length > 0 && (
                    <>
                        <b>{here.filter((b) => b.cut > 0).length}</b> of them are cut into pages
                        {waiting > 0 && (
                            <>
                                , <b>{waiting}</b> {waiting === 1 ? 'is' : 'are'} still to be cut
                            </>
                        )}
                        .
                    </>
                )}
            </p>
            {cutting && (
                <p className="mt-2 flex items-center gap-2 text-sm text-pri" role="status">
                    <Spinner /> Cutting {cutting} into pages…
                </p>
            )}
            {cutProblem && (
                <div className="mt-3 max-w-3xl rounded-lg bg-warn-soft px-3 py-2 text-sm text-warn" role="alert">
                    <p>
                        The server could not cut a book into pages, and tries again every 5 minutes:{' '}
                        <span className="break-all">{cutProblem}</span>
                    </p>
                    <p className="mt-1">
                        If it says &ldquo;permission denied&rdquo;, give the folder to the app on the server:{' '}
                        <code className="break-all">chown -R prostuti: /opt/prostuti/server/storage/app/private</code>
                    </p>
                </div>
            )}
            <div ref={list} className="mt-3 flex scroll-mt-20 flex-wrap items-center gap-2">
                <input
                    className="field max-w-sm"
                    placeholder="Find a book, such as Physics or c6_sci"
                    aria-label="Find a book"
                    value={search}
                    onChange={(e) => {
                        setSearch(e.target.value);
                        setPage(1);
                    }}
                />
                {(Object.keys(filters) as (keyof typeof filters)[]).map((f) => (
                    <button
                        key={f}
                        type="button"
                        aria-pressed={filter === f}
                        onClick={() => {
                            setFilter(f);
                            setPage(1);
                        }}
                        className={`chip ${filter === f ? 'bg-pri text-pri-ink' : 'bg-line text-mute'}`}
                    >
                        {filters[f].name}
                    </button>
                ))}
                {shown.length > 0 && (
                    <span className="text-sm text-mute" role="status">
                        {start + 1} to {start + shown.length} of {ordered.length}
                    </span>
                )}
            </div>
            {shown.length === 0 && <p className="card mt-4 p-6 text-center text-mute">No book matches.</p>}
            <Group
                title="Read opens chapters from these books, so add them first"
                books={shown.filter((b) => b.chapters > 0)}
                cutting={cutting}
            />
            <Group
                title="Books without chapter pages yet, opened whole"
                books={shown.filter((b) => b.chapters === 0)}
                cutting={cutting}
            />
            {lastPage > 1 && <Pages page={page} last={lastPage} turn={turn} />}
        </AdminLayout>
    );
}

function Pages({ page, last, turn }: { page: number; last: number; turn: (to: number) => void }) {
    return (
        <nav className="mt-6 flex flex-wrap items-center justify-center gap-2 text-sm" aria-label="Pages">
            <button
                type="button"
                className="btn-soft py-2"
                aria-label="Previous"
                disabled={page === 1}
                onClick={() => turn(page - 1)}
            >
                ←<span className="max-sm:hidden"> Previous</span>
            </button>
            {Array.from({ length: last }, (_, i) => i + 1).map((n) => (
                <button
                    key={n}
                    type="button"
                    className={`${n === page ? 'btn-pri' : 'btn-soft'} min-w-10 px-3 py-2`}
                    aria-label={`Page ${n}`}
                    aria-current={n === page ? 'page' : undefined}
                    onClick={() => turn(n)}
                >
                    {n}
                </button>
            ))}
            <button
                type="button"
                className="btn-soft py-2"
                aria-label="Next"
                disabled={page === last}
                onClick={() => turn(page + 1)}
            >
                <span className="max-sm:hidden">Next </span>→
            </button>
        </nav>
    );
}

function Group({ title, books, cutting }: { title: string; books: Row[]; cutting: string }) {
    if (books.length === 0) return null;

    return (
        <section className="mt-6">
            <h2 className="font-semibold">{title}</h2>
            <ul className="card mt-2 divide-y divide-line">
                {books.map((b) => (
                    <Line key={b.file} book={b} cutting={b.file === cutting} />
                ))}
            </ul>
        </section>
    );
}

function Line({ book, cutting }: { book: Row; cutting: boolean }) {
    const form = useForm<{ file: File | null }>({ file: null });
    const address = `/admin/textbooks/${book.subject_id}/${book.version}`;
    const [copied, setCopied] = useState(false);
    const have = book.size > 0;
    // Another edition has other page numbers, so a chapter would open at the wrong place.
    const odd = have && book.mb > 0 && Math.abs(book.size / 1e6 - book.mb) > 1.5;
    const upload = (file: File) => {
        form.transform(() => ({ file }));
        form.post(address, { forceFormData: true, preserveScroll: true });
    };

    return (
        <li className="p-3 text-sm">
            <div className="flex flex-wrap items-center gap-x-3 gap-y-2">
                <span className="min-w-52 flex-1">
                    <span className="font-medium">{book.name_en}</span>{' '}
                    <span className="text-mute">
                        {book.shared ? 'Both versions' : book.version === 'bn' ? 'Bangla version' : 'English version'}
                        {book.mb > 0 && `, ${book.mb} MB`}
                    </span>
                    <span className="mt-0.5 flex flex-wrap items-center gap-2">
                        <code className="text-xs">{book.file}</code>
                        <button
                            type="button"
                            className="text-xs font-semibold text-pri hover:underline"
                            onClick={() => {
                                navigator.clipboard.writeText(book.file).then(
                                    () => setCopied(true),
                                    () => setCopied(false),
                                );
                            }}
                        >
                            {copied ? 'Copied' : 'Copy name'}
                        </button>
                    </span>
                </span>
                <span className={`chip ${have ? 'bg-ok-soft text-ok' : 'bg-line text-mute'}`}>
                    {have ? `On this server, ${megabytes(book.size)} MB` : 'Google Drive only'}
                </span>
                {have && !book.cut_error && (
                    <span className={`chip ${book.cut > 0 ? 'bg-ok-soft text-ok' : 'bg-warn-soft text-warn'}`}>
                        {book.cut > 0
                            ? `Cut into ${book.cut} pages`
                            : cutting
                              ? 'Cutting into pages…'
                              : 'Waiting to be cut into pages'}
                    </span>
                )}
                <a href={book.url} target="_blank" rel="noreferrer" className="btn-soft py-1.5">
                    Get from NCTB ↗
                </a>
                <label className={`${have ? 'btn-soft' : 'btn-pri'} cursor-pointer py-1.5`}>
                    {form.processing
                        ? `Uploading ${form.progress?.percentage ?? 0}%`
                        : have
                          ? 'Replace'
                          : 'Upload here'}
                    <input
                        type="file"
                        accept="application/pdf,.pdf"
                        className="sr-only"
                        aria-label={`Upload ${book.file}`}
                        disabled={form.processing}
                        onChange={(e) => {
                            const file = e.target.files?.[0];
                            e.target.value = '';
                            if (file) upload(file);
                        }}
                    />
                </label>
                {have && (
                    <button
                        type="button"
                        className="btn-soft py-1.5 text-bad"
                        onClick={() =>
                            confirm(`Remove ${book.file} from this server? The book opens from Google Drive again.`) &&
                            router.delete(address, { preserveScroll: true })
                        }
                    >
                        Remove
                    </button>
                )}
            </div>
            {form.errors.file && <p className="mt-2 text-bad">{form.errors.file}</p>}
            {book.cut_error && (
                <p className="mt-2 rounded-lg bg-warn-soft px-3 py-2 text-warn">
                    This file could not be cut into pages, so it opens more slowly: {book.cut_error}
                </p>
            )}
            {odd && (
                <p className="mt-2 rounded-lg bg-warn-soft px-3 py-2 text-warn">
                    NCTB&apos;s file is {book.mb} MB, but this one is {megabytes(book.size)} MB. Check that it is the
                    same book, or chapters may open at the wrong page.
                </p>
            )}
        </li>
    );
}
