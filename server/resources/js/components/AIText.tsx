import { Fragment, type ReactNode } from 'react';
import MathText from '@/components/MathText';

type Block =
    | { kind: 'heading'; text: string }
    | { kind: 'paragraph'; lines: string[] }
    | { kind: 'list'; ordered: boolean; items: string[] };

const bullet = /^\s*(?:[-*•])\s+(.*)$/;
const numbered = /^\s*\d+[.)]\s+(.*)$/;
const heading = /^\s*#{1,6}\s+(.*)$/;

/**
 * Shows an AI answer written in simple Markdown: headings, **bold**, *italic*, `code`, and bullet or numbered lists.
 * It builds React elements and never injects HTML, so text from the AI cannot run code. Math in $…$ still renders.
 */
export default function AIText({ text, className = '' }: { text: string; className?: string }) {
    return (
        <div className={`space-y-2 break-words ${className}`}>
            {blocks(text).map((block, i) => {
                if (block.kind === 'heading') {
                    return (
                        <p key={i} className="pt-1 font-semibold">
                            <Inline text={block.text} />
                        </p>
                    );
                }
                if (block.kind === 'list') {
                    const List = block.ordered ? 'ol' : 'ul';
                    return (
                        <List key={i} className={`space-y-1 pl-5 ${block.ordered ? 'list-decimal' : 'list-disc'}`}>
                            {block.items.map((item, j) => (
                                <li key={j}>
                                    <Inline text={item} />
                                </li>
                            ))}
                        </List>
                    );
                }
                return (
                    <p key={i}>
                        {block.lines.map((line, j) => (
                            <Fragment key={j}>
                                {j > 0 && <br />}
                                <Inline text={line} />
                            </Fragment>
                        ))}
                    </p>
                );
            })}
        </div>
    );
}

function blocks(text: string): Block[] {
    const out: Block[] = [];
    let paragraph: string[] = [];
    let list: { ordered: boolean; items: string[] } | null = null;
    const flush = () => {
        if (paragraph.length) out.push({ kind: 'paragraph', lines: paragraph });
        if (list) out.push({ kind: 'list', ...list });
        paragraph = [];
        list = null;
    };

    for (const raw of text.replace(/\r\n/g, '\n').split('\n')) {
        const line = raw.trimEnd();
        const h = line.match(heading);
        const b = line.match(bullet);
        const n = line.match(numbered);
        if (!line.trim()) {
            flush();
        } else if (h) {
            flush();
            out.push({ kind: 'heading', text: h[1] });
        } else if (b || n) {
            const ordered = !b;
            if (paragraph.length || (list && list.ordered !== ordered)) flush();
            list ??= { ordered, items: [] };
            list.items.push((b ?? n)![1]);
        } else if (list && /^\s{2,}/.test(raw)) {
            // An indented line carries on the list item above it.
            list.items[list.items.length - 1] += ` ${line.trim()}`;
        } else {
            if (list) flush();
            // A line that is only bold text reads as a small heading, as AI answers often use it that way.
            const boldLine = line.match(/^\s*\*\*(.+)\*\*:?\s*$/);
            if (boldLine) {
                flush();
                out.push({ kind: 'heading', text: boldLine[1] });
            } else {
                paragraph.push(line);
            }
        }
    }
    flush();

    return out;
}

const inline = /(\*\*(?:[^*]|\*[^*]+\*)+\*\*|`[^`]+`|(?<![\w*])\*[^*\s][^*]*\*(?![\w*]))/g;

export function Inline({ text }: { text: string }) {
    const parts: ReactNode[] = text.split(inline).map((part, i) => {
        if (part.startsWith('**') && part.endsWith('**') && part.length > 4) {
            return (
                <strong key={i}>
                    <Inline text={part.slice(2, -2)} />
                </strong>
            );
        }
        if (part.startsWith('`') && part.endsWith('`') && part.length > 2) {
            return (
                <code key={i} className="rounded bg-line/60 px-1 py-0.5 text-[0.9em]">
                    {part.slice(1, -1)}
                </code>
            );
        }
        if (part.startsWith('*') && part.endsWith('*') && part.length > 2) {
            return <em key={i}>{mathOrText(part.slice(1, -1))}</em>;
        }
        return part ? <Fragment key={i}>{mathOrText(part)}</Fragment> : null;
    });

    return <>{parts}</>;
}

const mathOrText = (text: string) => (text.includes('$') ? <MathText text={text} /> : text);
