import { Link, router, useForm } from '@inertiajs/react';
import { useState } from 'react';
import { confirmAction } from '@/components/confirm';
import Icon from '@/components/Icon';
import PaperHeading from '@/components/PaperHeading';
import {
    AnswerSheet,
    inSet,
    type Paper,
    PaperAnswers,
    type PaperQuestion,
    type PaperSetName,
    PaperSheet,
    paperSets,
} from '@/components/PaperSheet';
import { choice } from '@/components/Step';
import TeacherLayout from '@/layouts/TeacherLayout';
import { t } from '@/lib/lang';

type View = 'paper' | 'sheet' | 'answers';

export default function TeacherPaper({
    paper,
    chapters,
    questions,
    tools: plan,
    mix,
}: {
    paper: Paper;
    chapters: string[];
    questions: PaperQuestion[];
    /** What the teacher's plan lets them do. */
    tools: { clean: boolean; sets: boolean; offer: boolean };
    /** The number each set mixes its questions by. */
    mix: number;
}) {
    const [view, setView] = useState<View>('paper');
    // No set until the teacher asks for sets, so a single paper carries no letter.
    const [set, setSet] = useState<PaperSetName | undefined>();
    const [editing, setEditing] = useState(false);
    const [busy, setBusy] = useState(false);
    const heading = useForm({ school: paper.school, title: paper.title, minutes: paper.minutes });
    const at = `/teacher/papers/${paper.id}`;
    const hasMcqs = questions.some((q) => q.type === 'mcq');
    // The answer sheet goes away with the last multiple choice question.
    const shown = view === 'sheet' && !hasMcqs ? 'paper' : view;
    const views: { key: View; label: string }[] = [
        { key: 'paper', label: t('Question paper') },
        ...(hasMcqs ? [{ key: 'sheet' as const, label: t('Answer sheet') }] : []),
        { key: 'answers', label: t('Right answers') },
    ];

    const options = {
        preserveScroll: true,
        preserveState: true,
        onStart: () => setBusy(true),
        onFinish: () => setBusy(false),
    };
    const remove = async () => {
        const sure = await confirmAction({
            title: t('Delete {0}?', paper.title),
            text: t('You cannot undo this.'),
            confirm: t('Delete paper'),
            tone: 'bad',
        });
        if (sure) router.delete(at);
    };
    const tool =
        'inline-flex min-h-9 items-center gap-1.5 rounded-lg border border-black/15 px-2.5 text-xs font-semibold outline-none hover:bg-black/5 focus-visible:ring-2 focus-visible:ring-pri/40 disabled:opacity-50';
    const tools = (q: PaperQuestion, n: number) => (
        <div className="mt-2 flex flex-wrap items-center gap-2 pl-6 print:hidden">
            <button
                type="button"
                disabled={busy}
                aria-label={t('Swap question {0}', n)}
                onClick={() => router.put(`${at}/questions/${q.id}`, {}, options)}
                className={tool}
            >
                <Icon name="refresh" className="size-3.5" />
                {t('Swap')}
            </button>
            <button
                type="button"
                disabled={busy}
                aria-label={t('Take out question {0}', n)}
                onClick={() => router.delete(`${at}/questions/${q.id}`, options)}
                className={tool}
            >
                <Icon name="close" className="size-3.5" />
                {t('Take out')}
            </button>
            {q.taken_down && (
                <span className="text-xs font-semibold text-[#b3261e]">
                    {t('We took this question down. Please swap it.')}
                </span>
            )}
        </div>
    );
    const add = (type: PaperQuestion['type'], label: string) => (
        <button
            type="button"
            className="btn-soft"
            disabled={busy}
            onClick={() => router.post(`${at}/questions`, { type }, options)}
        >
            <Icon name="plus" className="size-4 text-pri" />
            {label}
        </button>
    );
    const canMix = questions.filter((q) => q.type === 'mcq').length > 1;
    const props = {
        paper,
        chapters,
        set: plan.sets && canMix ? set : undefined,
        questions: plan.sets && canMix && set ? inSet(questions, mix, set) : questions,
        clean: plan.clean,
    };

    return (
        <TeacherLayout title={paper.title} back={{ href: '/teacher/papers', label: t('Question papers') }}>
            <div className="print:hidden">
                <h1 className="text-2xl font-bold">{paper.title}</h1>
                <div className="mt-4 flex flex-wrap items-center gap-2">
                    {views.map((v) => (
                        <button
                            key={v.key}
                            type="button"
                            aria-pressed={shown === v.key}
                            onClick={() => setView(v.key)}
                            className={choice(shown === v.key)}
                        >
                            {v.label}
                        </button>
                    ))}
                    <button
                        type="button"
                        className="btn-pri w-full px-5 py-3 text-base sm:ml-auto sm:w-auto"
                        disabled={!questions.length}
                        onClick={() => window.print()}
                    >
                        <Icon name="printer" />
                        {shown === 'paper'
                            ? t('Print the question paper')
                            : shown === 'sheet'
                              ? t('Print the answer sheet')
                              : t('Print the right answers')}
                    </button>
                </div>
                {canMix && plan.sets && (
                    <div className="mt-3 flex flex-wrap items-center gap-2" role="group" aria-label={t('Set')}>
                        <button
                            type="button"
                            aria-pressed={!set}
                            onClick={() => setSet(undefined)}
                            className={choice(!set)}
                        >
                            {t('One paper')}
                        </button>
                        {paperSets.map((s) => (
                            <button
                                key={s}
                                type="button"
                                aria-pressed={set === s}
                                onClick={() => setSet(s)}
                                className={choice(set === s)}
                            >
                                {t('Set {0}', s)}
                            </button>
                        ))}
                    </div>
                )}
                {canMix && plan.offer && (
                    <Link
                        href="/teacher/plan"
                        className="mt-3 inline-flex min-h-10 items-center gap-2 rounded-xl bg-pri-soft px-3 text-sm font-semibold text-pri outline-none hover:underline focus-visible:ring-2 focus-visible:ring-pri/40"
                    >
                        <Icon name="lock" className="size-4" />
                        {t('Sets A, B, C and D come with Teacher Pro')}
                    </Link>
                )}
                <p className="mt-3 mb-4 text-sm text-mute">
                    {props.set
                        ? t('The same questions in another order. Print the answers of the same set.')
                        : shown === 'paper'
                          ? t('Read each question. Swap one you do not like for another.')
                          : shown === 'sheet'
                            ? t('Print one for each student. They fill the circles with a pen.')
                            : t('Only for you. Hold it beside a student’s answer sheet to check it fast.')}
                </p>
            </div>

            {shown === 'paper' && <PaperSheet {...props} tools={tools} />}
            {shown === 'sheet' && <AnswerSheet {...props} />}
            {shown === 'answers' && <PaperAnswers {...props} />}

            <div className="mt-5 print:hidden">
                {editing ? (
                    <form
                        className="card max-w-3xl p-5"
                        onSubmit={(e) => {
                            e.preventDefault();
                            heading.put(at, { preserveScroll: true, onSuccess: () => setEditing(false) });
                        }}
                    >
                        <PaperHeading
                            value={heading.data}
                            errors={heading.errors}
                            onChange={(change) => heading.setData((old) => ({ ...old, ...change }))}
                        />
                        <div className="mt-4 flex gap-2">
                            <button className="btn-pri" disabled={heading.processing}>
                                {t('Save the heading')}
                            </button>
                            <button type="button" className="btn-soft" onClick={() => setEditing(false)}>
                                {t('Cancel')}
                            </button>
                        </div>
                    </form>
                ) : (
                    <div className="flex flex-wrap gap-2">
                        {shown === 'paper' && (
                            <>
                                {add('mcq', t('Add a multiple choice question'))}
                                {add('cq', t('Add a creative question'))}
                            </>
                        )}
                        <button type="button" className="btn-soft" onClick={() => setEditing(true)}>
                            <Icon name="pen" className="size-4 text-pri" />
                            {t('Change the heading')}
                        </button>
                        <button type="button" className="btn-soft text-bad" onClick={() => void remove()}>
                            {t('Delete paper')}
                        </button>
                    </div>
                )}
            </div>
        </TeacherLayout>
    );
}
