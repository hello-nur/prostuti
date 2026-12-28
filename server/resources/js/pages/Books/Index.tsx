import { Link } from '@inertiajs/react';
import BookCover from '@/components/BookCover';
import EmptyState from '@/components/EmptyState';
import VersionSwitch from '@/components/VersionSwitch';
import AppLayout from '@/layouts/AppLayout';
import type { ClassName, Shelf } from '@/lib/books';
import { say, t } from '@/lib/lang';

export default function Index({ subjects, level }: { subjects: Shelf[]; level: ClassName }) {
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
                <section className="mt-6 overflow-hidden rounded-2xl bg-shelf" aria-labelledby="shelf-class">
                    <h2 id="shelf-class" className="px-5 pt-5 text-lg font-bold">
                        {say(level.name_en, level.name_bn)}
                        <span className="ml-2 text-sm font-normal text-mute">{t('{0} books', subjects.length)}</span>
                    </h2>
                    <ul className="grid grid-cols-2 pt-6 pb-2 sm:grid-cols-3 lg:grid-cols-5">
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
                                    <span className="block px-3 pt-2 pb-7 text-center leading-snug">
                                        <span className="block font-semibold group-hover:underline">
                                            {say(s.name_en, s.name_bn)}
                                        </span>
                                        <span className="mt-0.5 block text-sm text-mute">
                                            {say(level.name_en, level.name_bn)}
                                        </span>
                                    </span>
                                </Link>
                            </li>
                        ))}
                    </ul>
                </section>
            )}
        </AppLayout>
    );
}
