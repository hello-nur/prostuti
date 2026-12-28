import { Head } from '@inertiajs/react';
import type { ReactNode } from 'react';
import { Inline } from '@/components/AIText';
import BookActivity from '@/components/BookActivity';
import type { BookBlock, BookLesson } from '@/lib/bookText';

const rule = 'border-paper-ink/25';

/** The typeface of the reader: a serif for long Bangla and English reading, as printed textbooks use. */
export function BookFont() {
    return (
        <Head>
            <link
                head-key="book-font"
                rel="stylesheet"
                href="https://fonts.bunny.net/css?family=noto-serif-bengali:400,600,700|noto-serif:400,400i,600,700"
            />
        </Head>
    );
}

export function BookBlocks({ blocks }: { blocks: BookBlock[] }) {
    return (
        <>
            {blocks.map((b, i) => {
                switch (b.kind) {
                    case 'heading':
                        return (
                            <h3 key={i} className="mt-6 mb-2 text-[1.12em] font-bold text-omr-ink first:mt-0">
                                <Inline text={b.text} />
                            </h3>
                        );
                    case 'paragraph':
                        return (
                            <p key={i} className="my-3 first:mt-0">
                                <Inline text={b.text} />
                            </p>
                        );
                    case 'list': {
                        const List = b.ordered ? 'ol' : 'ul';
                        return (
                            <List
                                key={i}
                                start={b.ordered ? b.start : undefined}
                                className={`my-3 space-y-1.5 pl-6 marker:text-omr-ink ${b.ordered ? 'list-decimal' : 'list-disc'}`}
                            >
                                {b.items.map((item, j) => (
                                    <li key={j}>
                                        <Inline text={item} />
                                    </li>
                                ))}
                            </List>
                        );
                    }
                    case 'table':
                        return (
                            <div key={i} className="my-4 overflow-x-auto">
                                <table className={`w-full border-collapse border text-[0.92em] ${rule}`}>
                                    <thead>
                                        <tr className="bg-paper-ink/5 text-left">
                                            {b.head.map((c, j) => (
                                                <th key={j} className={`border px-2.5 py-1.5 font-bold ${rule}`}>
                                                    <Inline text={c} />
                                                </th>
                                            ))}
                                        </tr>
                                    </thead>
                                    <tbody>
                                        {b.rows.map((r, j) => (
                                            <tr key={j} className="align-top">
                                                {r.map((c, k) => (
                                                    <td key={k} className={`border px-2.5 py-1.5 ${rule}`}>
                                                        <Inline text={c} />
                                                    </td>
                                                ))}
                                            </tr>
                                        ))}
                                    </tbody>
                                </table>
                            </div>
                        );
                    case 'figure':
                        return (
                            <figure key={i} className={`my-5 border p-3 ${rule}`}>
                                <img src={b.src} alt={b.caption} className="mx-auto max-h-72 w-full object-contain" />
                                <figcaption className="mt-2 text-center text-[0.88em] text-paper-mute">
                                    <Inline text={b.caption} />
                                </figcaption>
                            </figure>
                        );
                    case 'steps':
                    case 'try':
                    case 'slider':
                    case 'tap':
                        return <BookActivity key={i} activity={b} />;
                    case 'box':
                        return (
                            <aside key={i} className="my-5 rounded-lg bg-[#e9f2e6] px-4 py-3 text-[0.95em]">
                                <BookBlocks blocks={b.blocks} />
                            </aside>
                        );
                }
            })}
        </>
    );
}

/** One lesson on paper, from its name to its end, so a student reads, tries and understands on one page. */
export default function BookPaper({
    lesson,
    head,
    opening,
}: {
    lesson: BookLesson;
    head: string;
    /** The chapter's number and title, above its opening. */
    opening?: ReactNode;
}) {
    return (
        <article className="min-w-0 rounded-2xl bg-paper text-paper-ink">
            <header className={`mx-5 truncate border-b pt-4 pb-1.5 text-[0.75em] text-paper-mute sm:mx-9 ${rule}`}>
                {head}
            </header>
            <div className="px-5 py-5 sm:px-9 sm:py-7">
                {opening}
                {lesson.name && <h1 className="mb-4 text-[1.5em] leading-snug font-bold">{lesson.name}</h1>}
                <BookBlocks blocks={lesson.blocks} />
            </div>
        </article>
    );
}
