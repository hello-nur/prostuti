import { Link } from '@inertiajs/react';
import AdminLayout from '@/layouts/AdminLayout';
import Icon from '@/components/Icon';
import SubjectArt from '@/components/SubjectArt';

interface Chapter {
    id: ID;
    number: number;
    name: string;
    has_reading: boolean;
    questions: number;
    importance: number;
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

const levelStyle = [
    'border-line bg-card text-mute',
    'border-line bg-line text-ink',
    'border-warn bg-warn-soft text-ink',
    'border-pri bg-pri-soft text-pri',
    'border-ok bg-ok text-white',
];

export default function Subject({
    subject,
    chapters,
    group,
}: {
    subject: Subject;
    chapters: Chapter[];
    group: string;
}) {
    const hasBook = !!(subject.book_bn || subject.book_en);
    const readable = chapters.filter((c) => c.has_reading).length;

    return (
        <AdminLayout title={`${subject.name_en} — Subject preview`}>
            {/* Back link */}
            <Link
                href={`/admin/preview/books/${subject.slug}?group=${group}`}
                className="text-sm font-semibold text-pri hover:underline"
            >
                ← Back to book
            </Link>

            {/* Subject header */}
            <section className="card mt-3 p-5">
                <div className="flex items-center gap-4">
                    <SubjectArt slug={subject.slug} icon={subject.icon} className="h-18 w-24 shrink-0" />
                    <div className="min-w-0 flex-1">
                        <h1 className="text-2xl font-bold">{subject.name_en}</h1>
                        <p lang="bn" className="text-sm text-mute">
                            {subject.name_bn}
                        </p>
                    </div>
                    <Link href={`/admin/syllabus?subject=${subject.id}`} className="btn-soft shrink-0 py-2 text-sm">
                        Edit in Syllabus
                    </Link>
                </div>

                <div className="mt-4 flex flex-wrap gap-3 border-t border-line pt-4 text-sm text-mute">
                    <span>{chapters.length} chapters</span>
                    <span>·</span>
                    <span>{readable} readable</span>
                    <span>·</span>
                    <span>{chapters.reduce((n, c) => n + c.questions, 0)} questions</span>
                    {hasBook && (
                        <>
                            <span>·</span>
                            <span className="text-ok">📖 Has textbook</span>
                        </>
                    )}
                </div>
            </section>

            {/* Chapter list */}
            {chapters.length === 0 ? (
                <div className="card mt-4 p-10 text-center text-mute">No chapters added yet.</div>
            ) : (
                <ul className="mt-4 space-y-3">
                    {chapters.map((c) => (
                        <li key={c.id} className="card p-4">
                            <div className="flex items-center gap-3">
                                <span
                                    className={`grid size-11 shrink-0 place-items-center rounded-xl border font-bold ${levelStyle[0]}`}
                                >
                                    {c.number}
                                </span>
                                <div className="min-w-0 flex-1">
                                    <h3 className="font-semibold leading-snug">{c.name}</h3>
                                    <div className="mt-1 flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-mute">
                                        <span>{c.questions} questions</span>
                                        {c.has_reading && <span className="text-ok font-medium">✓ Readable</span>}
                                        {c.importance === 2 && (
                                            <span className="chip bg-sun text-sun-ink py-0 text-xs">
                                                Most important
                                            </span>
                                        )}
                                        {c.importance === 1 && (
                                            <span className="chip bg-pri-soft text-pri py-0 text-xs">Important</span>
                                        )}
                                    </div>
                                </div>

                                <div className="flex shrink-0 gap-2">
                                    {c.has_reading && (
                                        <a
                                            href={`/read/${c.id}`}
                                            target="_blank"
                                            rel="noreferrer"
                                            className="btn-soft flex items-center gap-1.5 py-1.5 text-sm"
                                            title="Open reading page as student"
                                        >
                                            <Icon name="book" className="size-4" />
                                            Read
                                        </a>
                                    )}
                                    <Link
                                        href={`/admin/chapters/${c.id}/reading`}
                                        className="btn-soft flex items-center gap-1.5 py-1.5 text-sm"
                                        title="Edit chapter reading content"
                                    >
                                        <Icon name="pen" className="size-4" />
                                        Edit
                                    </Link>
                                </div>
                            </div>
                        </li>
                    ))}
                </ul>
            )}
        </AdminLayout>
    );
}
