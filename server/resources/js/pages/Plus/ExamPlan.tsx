import { Link, router, useForm } from '@inertiajs/react';
import { useState } from 'react';
import Icon from '@/components/Icon';
import AppLayout from '@/layouts/AppLayout';
import { dateLocale, say, t } from '@/lib/lang';

interface Chapter {
    id: number;
    name: string;
    subject_id: number;
    subject_en: string;
    subject_bn: string;
    importance: number;
    level: number;
}

interface Day {
    date: string;
    kind: 'study' | 'revise' | 'exam';
    chapters: Chapter[];
    mock: boolean;
}

interface Topic {
    id: number;
    name: string;
    chapter: string;
    subject_id: number;
    subject_en: string;
    subject_bn: string;
    score: number;
}

interface Plan {
    /** "" until there is a date to plan for. */
    exam_on: string;
    own: boolean;
    paper_en: string;
    paper_bn: string;
    days_left: number;
    chapters: number;
    strong: number;
    per_day: number;
    beyond: number;
    done_today: Chapter[];
    days: Day[];
    weak: Topic[];
}

// The server sends plain days, so they are read and shown in UTC to stay on the same day.
const showDay = (day: string, style: Intl.DateTimeFormatOptions) =>
    new Date(`${day}T00:00:00Z`).toLocaleDateString(dateLocale, { ...style, timeZone: 'UTC' });

const QUESTIONS = 10;

function DateForm({ plan, onDone }: { plan: Plan; onDone?: () => void }) {
    const form = useForm({ exam_on: plan.own ? plan.exam_on : '' });
    const send = (exam_on: string) => {
        form.transform(() => ({ exam_on }));
        form.put('/exam-plan', { preserveScroll: true, onSuccess: onDone });
    };

    return (
        <form
            className="flex flex-wrap items-end gap-3"
            onSubmit={(e) => {
                e.preventDefault();
                send(form.data.exam_on);
            }}
        >
            <label className="block min-w-52 flex-1 text-sm font-medium">
                {t('Date of my exam')}
                <input
                    type="date"
                    required
                    className="field mt-1"
                    value={form.data.exam_on}
                    onChange={(e) => form.setData('exam_on', e.target.value)}
                />
            </label>
            <button className="btn-pri" disabled={form.processing}>
                {t('Make my plan')}
            </button>
            {plan.own && (
                <button type="button" className="btn-soft" disabled={form.processing} onClick={() => send('')}>
                    {t('Use the exam routine')}
                </button>
            )}
            {form.errors.exam_on && (
                <p role="alert" className="w-full text-sm text-bad">
                    {form.errors.exam_on}
                </p>
            )}
        </form>
    );
}

function WeekDay({ day }: { day: Day }) {
    return (
        <li className="card flex gap-4 p-4">
            <span
                className={`grid size-14 shrink-0 place-content-center rounded-2xl text-center leading-tight ${
                    day.kind === 'exam' ? 'bg-bad-soft text-bad' : 'bg-bg text-ink'
                }`}
            >
                <span className="text-xs">{showDay(day.date, { weekday: 'short' })}</span>
                <span className="text-xl font-bold tabular-nums">{showDay(day.date, { day: 'numeric' })}</span>
            </span>
            <div className="min-w-0 flex-1 self-center">
                {day.kind === 'exam' && <p className="font-semibold text-bad">{t('Exam day. Good luck!')}</p>}
                {day.kind === 'revise' && (
                    <p className="font-semibold">{t('Revision: your mistakes and weak topics')}</p>
                )}
                {day.kind === 'study' && day.chapters.length === 0 && (
                    <p className="font-semibold text-ok">{t('Today’s chapters are done')}</p>
                )}
                {day.chapters.map((c) => (
                    <p key={c.id} className="leading-snug not-first:mt-1.5">
                        <span className="font-semibold">{c.name}</span>{' '}
                        <span className="text-sm text-mute">{say(c.subject_en, c.subject_bn)}</span>
                    </p>
                ))}
                {day.mock && (
                    <Link
                        href="/tests/new"
                        className="mt-2 inline-flex items-center gap-1.5 rounded text-sm font-semibold text-pri outline-none hover:underline focus-visible:ring-2 focus-visible:ring-pri/40"
                    >
                        <Icon name="timer" className="size-4" />
                        {t('Take a mock test')}
                    </Link>
                )}
            </div>
        </li>
    );
}

