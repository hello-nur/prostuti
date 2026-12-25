import { router } from '@inertiajs/react';
import { useState } from 'react';
import { type CQAnswerPart, CQPartResult, type CQPartInfo } from '@/components/CQMarks';
import MathText from '@/components/MathText';
import TeacherLayout from '@/layouts/TeacherLayout';
import { t } from '@/lib/lang';

function Override({ answerId, part, max }: { answerId: number; part: CQAnswerPart; max: number }) {
    const [marks, setMarks] = useState(String(part.teacher_marks ?? part.ai_marks ?? 0));

    return (
        <form
            className="mt-3 flex items-center gap-2 text-sm"
            onSubmit={(e) => {
                e.preventDefault();
                router.put(
                    `/teacher/written-answers/${answerId}/parts/${part.id}`,
                    { marks: Number(marks) },
                    { preserveScroll: true },
                );
            }}
        >
            <label>
                {t('Your mark:')}{' '}
                <input
                    type="number"
                    min={0}
                    max={max}
                    className="field inline w-20"
                    value={marks}
                    onChange={(e) => setMarks(e.target.value)}
                />
            </label>
            <span className="text-mute">/ {max}</span>
            <button className="btn-soft">{t('Save')}</button>
            {part.ai_marks != null && <span className="text-xs text-mute">{t('AI gave {0}', part.ai_marks)}</span>}
        </form>
    );
}

export default function CQAnswerShow({
    answer,
    question,
    parts,
    total,
    max,
    student,
}: {
    answer: { id: number; status: string };
    question: { type: string; stem: string; parts: CQPartInfo[] };
    parts: CQAnswerPart[];
    total: number;
    max: number;
    student: string;
}) {
    return (
        <TeacherLayout title={student} back={{ href: '/teacher/written-answers', label: t('Written answers') }}>
            <h1 className="text-2xl font-bold">
                {student}: {total} / {max}
            </h1>
            {answer.status !== 'marked' && <p className="mt-1 text-sm text-warn">{t('Not marked yet')}</p>}
            <article className="card mt-4 p-4 text-sm">
                <MathText text={question.stem} />
            </article>
            <ol className="mt-4 grid gap-3">
                {question.parts.map((p) => {
                    const part = parts.find((x) => x.cq_part_id === p.id);
                    return (
                        <CQPartResult key={p.id} info={p} kind={question.type} part={part} answerId={answer.id}>
                            {part && answer.status === 'marked' && (
                                <Override answerId={answer.id} part={part} max={p.marks} />
                            )}
                        </CQPartResult>
                    );
                })}
            </ol>
        </TeacherLayout>
    );
}
