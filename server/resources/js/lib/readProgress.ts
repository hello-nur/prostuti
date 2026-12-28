import { useSyncExternalStore } from 'react';

// Which lessons a student has finished, kept in this browser. Lessons are kept by name, so a text that gains or loses one
// does not mix them up.

const key = (chapter: ID) => `prostuti.read.lessons.${chapter}`;
const changed = 'prostuti:read';

function stored(chapter: ID): string {
    try {
        return localStorage.getItem(key(chapter)) ?? '[]';
    } catch {
        return '[]';
    }
}

function parse(text: string): string[] {
    try {
        const names: unknown = JSON.parse(text);
        return Array.isArray(names) ? names.filter((n) => typeof n === 'string') : [];
    } catch {
        return [];
    }
}

export function finishLesson(chapter: ID, name: string) {
    const names = parse(stored(chapter));
    if (names.includes(name)) return;
    try {
        localStorage.setItem(key(chapter), JSON.stringify([...names, name]));
    } catch {
        // Private windows may refuse storage; the lessons still open.
    }
    window.dispatchEvent(new Event(changed));
}

function subscribe(tell: () => void) {
    window.addEventListener(changed, tell);
    window.addEventListener('storage', tell);
    return () => {
        window.removeEventListener(changed, tell);
        window.removeEventListener('storage', tell);
    };
}

/** The names of the chapter's lessons that were finished in this browser. */
export function useFinished(chapter: ID): string[] {
    return parse(
        useSyncExternalStore(
            subscribe,
            () => stored(chapter),
            () => '[]',
        ),
    );
}
