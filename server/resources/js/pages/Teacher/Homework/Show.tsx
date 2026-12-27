import { router } from '@inertiajs/react';
import { usePages } from '@/components/Pager';
import { confirmAction } from '@/components/confirm';
import { dayAndTime, type Homework, kindNames } from '@/components/Homework';
import MathText from '@/components/MathText';
import TeacherLayout from '@/layouts/TeacherLayout';
import { say, t } from '@/lib/lang';

interface Mark {
    user_id: number;
    name: string;
    started: boolean;
    completed_at: string | null;
    late: boolean;
    total: number;
    answered: number;
    correct: number;
}

interface Missed {
    id: number;
    stem: string;
    image: string | null;
    answer: string;
    answer_image: string | null;
    explanation: string | null;
    answered: number;
    wrong: number;
}

function Status({ mark }: { mark: Mark }) {
    if (mark.completed_at)
        return mark.late ? (
            <span className="chip bg-warn-soft text-warn">{t('Finished late')}</span>
        ) : (
            <span className="chip bg-ok-soft text-ok">{t('Finished')}</span>
        );
    if (mark.started) return <span className="chip bg-sky-soft text-sky">{t('Not finished')}</span>;
    return <span className="chip bg-bad-soft text-bad">{t('Not started')}</span>;
}

function Figure({ label, value }: { label: string; value: string }) {
    return (
        <div className="card p-4">
            <p className="text-3xl font-bold tabular-nums">{value}</p>
            <p className="text-sm text-mute">{label}</p>
        </div>
    );
}

export default function HomeworkMarks({
    classroom,
    homework: h,
    marks,
    missed,
}: {
    classroom: { id: number; name: string };
    homework: Homework;
    marks: Mark[];
    missed: Missed[];
}) {
    // Students who finished come first, best marks at the top; the rest follow, so a teacher sees whom to remind.
    const share = (m: Mark) => (m.total ? m.correct / m.total : 0);
    const rows = [...marks].sort(
        (a, b) =>
            Number(!!b.completed_at) - Number(!!a.completed_at) ||
            Number(b.started) - Number(a.started) ||
            share(b) - share(a),
    );
    const { shown, pager } = usePages(missed, 10);
    const remove = async () => {
        const sure = await confirmAction({
            title: t('Remove this homework?'),
            text: t('Its marks are removed too. You cannot undo this.'),
            confirm: t('Remove'),
            tone: 'bad',
        });
        if (sure) router.delete(`/teacher/classes/${classroom.id}/homework/${h.id}`);
    };

    return (
        <TeacherLayout title={h.title} back={{ href: `/teacher/classes/${classroom.id}`, label: classroom.name }}>
            <h1 className="text-2xl font-bold">{h.title}</h1>
            <p className="mt-1 text-mute">
                {[
                    kindNames[h.kind],
                    say(h.subject?.name_en, h.subject?.name_bn),
                    t('Last time: {0}', dayAndTime(h.due_at)),
                ]
                    .filter(Boolean)
                    .join(' · ')}
            </p>

            <div className="mt-5 grid grid-cols-2 gap-3 sm:max-w-md">
                <Figure label={t('students finished')} value={`${h.finished}/${h.students}`} />
                {h.kind !== 'chapter' && (
                    <Figure label={t('average mark')} value={h.average === null ? '–' : `${h.average}%`} />
                )}
            </div>

            <h2 className="mt-8 text-lg font-semibold">{t('Marks')}</h2>
            <ul className="card mt-2 divide-y divide-line">
                {rows.map((m) => (
                    <li key={m.user_id} className="flex items-center gap-3 p-4">
                        <span className="min-w-0 flex-1">
                            <span className="block truncate font-semibold">{m.name}</span>
                            {m.completed_at && (
                                <span className="block text-xs text-mute">{dayAndTime(m.completed_at)}</span>
                            )}
                        </span>
                        <Status mark={m} />
                        <span className="w-16 text-right text-lg font-bold tabular-nums">
                            {m.total > 0 && (m.completed_at || h.kind === 'chapter') ? `${m.correct}/${m.total}` : '–'}
                        </span>
                    </li>
                ))}
                {rows.length === 0 && (
                    <li className="p-6 text-center text-mute">{t('No students yet. Give them the class code.')}</li>
                )}
            </ul>

            <section data-list>
                <h2 className="mt-8 text-lg font-semibold">{t('Questions the class got wrong')}</h2>
                <p className="text-sm text-mute">{t('Teach these again. The hardest ones come first.')}</p>
                <ol className="mt-2 grid gap-3">
                    {shown.map((q) => (
                        <li key={q.id} className="card p-4">
                            <div className="flex items-start gap-3">
                                <p className="min-w-0 flex-1 font-medium">
                                    <MathText text={q.stem} />
                                </p>
                                <span className="chip shrink-0 bg-bad-soft text-bad">
                                    {t('{0} of {1} wrong', q.wrong, q.answered)}
                                </span>
                            </div>
                            {q.image && <img src={q.image} alt="" className="mt-3 max-h-48 rounded-lg" />}
                            <p className="mt-3 rounded-lg bg-ok-soft p-3 text-sm">
                                <b>{t('Right answer')}:</b> <MathText text={q.answer} />
                                {q.answer_image && (
                                    <img src={q.answer_image} alt="" className="mt-2 max-h-32 rounded-lg" />
                                )}
                            </p>
                            {q.explanation && (
                                <details className="mt-2 text-sm">
                                    <summary className="cursor-pointer font-semibold text-pri">
                                        {t('Explanation')}
                                    </summary>
                                    <p className="mt-1 text-mute">
                                        <MathText text={q.explanation} />
                                    </p>
                                </details>
                            )}
                        </li>
                    ))}
                    {missed.length === 0 && (
                        <li className="card p-6 text-center text-mute">
                            {h.finished > 0
                                ? t('Nobody got a question wrong. Well done!')
                                : t('They will show here when students answer.')}
                        </li>
                    )}
                </ol>
                {pager}
            </section>

            <button type="button" className="btn-soft mt-8 text-bad" onClick={remove}>
                {t('Remove this homework')}
            </button>
        </TeacherLayout>
    );
}
