import { Link } from '@inertiajs/react';
import Pager from '@/components/Pager';
import { dateLocale, t } from '@/lib/lang';
import EmptyState from '@/components/EmptyState';
import AppLayout from '@/layouts/AppLayout';
import type { Notice, Paginated } from '@/types';

export default function Notices({ notices, seen_at }: { notices: Paginated<Notice>; seen_at: string | null }) {
    const isNew = (n: Notice) => !!n.published_at && (!seen_at || Date.parse(n.published_at) > Date.parse(seen_at));

    return (
        <AppLayout title={t('Notices')}>
            <h1 className="text-2xl font-bold">{t('Notices')}</h1>
            <p className="mt-1 text-sm text-mute">{t('Exam dates, results and changes to the routine.')}</p>
            <Link href="/official" className="mt-2 inline-block text-sm font-medium text-pri hover:underline">
                {t('Board notices and routines')} →
            </Link>

            {notices.data.length === 0 ? (
                <EmptyState
                    icon="megaphone"
                    text={t('No notices yet. Exam dates and announcements will show here.')}
                    href="/dashboard"
                    action={t('Go to Home')}
                />
            ) : (
                <ul className="mt-6 space-y-3">
                    {notices.data.map((n) => (
                        <li key={n.id} className={`card p-5 ${n.pinned ? 'border-pri' : ''}`}>
                            <div className="flex flex-wrap items-center gap-2 text-xs text-mute">
                                {n.pinned && <span className="chip bg-pri-soft text-pri">{t('Pinned')}</span>}
                                {isNew(n) && <span className="chip bg-bad-soft text-bad">{t('New')}</span>}
                                {n.published_at && (
                                    <time dateTime={n.published_at}>
                                        {new Date(n.published_at).toLocaleDateString(dateLocale, {
                                            day: 'numeric',
                                            month: 'long',
                                            year: 'numeric',
                                        })}
                                    </time>
                                )}
                            </div>
                            <h2 className="mt-2 font-semibold">{n.title}</h2>
                            <p className="mt-1 whitespace-pre-line text-sm">{n.body}</p>
                            {n.link &&
                                (n.link.startsWith('/') ? (
                                    <Link href={n.link} className="mt-3 inline-block text-sm font-medium text-pri">
                                        {t('Open →')}
                                    </Link>
                                ) : (
                                    <a
                                        href={n.link}
                                        target="_blank"
                                        rel="noopener noreferrer"
                                        className="mt-3 inline-block text-sm font-medium text-pri"
                                    >
                                        {t('Official page ↗')}
                                    </a>
                                ))}
                        </li>
                    ))}
                </ul>
            )}
            <Pager page={notices} />
        </AppLayout>
    );
}
