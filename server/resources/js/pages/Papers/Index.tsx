import { Link, router } from '@inertiajs/react';
import EmptyState from '@/components/EmptyState';
import { round } from '@/components/format';
import Icon from '@/components/Icon';
import PaperFinder from '@/components/PaperFinder';
import AppLayout from '@/layouts/AppLayout';
import { place } from '@/lang/places';
import { say, t } from '@/lib/lang';
import type { PaperLink, PastPaper, Subject } from '@/types';

interface Filters {
    exam: string;
    place: string;
    year: number;
    subject: string;
    groups: string;
    level: '' | 'ssc' | 'hsc';
}

export default function Index({
    links,
    link_subjects,
    papers,
    total,
    page,
    pages,
    filters,
    exams,
    places,
    years,
    subjects,
}: {
    links: PaperLink[];
    /** The English names of their subjects, in syllabus order. */
    link_subjects: string[];
    papers: PastPaper[];
    total: number;
    page: number;
    pages: number;
    filters: Filters;
    exams: { en: string; bn: string }[];
    places: string[];
    years: number[];
    subjects: Subject[];
}) {
    const { exam, place: from, year, subject, groups, level } = filters;
    const open = (next: Partial<Filters> & { page?: number }) => {
        const query = Object.entries({ exam, place: from, year, subject, groups, level, ...next }).filter(([, v]) => v);
        router.get('/papers', Object.fromEntries(query), { preserveState: true, preserveScroll: true, replace: true });
    };
    const narrowed = !!(exam || from || year || subject);
    const pick = (on: boolean) => `${on ? 'btn-pri' : 'btn-soft'} px-4 py-2`;

    return (
        <AppLayout title={t('Past papers')}>
            <h1 className="text-2xl font-bold">{t('Past papers')}</h1>
            <p className="mt-1 text-mute">
                {level
                    ? t('Choose your exam, a subject and a year.')
                    : t('Choose a paper, then read it, practise it, or sit it with a timer.')}
            </p>

            {level && (
                <PaperFinder links={links} order={link_subjects} level={level} onLevel={(l) => open({ level: l })} />
            )}

            {/* A student with board papers above sees this part only once there is something in it. */}
            {(!level || total > 0 || narrowed) && (
                <>
                    {level && <h2 className="mt-10 text-lg font-bold">{t('Papers to practise here')}</h2>}
                    {(exams.length > 0 || narrowed) && (
                        <section className="card mt-5 p-4" aria-label={t('Choose a paper')}>
                            <div className="flex flex-wrap gap-2" role="group" aria-label={t('Exam')}>
                                <button
                                    type="button"
                                    className={pick(!exam)}
                                    aria-pressed={!exam}
                                    onClick={() => open({ exam: '', place: '', year: 0, subject: '' })}
                                >
                                    {t('All exams')}
                                </button>
                                {exams.map((e) => (
                                    <button
                                        key={e.en}
                                        type="button"
                                        className={pick(exam === e.en)}
                                        aria-pressed={exam === e.en}
                                        onClick={() => open({ exam: e.en, place: '', year: 0, subject: '' })}
                                    >
                                        {say(e.en, e.bn)}
                                    </button>
                                ))}
                            </div>
                            <div className="mt-4 grid grid-cols-2 gap-3 sm:grid-cols-3">
                                <label className="col-span-2 text-sm sm:col-span-1">
                                    <span className="label">{t('Board or university')}</span>
                                    <select
                                        className="field"
                                        value={from}
                                        onChange={(e) => open({ place: e.target.value, year: 0, subject: '' })}
                                    >
                                        <option value="">{t('All')}</option>
                                        {places.map((p) => (
                                            <option key={p} value={p}>
                                                {place(p)}
                                            </option>
                                        ))}
                                    </select>
                                </label>
                                <label className="text-sm">
                                    <span className="label">{t('Year')}</span>
                                    <select
                                        className="field"
                                        value={year || ''}
                                        onChange={(e) => open({ year: Number(e.target.value), subject: '' })}
                                    >
                                        <option value="">{t('All years')}</option>
                                        {years.map((y) => (
                                            <option key={y}>{y}</option>
                                        ))}
                                    </select>
                                </label>
                                <label className="text-sm">
                                    <span className="label">{t('Subject')}</span>
                                    <select
                                        className="field"
                                        value={subject}
                                        onChange={(e) => open({ subject: e.target.value })}
                                    >
                                        <option value="">{t('All subjects')}</option>
                                        {subjects.map((s) => (
                                            <option key={s.id} value={s.slug}>
                                                {say(s.name_en, s.name_bn)}
                                            </option>
                                        ))}
                                    </select>
                                </label>
                            </div>
                        </section>
                    )}

                    <div className="mt-6 flex flex-wrap items-center justify-between gap-2">
                        <p className="text-sm text-mute" role="status">
                            {total === 1 ? t('1 paper') : t('{0} papers', total)}
                        </p>
                        <button
                            type="button"
                            className="text-sm font-medium text-pri hover:underline"
                            onClick={() =>
                                open({
                                    exam: '',
                                    place: '',
                                    year: 0,
                                    subject: '',
                                    groups: groups === 'all' ? '' : 'all',
                                })
                            }
                        >
                            {groups === 'all' ? t('Show my group only') : t('Show every group')}
                        </button>
                    </div>

                    {papers.length === 0 ? (
                        <EmptyState
                            icon="book"
                            text={
                                narrowed
                                    ? t('No paper matches these choices.')
                                    : t(
                                          'No past papers for your group yet. They will show here as soon as they are added.',
                                      )
                            }
                            href={narrowed ? '/papers' : '/tests/new'}
                            action={narrowed ? t('Show all papers') : t('Make your own mock test')}
                        />
                    ) : (
                        <ul className="mt-3 grid gap-3 sm:grid-cols-2">
                            {papers.map((p) => (
                                <li key={p.id}>
                                    <Link
                                        href={`/papers/${p.id}`}
                                        className="card flex h-full items-start gap-3 p-4 hover:border-pri"
                                    >
                                        <span className="grid min-w-14 shrink-0 place-items-center rounded-xl bg-pri-soft px-2 py-3 font-display text-lg font-bold text-pri tabular-nums">
                                            {p.year ?? <Icon name="book" />}
                                        </span>
                                        <span className="min-w-0 flex-1">
                                            <span className="block leading-snug font-semibold">
                                                {say(p.title_en, p.title_bn)}
                                            </span>
                                            <span className="mt-1 block text-sm text-mute">{sizeText(p)}</span>
                                            {p.best && (
                                                <span className="chip mt-2 inline-block bg-ok-soft text-ok">
                                                    {t('Your best: {0}', `${round(p.best.score)}/${p.best.total}`)}
                                                </span>
                                            )}
                                        </span>
                                    </Link>
                                </li>
                            ))}
                        </ul>
                    )}

                    {pages > 1 && (
                        <nav className="mt-5 flex items-center justify-between text-sm" aria-label={t('Pages')}>
                            <button
                                type="button"
                                className="btn-soft px-4 py-2"
                                disabled={page <= 1}
                                onClick={() => open({ page: page - 1 })}
                            >
                                {t('Previous')}
                            </button>
                            <span className="text-mute">{t('Page {0} of {1}', page, pages)}</span>
                            <button
                                type="button"
                                className="btn-soft px-4 py-2"
                                disabled={page >= pages}
                                onClick={() => open({ page: page + 1 })}
                            >
                                {t('Next')}
                            </button>
                        </nav>
                    )}
                </>
            )}
        </AppLayout>
    );
}

/** sizeText says how long a paper is, such as "25 MCQ · 8 written · 25 minutes". */
export function sizeText(p: PastPaper): string {
    return [
        p.counts.mcq > 0 && t('{0} MCQ', p.counts.mcq),
        p.counts.written > 0 && t('{0} written', p.counts.written),
        p.counts.mcq > 0 && t('{0} minutes', p.minutes),
    ]
        .filter(Boolean)
        .join(' · ');
}
