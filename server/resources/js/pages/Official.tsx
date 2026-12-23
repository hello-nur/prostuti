import { Link, router } from '@inertiajs/react';
import EmptyState from '@/components/EmptyState';
import Icon from '@/components/Icon';
import Pager from '@/components/Pager';
import PaperLinks from '@/components/PaperLinks';
import AppLayout from '@/layouts/AppLayout';
import { dateLocale, say, t } from '@/lib/lang';
import type { OfficialItem, OfficialKind, OfficialSource, Paginated, PaperLink } from '@/types';

interface Filters {
    kind: OfficialKind;
    source: number;
    levels: string;
}

const tabs: { kind: OfficialKind; label: () => string }[] = [
    { kind: 'notice', label: () => t('Notices') },
    { kind: 'routine', label: () => t('Exam routines') },
    { kind: 'question', label: () => t('Questions and answers') },
];

export default function Official({
    items,
    papers,
    counts,
    sources,
    filters,
    narrow,
}: {
    items: Paginated<OfficialItem>;
    papers: PaperLink[];
    counts: Record<OfficialKind, number>;
    sources: OfficialSource[];
    filters: Filters;
    /** Whether the student's class can narrow the list. */
    narrow: boolean;
}) {
    const open = (next: Partial<Filters>) => {
        const { kind, source, levels } = { ...filters, ...next };
        const query = Object.entries({ kind, source, levels }).filter(([, v]) => v);
        router.get('/official', Object.fromEntries(query), {
            preserveState: true,
            preserveScroll: true,
            replace: true,
        });
    };
    const all = filters.levels === 'all';

    return (
        <AppLayout title={t('Board notices and routines')}>
            <h1 className="text-2xl font-bold">{t('Board notices and routines')}</h1>
            <p className="mt-1 text-mute">
                {t(
                    'Collected from the education boards, NCTB and other study sites. Each one names its source and opens there.',
                )}
            </p>

            <div className="mt-5 flex flex-wrap gap-2" role="group" aria-label={t('What to show')}>
                {tabs.map(({ kind, label }) => (
                    <button
                        key={kind}
                        type="button"
                        className={`${filters.kind === kind ? 'btn-pri' : 'btn-soft'} px-4 py-2`}
                        aria-pressed={filters.kind === kind}
                        onClick={() => open({ kind })}
                    >
                        {label()} ({counts[kind]})
                    </button>
                ))}
            </div>

            <div className="mt-4 flex flex-wrap items-end justify-between gap-3">
                <label className="w-full text-sm sm:w-72">
                    <span className="label">{t('From')}</span>
                    <select
                        className="field"
                        value={filters.source || ''}
                        onChange={(e) => open({ source: Number(e.target.value) })}
                    >
                        <option value="">{t('Every site')}</option>
                        {sources
                            .filter((s) => s.collect)
                            .map((s) => (
                                <option key={s.id} value={s.id}>
                                    {say(s.name_en, s.name_bn)}
                                </option>
                            ))}
                    </select>
                </label>
                {narrow && (
                    <button
                        type="button"
                        className="py-2 text-sm font-medium text-pri hover:underline"
                        onClick={() => open({ levels: all ? '' : 'all' })}
                    >
                        {all ? t('Only my class') : t('Show every class')}
                    </button>
                )}
            </div>

            {filters.kind === 'question' && (
                <p className="mt-4 rounded-xl bg-pri-soft px-4 py-3 text-sm">
                    {t('The boards publish most question papers without answers.')}{' '}
                    <Link href="/papers" className="font-medium text-pri hover:underline">
                        {t('Papers with answers on Prostuti')} →
                    </Link>
                </p>
            )}

            {filters.kind === 'question' &&
                sources
                    .filter((s) => s.kind === 'question' && !s.collect)
                    .map((s) => (
                        <a
                            key={s.id}
                            href={s.url}
                            target="_blank"
                            rel="noopener noreferrer"
                            className="card mt-3 flex items-center justify-between gap-3 p-4 hover:border-pri"
                        >
                            <span className="font-semibold">{say(s.name_en, s.name_bn)}</span>
                            <span className="shrink-0 text-sm font-medium text-pri">{t('Open ↗')}</span>
                        </a>
                    ))}

            <PaperLinks papers={papers} />
            {papers.length > 0 && items.data.length > 0 && (
                <h2 className="mt-8 text-lg font-bold">{t('From the boards')}</h2>
            )}

            {items.data.length === 0 && papers.length === 0 && (
                <EmptyState
                    icon="list"
                    text={t('Nothing here yet. We look at the official sites every few hours.')}
                    href="/notices"
                    action={t('See our notices')}
                />
            )}
            {items.data.length > 0 && (
                <ul className="mt-4 grid gap-3">
                    {items.data.map((item) => (
                        <li key={item.id}>
                            <a
                                href={item.link}
                                target="_blank"
                                rel="noopener noreferrer"
                                className="card flex items-start gap-3 p-4 hover:border-pri"
                            >
                                <span className="min-w-0 flex-1">
                                    <span className="block leading-snug font-semibold break-words">{item.title}</span>
                                    <span className="mt-1 block text-sm text-mute">
                                        {item.source && say(item.source.name_en, item.source.name_bn)}
                                        {item.published_on &&
                                            ` · ${new Date(item.published_on).toLocaleDateString(dateLocale, {
                                                timeZone: 'UTC',
                                                day: 'numeric',
                                                month: 'long',
                                                year: 'numeric',
                                            })}`}
                                    </span>
                                </span>
                                <span className="shrink-0 text-sm font-medium text-pri">{t('Open ↗')}</span>
                            </a>
                        </li>
                    ))}
                </ul>
            )}
            <Pager page={items} />

            <section className="card mt-8 p-4">
                <h2 className="font-semibold">{t('Official sites')}</h2>
                <p className="mt-1 text-sm text-mute">
                    {t('We cannot collect from some of these sites. Open them to see everything.')}
                </p>
                <ul className="mt-3 flex flex-wrap gap-2">
                    {sources.map((s) => (
                        <li key={s.id}>
                            <a href={s.url} target="_blank" rel="noopener noreferrer" className="btn-soft py-2 text-sm">
                                {say(s.name_en, s.name_bn)} <Icon name="external" className="size-4" />
                            </a>
                        </li>
                    ))}
                </ul>
            </section>
        </AppLayout>
    );
}
