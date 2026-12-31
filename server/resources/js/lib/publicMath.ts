import { mathParts } from '@/components/MathText';

/** Typesets the $…$ in the texts of a page that is plain HTML. Activities are left out, as they draw their own. */
export function typeset(root: HTMLElement) {
    const walk = document.createTreeWalker(root, NodeFilter.SHOW_TEXT);
    const texts: Text[] = [];
    while (walk.nextNode()) {
        const text = walk.currentNode as Text;
        if (text.data.includes('$') && !text.parentElement?.closest('[data-activity]')) texts.push(text);
    }
    for (const text of texts) {
        const parts = mathParts(text.data) ?? [];
        text.replaceWith(
            ...parts.map((p) => {
                if (!('html' in p)) return p.text;
                const span = document.createElement('span');
                // KaTeX made this HTML and escapes what it cannot read.
                span.innerHTML = p.html;
                return span;
            }),
        );
    }
}
