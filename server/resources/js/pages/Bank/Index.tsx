import { FilterSelect } from '@/components/FilterBar';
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
        <AppLayout title="Board questions">
            <div className="flex flex-wrap items-end justify-between gap-3">
                <div>
                    <h1 className="text-2xl font-bold">Past board questions</h1>
                    <p className="mt-1 text-sm text-mute">
                        MCQs from earlier SSC, HSC and admission exams. {questions.total} found.
                    </p>
                </div>
                <button className="btn-soft py-2 print:hidden" onClick={() => window.print()}>
                    Print or save as PDF
                </button>
            </div>

            <div className="mt-4 grid gap-3 sm:grid-cols-3 print:hidden">
                <FilterSelect label="Subject" name="subject" value={filters.subject} path="/bank" filters={query}>
                    <option value="">All subjects</option>
                    {subjects.map((s) => (
                        <option key={s.id} value={s.slug}>
                            {s.name_en}
                        </option>
                    ))}
                </FilterSelect>
                <FilterSelect label="Board" name="board" value={filters.board} path="/bank" filters={query}>
                    <option value="">All boards</option>
                    {boards.map((b) => (
                        <option key={b}>{b}</option>
                    ))}
                </FilterSelect>
                <FilterSelect label="Year" name="year" value={filters.year} path="/bank" filters={query}>
                    <option value="">All years</option>
                    {years.map((y) => (
                        <option key={y}>{y}</option>
                    ))}
                </FilterSelect>
            </div>

            {questions.data.length === 0 ? (
                <EmptyState
                    icon="list"
                    text="No past questions here yet. Try another subject, board or year."
                    bn="এখানে এখনো বোর্ড প্রশ্ন নেই। অন্য বিষয়, বোর্ড বা সাল দেখো।"
                    href="/dashboard#subjects"
                    action="Practise a chapter · অনুশীলন করো"
                />
            ) : (
                <div className="mt-6 space-y-4">
                    {questions.data.map((q, i) => (
                        <StudyCardView key={q.id} card={q} number={(questions.current_page - 1) * 20 + i + 1} />
                    ))}
                </div>
            )}
            <Pager page={questions} />
        </AppLayout>
    );
}
