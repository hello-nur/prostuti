import { router } from '@inertiajs/react';
import { useEffect, useRef } from 'react';
import { type BoardItem, isWriting } from './types';

// Two readings by the AI take a minute or two; after five minutes the page stops asking.
const every = 5000;
const most = 60;

/** Reloads the page's data while the AI tutor writes an answer to one of the student's own questions. */
export function useWritingRefresh(items: BoardItem[]) {
    const waiting = items.some((i) => i.mine && isWriting(i));
    const tries = useRef(0);

    useEffect(() => {
        if (!waiting) {
            tries.current = 0;
            return;
        }
        const timer = setInterval(() => {
            if (++tries.current > most) return clearInterval(timer);
            router.reload();
        }, every);
        return () => clearInterval(timer);
    }, [waiting]);
}
