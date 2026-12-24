import { router } from '@inertiajs/react';
import { useEffect } from 'react';

const busyEvery = 4000;
const idleEvery = 30_000;

/** Loads these props of the page again in the background. What the person typed stays, and a failed try says nothing. */
export function refresh(only: string[], onFinish?: () => void) {
    router.reload({
        only,
        preserveErrors: true,
        onHttpException: () => false,
        onNetworkError: () => false,
        onFinish,
    });
}

/**
 * Keeps these props up to date while the page is open: every few seconds while work is on its way, and now and then
 * otherwise, because the scheduler also starts work by itself. A hidden tab asks for nothing until it is seen again.
 */
export function useLive(busy: boolean, only: string[]) {
    const props = only.join();

    useEffect(() => {
        let timer: ReturnType<typeof setTimeout>;
        let stopped = false;
        const wait = () => {
            clearTimeout(timer);
            if (!stopped) timer = setTimeout(look, busy ? busyEvery : idleEvery);
        };
        const look = () => {
            clearTimeout(timer);
            if (document.visibilityState === 'visible') refresh(props.split(','), wait);
        };
        wait();
        document.addEventListener('visibilitychange', look);
        return () => {
            stopped = true;
            clearTimeout(timer);
            document.removeEventListener('visibilitychange', look);
        };
    }, [busy, props]);
}
