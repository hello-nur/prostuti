import { router } from '@inertiajs/react';
import { useCallback, useEffect, useRef, useState } from 'react';
import type { TypedResponse } from '@/components/AnswerByType';

/** An answer on its way to the server: a picked option, or what was typed, arranged or paired. */
export type Unsent = { option_id: number } | { response: TypedResponse };
type Answers = Record<number, Unsent>;

const PREFIX = 'prostuti-unsent-';
const RETRY_FIRST = 3000;
const RETRY_LAST = 20000;

/** A phone that refuses storage still gets its answers sent, only not after the page was closed. */
function load(attempt: number): Answers {
    try {
        const saved: unknown = JSON.parse(localStorage.getItem(PREFIX + attempt) ?? '{}');
        return saved && typeof saved === 'object' ? (saved as Answers) : {};
    } catch {
        return {};
    }
}

function store(attempt: number, answers: Answers) {
    try {
        if (Object.keys(answers).length === 0) localStorage.removeItem(PREFIX + attempt);
        else localStorage.setItem(PREFIX + attempt, JSON.stringify(answers));
    } catch {
        // Nothing to do: the answers are still in memory.
    }
}

/**
 * useAnswerOutbox sends answers one at a time, and keeps each one on the device until the server has it. One that could
 * not be sent is tried again, also after the page was closed and opened again.
 */
export function useAnswerOutbox(attempt: number, finished: boolean) {
    const [unsent, setUnsent] = useState<Answers>(() => (finished ? {} : load(attempt)));
    const [failing, setFailing] = useState(false);
    // The visit that waits for every answer to be saved, such as submitting the test.
    const [leaving, setLeaving] = useState(false);
    const answers = useRef(unsent);
    const sending = useRef(false);
    const failed = useRef(false);
    const after = useRef<(() => void) | null>(null);
    const timer = useRef<ReturnType<typeof setTimeout>>(undefined);
    const wait = useRef(RETRY_FIRST);
    const gone = useRef(false);

    const change = useCallback(
        (next: Answers) => {
            answers.current = next;
            setUnsent(next);
            store(attempt, next);
        },
        [attempt],
    );

    const pump = useCallback(() => {
        if (sending.current || gone.current) return;
        clearTimeout(timer.current);
        const id = Number(Object.keys(answers.current)[0]);
        if (!id) {
            const visit = after.current;
            after.current = null;
            setLeaving(false);
            visit?.();
            return;
        }
        const answer = answers.current[id];
        let settled = false;
        // The server has answered for this one, whether it took it or not. A newer choice for the question stays.
        const settle = () => {
            settled = true;
            if (answers.current[id] === answer) {
                const { [id]: _, ...rest } = answers.current;
                change(rest);
            }
        };
        sending.current = true;
        router.put(
            `/tests/${attempt}/answers/${id}`,
            'response' in answer ? { response: { ...answer.response } } : answer,
            {
                async: true,
                preserveScroll: true,
                preserveState: true,
                // Signed out meanwhile, the answer comes back as the sign-in page: it is kept until the test is open again.
                onSuccess: (page) => page.component === 'Attempts/Show' && settle(),
                onError: settle,
                onNetworkError: () => false,
                onHttpException: () => false,
                onFinish: () => {
                    sending.current = false;
                    failed.current = !settled;
                    setFailing(!settled);
                    if (settled) {
                        wait.current = RETRY_FIRST;
                        pump();
                    } else if (!gone.current) {
                        timer.current = setTimeout(pump, wait.current);
                        wait.current = Math.min(wait.current * 2, RETRY_LAST);
                    }
                },
            },
        );
    }, [attempt, change]);

    useEffect(() => {
        gone.current = false;
        if (finished) {
            store(attempt, {});
            return;
        }
        if (Object.keys(answers.current).length > 0) pump();
        window.addEventListener('online', pump);
        return () => {
            gone.current = true;
            clearTimeout(timer.current);
            window.removeEventListener('online', pump);
        };
    }, [attempt, finished, pump]);

    return {
        unsent,
        /** Some answers could not be sent and wait for the internet. */
        failing: failing && Object.keys(unsent).length > 0,
        /** A visit waits for them. */
        leaving,
        send: (question: number, answer: Unsent) => {
            // The newest answer goes last, so the one being sent keeps its place in the line.
            const { [question]: _, ...rest } = answers.current;
            change({ ...rest, [question]: answer });
            // While the internet is away, the timer tries again; each tap would only fail too.
            if (!failed.current) pump();
        },
        retry: pump,
        /** Runs the visit once every answer is saved. */
        afterAnswers: (visit: () => void) => {
            after.current = visit;
            setLeaving(true);
            pump();
        },
        /** Gives up a waiting visit, so the student can go on answering. */
        stay: () => {
            after.current = null;
            setLeaving(false);
        },
    };
}
