import { Head, Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';
import { SiteFooter, SiteHeader } from '@/components/SiteChrome';
import type { SharedProps } from '@/types';

/** A plain reading page for the privacy policy and terms, open to everyone. */
export default function LegalPage({
    title,
    updated,
    children,
}: {
    title: string;
    updated: string;
    children: ReactNode;
}) {
    const { site } = usePage<SharedProps>().props;

    return (
        <div className="flex min-h-dvh flex-col">
            <Head title={`${title} · Prostuti`} />
            <SiteHeader />
            <main className="mx-auto w-full max-w-3xl flex-1 px-4 py-10 sm:py-14">
                <article className="card p-6 sm:p-10 [&_h2]:mt-8 [&_h2]:text-lg [&_h2]:font-semibold [&_li]:mt-1.5 [&_p]:mt-3 [&_p]:leading-relaxed [&_ul]:mt-3 [&_ul]:list-disc [&_ul]:pl-5">
                    <h1 className="text-3xl font-bold">{title}</h1>
                    <p className="text-sm text-mute">Last updated {updated}</p>
                    {children}
                    <h2>Contact</h2>
                    {site.support_form && (
                        <p>
                            Questions or requests: sign in and{' '}
                            <Link className="text-pri hover:underline" href="/support">
                                message us from Support
                            </Link>
                            . We reply there.
                        </p>
                    )}
                    {site.contact_form && (
                        <p>
                            Without an account, or if you cannot sign in, use the{' '}
                            <Link className="text-pri hover:underline" href="/contact">
                                contact form
                            </Link>
                            .
                        </p>
                    )}
                    {site.support_email && (
                        <p>
                            Email:{' '}
                            <a className="text-pri hover:underline" href={`mailto:${site.support_email}`}>
                                {site.support_email}
                            </a>
                        </p>
                    )}
                    {site.support_phone && (
                        <p>
                            Phone:{' '}
                            <a className="text-pri hover:underline" href={`tel:${site.support_phone}`}>
                                {site.support_phone}
                            </a>
                        </p>
                    )}
                </article>
            </main>
            <SiteFooter />
        </div>
    );
}
