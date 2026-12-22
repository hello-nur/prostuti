// The short Markdown chapters are written in, turned into pages of a book. It builds plain data, never HTML, so a text
// cannot run code.

export type BookBlock =
    | { kind: 'heading'; text: string }
    | { kind: 'paragraph'; text: string }
    | { kind: 'list'; ordered: boolean; start: number; items: string[] }
    | { kind: 'table'; head: string[]; rows: string[][] }
    | { kind: 'figure'; src: string; caption: string }
    | { kind: 'box'; blocks: BookBlock[] };

export interface BookPage {
    /** The section this page belongs to, "" for the chapter's opening. */
    section: string;
    /** Whether the section starts on this page. */
    first: boolean;
    blocks: BookBlock[];
}

const bullet = /^\s*[-*•]\s+(.*)$/;
const numbered = /^\s*(\d+)[.)]\s+(.*)$/;
const figure = /^!\[(.*)\]\(([^)\s]+)\)$/;
const cells = (line: string) =>
    line
        .trim()
        .replace(/^\||\|$/g, '')
        .split('|')
        .map((c) => c.trim());

// A picture must come from this site or over https.
const safe = (src: string) => /^(\/(?!\/)|https:\/\/)/.test(src);

export function bookBlocks(lines: string[]): BookBlock[] {
    const out: BookBlock[] = [];
    let i = 0;
    while (i < lines.length) {
        const line = lines[i].trimEnd();
        const pic = line.trim().match(figure);
        const list = line.match(bullet) ?? line.match(numbered);
        if (!line.trim()) {
            i++;
        } else if (/^#{3,6}\s/.test(line)) {
            out.push({ kind: 'heading', text: line.replace(/^#+\s+/, '') });
            i++;
        } else if (pic && safe(pic[2])) {
            out.push({ kind: 'figure', caption: pic[1], src: pic[2] });
            i++;
        } else if (line.startsWith('>')) {
            const inside: string[] = [];
            while (i < lines.length && lines[i].startsWith('>')) inside.push(lines[i++].replace(/^>\s?/, ''));
            out.push({ kind: 'box', blocks: bookBlocks(inside) });
        } else if (line.startsWith('|')) {
            const rows: string[][] = [];
            while (i < lines.length && lines[i].startsWith('|')) rows.push(cells(lines[i++]));
            const body = rows.filter((r) => !r.every((c) => /^:?-+:?$/.test(c)));
            out.push({ kind: 'table', head: body[0] ?? [], rows: body.slice(1) });
        } else if (list) {
            const ordered = !bullet.test(line);
            const items: string[] = [];
            const start = ordered ? Number(line.match(numbered)![1]) : 1;
            while (i < lines.length) {
                const item = ordered ? lines[i].match(numbered)?.[2] : lines[i].match(bullet)?.[1];
                if (item === undefined) break;
                items.push(item);
                i++;
            }
            out.push({ kind: 'list', ordered, start, items });
        } else {
            const words: string[] = [];
            do words.push(lines[i++].trim());
            while (
                i < lines.length &&
                lines[i].trim() &&
                !/^(#{2,6}\s|>|\||!\[|\s*[-*•]\s|\s*\d+[.)]\s)/.test(lines[i])
            );
            out.push({ kind: 'paragraph', text: words.join(' ') });
        }
    }

    return out;
}

/** Splits a chapter into pages: "## " starts a section on a new page and "---" turns the page. */
export function bookPages(body: string): BookPage[] {
    const pages: BookPage[] = [];
    let section = '';
    let first = true;
    let lines: string[] = [];
    const turn = () => {
        const blocks = bookBlocks(lines);
        if (blocks.length || (first && section)) {
            pages.push({ section, first, blocks });
            first = false;
        }
        lines = [];
    };
    for (const line of body.replace(/\r\n/g, '\n').split('\n')) {
        if (/^##\s/.test(line)) {
            turn();
            section = line.replace(/^##\s+/, '').trim();
            first = true;
        } else if (/^-{3,}\s*$/.test(line)) {
            turn();
        } else {
            lines.push(line);
        }
    }
    turn();

    return pages;
}

/** The page a Google Drive file can be shown on inside another page, or "" for other addresses. */
export function drivePreview(url: string): string {
    const id = url.match(/^https:\/\/drive\.google\.com\/file\/d\/([\w-]+)/)?.[1];
    return id ? `https://drive.google.com/file/d/${id}/preview` : '';
}
