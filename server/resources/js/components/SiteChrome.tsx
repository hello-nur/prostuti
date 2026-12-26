import LanguageSwitch from '@/components/LanguageSwitch';
import { Link, router, usePage } from '@inertiajs/react';
import Logo from '@/components/Logo';
import { t } from '@/lib/lang';
import type { SharedProps } from '@/types';

function useShared() {
    const page = usePage<Partial<SharedProps>>();

    return { path: page.url.split('?')[0], user: page.props.auth?.user ?? null, site: page.props.site };
}

const sections = [
    { href: '/#classes', label: t('Classes') },
    { href: '/#inside', label: t('What’s inside') },
    { href: '/for-teachers', label: t('For teachers') },
];

/** The public site header on the green band, shared by the front page, sign-in pages, legal pages and errors. */
export function SiteHeader() {
    const { path, user } = useShared();
    const signIn = path !== '/login';
    const register = path !== '/register';

    return (
        <header className="relative z-10 bg-band text-band-ink">
            <div className="mx-auto flex max-w-6xl items-center justify-between gap-2 px-5 py-5 sm:gap-4 sm:px-8">
                <Link
                    href="/"
                    aria-label={t('Prostuti home')}
                    className="rounded-lg focus-visible:outline-2 focus-visible:outline-band-ink"
                >
                    <Logo onBand />
                </Link>
                <nav
                    aria-label={t('Sections')}
                    className="hidden items-center gap-7 text-sm font-medium text-band-mute md:flex"
                >
                    {sections.map((s) => (
                        <a key={s.href} href={s.href} className="transition hover:text-band-ink">
                            {s.label}
                        </a>
                    ))}
                </nav>
                {!path.startsWith('/staff') && <LanguageSwitch onBand className="ml-auto md:ml-0" />}
                {user ? (
                    <div className="flex items-center gap-2">
                        <button
                            type="button"
                            onClick={() => router.post('/logout')}
                            className="hidden rounded-xl px-3 py-2 text-sm font-semibold whitespace-nowrap text-band-ink transition sm:block hover:bg-white/10"
                        >
                            {t('Sign out')}
                        </button>
                        <Link href="/dashboard" className="btn-paper">
                            {t('Dashboard')}
                        </Link>
                    </div>
                ) : (
                    <div className="flex items-center gap-2">
                        {signIn && (
                            <Link
                                href="/login"
                                className="rounded-xl px-1.5 py-2 text-sm font-semibold whitespace-nowrap text-band-ink sm:px-3 transition hover:bg-white/10"
                            >
                                {t('Sign in')}
                            </Link>
                        )}
                        {register && (
                            <Link href="/register" className="btn-paper hidden sm:inline-flex">
                                {t('Create account')}
                            </Link>
                        )}
                    </div>
                )}
            </div>
        </header>
    );
}

/** The public site footer: links, support contacts and the year. */
export function SiteFooter() {
    const { user, site } = useShared();
    const link = 'hover:text-band-ink';

    return (
        <footer className="bg-band-deep text-band-mute print:hidden">
            <div className="mx-auto flex max-w-6xl flex-col gap-8 px-5 py-12 sm:px-8 md:flex-row md:items-start md:justify-between">
                <div>
                    <Logo onBand className="text-band-ink" />
                    <p className="mt-3 max-w-xs text-sm">{t('Free exam preparation for students in Bangladesh.')}</p>
                </div>
                <nav aria-label={t('Footer')} className="grid grid-cols-2 gap-x-12 gap-y-2 text-sm">
                    {user ? (
                        <Link href="/dashboard" className={link}>
                            {t('Dashboard')}
                        </Link>
                    ) : (
                        <Link href="/register" className={link}>
                            {t('Create account')}
                        </Link>
                    )}
                    <a href="/learn" className={link}>
                        {t('Free MCQs by chapter')}
                    </a>
                    <Link href="/for-parents" className={link}>
                        {t('For parents')}
                    </Link>
                    <Link href="/for-teachers" className={link}>
                        {t('For teachers')}
                    </Link>
                    {!user && site?.contact_form && (
                        <Link href="/contact" className={link}>
                            {t('Contact us')}
                        </Link>
                    )}
                    {site?.support_form && (
                        <Link href="/support" className={link}>
                            {t('Support')}
                        </Link>
                    )}
                    <Link href="/privacy" className={link}>
                        {t('Privacy')}
                    </Link>
                    {user ? (
                        <Link href="/profile" className={link}>
                            {t('Profile')}
                        </Link>
                    ) : (
                        <Link href="/login" className={link}>
                            {t('Sign in')}
                        </Link>
                    )}
                    <Link href="/terms" className={link}>
                        {t('Terms')}
                    </Link>
                    {!user && (
                        <Link href="/staff/login" className={link}>
                            {t('Staff sign-in')}
                        </Link>
                    )}
                </nav>
                {(site?.support_phone || site?.support_email) && (
                    <div className="text-sm">
                        <p className="font-semibold text-band-ink">{t('Need help?')}</p>
                        {site.support_phone && (
                            <a href={`tel:${site.support_phone}`} className={`mt-1 block ${link}`}>
                                {site.support_phone}
                            </a>
                        )}
                        {site.support_email && (
                            <a href={`mailto:${site.support_email}`} className={`block ${link}`}>
                                {site.support_email}
                            </a>
                        )}
                    </div>
                )}
            </div>
            <p className="border-t border-white/10 py-5 text-center text-xs">
                {t('© {0} Prostuti', new Date().getFullYear())}
            </p>
        </footer>
    );
}
