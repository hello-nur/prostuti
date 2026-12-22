import { Link, router, usePage } from '@inertiajs/react';
import { type ReactNode, useEffect, useState } from 'react';
import AIText from '@/components/AIText';
import { dateLocale, say, t } from '@/lib/lang';
import Icon from '@/components/Icon';
import MathText from '@/components/MathText';
import Pager from '@/components/Pager';
import AppLayout from '@/layouts/AppLayout';
import type { Paginated, SharedProps } from '@/types';

interface SavedAnswer {
    id: number;
    chat_uuid: string;
    chat_title: string;
    subject: string | null;
    question: string | null;
    answer: string;
    created_at: string;
}

interface Filters {
    search: string;
    subject: string;
}

const day = (iso: string) =>
    new Date(iso).toLocaleDateString(dateLocale, { day: 'numeric', month: 'short', year: 'numeric' });

export default function Saved({
    answers: given,
    filters = { search: '', subject: '' },
    subjects = [],
}: {
    // A server started before search was added sends a plain list and no filters; the page still shows it.
    answers: Paginated<SavedAnswer> | SavedAnswer[];
    filters?: Filters;
    subjects?: { slug: string; name_en: string; name_bn: string }[];
}) {
    const user = usePage<SharedProps>().props.auth.user!;
    const [search, setSearch] = useState(filters.search ?? '');
    const [open, setOpen] = useState<number[]>([]);
    const [printing, setPrinting] = useState<'all' | number | null>(null);
    const answers: Paginated<SavedAnswer> = Array.isArray(given)
        ? { data: given, current_page: 1, last_page: 1, total: given.length, next_page_url: null, prev_page_url: null }
        : given;
    const rows = answers.data;
    const filtered = !!filters.search || !!filters.subject;
    const allOpen = rows.length > 0 && rows.every((a) => open.includes(a.id));
    const subjectName = (slug: string | null) => {
        const subject = subjects?.find((s) => s.slug === slug);
        return subject ? say(subject.name_en, subject.name_bn) : t('General');
    };

    useEffect(() => {
        if (printing === null) return;
        const done = () => setPrinting(null);
        window.addEventListener('afterprint', done);
        const id = window.setTimeout(() => window.print(), 50);
        return () => {
            window.clearTimeout(id);
            window.removeEventListener('afterprint', done);
        };
    }, [printing]);

    const apply = (change: Partial<Filters>) => {
        const next = { ...filters, search, ...change };
        router.get(
            '/tutor/saved',
            { search: next.search || undefined, subject: next.subject || undefined },
            { preserveState: true, preserveScroll: true, replace: true },
        );
    };

    const toggle = (id: number) => setOpen((ids) => (ids.includes(id) ? ids.filter((x) => x !== id) : [...ids, id]));

    const unsave = (a: SavedAnswer) => {
        if (!window.confirm(t('Remove this answer from your saved answers? It stays in its chat.'))) return;
        router.put(`/tutor/messages/${a.id}`, { bookmarked: false }, { preserveScroll: true, preserveState: true });
    };

    return (
        <AppLayout title={t('Saved answers · AI tutor')}>
            <div className="mx-auto max-w-4xl">
                <Link href="/tutor" className="text-sm text-pri hover:underline print:hidden">
                    {t('← Back to the AI tutor')}
                </Link>
                <div className="mt-2 flex flex-wrap items-end justify-between gap-3">
                    <div>
                        <h1 className="text-2xl font-bold">{t('Saved answers')}</h1>
                        <p className="mt-1 text-sm text-mute print:text-black">
                            <span className="hidden print:inline">
                                {t('Prostuti · {0} · {1}', user.name, day(new Date().toISOString()))}
                            </span>
                            <span className="print:hidden">
                                {t('Tutor answers you saved. Tap a question to read its answer.')}
                            </span>
                        </p>
                    </div>
                    {rows.length > 0 && (
                        <div className="flex flex-wrap gap-2 print:hidden">
                            <button
                                type="button"
                                className="btn-soft"
                                onClick={() => setOpen(allOpen ? [] : rows.map((a) => a.id))}
                            >
                                {allOpen ? t('Collapse all') : t('Expand all')}
                            </button>
                            <button type="button" className="btn-soft" onClick={() => setPrinting('all')}>
                                <Icon name="upload" className="size-4 rotate-180" />
                                {t('Save page as PDF')}
                            </button>
                        </div>
                    )}
                </div>

                <div className="mt-4 flex flex-wrap gap-2 print:hidden">
                    <form
                        className="min-w-56 flex-1"
                        onSubmit={(e) => {
                            e.preventDefault();
                            apply({});
                        }}
                    >
                        <label className="relative block">
                            <span className="sr-only">{t('Search saved answers')}</span>
                            <Icon
                                name="search"
                                className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-mute"
                            />
                            <input
                                className="field pl-9"
                                type="search"
                                placeholder={t('Search questions, answers or chat names… (press Enter)')}
                                value={search}
                                onChange={(e) => setSearch(e.target.value)}
                            />
                        </label>
                    </form>
                    {subjects.length > 0 && (
                        <select
                            className="field w-auto"
                            aria-label={t('Filter by subject')}
                            value={filters.subject ?? ''}
                            onChange={(e) => apply({ subject: e.target.value })}
                        >
                            <option value="">{t('All subjects')}</option>
                            {subjects.map((s) => (
                                <option key={s.slug} value={s.slug}>
                                    {say(s.name_en, s.name_bn)}
                                </option>
                            ))}
                        </select>
                    )}
                    {filtered && (
                        <button
                            type="button"
                            className="btn-soft"
                            onClick={() => {
                                setSearch('');
                                apply({ search: '', subject: '' });
                            }}
                        >
                            {t('Clear')}
                        </button>
                    )}
                </div>

                {rows.length === 0 ? (
                    <div className="card mt-6 p-8 text-center">
                        <Icon name={filtered ? 'search' : 'bookmark'} className="mx-auto size-8 text-pri" />
                        <p className="mt-2 font-semibold">
                            {filtered ? t('Nothing matches your search') : t('No saved answers yet')}
                        </p>
                        <p className="mt-1 text-sm text-mute">
                            {filtered
                                ? t('Try other words, or clear the search.')
                                : t('In a tutor chat, press “Save” under an answer to keep it here.')}
                        </p>
                    </div>
                ) : (
                    <>
                        <p className="mt-4 text-sm text-mute print:hidden">
                            {t(
                                '{0} saved answer{1}{2}',
                                answers.total,
                                answers.total === 1 ? '' : 's',
                                filtered ? t('found') : '',
                            )}
                        </p>
                        <div className="card mt-2 overflow-hidden print:border-0">
                            <div
                                className="hidden grid-cols-[minmax(0,1fr)_11rem_7rem_6.5rem] gap-3 border-b border-line px-4 py-2 text-xs font-medium tracking-wide text-mute uppercase md:grid print:hidden"
                                aria-hidden="true"
                            >
                                <span>{t('Question')}</span>
                                <span>{t('Chat')}</span>
                                <span>{t('Saved')}</span>
                                <span className="text-right">{t('Actions')}</span>
                            </div>
                            <ul className="divide-y divide-line">
                                {rows.map((a) => {
                                    const expanded = open.includes(a.id);
                                    const inPrint = printing === null || printing === 'all' || printing === a.id;
                                    return (
                                        <li
                                            key={a.id}
                                            className={`print:break-inside-avoid ${inPrint ? '' : 'print:hidden'}`}
                                        >
                                            <div className="grid grid-cols-[minmax(0,1fr)_auto] items-center gap-3 px-4 py-3 md:grid-cols-[minmax(0,1fr)_11rem_7rem_6.5rem]">
                                                <button
                                                    type="button"
                                                    className="flex min-w-0 items-start gap-2 text-left"
                                                    aria-expanded={expanded}
                                                    aria-controls={`answer-${a.id}`}
                                                    onClick={() => toggle(a.id)}
                                                >
                                                    <Icon
                                                        name="chevron"
                                                        className={`mt-0.5 size-4 shrink-0 text-mute transition-transform print:hidden ${expanded ? '' : '-rotate-90'}`}
                                                    />
                                                    <span className="min-w-0">
                                                        <span
                                                            className={`block font-medium ${expanded ? '' : 'line-clamp-2'} print:line-clamp-none`}
                                                        >
                                                            {a.question ? <MathText text={a.question} /> : a.chat_title}
                                                        </span>
                                                        <span className="mt-0.5 block text-xs text-mute md:hidden">
                                                            {a.chat_title} · {day(a.created_at)}
                                                        </span>
                                                    </span>
                                                </button>
                                                <span className="hidden min-w-0 text-sm md:block">
                                                    <Link
                                                        href={`/tutor?chat=${a.chat_uuid}`}
                                                        className="block truncate text-pri hover:underline"
                                                        title={a.chat_title}
                                                    >
                                                        {a.chat_title}
                                                    </Link>
                                                    <span className="block truncate text-xs text-mute">
                                                        {subjectName(a.subject)}
                                                    </span>
                                                </span>
                                                <span className="hidden text-sm text-mute md:block">
                                                    {day(a.created_at)}
                                                </span>
                                                <span className="flex justify-end gap-1 print:hidden">
                                                    <RowAction
                                                        label={t('Save as PDF')}
                                                        onClick={() => setPrinting(a.id)}
                                                    >
                                                        <Icon name="upload" className="size-4 rotate-180" />
                                                    </RowAction>
                                                    <RowAction label={t('Unsave')} onClick={() => unsave(a)} danger>
                                                        <Icon name="bookmark" className="size-4 fill-current" />
                                                    </RowAction>
                                                </span>
                                            </div>
                                            <div
                                                id={`answer-${a.id}`}
                                                className={`${expanded ? 'block' : 'hidden'} border-t border-line bg-bg/40 px-4 py-4 text-sm leading-relaxed md:pl-10 print:block print:border-0 print:bg-transparent print:pl-4`}
                                            >
                                                <AIText text={a.answer} />
                                                <div className="mt-3 flex flex-wrap gap-2 print:hidden">
                                                    <Link
                                                        href={`/tutor?chat=${a.chat_uuid}`}
                                                        className="btn-soft py-1.5"
                                                    >
                                                        <Icon name="chat" className="size-4" />
                                                        {t('Open chat')}
                                                    </Link>
                                                    <button
                                                        type="button"
                                                        className="btn-soft py-1.5 text-bad"
                                                        onClick={() => unsave(a)}
                                                    >
                                                        <Icon name="bookmark" className="size-4" />
                                                        {t('Unsave')}
                                                    </button>
                                                </div>
                                            </div>
                                        </li>
                                    );
                                })}
                            </ul>
                        </div>
                        <Pager page={answers} />
                    </>
                )}

                <p className="mt-6 hidden border-t border-black pt-2 text-xs print:block">
                    {t('Made with Prostuti. AI answers may contain mistakes — check with your textbook.')}
                </p>
            </div>
        </AppLayout>
    );
}

function RowAction({
    label,
    onClick,
    danger = false,
    children,
}: {
    label: string;
    onClick: () => void;
    danger?: boolean;
    children: ReactNode;
}) {
    return (
        <button
            type="button"
            className={`grid size-9 place-items-center rounded-lg hover:bg-line/60 ${danger ? 'text-warn hover:text-bad' : 'text-mute hover:text-ink'}`}
            aria-label={label}
            title={label}
            onClick={onClick}
        >
            {children}
        </button>
    );
}
