import { place } from '@/lang/places';
import { FilterSelect } from '@/components/FilterBar';
import { say, t } from '@/lib/lang';
import Pager from '@/components/Pager';
import StudyCardView from '@/components/StudyCardView';
import EmptyState from '@/components/EmptyState';
import AppLayout from '@/layouts/AppLayout';
import type { Paginated, StudyCard, Subject } from '@/types';

interface Filters {
    subject: string;
    chapter: number;
    board: string;
    year: number;
}

export default function Index({
    questions,
    subjects,
    filters,
    boards,
    years,
}: {
    questions: Paginated<StudyCard>;
    subjects: Subject[];
    filters: Filters;
    boards: string[];
    years: number[];
}) {
    const query = { ...filters };

    return (
        <AppLayout title={t('Board questions')}>
            <div className="flex flex-wrap items-end justify-between gap-3">
                <div>
                    <h1 className="text-2xl font-bold">{t('Past board questions')}</h1>
                    <p className="mt-1 text-sm text-mute">
                        {t('MCQs from earlier SSC, HSC and admission exams. {0} found.', questions.total)}
                    </p>
                </div>
                <button className="btn-soft py-2 print:hidden" onClick={() => window.print()}>
                    {t('Print or save as PDF')}
                </button>
            </div>

            <div className="mt-4 grid gap-3 sm:grid-cols-3 print:hidden">
                <FilterSelect label={t('Subject')} name="subject" value={filters.subject} path="/bank" filters={query}>
                    <option value="">{t('All subjects')}</option>
                    {subjects.map((s) => (
                        <option key={s.id} value={s.slug}>
                            {say(s.name_en, s.name_bn)}
                        </option>
                    ))}
                </FilterSelect>
                <FilterSelect label={t('Board')} name="board" value={filters.board} path="/bank" filters={query}>
                    <option value="">{t('All boards')}</option>
                    {boards.map((b) => (
                        <option key={b} value={b}>
                            {place(b)}
                        </option>
                    ))}
                </FilterSelect>
                <FilterSelect label={t('Year')} name="year" value={filters.year} path="/bank" filters={query}>
                    <option value="">{t('All years')}</option>
                    {years.map((y) => (
                        <option key={y}>{y}</option>
                    ))}
                </FilterSelect>
            </div>

            <section data-list>
                <Pager page={questions} className="mt-5" />
                {questions.data.length === 0 ? (
                    <EmptyState
                        icon="list"
                        text={t('No past questions here yet. Try another subject, board or year.')}
                        href="/dashboard#subjects"
                        action={t('Practise a chapter')}
                    />
                ) : (
                    <div className="mt-6 space-y-4">
                        {questions.data.map((q, i) => (
                            <StudyCardView key={q.id} card={q} number={(questions.current_page - 1) * 20 + i + 1} />
                        ))}
                    </div>
                )}
                <Pager page={questions} />
            </section>
        </AppLayout>
    );
}
