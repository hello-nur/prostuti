import { Link } from '@inertiajs/react';
import { useState } from 'react';
import BookCover from '@/components/BookCover';
import Icon from '@/components/Icon';
import SubjectBar from '@/components/SubjectBar';
import VersionSwitch, { useVersion } from '@/components/VersionSwitch';
import AppLayout from '@/layouts/AppLayout';
import { bookDigits, type ClassName, type Shelf } from '@/lib/books';
import { say, t } from '@/lib/lang';
import { useFinished } from '@/lib/readProgress';

interface ContentsChapter {
    id: ID;
    number: number;
    name: string;
    has_reading: boolean;
    /** The parts of our own text; empty while the chapter opens as pages of the textbook. */
    lessons: string[];
}

export default function Show({
    subject,
    subjects,
    chapters,
    level,
    oneVersion,
}: {
    subject: Shelf;
    subjects: Shelf[];
    chapters: ContentsChapter[];
    /** The class the book is for; null when it is not one of the student's own books. */
    level: ClassName | null;
    oneVersion: boolean;
}) {
    const version = useVersion();
    const name = say(subject.name_en, subject.name_bn);
    const ready = chapters.filter((c) => c.has_reading).length;
    const digits = (n: number) => bookDigits(n, version);

    return (
        <AppLayout title={name}>
            <SubjectBar subjects={subjects} current={subject.slug} base="/books" />
            <div className="flex flex-wrap items-center justify-between gap-x-4 gap-y-2">
                <Link href="/books" className="text-sm font-semibold text-pri hover:underline">
                    ← {t('All books')}
                </Link>
                {!oneVersion && <VersionSwitch short />}
            </div>
            {/* An open book: its cover on the left page, its contents on the right one. */}
            <div className="mt-3 overflow-hidden rounded-2xl bg-paper text-paper-ink shadow-[0_1px_2px_rgb(0_0_0/0.2),0_12px_32px_-12px_rgb(0_0_0/0.35)] ring-1 ring-black/10 md:grid md:grid-cols-[17rem_1fr]">
                <section className="flex items-center gap-5 border-b border-paper-ink/15 bg-black/[0.03] p-5 md:flex-col md:gap-0 md:border-b-0 md:bg-linear-to-l md:from-black/10 md:via-black/[0.03] md:via-10% md:to-black/[0.03] md:px-6 md:py-8 md:text-center">
                    <BookCover
                        key={subject.books[0]?.url ?? subject.slug}
                        shelf={subject}
                        className="w-28 shrink-0 md:w-44"
                    />
                    <div className="min-w-0 flex-1 md:w-full">
                        <h1 className="text-2xl font-bold md:mt-5">{name}</h1>
                        {level && (
                            <p className="mt-1 font-semibold text-[#0b5d45]">{say(level.name_en, level.name_bn)}</p>
                        )}
                        <p className="mt-1 text-paper-mute">
                            {ready === chapters.length
                                ? t('{0} chapters', digits(chapters.length))
                                : t('{0} of {1} chapters can be read here', digits(ready), digits(chapters.length))}
                        </p>
                        <Link href={`/subjects/${subject.slug}`} className="btn-pri mt-3 w-full py-3 md:mt-5">
                            {t('Practise this subject')}
                        </Link>
                        {subject.books.length > 0 && (
                            <Link
                                href={`/books/${subject.slug}/whole`}
                                className="mt-1 inline-block rounded-lg py-2.5 md:mt-2 text-sm font-semibold text-paper-mute underline underline-offset-4 outline-none hover:text-paper-ink focus-visible:ring-2 focus-visible:ring-paper-ink/40"
                            >
                                {t('Whole NCTB book (PDF)')}
                            </Link>
                        )}
                    </div>
                </section>
                <section className="px-3 py-6 sm:px-6 md:py-8">
                    <h2 className="flex items-center gap-2 px-2 text-xl font-bold">
                        <Icon name="book" className="size-6" />
                        {t('Contents')}
                    </h2>
                    {chapters.length === 0 ? (
                        <p className="mt-3 px-2 text-paper-mute">
                            {t('The chapters of this subject are being added.')}
                        </p>
                    ) : (
                        <ol className="mt-3 divide-y divide-paper-ink/12">
                            {chapters.map((c) => (
                                <ChapterRow key={c.id} chapter={c} digits={digits} />
                            ))}
                        </ol>
                    )}
                </section>
            </div>
        </AppLayout>
    );
}

const row =
    'flex min-h-11 items-center gap-3 rounded-lg px-2 outline-none hover:bg-paper-ink/6 focus-visible:ring-2 focus-visible:ring-paper-ink/40';

function ChapterRow({ chapter, digits }: { chapter: ContentsChapter; digits: (n: number) => string }) {
    const [open, setOpen] = useState(true);
    const finished = useFinished(chapter.id);
    const { lessons } = chapter;
    const done = lessons.filter((l) => finished.includes(l)).length;
    const title = (
        <>
            <span
                className={`grid size-9 shrink-0 place-items-center rounded-full font-bold ${chapter.has_reading ? 'bg-[#0b5d45] text-white' : 'bg-paper-ink/10 text-paper-mute'}`}
            >
                {digits(chapter.number)}
            </span>
            <span className="min-w-0 flex-1 leading-snug font-semibold">{chapter.name}</span>
        </>
    );

    return (
        <li className="py-1.5">
            {chapter.has_reading ? (
                <Link href={`/read/${chapter.id}`} className={`${row} py-2`}>
                    {title}
                    <span className="shrink-0 text-sm font-semibold text-[#0b5d45]">{t('Read')} →</span>
                </Link>
            ) : (
                <div className="flex min-h-11 items-center gap-3 px-2 py-2 text-paper-mute">
                    {title}
                    <span className="shrink-0 text-sm">{t('Coming soon')}</span>
                </div>
            )}
            {lessons.length > 0 && (
                <div className="ml-12">
                    <button
                        type="button"
                        aria-expanded={open}
                        onClick={() => setOpen(!open)}
                        className={`${row} text-sm font-semibold text-paper-mute`}
                    >
                        {done
                            ? t('{0} of {1} lessons read', digits(done), digits(lessons.length))
                            : t('{0} lessons', digits(lessons.length))}
                        <span aria-hidden="true" className={`transition-transform ${open ? 'rotate-180' : ''}`}>
                            ▾
                        </span>
                    </button>
                    {open && (
                        <ol className="mb-2 border-l-2 border-[#0b5d45]/30 pl-2">
                            {lessons.map((lesson, i) => (
                                <li key={i}>
                                    <Link href={`/read/${chapter.id}?lesson=${i + 1}`} className={`${row} py-2`}>
                                        <span className="min-w-0 flex-1">{lesson}</span>
                                        {finished.includes(lesson) && (
                                            <span className="font-bold text-[#0b5d45]" aria-label={t('Read before')}>
                                                ✓
                                            </span>
                                        )}
                                    </Link>
                                </li>
                            ))}
                        </ol>
                    )}
                </div>
            )}
        </li>
    );
}
