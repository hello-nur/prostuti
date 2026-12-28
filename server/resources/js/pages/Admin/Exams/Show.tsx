import { Link } from '@inertiajs/react';
import { usePages } from '@/components/Pager';
import type { ReactNode } from 'react';
import ExamStatus from '@/components/ExamStatus';
import { examGroup } from '@/components/ExamPublish';
import MathText from '@/components/MathText';
import AdminLayout from '@/layouts/AdminLayout';
import { dhakaTime, type Exam } from '@/types';

interface Item {
    id: ID;
    position: number;
    question_id: ID;
    stem: string;
    subject: string;
    chapter: string;
    difficulty: number;
    status: string;
}

export default function Show({
    exam,
    questions,
    sittings,
    now,
}: {
    exam: Exam;
    questions: Item[];
    sittings: number;
    now: string;
}) {
    const { shown, start, pager } = usePages(questions, 25);

    return (
        <AdminLayout title={exam.title}>
            <Link href="/admin/exams" className="text-sm text-mute hover:text-ink">
                ← Exams
            </Link>
            <div className="mt-2 flex flex-wrap items-center gap-3">
                <h1 className="min-w-0 flex-1 text-2xl font-bold">{exam.title}</h1>
                <ExamStatus exam={exam} now={now} />
                <Link href={`/admin/exams/${exam.id}/edit`} className="btn-pri">
                    Edit exam
                </Link>
            </div>

            <section className="card mt-5 p-5">
                <h2 className="text-lg font-semibold">Exam details</h2>
                <dl className="mt-4 grid gap-x-6 gap-y-4 sm:grid-cols-2 lg:grid-cols-3">
                    <Detail label="Type">{exam.kind === 'live' ? 'Live exam' : 'Model test'}</Detail>
                    <Detail label="Student group">{examGroup(exam)}</Detail>
                    <Detail label="Duration">{exam.duration_minutes} minutes</Detail>
                    <Detail label="Questions">{exam.questions_count ?? questions.length}</Detail>
                    <Detail label="Students who sat">{sittings}</Detail>
                    <Detail label="Marks deducted per wrong answer">{exam.negative_mark}</Detail>
                    <Detail label="Starts">{exam.starts_at ? dhakaTime(exam.starts_at) : 'Any time'}</Detail>
                    <Detail label="Ends">{exam.ends_at ? dhakaTime(exam.ends_at) : 'Not scheduled'}</Detail>
                    <Detail label="Late entry">
                        {exam.entry_minutes ? `${exam.entry_minutes} minutes after start` : 'Until the exam ends'}
                    </Detail>
                    <Detail label="Question order shuffled">{exam.shuffle_questions ? 'Yes' : 'No'}</Detail>
                    <Detail label="Answer options shuffled">{exam.shuffle_options ? 'Yes' : 'No'}</Detail>
                    <Detail label="One device per sitting">{exam.one_device ? 'Yes' : 'No'}</Detail>
                    <Detail label="Merit list">
                        {exam.merit_published_at ? `Published ${dhakaTime(exam.merit_published_at)}` : 'Not published'}
                    </Detail>
                </dl>
                {exam.description && (
                    <div className="mt-5 border-t border-line pt-4">
                        <h3 className="text-sm font-semibold">Instructions</h3>
                        <p className="mt-1 whitespace-pre-wrap text-sm text-mute">{exam.description}</p>
                    </div>
                )}
            </section>

            <section className="mt-6" data-list>
                <h2 className="mb-2 font-semibold">
                    Questions <span className="font-normal text-mute">({questions.length})</span>
                </h2>
                {questions.length === 0 ? (
                    <p className="card p-5 text-sm text-mute">No questions have been added to this exam.</p>
                ) : (
                    <ol className="card divide-y divide-line">
                        {shown.map((question, index) => (
                            <li key={question.id} className="flex gap-3 p-3">
                                <span className="w-6 shrink-0 pt-0.5 text-right text-sm font-semibold text-mute">
                                    {start + index + 1}
                                </span>
                                <div className="min-w-0 flex-1">
                                    <p className="line-clamp-3 text-sm">
                                        <MathText text={question.stem} />
                                    </p>
                                    <p className="mt-1 text-xs text-mute">
                                        #{question.question_id} · {question.subject} · {question.chapter}
                                        {question.difficulty > 0 && ` · difficulty ${question.difficulty}`}
                                        {question.status !== 'published' && (
                                            <span className="text-bad"> · no longer published</span>
                                        )}
                                    </p>
                                </div>
                            </li>
                        ))}
                    </ol>
                )}
                {pager}
            </section>
        </AdminLayout>
    );
}

function Detail({ label, children }: { label: string; children: ReactNode }) {
    return (
        <div>
            <dt className="text-xs text-mute">{label}</dt>
            <dd className="mt-0.5 text-sm font-medium">{children}</dd>
        </div>
    );
}
