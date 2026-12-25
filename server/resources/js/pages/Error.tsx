import { Head, Link, usePage } from '@inertiajs/react';
import { SiteFooter, SiteHeader } from '@/components/SiteChrome';
import AdminLayout from '@/layouts/AdminLayout';
import AppLayout from '@/layouts/AppLayout';
import TeacherLayout from '@/layouts/TeacherLayout';
import { t } from '@/lib/lang';
import { can, type SharedProps } from '@/types';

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

function Message({ error, home }: Props & { home: string }) {
    return (
        <div className="mx-auto max-w-md py-12 text-center">
            <p className="font-display text-7xl leading-none font-extrabold text-omr-ink tabular-nums">
                {error.status}
            </p>
            <p className="mt-5 font-display text-2xl font-bold">{text[error.status] ?? error.message}</p>
            <Link href={home} className="btn-omr mt-8 px-6 py-3">
                {t('Go to the home page')}
            </Link>
        </div>
    );
}

/** An error keeps the header of the part of the site the person was in: admin, student or public. */
export default function Error({ error }: Props) {
    const { url, props } = usePage<Partial<SharedProps>>();
    const user = props.auth?.user;

    if (user?.is_staff && /^\/admin(\/|\?|$)/.test(url)) {
        return (
            <AdminLayout title={String(error.status)}>
                <Message error={error} home="/admin" />
            </AdminLayout>
        );
    }
    if (user && /^\/teacher(\/|\?|$)/.test(url)) {
        return (
            <TeacherLayout title={String(error.status)}>
                <Message error={error} home={can(user, 'classes.teach') ? '/teacher' : '/for-teachers'} />
            </TeacherLayout>
        );
    }
    if (user) {
        return (
            <AppLayout title={String(error.status)}>
                <Message error={error} home="/dashboard" />
            </AppLayout>
        );
    }

    return (
        <div className="flex min-h-dvh flex-col">
            <Head title={t('{0} · Prostuti', error.status)} />
            <SiteHeader />
            <main className="grid flex-1 place-items-center px-5 py-8">
                <Message error={error} home="/" />
            </main>
            <SiteFooter />
        </div>
    );
}