export default function ExamPlan({ plan }: { plan: Plan }) {
    const [editing, setEditing] = useState(false);
    const [busy, setBusy] = useState(false);
    const [first, ...rest] = plan.days;
    const total = plan.chapters || 1;
    const [problem, setProblem] = useState('');
    const practise = (data: Record<string, number[]>) =>
        router.post(
            '/tests',
            { mode: 'practice', count: QUESTIONS, ...data },
            {
                onStart: () => setBusy(true),
                onFinish: () => setBusy(false),
                onError: (errors) => setProblem(Object.values(errors)[0] ?? ''),
            },
        );

    if (!plan.exam_on) {
        return (
            <AppLayout title={t('My exam plan')}>
                <h1 className="text-2xl font-bold">{t('My exam plan')}</h1>
                <section className="card mt-4 max-w-2xl p-5 sm:p-6">
                    <span className="grid size-14 place-items-center rounded-2xl bg-pri-soft text-pri">
                        <Icon name="calendar" className="size-8" />
                    </span>
                    <h2 className="mt-4 font-display text-xl font-bold">{t('When is your exam?')}</h2>
                    <p className="mt-1 mb-4 text-mute">
                        {t('We spread your chapters over the days that are left, and keep time for revision.')}
                    </p>
                    <DateForm plan={plan} />
                </section>
            </AppLayout>
        );
    }

    return (
        <AppLayout title={t('My exam plan')} wide>
            <section className="rounded-3xl bg-board p-5 text-white sm:p-7">
                <div className="flex flex-wrap items-end gap-x-8 gap-y-4">
                    <div className="min-w-0 flex-1 basis-60">
                        <h1 className="font-semibold text-board-mute">{t('My exam plan')}</h1>
                        <p className="mt-1 font-display text-4xl font-extrabold sm:text-5xl">
                            {plan.days_left === 0
                                ? t('Today is the day')
                                : plan.days_left === 1
                                  ? t('1 day left')
                                  : t('{0} days left', plan.days_left)}
                        </p>
                        <p className="mt-2 text-board-mute">
                            {plan.own ? t('Exam') : say(plan.paper_en, plan.paper_bn)} ·{' '}
                            {showDay(plan.exam_on, { day: 'numeric', month: 'long', year: 'numeric' })}
                        </p>
                    </div>
                    <button
                        type="button"
                        aria-expanded={editing}
                        onClick={() => setEditing(!editing)}
                        className="btn border border-white/30 text-white outline-none hover:bg-white/10 focus-visible:ring-2 focus-visible:ring-sun"
                    >
                        <Icon name="calendar" className="size-4" />
                        {t('Change the date')}
                    </button>
                </div>
                <div className="mt-6 flex items-center gap-3">
                    <span className="h-3 flex-1 overflow-hidden rounded-full bg-white/15">
                        <span
                            className="block h-full rounded-full bg-sun"
                            style={{ width: `${(plan.strong / total) * 100}%` }}
                        />
                    </span>
                    <span className="text-sm font-semibold">
                        {t('{0} of {1} chapters strong', plan.strong, plan.chapters)}
                    </span>
                </div>
            </section>
            {editing && (
                <div className="card mt-3 p-5">
                    <DateForm key={plan.exam_on} plan={plan} onDone={() => setEditing(false)} />
                </div>
            )}

            <div className="mt-8 grid gap-8 lg:grid-cols-[3fr_2fr]">
                <div>
                    <h2 className="font-display text-2xl font-bold">{t('Today')}</h2>
                    {problem && (
                        <p role="alert" className="mt-3 rounded-xl bg-bad-soft p-3 text-sm font-medium text-bad">
                            {problem}
                        </p>
                    )}
                    <div className="mt-3 grid gap-3">
                        {first?.chapters.map((c) => (
                            <article key={c.id} className="card flex flex-wrap items-center gap-3 p-4">
                                <div className="min-w-0 flex-1 basis-48">
                                    <h3 className="font-semibold leading-snug">{c.name}</h3>
                                    <p className="mt-0.5 text-sm text-mute">
                                        {say(c.subject_en, c.subject_bn)}
                                        {c.importance > 0 && (
                                            <span className="chip ml-2 bg-warn-soft text-warn">{t('Important')}</span>
                                        )}
                                    </p>
                                </div>
                                <button
                                    type="button"
                                    className="btn-pri"
                                    disabled={busy}
                                    onClick={() => practise({ subject_ids: [c.subject_id], chapter_ids: [c.id] })}
                                >
                                    {t('Practise')}
                                </button>
                            </article>
                        ))}
                        {plan.done_today.map((c) => (
                            <p key={c.id} className="flex items-center gap-3 rounded-2xl bg-ok-soft p-4 text-ok">
                                <Icon name="check" />
                                <span className="min-w-0 flex-1 font-semibold">{c.name}</span>
                                <span className="text-sm">{t('Practised today')}</span>
                            </p>
                        ))}
                        {first?.chapters.length === 0 && first.kind !== 'exam' && (
                            <div className="card p-5">
                                <p className="font-semibold">
                                    {plan.done_today.length > 0
                                        ? t('Today’s chapters are done')
                                        : t('Today is for revision')}
                                </p>
                                <div className="mt-3 flex flex-wrap gap-2">
                                    <Link href="/mistakes" className="btn-soft">
                                        {t('My mistakes')}
                                    </Link>
                                    <Link href="/tests/new" className="btn-soft">
                                        {t('Take a mock test')}
                                    </Link>
                                </div>
                            </div>
                        )}
                        {first?.kind === 'exam' && (
                            <p className="card p-5 font-semibold">{t('Exam day. Good luck!')}</p>
                        )}
                    </div>

                    {plan.weak.length > 0 && (
                        <section className="mt-8">
                            <h2 className="font-display text-2xl font-bold">{t('Topics to make stronger')}</h2>
                            <ul className="card mt-3 divide-y divide-line">
                                {plan.weak.map((w) => (
                                    <li key={w.id} className="flex items-center gap-3 p-4">
                                        <span className="w-12 shrink-0 text-lg font-bold text-bad tabular-nums">
                                            {Math.round(w.score)}%
                                        </span>
                                        <span className="min-w-0 flex-1">
                                            <span className="block font-semibold leading-snug">{w.name}</span>
                                            <span className="text-sm text-mute">
                                                {say(w.subject_en, w.subject_bn)} · {w.chapter}
                                            </span>
                                        </span>
                                        <button
                                            type="button"
                                            className="btn-soft"
                                            disabled={busy}
                                            onClick={() => practise({ subject_ids: [w.subject_id], topic_ids: [w.id] })}
                                        >
                                            {t('Practise')}
                                        </button>
                                    </li>
                                ))}
                            </ul>
                        </section>
                    )}
                </div>

                {rest.length > 0 && (
                    <section>
                        <h2 className="font-display text-2xl font-bold">{t('The days ahead')}</h2>
                        <ol className="mt-3 grid gap-3">
                            {rest.map((d) => (
                                <WeekDay key={d.date} day={d} />
                            ))}
                        </ol>
                    </section>
                )}
            </div>

            <p className="mt-6 text-sm text-mute">
                {plan.beyond > 0 &&
                    `${t('{0} chapters do not fit before the exam, so the most important ones come first.', plan.beyond)} `}
                {t('The plan changes with your answers. A chapter leaves it when you are strong in it.')}
            </p>
        </AppLayout>
    );
}
