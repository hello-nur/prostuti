import { Head, Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';
import Logo from '@/components/Logo';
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
    const { auth, site } = usePage<SharedProps>().props;

    return (
        <div className="min-h-dvh">
            <Head title={`${title} · Prostuti`} />
            <header className="mx-auto flex max-w-3xl items-center justify-between px-4 py-5">
                <Link href={auth.user ? '/dashboard' : '/'} aria-label="Prostuti home">
                    <Logo />
                </Link>
                <nav className="flex gap-4 text-sm text-mute">
                    <Link href="/privacy" className="hover:text-ink">
                        Privacy
                    </Link>
                    <Link href="/terms" className="hover:text-ink">
                        Terms
                    </Link>
                </nav>
            </header>
            <main className="mx-auto max-w-3xl px-4 pb-16">
                <article className="card p-6 sm:p-10 [&_h2]:mt-8 [&_h2]:text-lg [&_h2]:font-semibold [&_li]:mt-1.5 [&_p]:mt-3 [&_p]:leading-relaxed [&_ul]:mt-3 [&_ul]:list-disc [&_ul]:pl-5">
                    <h1 className="text-3xl font-bold">{title}</h1>
                    <p className="text-sm text-mute">Last updated {updated}</p>
                    {children}
                    <h2>Contact</h2>
                    <p>
                        Questions or requests:{' '}
                        {site.support_email ? (
                            <a className="text-pri hover:underline" href={`mailto:${site.support_email}`}>
                                {site.support_email}
                            </a>
                        ) : (
                            'use the support details shown in the app'
                        )}
                        {site.support_phone && <> or {site.support_phone}</>}.
                    </p>
                </article>
            </main>
        </div>
    );
}
