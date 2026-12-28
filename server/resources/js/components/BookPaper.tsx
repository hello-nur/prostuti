import { Head } from '@inertiajs/react';
import type { ReactNode } from 'react';
import { Inline } from '@/components/AIText';
import StepPlayer from '@/components/StepPlayer';
import type { BookBlock, BookPage } from '@/lib/bookText';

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
                        return <StepPlayer key={i} steps={b.steps} />;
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

/** One printed page: a running head, the text and the page number at the foot. */
export default function BookPaper({
    page,
    number,
    total,
    head,
    side = 'single',
    opening,
}: {
    page: BookPage;
    number: string;
    total: string;
    head: string;
    side?: 'left' | 'right' | 'single';
    /** The chapter's number and title, above the text of its first page. */
    opening?: ReactNode;
}) {
    const edge = {
        left: 'rounded-l-lg bg-linear-to-l from-black/10 via-transparent via-8% to-transparent',
        right: 'rounded-r-lg bg-linear-to-r from-black/10 via-transparent via-8% to-transparent',
        single: 'rounded-lg',
    }[side];

    return (
        <article className={`flex min-w-0 flex-col bg-paper text-paper-ink ${edge}`}>
            <header
                className={`mx-5 flex justify-between gap-4 border-b pt-4 pb-1.5 text-[0.75em] text-paper-mute sm:mx-9 ${rule}`}
            >
                <span className="truncate">{side === 'right' && page.section ? page.section : head}</span>
            </header>
            <div className="flex-1 px-5 py-5 sm:px-9 sm:py-7">
                {opening}
                {page.first && page.section && (
                    <h2 className="mb-4 text-[1.4em] leading-snug font-bold">{page.section}</h2>
                )}
                <BookBlocks blocks={page.blocks} />
            </div>
            <footer className="pb-4 text-center text-[0.8em] text-paper-mute">
                {number} / {total}
            </footer>
        </article>
    );
}
