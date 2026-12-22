import { Head, Link } from '@inertiajs/react';
import { SiteFooter, SiteHeader } from '@/components/SiteChrome';
import { t } from '@/lib/lang';

interface Props {
    error: {
        status: number;
        message: string;
    };
}

const text: Record<number, string> = {
    403: t('You are not allowed to open this page.'),
    404: t('This page could not be found.'),
    419: t('This page has expired. Please try again.'),
    429: t('Too many tries. Please wait a little and try again.'),
    500: t('Something went wrong on our side.'),
    503: t('Prostuti is being updated. Please come back in a few minutes.'),
};

export default function Error({ error }: Props) {
    return (
        <div className="flex min-h-dvh flex-col">
            <Head title={t('{0} · Prostuti', error.status)} />
            <SiteHeader />
            <main className="grid flex-1 place-items-center px-5 py-20">
                <div className="max-w-md text-center">
                    <p className="font-display text-7xl leading-none font-extrabold text-omr-ink tabular-nums">
                        {error.status}
                    </p>
                    <p className="mt-5 font-display text-2xl font-bold">{text[error.status] ?? error.message}</p>
                    <Link href="/" className="btn-omr mt-8 px-6 py-3">
                        {t('Go to the home page')}
                    </Link>
                </div>
            </main>
            <SiteFooter />
        </div>
    );
}
