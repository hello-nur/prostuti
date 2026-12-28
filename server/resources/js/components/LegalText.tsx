import { Fragment, type ReactNode } from 'react';
import { siteName, siteNameBn } from '@/lib/brand';

export interface LegalVersion {
    body_en: string;
    body_bn: string;
    updated_at: string;
}

export type LegalPageName = 'privacy' | 'terms';

/** The look of a legal page's words, on the page itself and in the admin's preview. */
export const legalLook =
    '[&_a]:text-pri [&_a:hover]:underline [&_h2]:mt-8 [&_h2]:scroll-mt-20 [&_h2]:text-lg [&_h2]:font-semibold [&_li]:mt-1.5 [&_p]:mt-3 [&_p]:leading-relaxed [&_ul]:mt-3 [&_ul]:list-disc [&_ul]:pl-5';

/**
 * Shows the privacy policy or the terms as an admin wrote them: "## " starts a heading, "- " a bullet, a blank line a
 * paragraph; **bold**, [words](address) and {site} work inside. It builds React elements and never injects HTML.
 */
export default function LegalText({ text, bangla }: { text: string; bangla: boolean }) {
    const named = text.replaceAll('{site}', bangla ? siteNameBn : siteName);

    return blocks(named).map((block, i) => {
        if (block.kind === 'heading') {
            const [, words, id] = block.lines[0].match(/^(.*?)(?:\s*\{#([\w-]+)\})?$/)!;
            return (
                <h2 key={i} id={id}>
                    <Inline text={words} />
                </h2>
            );
        }
        if (block.kind === 'list') {
            return (
                <ul key={i}>
                    {block.lines.map((line, j) => (
                        <li key={j}>
                            <Inline text={line} />
                        </li>
                    ))}
                </ul>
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
    });
}

interface Block {
    kind: 'heading' | 'list' | 'paragraph';
    lines: string[];
}

function blocks(text: string): Block[] {
    const out: Block[] = [];
    let open: Block | undefined;
    for (const raw of text.split(/\r?\n/)) {
        const line = raw.trim();
        const [, sign, rest] = line.match(/^(#{1,6}|[-*•])\s+(.*)$/) ?? [];
        if (!line) {
            open = undefined;
        } else if (sign?.startsWith('#')) {
            out.push({ kind: 'heading', lines: [rest] });
            open = undefined;
        } else {
            const kind = sign ? 'list' : 'paragraph';
            if (open?.kind !== kind) {
                open = { kind, lines: [] };
                out.push(open);
            }
            open.lines.push(sign ? rest : line);
        }
    }

    return out;
}

const link = /^\[([^\]]+)\]\(([^)\s]+)\)$/;
const safe = /^(https?:\/\/|mailto:|tel:|\/(?!\/)|#)/i;

function Inline({ text }: { text: string }): ReactNode {
    return text.split(/(\*\*.+?\*\*|\[[^\]]+\]\([^)\s]+\))/).map((part, i) => {
        const [, words, address] = part.match(link) ?? [];
        if (address && safe.test(address)) {
            return (
                <a key={i} href={address}>
                    {words}
                </a>
            );
        }
        if (part.length > 4 && part.startsWith('**') && part.endsWith('**')) {
            return (
                <strong key={i}>
                    <Inline text={part.slice(2, -2)} />
                </strong>
            );
        }
        return part;
    });
}
