import { useState } from 'react';
import SubjectArt from '@/components/SubjectArt';
import { coverOf, type Shelf } from '@/lib/books';
import { say } from '@/lib/lang';

const colours = ['#0b5d45', '#1f4f9c', '#8a2f4d', '#5b3a94', '#9a4a12', '#0f6570'];

/** Always the same colour for the same book, so students know it on the shelf. */
const colourOf = (slug: string) =>
    colours[Array.from(slug).reduce((sum, c) => sum + c.charCodeAt(0), 0) % colours.length];

/** The front of a book: the textbook's own cover, or a drawn one until that loads or while Google Drive gives none. */
export default function BookCover({
    shelf,
    small = false,
    className = '',
}: {
    shelf: Shelf;
    /** Three books in a row of a phone leave the name less room. */
    small?: boolean;
    className?: string;
}) {
    const cover = shelf.books[0] ? coverOf(shelf.books[0]) : '';
    const [shown, setShown] = useState(false);
    const [failed, setFailed] = useState(false);

    return (
        <span
            className={`relative block aspect-3/4 overflow-hidden rounded-l-xs rounded-r-md shadow-[2px_3px_4px_rgb(0_0_0/0.25),8px_12px_18px_-6px_rgb(0_0_0/0.45)] ${className}`}
            style={{ backgroundColor: colourOf(shelf.slug) }}
        >
            <span
                className={`flex size-full flex-col items-center text-center text-white ${small ? 'gap-1.5 px-2 pt-3 pb-2 sm:gap-2 sm:px-3 sm:py-4' : 'gap-2 px-3 py-4'}`}
                aria-hidden="true"
            >
                <span
                    className={`line-clamp-3 shrink-0 leading-snug font-bold sm:text-base ${small ? 'text-xs' : 'text-sm'}`}
                >
                    {say(shelf.name_en, shelf.name_bn)}
                </span>
                <span className="grid min-h-0 w-full flex-1 grid-rows-1 place-items-center rounded-md bg-white/95 p-1">
                    <SubjectArt slug={shelf.slug} icon={shelf.icon} className="size-full max-w-24" />
                </span>
            </span>
            {cover && !failed && (
                <img
                    src={cover}
                    alt=""
                    loading="lazy"
                    referrerPolicy="no-referrer"
                    className={`absolute inset-0 size-full object-cover ${shown ? '' : 'opacity-0'}`}
                    onLoad={() => setShown(true)}
                    onError={() => setFailed(true)}
                />
            )}
            {/* The fold beside the spine. */}
            <span
                aria-hidden="true"
                className="absolute inset-y-0 left-0 w-3 bg-linear-to-r from-black/30 via-white/25 to-transparent"
            />
        </span>
    );
}
