// The short Markdown chapters are written in, turned into the lessons of a book. It builds plain data, never HTML, so a text
// cannot run code.

export type BookBlock =
    | { kind: 'heading'; text: string }
    | { kind: 'paragraph'; text: string }
    | { kind: 'list'; ordered: boolean; start: number; items: string[] }
    | { kind: 'table'; head: string[]; rows: string[][] }
    | { kind: 'figure'; src: string; caption: string }
    | { kind: 'box'; blocks: BookBlock[] }
    | BookActivity;

/** A file's address, or a drawing written in the text. Both are "" when there is no picture. */
export interface Picture {
    src: string;
    svg: string;
}

/** One step of a process, one thing to try, or one place in a picture. */
export interface BookStep extends Picture {
    name: string;
    text: string;
}

/** A picture that moves with the student: tabs to follow, things to try, a value to change, or places to tap. */
export type BookActivity =
    | { kind: 'steps'; steps: BookStep[] }
    | { kind: 'try'; question: string; before: Picture; options: BookStep[] }
    | { kind: 'slider'; question: string; picture: Picture; range: SliderRange; bands: (BookStep & { from: number })[] }
    | { kind: 'tap'; question: string; picture: Picture; spots: (BookStep & { x: number; y: number })[] };

export interface SliderRange {
    from: number;
    to: number;
    by: number;
    unit: string;
}

export interface BookLesson {
    /** "" for the chapter's opening. */
    name: string;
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

const opens = /^```(steps|try|slider|tap)\s*$/;
const closes = /^```/;

/**
 * "# Name" starts a part; its picture is a ![…](…) line or a drawing from <svg to </svg>, and the rest is its text. The
 * lines before the first part are the activity's own: its question and its picture.
 */
function parts(lines: string[]): [BookStep, ...BookStep[]] {
    const all: [BookStep, ...BookStep[]] = [{ name: '', text: '', src: '', svg: '' }];
    let drawing = false;
    for (const raw of lines) {
        const line = raw.trim();
        const name = line.match(/^#\s+(.+)$/);
        if (name && !drawing) {
            all.push({ name: name[1], text: '', src: '', svg: '' });
            continue;
        }
        const part = all[all.length - 1];
        if (!line) continue;
        const pic = line.match(figure);
        if (drawing || line.startsWith('<svg')) {
            part.svg += `${line}\n`;
            drawing = !line.endsWith('</svg>');
        } else if (pic) {
            if (safe(pic[2])) part.src = pic[2];
        } else {
            part.text = `${part.text} ${line}`.trim();
        }
    }

    return all;
}

/** Takes the numbers before the | off a part's name, as in "# 50 20 | Cap". */
function numbers(part: BookStep): { at: number[]; part: BookStep } {
    const [before, ...name] = part.name.split('|');
    if (!name.length) return { at: [], part };
    return { at: before.trim().split(/\s+/).map(Number), part: { ...part, name: name.join('|').trim() } };
}

/** Builds an activity, or null when something it needs is missing. */
function activity(kind: string, lines: string[]): BookActivity | null {
    const range = lines.findIndex((l) => l.trim().startsWith('range:'));
    const settings = range < 0 ? '' : lines[range].trim();
    const [head, ...rest] = parts(kind === 'slider' ? lines.filter((_, i) => i !== range) : lines);
    if (!rest.length) return null;
    const picture = { src: head.src, svg: head.svg };
    switch (kind) {
        case 'steps':
            return { kind, steps: rest };
        case 'try':
            return { kind, question: head.text, before: picture, options: rest };
        case 'slider': {
            // range: 0 14 1 days
            const [, from, to, by, unit] = settings.match(/^range:\s*(-?[\d.]+)\s+(-?[\d.]+)\s+([\d.]+)\s*(.*)$/) ?? [];
            if (from === undefined || !(Number(to) > Number(from)) || !(Number(by) > 0)) return null;
            const bands = rest
                .map(numbers)
                .map(({ at, part }) => ({ ...part, from: at[0] ?? Number(from) }))
                .filter((b) => !Number.isNaN(b.from))
                .sort((x, y) => x.from - y.from);
            return bands.length
                ? {
                      kind,
                      question: head.text,
                      picture,
                      range: { from: Number(from), to: Number(to), by: Number(by), unit },
                      bands,
                  }
                : null;
        }
        case 'tap': {
            const spots = rest
                .map(numbers)
                .filter(({ at }) => at.length === 2 && at.every((n) => n >= 0 && n <= 100))
                .map(({ at, part }) => ({ ...part, x: at[0], y: at[1] }));
            return spots.length && (picture.src || picture.svg) ? { kind, question: head.text, picture, spots } : null;
        }
    }

    return null;
}

/** The address of a picture. Drawings open as pictures, where a browser plays their motion but never runs a script. */
export const pictureOf = (p: Picture) => p.src || (p.svg ? `data:image/svg+xml,${encodeURIComponent(p.svg)}` : '');

/**
 * Draws a slider's picture for one value. {10..200} in it becomes a number from 10 at the slider's start to 200 at its
 * end, and {10..200@3..6} moves only while the value goes from 3 to 6.
 */
export function drawnAt(p: Picture, value: number, range: SliderRange): Picture {
    if (!p.svg) return p;
    const number = '(-?[\\d.]+)';
    const moving = new RegExp(`\\{${number}\\.\\.${number}(?:@${number}\\.\\.${number})?\\}`, 'g');
    const svg = p.svg.replace(moving, (_, a: string, b: string, from?: string, to?: string) => {
        const start = from === undefined ? range.from : Number(from);
        const end = to === undefined ? range.to : Number(to);
        const part = Math.max(0, Math.min(1, (value - start) / (end - start || 1)));
        return String(Math.round((Number(a) + (Number(b) - Number(a)) * part) * 100) / 100);
    });

    return { src: '', svg };
}

export function bookBlocks(lines: string[]): BookBlock[] {
    const out: BookBlock[] = [];
    let i = 0;
    while (i < lines.length) {
        const line = lines[i].trimEnd();
        const pic = line.trim().match(figure);
        const kind = line.match(opens)?.[1];
        const list = line.match(bullet) ?? line.match(numbered);
        if (!line.trim()) {
            i++;
        } else if (kind) {
            const inside: string[] = [];
            i++;
            while (i < lines.length && !closes.test(lines[i])) inside.push(lines[i++]);
            i++;
            const made = activity(kind, inside);
            if (made) out.push(made);
        } else if (/^-{3,}$/.test(line)) {
            // Older texts turned a page here.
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
                !/^(#{2,6}\s|```(steps|try|slider|tap)|-{3,}\s*$|>|\||!\[|\s*[-*•]\s|\s*\d+[.)]\s)/.test(lines[i])
            );
            out.push({ kind: 'paragraph', text: words.join(' ') });
        }
    }

    return out;
}

/** Splits a chapter into its lessons: "## " starts one, and what comes before the first is the chapter's opening. */
export function bookLessons(body: string): BookLesson[] {
    const lessons: BookLesson[] = [];
    let name = '';
    let lines: string[] = [];
    let inside = false;
    const end = () => {
        const blocks = bookBlocks(lines);
        if (blocks.length || name) lessons.push({ name, blocks });
        lines = [];
    };
    for (const line of body.replace(/\r\n/g, '\n').split('\n')) {
        if (inside ? closes.test(line) : opens.test(line)) inside = !inside;
        const heading = inside ? null : line.match(/^##\s+(.*\S)/);
        if (heading) {
            end();
            name = heading[1];
        } else {
            lines.push(line);
        }
    }
    end();

    return lessons;
}
