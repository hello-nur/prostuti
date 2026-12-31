import { createRoot } from 'react-dom/client';
import BookActivity from '@/components/BookActivity';
import { bookBlocks } from '@/lib/bookText';

/** Puts the activity that can be worked in the place of its plain picture and words, from the text it is written in. */
export function mount(places: HTMLElement[]): () => void {
    const roots = places.flatMap((place) => {
        const [block] = bookBlocks((place.dataset.activity ?? '').split('\n'));
        if (block?.kind !== 'steps' && block?.kind !== 'try' && block?.kind !== 'slider' && block?.kind !== 'tap')
            return [];
        const root = createRoot(place);
        root.render(<BookActivity activity={block} />);
        // The frame around the plain picture goes, as the activity has its own.
        place.removeAttribute('data-activity');

        return [root];
    });

    return () => roots.forEach((root) => root.unmount());
}
