import LanguageSwitch from '@/components/LanguageSwitch';
import { Link, router, usePage } from '@inertiajs/react';
import { useEffect, useState } from 'react';
import LoginAsBanner from '@/components/LoginAsBanner';
import Logo from '@/components/Logo';
import { say, t } from '@/lib/lang';
import { useBrand } from '@/lib/useBrand';
import type { Brand, SharedProps } from '@/types';

function useShared() {
    const page = usePage<Partial<SharedProps>>();

    return { path: page.url.split('?')[0], user: page.props.auth?.user ?? null, site: page.props.site };
}

const sections = [
    { href: '/jobs', label: t('Job circulars') },
    { href: '/#account', label: t('What’s inside') },
    { href: '/try-lab', label: t('3D lab') },
    { href: '/for-parents', label: t('For parents') },
    { href: '/for-teachers', label: t('For teachers') },
];

/** Whether the page is scrolled down, which makes the menu narrow on computers. See .site-bar in app.css. */
function useScrolled() {
    const [scrolled, setScrolled] = useState(false);
    useEffect(() => {
        const read = () => setScrolled(window.scrollY > 50);
        read();
        window.addEventListener('scroll', read, { passive: true });
        return () => window.removeEventListener('scroll', read);
    }, []);

    return scrolled;
}

/**
 * The public site header, the same on every page a visitor opens: on a green band, or on the front page's stage.
 * resources/views/learn/layout.html draws this header and the footer again for the pages search engines read.
 */
export function SiteHeader({ onStage = false }: { onStage?: boolean }) {
    const { path, user, site } = useShared();
    const shown = sections.filter(
        (s) => (s.href !== '/try-lab' || site?.lab) && (s.href !== '/jobs' || site?.circulars),
    );
    const narrow = useScrolled();
    const ink = onStage ? 'text-stage-ink' : 'text-band-ink';
    const quiet = onStage ? 'text-stage-mute hover:text-stage-ink' : 'text-band-mute hover:text-band-ink';
    const wash = onStage ? 'hover:bg-stage-ink/10' : 'hover:bg-white/10';
    const button = onStage ? 'btn bg-stage-ink text-stage hover:brightness-125' : 'btn-paper';

    return (
        <>
            <LoginAsBanner />
            <header
                data-narrow={narrow || undefined}
                className={`site-header relative z-10 print:hidden ${onStage ? `${narrow ? 'bg-stage' : 'bg-transparent'} text-stage-ink` : 'bg-band text-band-ink'}`}
            >
                <div className="site-bar mx-auto flex max-w-6xl items-center justify-between gap-2 px-5 py-5 sm:gap-4 sm:px-8">
                    <Link
                        href="/"
                        aria-label={t('Prostuti home')}
                        className="rounded-lg focus-visible:outline-2 focus-visible:outline-current"
                    >
                        <Logo onBand={!onStage} />
                    </Link>
                    <nav
                        aria-label={t('Sections')}
                        className="site-bar-more hidden items-center gap-3 text-[13px] font-medium whitespace-nowrap xl:gap-7 xl:text-sm lg:flex"
                    >
                        {shown.map((s) => (
                            <a key={s.href} href={s.href} className={`transition ${quiet}`}>
                                {s.label}
                            </a>
                        ))}
                    </nav>
                    {!path.startsWith('/staff') && (
                        <LanguageSwitch inHeader onBand={!onStage} className="site-bar-more ml-auto lg:ml-0" />
                    )}
                    {user ? (
                        <div className="flex items-center gap-2">
                            <button
                                type="button"
                                onClick={() => router.post('/logout')}
                                className={`hidden rounded-xl px-3 py-2 text-sm font-semibold whitespace-nowrap transition sm:block ${ink} ${wash}`}
                            >
                                {t('Sign out')}
                            </button>
                            <Link href="/dashboard" className={button}>
                                {t('Dashboard')}
                            </Link>
                        </div>
                    ) : (
                        <div className="flex items-center gap-2">
                            <Link
                                href="/login"
                                className={`rounded-xl px-1.5 py-2 text-sm font-semibold whitespace-nowrap transition sm:px-3 ${ink} ${wash} ${onStage ? 'max-sm:bg-stage/85' : ''}`}
                            >
                                {t('Sign in')}
                            </Link>
                            <Link href="/register" className={`max-sm:hidden ${button}`}>
                                {t('Create account')}
                            </Link>
                        </div>
                    )}
                </div>
            </header>
        </>
    );
}

function SiteDetails({ brand }: { brand: Brand }) {
    const pages = [
        ['Facebook', brand.facebook],
        ['YouTube', brand.youtube],
    ].filter(([, href]) => href);

    return (
        <>
            {brand.address && <p className="mt-2 max-w-xs text-sm">{brand.address}</p>}
            {pages.length > 0 && (
                <p className="mt-2 flex gap-4 text-sm">
                    {pages.map(([name, href]) => (
                        <a key={name} href={href} rel="noopener" target="_blank" className="hover:text-band-ink">
                            {name}
                        </a>
                    ))}
                </p>
            )}
        </>
    );
}

/** The public site footer: links, support contacts and the year. */
export function SiteFooter() {
    const { user, site } = useShared();
    const brand = useBrand();
    const link = 'hover:text-band-ink';

    return (
        <footer className="bg-band-deep text-band-mute print:hidden">
            <div className="mx-auto flex max-w-6xl flex-col gap-8 px-5 py-12 sm:px-8 md:flex-row md:items-start md:justify-between">
                <div>
                    <Logo onBand className="text-band-ink" />
                    <p className="mt-3 max-w-xs text-sm">{say(brand.tagline_en, brand.tagline_bn)}</p>
                    <SiteDetails brand={brand} />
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
                    {site?.lab && (
                        <Link href="/try-lab" className={link}>
                            {t('3D lab')}
                        </Link>
                    )}
                    {site?.learn && (
                        <a href="/learn" className={link}>
                            {t('Free MCQs by chapter')}
                        </a>
                    )}
                    {site?.circulars && (
                        <a href="/circulars" className={link}>
                            {t('Circulars')}
                        </a>
                    )}
                    {site?.circulars && (
                        <a href="/jobs" className={link}>
                            {t('Job circulars')}
                        </a>
                    )}
                    <a href="/guides" className={link}>
                        {t('Exam guides')}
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
                    <a href="/about" className={link}>
                        {t('About us')}
                    </a>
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
