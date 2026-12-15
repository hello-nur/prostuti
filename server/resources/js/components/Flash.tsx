import { usePage } from '@inertiajs/react';
import { useEffect, useState } from 'react';

export default function Flash() {
    const { flash } = usePage();
    const toast = typeof flash.toast === 'string' ? flash.toast : null;
    const error = typeof flash.error === 'string' ? flash.error : null;
    const [shown, setShown] = useState<{ text: string; bad: boolean } | null>(null);

    useEffect(() => {
        if (!toast && !error) return;
        setShown({ text: (error ?? toast) as string, bad: !!error });
        const timer = setTimeout(() => setShown(null), 5000);
        return () => clearTimeout(timer);
    }, [toast, error]);

    if (!shown) return null;

    return (
        <div
            role="status"
            className={`fixed bottom-[calc(var(--tabbar)+1.25rem)] left-1/2 z-50 -translate-x-1/2 rounded-xl px-4 py-3 text-sm font-medium shadow-lg ${
                shown.bad ? 'bg-bad text-white' : 'bg-ink text-bg'
            }`}
        >
            {shown.text}
        </div>
    );
}
