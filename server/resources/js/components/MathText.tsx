import katex from 'katex';
import 'katex/contrib/mhchem';
import 'katex/dist/katex.min.css';
import { useMemo } from 'react';

// Splits text on $…$ (inline) and $$…$$ (display) and renders those parts as math. Chemistry uses mhchem, as in
// $\ce{H2O}$. LaTeX that KaTeX cannot read stays as the raw text the teacher typed, so a typo never breaks the page.
const pattern = /(\$\$[^$]+\$\$|\$[^$\n]+\$)/g;

type Part = { text: string } | { html: string };

export function mathParts(text: string): Part[] | null {
    if (!text.includes('$')) return null;
    return text.split(pattern).map((part) => {
        const display = part.startsWith('$$') && part.endsWith('$$') && part.length > 4;
        const inline = !display && part.startsWith('$') && part.endsWith('$') && part.length > 2;
        if (!display && !inline) return { text: part };
        const source = display ? part.slice(2, -2) : part.slice(1, -1);
        try {
            return { html: katex.renderToString(source, { displayMode: display, throwOnError: true }) };
        } catch {
            return { text: part };
        }
    });
}

export default function MathText({ text, className }: { text: string; className?: string }) {
    const parts = useMemo(() => mathParts(text), [text]);

    if (!parts) return <span className={`whitespace-pre-line ${className ?? ''}`}>{text}</span>;

    return (
        <span className={`whitespace-pre-line ${className ?? ''}`}>
            {parts.map((p, i) =>
                'html' in p ? (
                    <span key={i} dangerouslySetInnerHTML={{ __html: p.html }} />
                ) : (
                    <span key={i}>{p.text}</span>
                ),
            )}
        </span>
    );
}
