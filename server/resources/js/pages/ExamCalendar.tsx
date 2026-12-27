import { Link, router } from '@inertiajs/react';
import { useState } from 'react';
import EmptyState from '@/components/EmptyState';
import Icon from '@/components/Icon';
import { dayOf, daysLeft, daysTo, showDay, showTime } from '@/components/examDates';
import { usePages } from '@/components/Pager';
import AppLayout from '@/layouts/AppLayout';
import { say, t } from '@/lib/lang';
import type { ExamDates } from '@/types';

interface CalendarExam extends ExamDates {
    following: boolean;
}

export default function ExamCalendar({
    exams,
    all,
    today,
    remind_days,
    details,
}: {
    exams: CalendarExam[];
    all: boolean;
    today: string;
    remind_days: number;
    details: boolean;
}) {
    const [mine, setMine] = useState(false);
    const following = exams.filter((e) => e.following);
    const shown = mine ? following : exams;
    const ahead = (e: CalendarExam) => !!e.exam_on && daysTo(e.exam_on, today) >= 0;
    // With every group listed, the nearest exam may be another group's, so only a followed one is shown on top.
    const next = following.find(ahead) ?? (all ? undefined : exams.find(ahead));
    // Dated exams first by month, then those without a date, then finished ones: one list in pages.
    const ordered = [
        ...shown.filter(ahead),
        ...shown.filter((e) => !e.exam_on),
        ...shown.filter((e) => e.exam_on && !ahead(e)),
    ];
    const { shown: onPage, pager } = usePages(ordered, 20, String(mine));
    const months = new Map<string, CalendarExam[]>();
    for (const e of onPage.filter(ahead)) {
        const month = e.exam_on!.slice(0, 7);
        months.set(month, [...(months.get(month) ?? []), e]);
    }
    const undated = onPage.filter((e) => !e.exam_on);
    const sat = onPage.filter((e) => e.exam_on && !ahead(e));
    const tab = (on: boolean) => (on ? 'btn-pri py-2' : 'btn-soft py-2');
    const list = (items: CalendarExam[]) => (
        <ul className="grid gap-3 lg:grid-cols-2">
            {items.map((e) => (
                <ExamCard key={e.id} exam={e} today={today} details={details} />
            ))}
        </ul>
    );

    return (
        <AppLayout title={t('Exam calendar')}>
            <h1 className="text-2xl font-bold">{t('Exam calendar')}</h1>
            <p className="mt-1 text-mute">
                {t('Dates to apply, print your admit card, sit the exam and see the result.')}
            </p>

            {next && <NextExam exam={next} today={today} />}

            <div className="mt-6 flex flex-wrap items-center gap-2">
                <div className="flex gap-2" role="group" aria-label={t('Which exams')}>
                    <button type="button" className={tab(!mine)} aria-pressed={!mine} onClick={() => setMine(false)}>
                        {t('All exams')}
                    </button>
                    <button type="button" className={tab(mine)} aria-pressed={mine} onClick={() => setMine(true)}>
                        {t('My exams ({0})', following.length)}
                    </button>
                </div>
                {!mine && (
                    <Link
                        href={all ? '/exam-calendar' : '/exam-calendar?groups=all'}
                        preserveScroll
                        className="px-1 py-2 text-sm font-medium text-pri hover:underline"
                    >
                        {all ? t('Only my group') : t('Show every group')}
                    </Link>
                )}
            </div>
            <p className="mt-3 text-sm text-mute">
                {remind_days > 1
                    ? t(
                          'Tap “I will sit this” and we remind you {0} days before the exam and the day before, and tell you if the date changes.',
                          remind_days,
                      )
                    : remind_days === 1
                      ? t('Tap “I will sit this” and we remind you the day before, and tell you if the date changes.')
                      : t('Tap “I will sit this” to keep an exam on your own list.')}
            </p>

            {shown.length === 0 &&
                (mine ? (
                    <EmptyState
                        icon="calendar"
                        text={t('No exams on your list yet. Tap “I will sit this” on an exam.')}
                    />
                ) : (
                    <EmptyState
                        icon="calendar"
                        text={t('No exam dates for your group yet. They show here as soon as they are announced.')}
                        href={all ? '/dashboard' : '/exam-calendar?groups=all'}
                        action={all ? t('Go to Home') : t('Show every group')}
                    />
                ))}

            <div data-list>
                {[...months].map(([month, items]) => (
                    <section key={month} className="mt-8" aria-labelledby={`month-${month}`}>
                        <h2 id={`month-${month}`} className="mb-3 text-lg font-semibold">
                            {showDay(`${month}-01`, { month: 'long', year: 'numeric' })}
                        </h2>
                        {list(items)}
                    </section>
                ))}
                {undated.length > 0 && (
                    <section className="mt-8" aria-labelledby="undated">
                        <h2 id="undated" className="mb-3 text-lg font-semibold">
                            {t('Exam date not announced yet')}
                        </h2>
                        {list(undated)}
                    </section>
                )}
                {sat.length > 0 && (
                    <section className="mt-8" aria-labelledby="sat">
                        <h2 id="sat" className="mb-3 text-lg font-semibold">
                            {t('Exam finished, result next')}
                        </h2>
                        {list(sat)}
                    </section>
                )}
                {pager}
            </div>
        </AppLayout>
    );
}

