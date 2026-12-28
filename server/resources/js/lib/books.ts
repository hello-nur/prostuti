export interface Book {
    version: 'bn' | 'en';
    url: string;
    /** The file's size in megabytes, 0 when it is not known. */
    mb: number;
    /** Names our own copy of the file and changes when it is replaced; "" when the book is only on Google Drive. */
    copy?: string;
    /** How many pages our copy was cut into, each a small file of its own; 0 or left out while it was not. */
    cut?: number;
}

/** A chapter's pages in one book, counted from the first page of the PDF. */
export interface BookPages extends Book {
    from: number;
    to: number;
}

/** The class a shelf of books is for, such as Class 9–10. */
export interface ClassName {
    name_en: string;
    name_bn: string;
}

export interface Shelf {
    slug: string;
    name_en: string;
    name_bn: string;
    icon: string | null;
    /** The student's version first. */
    books: Book[];
    chapters: number;
}

/** Books in Bangla print their numbers with Bangla digits. */
export const bookDigits = (n: number, version: 'bn' | 'en') =>
    version === 'bn' ? String(n).replace(/\d/g, (d) => '০১২৩৪৫৬৭৮৯'[Number(d)]) : String(n);

/** Google Drive asks to download a PDF of this many megabytes instead of showing it. */
const TOO_LARGE = 100;

export const driveId = (url: string) => url.match(/^https:\/\/drive\.google\.com\/file\/d\/([\w-]+)/)?.[1];

/** Google Drive's own page by page view of a book, or "" when Prostuti shows the book itself or cannot show it. */
export function previewOf(book: Book): string {
    const id = driveId(book.url);
    return id && !book.copy && !tooLarge(book) ? `https://drive.google.com/file/d/${id}/preview` : '';
}

export const tooLarge = (book: Book) => book.mb >= TOO_LARGE;

/** Whether Prostuti shows the book page by page itself: from our own copy, or because Google Drive would not. */
export const readHere = (book: Book) => !!book.copy || (!!driveId(book.url) && tooLarge(book));

/** A small picture of the book's cover, or "". */
export function coverOf(book: Book): string {
    const id = driveId(book.url);
    return id ? `https://drive.google.com/thumbnail?id=${id}&sz=w320` : '';
}
