import { Head, usePage } from '@inertiajs/react';
import { t } from '@/lib/lang';

/** The browser tab's title. A public page brings its own from the server, which admins write in Search and AI. */
export default function PageTitle({ title }: { title: string }) {
    const { head } = usePage<{ head?: unknown }>().props;
    if (JSON.stringify(head ?? '').includes('og:description')) return null;

    return <Head title={t('{0} · Prostuti', title)} />;
}