function when(exam: ExamDates): string {
    const day = showDay(exam.exam_on!, { weekday: 'long', day: 'numeric', month: 'long' });
    return exam.exam_time ? `${day}, ${showTime(exam.exam_time)}` : day;
}

function NextExam({ exam, today }: { exam: CalendarExam; today: string }) {
    const days = daysTo(exam.exam_on!, today);

    return (
        <section
            className="mt-5 flex items-center gap-4 rounded-2xl bg-band p-5 text-band-ink"
            aria-label={t('Next exam')}
        >
            <span className="grid min-w-20 shrink-0 place-items-center rounded-2xl bg-white/10 px-3 py-3 text-center">
                <b className="font-display text-4xl leading-none tabular-nums">{days}</b>
                <span className="mt-1 text-sm">{days === 1 ? t('day left') : t('days left')}</span>
            </span>
            <span className="min-w-0">
                <span className="block text-sm text-band-mute">
                    {exam.following ? t('Your next exam') : t('Next exam for your group')}
                </span>
                <span className="block text-lg leading-snug font-semibold">{say(exam.title_en, exam.title_bn)}</span>
                <span className="block text-sm text-band-mute">{when(exam)}</span>
            </span>
        </section>
    );
}

function ExamCard({ exam, today, details }: { exam: CalendarExam; today: string; details: boolean }) {
    const [busy, setBusy] = useState(false);
    const days = exam.exam_on ? daysTo(exam.exam_on, today) : null;
    const follow = () => {
        const url = `/exam-calendar/${exam.id}/follow`;
        const options = {
            preserveScroll: true,
            preserveState: true,
            onStart: () => setBusy(true),
            onFinish: () => setBusy(false),
        };
        if (exam.following) router.delete(url, options);
        else router.post(url, {}, options);
    };
    const opens = !!exam.apply_from && daysTo(exam.apply_from, today) > 0;
    const steps = [
        opens
            ? { label: t('Apply from'), day: exam.apply_from!.slice(0, 10) }
            : { label: t('Apply by'), day: dayOf(exam.deadline) },
        { label: t('Admit card'), day: exam.admit_card_on },
        { label: t('Exam'), day: exam.exam_on },
        { label: t('Result'), day: exam.result_on },
    ];
    const nextStep = steps.findIndex((s) => s.day && daysTo(s.day, today) >= 0);

    return (
        <li className={`card flex flex-col p-4 ${exam.following ? 'border-pri' : ''}`}>
            <div className="flex items-start gap-3">
                <span className="grid w-14 shrink-0 place-items-center rounded-xl bg-pri-soft py-2 text-center text-pri">
                    {exam.exam_on ? (
                        <>
                            <b className="text-xl leading-none tabular-nums">
                                {showDay(exam.exam_on, { day: 'numeric' })}
                            </b>
                            <span className="mt-1 text-xs">{showDay(exam.exam_on, { month: 'short' })}</span>
                        </>
                    ) : (
                        <Icon name="calendar" className="size-6" />
                    )}
                </span>
                <div className="min-w-0 flex-1">
                    <h3 className="leading-snug font-semibold">{say(exam.title_en, exam.title_bn)}</h3>
                    <p className="text-sm text-mute">{exam.organisation}</p>
                    <p className="mt-1 flex flex-wrap items-center gap-x-2 gap-y-1 text-sm">
                        {days !== null && days >= 0 && (
                            <span className={`font-semibold ${days <= 7 ? 'text-warn' : 'text-pri'}`}>
                                {daysLeft(days)}
                            </span>
                        )}
                        {exam.exam_on && exam.exam_time && <span>{showTime(exam.exam_time)}</span>}
                        {exam.dates_tentative && (
                            <span className="chip bg-warn-soft text-warn">{t('Dates may change')}</span>
                        )}
                    </p>
                </div>
            </div>

            <dl className="mt-4 grid grid-cols-2 gap-2 text-sm sm:grid-cols-4">
                {steps.map((s, i) => (
                    <div
                        key={s.label}
                        className={`rounded-lg px-2.5 py-2 ${i === nextStep ? 'bg-pri-soft text-pri' : 'bg-bg'}`}
                    >
                        <dt className={i === nextStep ? '' : 'text-mute'}>{s.label}</dt>
                        <dd
                            className={`font-medium ${s.day && daysTo(s.day, today) < 0 ? 'text-mute line-through' : ''}`}
                        >
                            {s.day ? showDay(s.day) : t('Not yet')}
                        </dd>
                    </div>
                ))}
            </dl>

            <div className="mt-auto flex flex-wrap items-center gap-x-4 gap-y-2 pt-4">
                <button
                    type="button"
                    className={exam.following ? 'btn-soft py-2' : 'btn-pri py-2'}
                    aria-pressed={exam.following}
                    disabled={busy}
                    onClick={follow}
                >
                    {exam.following && <Icon name="check" className="size-4" />}
                    {exam.following
                        ? t('On my list')
                        : days !== null && days < 0
                          ? t('Follow the result')
                          : t('I will sit this')}
                </button>
                {details && (
                    <a
                        href={`/circulars/${exam.id}-${exam.slug}`}
                        className="py-1 text-sm font-medium text-pri hover:underline"
                    >
                        {t('Details')}
                    </a>
                )}
                <a
                    href={exam.link}
                    target="_blank"
                    rel="noopener noreferrer"
                    className="py-1 text-sm font-medium text-pri hover:underline"
                >
                    {t('Official site ↗')}
                </a>
            </div>
        </li>
    );
}
