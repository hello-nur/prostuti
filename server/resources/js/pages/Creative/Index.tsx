import { Link } from '@inertiajs/react';
import { FilterSelect } from '@/components/FilterBar';
import Pager from '@/components/Pager';
import StudyCardView from '@/components/StudyCardView';
import EmptyState from '@/components/EmptyState';
import AppLayout from '@/layouts/AppLayout';
import type { Chapter, Paginated, StudyCard, Subject } from '@/types';

interface Filters {
    subject: string;
    chapter: number;
    board: string;
    year: number;
}

export default function Index({
    questions,
    subjects,
    chapters,
    filters,
}: {
    questions: Paginated<StudyCard>;
    subjects: Subject[];
    chapters: Chapter[] | null;
    filters: Filters;
}) {
    const query = { subject: filters.subject, chapter: filters.chapter };

    return (
        <AppLayout title="Creative questions">
            <div className="flex flex-wrap items-end justify-between gap-3">
                <div>
                    <h1 className="text-2xl font-bold">Creative questions (CQ)</h1>
                    <p className="mt-1 text-sm text-mute">
                        Write your answer on paper first, then compare it with the model answer of each part, or send it
                        to be marked.
                    </p>
                </div>
                <button className="btn-soft py-2 print:hidden" onClick={() => window.print()}>
                    Print or save as PDF
                </button>
            </div>

            <div className="mt-4 grid gap-3 sm:grid-cols-2 print:hidden">
                <FilterSelect label="Subject" name="subject" value={filters.subject} path="/creative" filters={query}>
                    <option value="">All subjects</option>
                    {subjects.map((s) => (
                        <option key={s.id} value={s.slug}>
                            {s.name_en}
                        </option>
                    ))}
                </FilterSelect>
                {chapters && chapters.length > 0 && (
                    <FilterSelect
                        label="Chapter"
                        name="chapter"
                        value={filters.chapter}
                        path="/creative"
                        filters={query}
                    >
                        <option value="">All chapters</option>
                        {chapters.map((c) => (
                            <option key={c.id} value={c.number}>
                                {c.number}. {c.name}
                            </option>
                        ))}
                    </FilterSelect>
                )}
            </div>

            {questions.data.length === 0 ? (
                <EmptyState
                    icon="pen"
                    text="No creative questions here yet. Try another subject or chapter."
                    bn="এখানে এখনো সৃজনশীল প্রশ্ন নেই। অন্য বিষয় বা অধ্যায় দেখো।"
                    href="/dashboard#subjects"
                    action="Practise a chapter · অনুশীলন করো"
                />
            ) : (
                <div className="mt-6 space-y-4">
                    {questions.data.map((q, i) => (
                        <StudyCardView key={q.id} card={q} number={(questions.current_page - 1) * 10 + i + 1}>
                            <Link
                                href={`/creative/${q.id}/answer`}
                                className="text-sm font-medium text-pri hover:underline"
                            >
                                Write my answer, AI marks it · উত্তর লেখো
                            </Link>
                        </StudyCardView>
                    ))}
                </div>
            )}
            <Pager page={questions} />
        </AppLayout>
    );
}
