import { Link } from '@inertiajs/react';
import AdminLayout from '@/layouts/AdminLayout';
import BookCover from '@/components/BookCover';
import Icon from '@/components/Icon';
import type { Book } from '@/lib/books';

interface Chapter {
    id: ID;
    number: number;
    name: string;
    has_reading: boolean;
    lessons: string[];
}

interface Subject {
    id: ID;
    slug: string;
    name_en: string;
    name_bn: string;
    icon: string | null;
    book_bn: string | null;
    book_en: string | null;
}

const row =
    'flex min-h-11 items-center gap-3 rounded-lg px-2 outline-none hover:bg-paper-ink/6 focus-visible:ring-2 focus-visible:ring-paper-ink/40';

export default function Book({
    subject,
    books,
    chapters,
    group,
}: {
    subject: Subject;
    books: Book[];
    chapters: Chapter[];
    group: string;
}) {
    const ready = chapters.filter((c) => c.has_reading).length;
    const shelf = {
        slug: subject.slug,
        name_en: subject.name_en,
        name_bn: subject.name_bn,
        icon: subject.icon,
        books,
        chapters: chapters.length,
    };

    return (
        <AdminLayout title={`${subject.name_en} — Books preview`}>
            <Link
                href={`/admin/preview/books?group=${group}`}
                className="text-sm font-semibold text-pri hover:underline"
            >
                ← Back to books
            </Link>

            <div className="mt-3 overflow-hidden rounded-2xl bg-paper text-paper-ink shadow-[0_1px_2px_rgb(0_0_0/0.2),0_12px_32px_-12px_rgb(0_0_0/0.35)] ring-1 ring-black/10 md:grid md:grid-cols-[17rem_1fr]">
                {/* Cover side */}
                <section className="flex items-center gap-5 border-b border-paper-ink/15 bg-black/[0.03] p-5 md:flex-col md:gap-0 md:border-b-0 md:bg-linear-to-l md:from-black/10 md:via-black/[0.03] md:via-10% md:to-black/[0.03] md:px-6 md:py-8 md:text-center">
                    <BookCover shelf={shelf} className="w-28 shrink-0 md:w-44" />
                    <div className="min-w-0 flex-1 md:w-full">
                        <h1 className="text-2xl font-bold md:mt-5">{subject.name_en}</h1>
                        <p lang="bn" className="mt-0.5 font-semibold text-[#0b5d45]">
                            {subject.name_bn}
                        </p>
                        <p className="mt-1 text-paper-mute text-sm">
                            {ready === chapters.length
                                ? `${chapters.length} chapters`
                                : `${ready} of ${chapters.length} chapters can be read`}
                        </p>
                        <div className="mt-3 space-y-2 md:mt-5">
                            <Link
                                href={`/admin/preview/subjects/${subject.slug}?group=${group}`}
                                className="btn-pri block w-full py-2.5 text-center text-sm"
                            >
                                View as Subjects page →
                            </Link>
                            <Link
                                href={`/admin/syllabus?subject=${subject.id}`}
                                className="block w-full rounded-lg py-2.5 text-center text-sm font-semibold text-paper-mute underline underline-offset-4 hover:text-paper-ink"
                            >
                                Edit in Syllabus
                            </Link>
                        </div>
                    </div>
                </section>

                {/* Chapters side */}
                <section className="px-3 py-6 sm:px-6 md:py-8">
                    <h2 className="flex items-center gap-2 px-2 text-xl font-bold">
                        <Icon name="book" className="size-6" />
                        Contents
                    </h2>
                    {chapters.length === 0 ? (
                        <p className="mt-3 px-2 text-paper-mute">No chapters added yet.</p>
                    ) : (
                        <ol className="mt-3 divide-y divide-paper-ink/12">
                            {chapters.map((c) => (
                                <ChapterRow key={c.id} chapter={c} subjectSlug={subject.slug} group={group} />
                            ))}
                        </ol>
                    )}
                </section>
            </div>
        </AdminLayout>
    );
}

function ChapterRow({ chapter, subjectSlug, group }: { chapter: Chapter; subjectSlug: string; group: string }) {
    const title = (
        <>
            <span
                className={`grid size-9 shrink-0 place-items-center rounded-full font-bold ${
                    chapter.has_reading ? 'bg-[#0b5d45] text-white' : 'bg-paper-ink/10 text-paper-mute'
                }`}
            >
                {chapter.number}
            </span>
            <span className="min-w-0 flex-1 leading-snug font-semibold">{chapter.name}</span>
        </>
    );

    return (
        <li className="py-1.5">
            {chapter.has_reading ? (
                <Link
                    href={`/admin/preview/chapter/${chapter.id}?group=${group}&subject=${subjectSlug}`}
                    className={`${row} py-2`}
                >
                    {title}
                    <span className="shrink-0 text-sm font-semibold text-[#0b5d45]">View →</span>
                </Link>
            ) : (
                <div className="flex min-h-11 items-center gap-3 px-2 py-2 text-paper-mute">
                    {title}
                    <span className="shrink-0 text-sm">No reading yet</span>
                </div>
            )}
            {chapter.lessons.length > 0 && (
                <ol className="mb-2 ml-12 border-l-2 border-[#0b5d45]/30 pl-2">
                    {chapter.lessons.map((lesson, i) => (
                        <li key={i}>
                            <Link
                                href={`/admin/preview/chapter/${chapter.id}?lesson=${i + 1}&group=${group}&subject=${subjectSlug}`}
                                className={`${row} py-2 text-sm`}
                            >
                                <span className="min-w-0 flex-1">{lesson}</span>
                                <span className="shrink-0 text-xs text-[#0b5d45]">View</span>
                            </Link>
                        </li>
                    ))}
                </ol>
            )}
        </li>
    );
}
