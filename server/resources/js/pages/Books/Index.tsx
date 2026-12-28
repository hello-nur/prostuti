import { Link } from '@inertiajs/react';
import BookCover from '@/components/BookCover';
import EmptyState from '@/components/EmptyState';
import VersionSwitch from '@/components/VersionSwitch';
import AppLayout from '@/layouts/AppLayout';
import type { Shelf } from '@/lib/books';
import { say, t } from '@/lib/lang';

export default function Index({ subjects }: { subjects: Shelf[] }) {
    return (
        <AppLayout title={t('Books')}>
            <div className="flex flex-wrap items-start justify-between gap-3">
                <div>
                    <h1 className="text-2xl font-bold">{t('Books')}</h1>
                    <p className="mt-1 text-mute">{t('Take a book from the shelf to see its chapters and lessons.')}</p>
                </div>
                <VersionSwitch />
            </div>
            {subjects.length === 0 ? (
                <EmptyState
                    text={t('Textbooks for your class will be added here.')}
                    href="/dashboard"
                    action={t('Subjects')}
                />
            ) : (
                <ul className="mt-6 grid grid-cols-2 overflow-hidden rounded-2xl bg-shelf pt-6 pb-2 sm:grid-cols-3 lg:grid-cols-5">
                    {subjects.map((s) => (
                        <li key={s.slug}>
                            <Link
                                href={`/books/${s.slug}`}
                                className="group block outline-none"
                                aria-label={`${say(s.name_en, s.name_bn)}, ${t('{0} chapters', s.chapters)}`}
                            >
                                <span className="relative z-10 mx-auto block w-30 sm:w-34">
                                    <BookCover
                                        key={s.books[0].url}
                                        shelf={s}
                                        className="group-focus-visible:ring-4 group-focus-visible:ring-pri motion-safe:transition-transform motion-safe:group-hover:-translate-y-2"
                                    />
                                    <span className="absolute -top-2.5 -right-3 rounded-full bg-sun px-2.5 py-0.5 text-xs font-bold text-sun-ink shadow-sm">
                                        {t('{0} chapters', s.chapters)}
                                    </span>
                                </span>
                                <span className="shelf-board" aria-hidden="true" />
                                <span className="block px-3 pt-2 pb-7 text-center leading-snug font-semibold group-hover:underline">
                                    {say(s.name_en, s.name_bn)}
                                </span>
                            </Link>
                        </li>
                    ))}
                </ul>
            )}
        </AppLayout>
    );
}
