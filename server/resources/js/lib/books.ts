export interface Book {
    version: 'bn' | 'en';
    url: string;
    /** The file's size in megabytes, 0 when it is not known. */
    mb: number;
}

/** A chapter's pages in one book, counted from the first page of the PDF. */
export interface BookPages extends Book {
    from: number;
    to: number;
}

export interface Shelf {
    slug: string;
    name_en: string;
    name_bn: string;
    icon: string | null;
    /** The student's version first. */
    books: Book[];
}

/** Google Drive asks to download a PDF of this many megabytes instead of showing it. */
const TOO_LARGE = 100;

export const driveId = (url: string) => url.match(/^https:\/\/drive\.google\.com\/file\/d\/([\w-]+)/)?.[1];

/** The address that shows a book page by page inside the site, or "" when it can only be opened or downloaded. */
export function previewOf(book: Book): string {
    const id = driveId(book.url);
    return id && book.mb < TOO_LARGE ? `https://drive.google.com/file/d/${id}/preview` : '';
}

/** Whether Prostuti must show the book page by page itself, because Google Drive would ask to download it. */
export const readHere = (book: Book) => !!driveId(book.url) && book.mb >= TOO_LARGE;

/** A small picture of the book's cover, or "". */
export function coverOf(book: Book): string {
    const id = driveId(book.url);
    return id ? `https://drive.google.com/thumbnail?id=${id}&sz=w320` : '';
}
