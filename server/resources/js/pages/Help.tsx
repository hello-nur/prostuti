import { Link, usePage } from '@inertiajs/react';
import { useState } from 'react';
import AppLayout from '@/layouts/AppLayout';
import { language, t } from '@/lib/lang';
import type { HelpArticle, SharedProps } from '@/types';

export default function Help({ articles }: { articles: HelpArticle[] }) {
    const { auth } = usePage<SharedProps>().props;
    const [open, setOpen] = useState<number | null>(null);
    const [bangla, setBangla] = useState(language === 'bn');
    const categories = [...new Set(articles.map((a) => a.category))];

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

            {articles.length === 0 && (
                <p className="card mt-6 p-6 text-center text-mute">{t('No help articles yet.')}</p>
            )}

            {categories.map((category) => (
                <section key={category} className="mt-6">
                    <h2 className="text-sm font-semibold tracking-wide text-mute uppercase">{category}</h2>
                    <ul className="card mt-2 divide-y divide-line">
                        {articles
                            .filter((a) => a.category === category)
                            .map((a) => (
                                <li key={a.id} id={a.slug}>
                                    <button
                                        className="flex w-full items-center gap-3 p-4 text-left font-medium"
                                        aria-expanded={open === a.id}
                                        onClick={() => setOpen(open === a.id ? null : a.id)}
                                    >
                                        <span className="flex-1">{bangla ? a.title_bn : a.title_en}</span>
                                        <span className="text-mute">{open === a.id ? '−' : '+'}</span>
                                    </button>
                                    {open === a.id && (
                                        <p className="px-4 pb-4 text-sm whitespace-pre-line">
                                            {bangla ? a.body_bn : a.body_en}
                                        </p>
                                    )}
                                </li>
                            ))}
                    </ul>
                </section>
            ))}

            <div className="card mt-8 p-5">
                <p className="font-semibold">{t('Still stuck?')}</p>
                <p className="mt-1 text-sm text-mute">{t('Tell us what went wrong and we will reply.')}</p>
                <Link href={auth.user ? '/support' : '/login'} className="btn-pri mt-3 inline-block">
                    {t('Report a problem')}
                </Link>
            </div>
        </AppLayout>
    );
}
