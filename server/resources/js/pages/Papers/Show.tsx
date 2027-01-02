import { Link, router } from '@inertiajs/react';
import { usePages } from '@/components/Pager';
import { useState } from 'react';
import { dateText, round, scoreText } from '@/components/format';
import Icon from '@/components/Icon';
import StudyCardView from '@/components/StudyCardView';
import AppLayout from '@/layouts/AppLayout';
import { say, t } from '@/lib/lang';
import type { Attempt, PastPaper, StudyCard } from '@/types';
import { sizeText } from './Index';

type Mode = 'practice' | 'mock';

export default function Show({
    paper,
    questions,
    attempts,
    unfinished,
    practice,
    timed,
    source,
}: {
    paper: PastPaper;
    questions: (StudyCard & { item: string })[];
    attempts: Attempt[];
    unfinished: Record<Mode, boolean>;
    practice: number;
    timed: number;
    /** Where a paper we have no permission for came from. Its url is empty for other papers. */
    source: { site: string; url: string };
}) {
    const { shown, pager } = usePages(questions, 20);
    const [answers, setAnswers] = useState(false);
    const [starting, setStarting] = useState(false);
    const title = say(paper.title_en, paper.title_bn);
    const start = (mode: Mode) =>
        router.post(
            `/papers/${paper.id}/attempts`,
            { mode },
            { onStart: () => setStarting(true), onFinish: () => setStarting(false) },
        );

    return (
        <AppLayout title={title}>
            <Link href="/papers" className="text-sm text-mute hover:text-pri print:hidden">
                {t('← Past papers')}
            </Link>
            <h1 className="mt-2 text-2xl font-bold">{title}</h1>
            <p className="mt-1 text-mute">{sizeText(paper)}</p>

            <section
                className="mt-5 grid gap-3 sm:grid-cols-3 print:hidden"
                aria-label={t('What to do with this paper')}
            >
                {timed > 0 && (
                    <Way
                        icon="timer"
                        title={t('Sit with a timer')}
                        text={[
                            t('{0} questions in {1} minutes, answers at the end.', timed, paper.minutes),
                            paper.negative_mark > 0 && t('Each wrong answer takes {0}.', round(paper.negative_mark)),
                        ]}
                        action={unfinished.mock ? t('Go on') : t('Start the test')}
                        main
                        disabled={starting}
                        onClick={() => start('mock')}
                    />
                )}
                {practice > 0 && (
                    <Way
                        icon="pen"
                        title={t('Practise')}
                        text={[t('No timer. The answer shows after each question.')]}
                        action={unfinished.practice ? t('Go on') : t('Start practice')}
                        disabled={starting}
                        onClick={() => start('practice')}
                    />
                )}
                <Way
                    icon="book"
                    title={t('Read')}
                    text={[t('The whole paper below. Open the answers when you want.')]}
                    action={t('Read the paper')}
                    onClick={() => document.getElementById('paper')?.scrollIntoView({ behavior: 'smooth' })}
                />
            </section>

            {attempts.length > 0 && (
                <section className="mt-6 print:hidden">
                    <h2 className="text-lg font-semibold">{t('Your tries')}</h2>
                    <ul className="card mt-2 divide-y divide-line">
                        {attempts.map((a) => (
                            <li key={a.id}>
                                <Link
                                    href={`/tests/${a.id}`}
                                    className="flex items-center gap-3 p-3 text-sm hover:bg-pri-soft/40"
                                >
                                    <span
                                        className={`chip ${a.mode === 'mock' ? 'bg-warn-soft text-warn' : 'bg-pri-soft text-pri'}`}
                                    >
                                        {a.mode === 'mock' ? t('With timer') : t('Practice')}
                                    </span>
                                    <span className="min-w-0 flex-1 text-mute">{dateText(a.created_at)}</span>
                                    <span className="font-semibold">{scoreText(a)}</span>
                                </Link>
                            </li>
                        ))}
                    </ul>
                </section>
            )}

            <section id="paper" className="mt-8 scroll-mt-20" data-list>
                <div className="flex flex-wrap items-center justify-between gap-2">
                    <h2 className="text-lg font-semibold">{t('The paper')}</h2>
                    <div className="flex flex-wrap gap-2 print:hidden">
                        <button
                            type="button"
                            className="btn-soft px-4 py-2"
                            aria-pressed={answers}
                            onClick={() => setAnswers(!answers)}
                        >
                            {answers ? t('Hide all answers') : t('Show all answers')}
                        </button>
                        <button type="button" className="btn-soft px-4 py-2" onClick={() => window.print()}>
                            {t('Print or save as PDF')}
                        </button>
                    </div>
                </div>
                <div className="mt-3 space-y-4">
                    {shown.map((q) => (
                        <StudyCardView key={`${q.id}-${answers}`} card={q} number={q.item} open={answers}>
                            {(q.type === 'cq' || q.type === 'structured') && (
                                <Link
                                    href={`/creative/${q.id}/answer`}
                                    className="text-sm font-medium text-pri hover:underline"
                                >
                                    {t('Write my answer, AI marks it')}
                                </Link>
                            )}
                        </StudyCardView>
                    ))}
                </div>
                {pager}
                {source.url && (
                    <p className="mt-6 text-sm text-mute">
                        {t(
                            'These questions belong to whoever set the exam. The answers and explanations are not official.',
                        )}{' '}
                        {t('Source:')}{' '}
                        <a
                            href={source.url}
                            target="_blank"
                            rel="noopener nofollow"
                            className="text-pri hover:underline"
                        >
                            {source.site} ↗
                        </a>
                    </p>
                )}
            </section>
        </AppLayout>
    );
}

/** Way is one of the three things a student can do with the paper. */
function Way({
    icon,
    title,
    text,
    action,
    main,
    disabled,
    onClick,
}: {
    icon: 'timer' | 'pen' | 'book';
    title: string;
    text: (string | false)[];
    action: string;
    main?: boolean;
    disabled?: boolean;
    onClick: () => void;
}) {
    return (
        <div className={`card flex flex-col p-4 ${main ? 'border-pri' : ''}`}>
            <h2 className="flex items-center gap-2 font-semibold">
                <Icon name={icon} className="size-5 text-pri" />
                {title}
            </h2>
            <p className="mt-1 flex-1 text-sm text-mute">{text.filter(Boolean).join(' ')}</p>
            <button
                type="button"
                className={`${main ? 'btn-pri' : 'btn-soft'} mt-3 w-full py-2`}
                disabled={disabled}
                onClick={onClick}
            >
                {action}
            </button>
        </div>
    );
}
