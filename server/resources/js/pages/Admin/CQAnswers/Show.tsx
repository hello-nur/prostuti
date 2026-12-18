import { Link, router } from '@inertiajs/react';
import { useState } from 'react';
import { type CQAnswerPart, CQPartResult, type CQPartInfo } from '@/components/CQMarks';
import MathText from '@/components/MathText';
import AdminLayout from '@/layouts/AdminLayout';

function Override({ answerId, part, max }: { answerId: number; part: CQAnswerPart; max: number }) {
    const [marks, setMarks] = useState(String(part.teacher_marks ?? part.ai_marks ?? 0));

    return (
        <form
            className="mt-3 flex items-center gap-2 text-sm"
            onSubmit={(e) => {
                e.preventDefault();
                router.put(
                    `/admin/cq-answers/${answerId}/parts/${part.id}`,
                    { marks: Number(marks) },
                    { preserveScroll: true },
                );
            }}
        >
            <label>
                Your mark:{' '}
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
            <button className="btn-soft">Save</button>
            {part.ai_marks != null && <span className="text-xs text-mute">AI gave {part.ai_marks}</span>}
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
        <AdminLayout title="Written answer">
            <Link href="/admin/cq-answers" className="text-sm text-pri hover:underline">
                ← Written answers
            </Link>
            <h1 className="mt-2 text-2xl font-bold">
                {student}: {total} / {max}
            </h1>
            <p className="mt-1 text-sm text-mute">Status: {answer.status}</p>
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
        </AdminLayout>
    );
}
