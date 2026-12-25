import { Link, router, useRemember } from '@inertiajs/react';
import { useState } from 'react';
import { FilterSelect } from '@/components/FilterBar';
import { say, t } from '@/lib/lang';
import Pager from '@/components/Pager';
import PracticeNote from '@/components/PracticeNote';
import {
    type ListedQuestion,
    MarkStrip,
    QuestionDrawer,
    QuestionListButton,
    QuestionSide,
    QuestionSteps,
} from '@/components/QuestionList';
import ReportDialog from '@/components/ReportDialog';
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

interface WrittenResult {
    answer_id: number;
    status: string;
    marks: number;
    out_of: number;
}

export default function Index({
    questions,
    subjects,
    chapters,
    filters,
    results,
    per_page,
    reasons,
}: {
    questions: Paginated<StudyCard>;
    subjects: Subject[];
    chapters: Chapter[] | null;
    filters: Filters;
    results: Record<number, WrittenResult>;
    per_page: number;
    reasons: string[];
}) {
    const query = { subject: filters.subject, chapter: filters.chapter };
    // Kept with the page in the browser's history, so Back from writing an answer returns to the same question.
    const [currentId, setCurrentId] = useRemember<number | null>(null, 'creative-question');
    const [listOpen, setListOpen] = useState(false);
    const [reporting, setReporting] = useState<number | null>(null);
    const cards = questions.data;
    const at = Math.max(
        0,
        cards.findIndex((q) => q.id === currentId),
    );
    const before = (questions.current_page - 1) * per_page;
    const list = cards.map((q, i): ListedQuestion => {
        const result = results[q.id];
        return {
            id: q.id,
            number: before + i + 1,
            stem: q.stem,
            mark: result ? 'answered' : 'open',
            bookmark_id: q.bookmark_id,
            note:
                result &&
                (result.status === 'marked' ? t('You got {0} of {1}', result.marks, result.out_of) : t('Being marked')),
        };
    });
    const goTo = (id: number) => {
        setListOpen(false);
        setCurrentId(id);
        setTimeout(() => {
            const card = document.getElementById(`question-${id}`);
            if (card && card.getBoundingClientRect().top < 0) card.scrollIntoView();
        });
    };
    const visit = (url: string | null) => (url ? () => router.visit(url) : undefined);
    const listProps = {
        questions: list,
        current: cards[at]?.id,
        onPick: goTo,
        graded: false,
        footer: questions.last_page > 1 ? <Pager page={questions} /> : undefined,
    };

    return (
        <AppLayout title={t('Creative questions')} wide>
            <div className="flex flex-wrap items-end justify-between gap-3">
                <div>
                    <h1 className="text-2xl font-bold">{t('Creative questions (CQ)')}</h1>
                    <p className="mt-1 text-sm text-mute">
                        {t(
                            'Write your answer on paper first, then compare it with the model answer of each part, or send it to be marked.',
                        )}
                    </p>
                    <PracticeNote />
                </div>
                <button className="btn-soft py-2 print:hidden" onClick={() => window.print()}>
                    {t('Print or save as PDF')}
                </button>
            </div>

            <div className="mt-4 grid grid-cols-2 gap-3 *:min-w-0 print:hidden">
                <FilterSelect
                    label={t('Subject')}
                    name="subject"
                    value={filters.subject}
                    path="/creative"
                    filters={query}
                >
                    <option value="">{t('All subjects')}</option>
                    {subjects.map((s) => (
                        <option key={s.id} value={s.slug}>
                            {say(s.name_en, s.name_bn)}
                        </option>
                    ))}
                </FilterSelect>
                {chapters && chapters.length > 0 && (
                    <FilterSelect
                        label={t('Chapter')}
                        name="chapter"
                        value={filters.chapter}
                        path="/creative"
                        filters={query}
                    >
                        <option value="">{t('All chapters')}</option>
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
                    text={t('No creative questions here yet. Try another subject or chapter.')}
                    href="/dashboard#subjects"
                    action={t('Practise a chapter')}
                />
            ) : (
                <div className="mt-6 gap-6 lg:grid lg:grid-cols-[minmax(0,1fr)_20rem] print:block">
                    <div className="min-w-0">
                        <div className="mb-3 flex items-center gap-3 print:hidden">
                            <p className="shrink-0 text-sm text-mute" aria-live="polite">
                                {t('Question {0} of {1}', before + at + 1, questions.total)}
                            </p>
                            <MarkStrip questions={list} current={cards[at]?.id} />
                            <QuestionListButton className="lg:hidden" onClick={() => setListOpen(true)} />
                        </div>
                        {cards.map((q, i) => (
                            <div
                                key={q.id}
                                id={`question-${q.id}`}
                                className={`scroll-mt-20 ${i === at ? '' : 'hidden print:mt-4 print:block'}`}
                            >
                                <StudyCardView card={q} number={before + i + 1} onReport={() => setReporting(i)}>
                                    <Link href={`/creative/${q.id}/answer`} className="btn-pri">
                                        {t('Write my answer, AI marks it')}
                                    </Link>
                                    {results[q.id] && (
                                        <Link
                                            href={`/cq-answers/${results[q.id].answer_id}`}
                                            className="text-sm font-semibold text-pri hover:underline"
                                        >
                                            {t('See my marks')}
                                        </Link>
                                    )}
                                </StudyCardView>
                            </div>
                        ))}
                        <QuestionSteps
                            onPrevious={at > 0 ? () => goTo(cards[at - 1].id) : visit(questions.prev_page_url)}
                            onNext={
                                at < cards.length - 1 ? () => goTo(cards[at + 1].id) : visit(questions.next_page_url)
                            }
                            next={
                                at === cards.length - 1 && questions.next_page_url
                                    ? t('Next questions')
                                    : t('Next question')
                            }
                        />
                    </div>
                    <QuestionSide {...listProps} />
                </div>
            )}
            {listOpen && <QuestionDrawer {...listProps} onClose={() => setListOpen(false)} />}
            {reporting !== null && cards[reporting] && (
                <ReportDialog
                    questionId={cards[reporting].id}
                    number={before + reporting + 1}
                    reasons={reasons}
                    onClose={() => setReporting(null)}
                />
            )}
        </AppLayout>
    );
}
