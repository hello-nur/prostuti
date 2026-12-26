import { Link, usePage } from '@inertiajs/react';
import { useEffect, useState } from 'react';
import AppLayout from '@/layouts/AppLayout';
import { language, t } from '@/lib/lang';
import type { HelpArticle, SharedProps } from '@/types';

export default function Help({ articles }: { articles: HelpArticle[] }) {
    const { auth, site } = usePage<SharedProps>().props;
    const [open, setOpen] = useState<number | null>(null);
    const [bangla, setBangla] = useState(language === 'bn');
    const [query, setQuery] = useState('');
    // A "?" link on another page opens its article here: /help#daily-dose.
    useEffect(() => {
        const slug = decodeURIComponent(window.location.hash.slice(1));
        const linked = articles.find((a) => a.slug === slug);
        if (!linked) return;
        setOpen(linked.id);
        requestAnimationFrame(() => document.getElementById(slug)?.scrollIntoView({ block: 'start' }));
    }, [articles]);
    const words = query.trim().toLowerCase();
    const shown = words
        ? articles.filter((a) =>
              [a.title_en, a.title_bn, a.body_en, a.body_bn].some((text) => text.toLowerCase().includes(words)),
          )
        : articles;
    const categories = [...new Set(shown.map((a) => a.category))];

    return (
        <AppLayout title={t('Help')}>
            <div className="flex flex-wrap items-end justify-between gap-3">
                <div>
                    <h1 className="text-2xl font-bold">{t('Help')}</h1>
                    <p className="mt-1 text-sm text-mute">{t('Answers to common questions.')}</p>
                </div>
                <button className="btn-soft py-1.5" onClick={() => setBangla(!bangla)}>
                    {bangla ? 'English' : 'বাংলা'}
                </button>
            </div>

            {articles.length > 0 && (
                <input
                    type="search"
                    className="field mt-4"
                    value={query}
                    onChange={(e) => setQuery(e.target.value)}
                    placeholder={t('Search help')}
                    aria-label={t('Search help')}
                />
            )}

            {articles.length === 0 && (
                <p className="card mt-6 p-6 text-center text-mute">{t('No help articles yet.')}</p>
            )}
            {articles.length > 0 && shown.length === 0 && (
                <p className="card mt-6 p-6 text-center text-mute">{t('No article matches. Try another word.')}</p>
            )}

            {categories.map((category) => (
                <section key={category} className="mt-6">
                    <h2 className="text-sm font-semibold tracking-wide text-mute uppercase">
                        {half(category, bangla)}
                    </h2>
                    <ul className="card mt-2 divide-y divide-line">
                        {articles
                            .filter((a) => shown.includes(a) && a.category === category)
                            .map((a) => (
                                <li key={a.id} id={a.slug} className="scroll-mt-20">
                                    <button
                                        className="flex min-h-12 w-full items-center gap-3 p-4 text-left font-medium"
                                        aria-expanded={open === a.id}
                                        onClick={() => setOpen(open === a.id ? null : a.id)}
                                    >
                                        <span className="flex-1">{bangla ? a.title_bn : a.title_en}</span>
                                        <span className="text-mute">{open === a.id ? '−' : '+'}</span>
                                    </button>
                                    {(open === a.id || words !== '') && (
                                        <p className="px-4 pb-4 text-sm whitespace-pre-line">
                                            {bangla ? a.body_bn : a.body_en}
                                        </p>
                                    )}
                                </li>
                            ))}
                    </ul>
                </section>
            ))}

            {(site.support_form || (!auth.user && site.contact_form)) && (
                <div className="card mt-8 p-5">
                    <p className="font-semibold">{t('Still stuck?')}</p>
                    <p className="mt-1 text-sm text-mute">{t('Tell us what went wrong and we will reply.')}</p>
                    <div className="mt-3 flex flex-wrap gap-2">
                        {site.support_form && (
                            <Link href="/support" className="btn-pri">
                                {t('Report a problem')}
                            </Link>
                        )}
                        {!auth.user && site.contact_form && (
                            <Link href="/contact" className="btn-soft">
                                {t('I can’t sign in')}
                            </Link>
                        )}
                    </div>
                </div>
            )}
        </AppLayout>
    );
}

/** half shows one side of a category written "English · বাংলা"; a category written in one language shows as it is. */
function half(category: string, bangla: boolean): string {
    const [en, bn] = category.split(' · ');
    return bn ? (bangla ? bn : en) : category;
}
