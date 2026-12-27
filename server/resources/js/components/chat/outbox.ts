import { router } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';

/** A message on its way to the server, shown at once. */
export interface Pending {
    key: number;
    body?: string;
    ready?: number;
    file?: File;
    /** The picture shown until the server has it. */
    preview?: string;
    failed?: boolean;
}

/** The messages being sent, one after another so that they arrive in order. */
export function useOutbox(url: string, onSending: (on: boolean) => void, onRefused: (item: Pending) => void) {
    const [list, setList] = useState<Pending[]>([]);
    const [percent, setPercent] = useState(0);
    const busy = useRef(false);
    const next = list.find((p) => !p.failed);
    const drop = (p: Pending) => {
        if (p.preview) URL.revokeObjectURL(p.preview);
        setList((all) => all.filter((x) => x.key !== p.key));
    };

    useEffect(() => {
        if (!next || busy.current) return;
        busy.current = true;
        onSending(true);
        setPercent(0);
        let sent = false;
        let refused = false;
        const data: Record<string, string | number | File> = {};
        if (next.ready !== undefined) data.ready = next.ready;
        if (next.body) data.body = next.body;
        if (next.file) data.file = next.file;
        router.post(`${url}/messages`, data, {
            preserveScroll: true,
            preserveState: true,
            async: true,
            showProgress: false,
            only: ['chat', 'chats', 'auth'],
            onProgress: (p) => setPercent(p?.percentage ?? 0),
            onSuccess: () => {
                sent = true;
            },
            onError: () => {
                refused = true;
            },
            // Without a network, or when the server is busy, the message stays with its own "Send again".
            onNetworkError: () => false,
            onHttpException: () => false,
            onFinish: () => {
                busy.current = false;
                onSending(false);
                if (refused) onRefused(next);
                if (sent || refused) drop(next);
                else setList((all) => all.map((x) => (x.key === next.key ? { ...x, failed: true } : x)));
            },
        });
    });

    return {
        list,
        percent,
        drop,
        add: (p: Omit<Pending, 'key'>) => setList((all) => [...all, { ...p, key: Date.now() + Math.random() }]),
        retry: (p: Pending) => setList((all) => all.map((x) => (x.key === p.key ? { ...x, failed: false } : x))),
    };
}
