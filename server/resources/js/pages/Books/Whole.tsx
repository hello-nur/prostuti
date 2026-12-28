import { Link } from '@inertiajs/react';
import { lazy, Suspense, useState } from 'react';
import EmptyState from '@/components/EmptyState';
import { useHasVersions, VersionName } from '@/components/VersionSwitch';
import AppLayout from '@/layouts/AppLayout';
import { previewOf, readHere, type Shelf } from '@/lib/books';
import { say, t } from '@/lib/lang';

// The PDF reader is large, so only the books that need it load it.
const PdfBook = lazy(() => import('@/components/PdfBook'));

/** NCTB's own file of the whole book. */
export default function Whole({ subject }: { subject: Shelf }) {
    const [at, setAt] = useState(0);
    const hasVersions = useHasVersions();
    const name = say(subject.name_en, subject.name_bn);
    const book = subject.books[at];
    const preview = book ? previewOf(book) : '';

    return (
        <AppLayout title={name}>
            <div className="flex flex-wrap items-center justify-between gap-x-4 gap-y-2">
                <Link href={`/books/${subject.slug}`} className="text-sm font-semibold text-pri hover:underline">
                    ← {t('Chapters')}
                </Link>
                {subject.books.length > 1 && hasVersions && (
                    <div className="flex gap-1 rounded-xl bg-line/60 p-1">
                        {subject.books.map((b, i) => (
                            <button
                                key={b.version}
                                type="button"
                                aria-pressed={i === at}
                                onClick={() => setAt(i)}
                                className={`rounded-lg px-3 py-1.5 text-sm font-semibold outline-none focus-visible:ring-2 focus-visible:ring-pri/40 ${i === at ? 'bg-card text-pri shadow-sm' : 'text-mute hover:text-ink'}`}
                            >
                                <VersionName version={b.version} short />
                            </button>
                        ))}
                    </div>
                )}
            </div>
            <h1 className="mt-2 text-2xl font-bold">{name}</h1>
            {!book ? (
                <EmptyState
                    text={t('Textbooks for your class will be added here.')}
                    href="/books"
                    action={t('All books')}
                />
            ) : preview ? (
                <>
                    <iframe
                        key={preview}
                        src={preview}
                        title={name}
                        className="mt-4 h-[78dvh] w-full rounded-lg border border-line bg-card"
                        allow="fullscreen"
                        allowFullScreen
                    />
                    <p className="mt-2 flex flex-wrap items-center justify-between gap-2 text-sm text-mute">
                        {t('From the National Curriculum and Textbook Board (NCTB). Pages load as you scroll.')}
                        <a
                            href={book.url}
                            target="_blank"
                            rel="noreferrer"
                            className="font-semibold text-pri hover:underline"
                        >
                            {t('Open in Google Drive')} ↗
                        </a>
                    </p>
                </>
            ) : readHere(book) ? (
                <Suspense fallback={<p className="mt-6 text-mute">{t('Opening the book…')}</p>}>
                    <PdfBook key={book.url} slug={subject.slug} book={book} />
                </Suspense>
            ) : (
                <a href={book.url} target="_blank" rel="noreferrer" className="btn-pri mt-4 py-3">
                    {t('Open in a new tab')} ↗
                </a>
            )}
        </AppLayout>
    );
}
