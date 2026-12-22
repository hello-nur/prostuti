import { Link } from '@inertiajs/react';
import { useState } from 'react';
import EmptyState from '@/components/EmptyState';
import SubjectArt from '@/components/SubjectArt';
import VersionSwitch from '@/components/VersionSwitch';
import AppLayout from '@/layouts/AppLayout';
import { coverOf, type Shelf } from '@/lib/books';
import { say, t } from '@/lib/lang';

export default function Index({ subjects }: { subjects: Shelf[] }) {
    return (
        <AppLayout title={t('Books')}>
            <div className="flex flex-wrap items-start justify-between gap-3">
                <div>
                    <h1 className="text-2xl font-bold">{t('Books')}</h1>
                    <p className="mt-1 text-mute">
                        {t('The official NCTB textbooks of your subjects. A book opens only when you press it.')}
                    </p>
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
                <ul className="mt-6 grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-4">
                    {subjects.map((s) => (
                        <li key={s.slug}>
                            <Link
                                href={`/books/${s.slug}`}
                                className="card block h-full p-3 outline-none hover:border-pri/60 focus-visible:ring-2 focus-visible:ring-pri/40"
                            >
                                <Cover key={s.books[0].url} shelf={s} />
                                <span className="mt-3 block leading-snug font-semibold">
                                    {say(s.name_en, s.name_bn)}
                                </span>
                                {s.books[0].mb > 0 && (
                                    <span className="text-sm text-mute">{t('{0} MB', s.books[0].mb)}</span>
                                )}
                            </Link>
                        </li>
                    ))}
                </ul>
            )}
        </AppLayout>
    );
}

/** The book's cover, or the subject's drawing while Google Drive gives none. */
function Cover({ shelf }: { shelf: Shelf }) {
    const cover = coverOf(shelf.books[0]);
    const [failed, setFailed] = useState(false);

    return (
        <span className="grid aspect-3/4 place-items-center overflow-hidden rounded-lg bg-line/50">
            {cover && !failed ? (
                <img
                    src={cover}
                    alt=""
                    loading="lazy"
                    referrerPolicy="no-referrer"
                    className="size-full object-cover"
                    onError={() => setFailed(true)}
                />
            ) : (
                <SubjectArt slug={shelf.slug} icon={shelf.icon} className="h-18 w-24" />
            )}
        </span>
    );
}
