import { Link, useForm } from '@inertiajs/react';
import { lazy, Suspense, useRef, useState } from 'react';
import AdminLayout from '@/layouts/AdminLayout';
import { driveId, type Book } from '@/lib/books';
import type { Subject } from '@/types';

const PdfBook = lazy(() => import('@/components/PdfBook'));

type Version = 'bn' | 'en';
type Field = 'bn_from' | 'bn_to' | 'en_from' | 'en_to';

interface Row extends Record<Field, number | null> {
    id: number;
    number: number;
    name: string;
    set_at: string | null;
}

const names = { bn: 'Bangla', en: 'English' };

/** Where each chapter is in the subject's textbook, with the pages beside it to check them. */
export default function Pages({
    subject,
    books,
    chapters,
    max,
}: {
    subject: Subject;
    books: Book[];
    chapters: Row[];
    max: number;
}) {
    const form = useForm({
        chapters: chapters.map(({ id, bn_from, bn_to, en_from, en_to }) => ({ id, bn_from, bn_to, en_from, en_to })),
    });
    const [version, setVersion] = useState<Version>(books[0]?.version ?? 'bn');
    const [shift, setShift] = useState(5);
    const [looking, setLooking] = useState<{ row: number; from: number; to: number } | null>(null);
    const preview = useRef<HTMLElement>(null);
    const book = books.find((b) => b.version === version);
    const from: Field = `${version}_from`;
    const to: Field = `${version}_to`;
    const rows = form.data.chapters;
    const change = (next: (row: (typeof rows)[number], i: number) => Partial<Record<Field, number | null>>) =>
        form.setData(
            'chapters',
            rows.map((r, i) => ({ ...r, ...next(r, i) })),
        );
    const set = (at: number, field: Field, value: string) =>
        change((_, i) => (i === at ? { [field]: value === '' ? null : Number(value) } : {}));
    // A chapter ends on the page before the next one starts.
    const fillEnds = () =>
        change((r, i) => {
            const next = rows[i + 1]?.[from];
            return r[from] && next && next > r[from] ? { [to]: next - 1 } : {};
        });
    const move = (by: number) =>
        change((r) => {
            const first = r[from];
            const last = r[to];
            return { [from]: first && Math.max(1, first + by), [to]: last && Math.max(1, last + by) };
        });

    return (
        <AdminLayout title="Textbook pages">
            <Link href="/admin/reading" className="text-sm text-pri hover:underline">
                ← Reading
            </Link>
            <h1 className="mt-2 text-2xl font-bold">Textbook pages · পাঠ্যবইয়ের পৃষ্ঠা</h1>
            <p className="mt-1 max-w-3xl text-sm text-mute">
                {subject.name_en}. Read opens a chapter from its first to its last page here. Count from the first page
                of the PDF, with the cover as page 1, and not the number printed on the page.
            </p>
            {books.length === 0 ? (
                <p className="card mt-4 p-4">
                    This subject has no textbook yet. Add its address in{' '}
                    <Link href="/admin/syllabus" className="text-pri hover:underline">
                        Syllabus
                    </Link>
                    .
                </p>
            ) : (
                <div className="mt-4 grid gap-6 xl:grid-cols-2">
                    <form
                        onSubmit={(e) => {
                            e.preventDefault();
                            form.put(`/admin/subjects/${subject.id}/pages`, { preserveScroll: true });
                        }}
                    >
                        {books.length > 1 && (
                            <div className="mb-4 flex gap-1 rounded-xl bg-line/60 p-1 sm:max-w-sm" role="tablist">
                                {(['bn', 'en'] as const).map((v) => (
                                    <button
                                        key={v}
                                        type="button"
                                        role="tab"
                                        aria-selected={version === v}
                                        onClick={() => {
                                            setVersion(v);
                                            setLooking(null);
                                        }}
                                        className={`flex-1 rounded-lg px-3 py-1.5 text-sm font-semibold ${version === v ? 'bg-card text-pri shadow-sm' : 'text-mute'}`}
                                    >
                                        {names[v]} book
                                    </button>
                                ))}
                            </div>
                        )}
                        <details className="card mb-4 p-3 text-sm">
                            <summary className="cursor-pointer font-semibold">
                                Fill it faster from the contents page
                            </summary>
                            <ol className="mt-2 list-decimal space-y-2 pl-5">
                                <li>Enter the first page of each chapter as the contents page prints it.</li>
                                <li>
                                    <button type="button" className="btn-soft" onClick={fillEnds}>
                                        Fill the last pages
                                    </button>{' '}
                                    sets each to the page before the next chapter. Enter the last chapter&apos;s
                                    yourself.
                                </li>
                                <li className="space-x-2">
                                    <label>
                                        Printed page 1 is some pages into the file. Add{' '}
                                        <input
                                            type="number"
                                            className="field w-20"
                                            value={shift}
                                            onChange={(e) => setShift(Number(e.target.value))}
                                        />{' '}
                                        to every page:
                                    </label>
                                    <button type="button" className="btn-soft" onClick={() => move(shift)}>
                                        Add
                                    </button>
                                    <button type="button" className="btn-soft" onClick={() => move(-shift)}>
                                        Take away
                                    </button>
                                </li>
                            </ol>
                        </details>
                        <ul className="card divide-y divide-line">
                            {chapters.map((c, i) => {
                                const first = rows[i][from];
                                const last = rows[i][to];
                                return (
                                    <li key={c.id} className="flex flex-wrap items-center gap-2 p-3 text-sm">
                                        <span className="w-full sm:w-auto sm:min-w-32 sm:flex-1">
                                            {c.number}. {c.name}
                                            {c.set_at && <span className="ml-2 text-xs text-mute">set by staff</span>}
                                        </span>
                                        {([from, to] as const).map((field) => (
                                            <input
                                                key={field}
                                                type="number"
                                                min={1}
                                                max={max}
                                                className="field w-20"
                                                placeholder={field === from ? 'First' : 'Last'}
                                                aria-label={`${field === from ? 'First' : 'Last'} page of chapter ${c.number}, ${names[version]} book`}
                                                value={rows[i][field] ?? ''}
                                                onChange={(e) => set(i, field, e.target.value)}
                                            />
                                        ))}
                                        <button
                                            type="button"
                                            className="btn-soft"
                                            aria-label={`Check chapter ${c.number}`}
                                            disabled={!first || !last || last < first || !book || !driveId(book.url)}
                                            onClick={() => {
                                                if (!first || !last) return;
                                                setLooking({ row: i, from: first, to: last });
                                                preview.current?.scrollIntoView({ block: 'start' });
                                            }}
                                        >
                                            Check
                                        </button>
                                    </li>
                                );
                            })}
                        </ul>
                        {form.errors.chapters && (
                            <p className="mt-3 text-sm text-bad" role="alert">
                                {form.errors.chapters}
                            </p>
                        )}
                        <button type="submit" className="btn-pri mt-4" disabled={form.processing || !form.isDirty}>
                            Save pages
                        </button>
                    </form>
                    <section aria-label="Preview" ref={preview} className="scroll-mt-20">
                        {book && looking ? (
                            <>
                                <h2 className="font-semibold">
                                    What students see for chapter {chapters[looking.row].number}
                                </h2>
                                <Suspense fallback={<p className="mt-4 text-mute">Opening the book…</p>}>
                                    <PdfBook
                                        key={`${version}-${looking.from}-${looking.to}`}
                                        slug={subject.slug}
                                        book={book}
                                        from={looking.from}
                                        to={looking.to}
                                    />
                                </Suspense>
                            </>
                        ) : (
                            <p className="card p-6 text-sm text-mute">
                                Press Check beside a chapter to see its pages here before you save.
                                {book &&
                                    !driveId(book.url) &&
                                    ' This book is not on Google Drive, so its pages cannot be shown inside the site.'}
                            </p>
                        )}
                    </section>
                </div>
            )}
        </AdminLayout>
    );
}
