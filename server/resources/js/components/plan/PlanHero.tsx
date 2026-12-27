import type { ReactNode } from 'react';
import Icon from '@/components/Icon';
import { t } from '@/lib/lang';
import { dayAndTime, fullDay, lengthName, planName, taka } from './text';
import type { PlanLength, PlanView } from './types';

const days = [t('Sat'), t('Sun'), t('Mon'), t('Tue'), t('Wed'), t('Thu'), t('Fri')];

/** A week of the exam plan: two days done, today lit, and a mock test on Friday. */
function WeekArt() {
    return (
        <div aria-hidden="true" className="mt-6 grid max-w-md grid-cols-7 gap-1.5">
            {days.map((day, i) => (
                <div
                    key={day}
                    className={`flex flex-col items-center gap-1.5 rounded-xl py-2 text-xs font-semibold ${
                        i === 2 ? 'bg-sun text-sun-ink' : 'bg-white/10 text-board-mute'
                    }`}
                >
                    {day}
                    <Icon name={i < 2 ? 'check' : i === 6 ? 'timer' : 'book'} className="size-4" />
                </div>
            ))}
        </div>
    );
}

/** One question paper as four sets. */
function SetsArt() {
    return (
        <div aria-hidden="true" className="mt-6 flex h-28 items-end">
            {['A', 'B', 'C', 'D'].map((set, i) => (
                <div
                    key={set}
                    style={{ rotate: `${(i - 1.5) * 5}deg`, translate: `0 ${Math.abs(i - 1.5) * 5}px` }}
                    className="-ml-3 h-26 w-20 rounded-lg bg-paper p-2 text-paper-ink shadow-[0_6px_16px_rgb(0_0_0/.25)] first:ml-0"
                >
                    <span className="grid size-6 place-items-center rounded-full bg-sun text-xs font-bold text-sun-ink">
                        {set}
                    </span>
                    {[70, 90, 55, 80].map((width) => (
                        <span
                            key={width}
                            style={{ width: `${width}%` }}
                            className="mt-1.5 block h-1 rounded-full bg-paper-ink/20"
                        />
                    ))}
                </div>
            ))}
        </div>
    );
}

/** What one month costs in a longer length, when that is less than a single month. */
function perMonth(length: PlanLength, all: PlanLength[]) {
    const month = all.find((l) => l.key === 'month');
    const each = Math.round(length.amount / (length.key === 'year' ? 12 : 3));
    return length.key !== 'month' && month && each < month.amount ? t('About {0} a month', taka(each)) : '';
}

/** The top of a plan page: what the plan is for, and beside it the price or how long the plan still runs. */
export default function PlanHero({
    view,
    title,
    text,
    length,
    onLength,
    onPay,
    paying,
}: {
    view: PlanView;
    title: string;
    text: string;
    length: PlanLength | undefined;
    onLength: (key: PlanLength['key']) => void;
    onPay: () => void;
    /** The form below is open. */
    paying: boolean;
}) {
    const waiting = view.payments.find((p) => p.status === 'waiting');
    // On for now, while the payment is looked for.
    const trial = !!view.until && waiting?.trial_until === view.until;
    let action: ReactNode;
    if (waiting) {
        action = (
            <p className="flex items-start gap-2 rounded-xl bg-warn-soft p-3 text-sm font-medium text-warn">
                <Icon name="timer" className="mt-0.5 size-4" />
                <span>
                    {trial && (
                        <b className="block">{t('The plan is on until {0} while we check', dayAndTime(view.until!))}</b>
                    )}
                    {t('We are checking the payment. The answer comes here and under the bell.')}
                </span>
            </p>
        );
    } else if (!view.can_pay) {
        action = (
            <p className="rounded-xl bg-pri-soft p-3 text-sm font-medium text-ink">
                {t('Payment opens soon. Everything that is free works as always.')}
            </p>
        );
    } else {
        action = (
            <button type="button" onClick={onPay} aria-expanded={paying} className="btn-pri w-full py-3 text-base">
                {view.until ? t('Add more days') : t('Get {0}', planName[view.plan])}
                <Icon name="arrow" className="size-4" />
            </button>
        );
    }

    return (
        <section className="overflow-hidden rounded-3xl bg-board p-5 text-white sm:p-8 lg:grid lg:grid-cols-[1fr_21rem] lg:items-center lg:gap-10">
            <div>
                <p className="inline-flex items-center gap-1.5 rounded-full bg-sun px-3 py-1 text-sm font-bold text-sun-ink">
                    <Icon name="sparkles" className="size-4" />
                    {planName[view.plan]}
                </p>
                <h1 className="mt-4 max-w-xl font-display text-3xl leading-tight font-extrabold text-balance sm:text-4xl">
                    {title}
                </h1>
                <p className="mt-3 max-w-lg text-board-mute">{text}</p>
                {view.plan === 'student' ? <WeekArt /> : <SetsArt />}
            </div>

            <div className="mt-7 rounded-2xl bg-card p-4 text-ink shadow-[0_12px_32px_rgb(0_0_0/.22)] sm:p-5 lg:mt-0">
                {view.until && !trial && (
                    <p className="mb-4 flex items-start gap-2 rounded-xl bg-ok-soft p-3 text-sm font-semibold text-ok">
                        <Icon name="check" className="mt-0.5 size-4" />
                        {t('On until {0}', fullDay(view.until))}
                    </p>
                )}
                {length && (
                    <>
                        {view.lengths.length > 1 && (
                            <div
                                role="group"
                                aria-label={t('How long')}
                                className="mb-4 flex gap-1 rounded-xl bg-bg p-1 text-sm font-semibold"
                            >
                                {view.lengths.map((l) => (
                                    <button
                                        key={l.key}
                                        type="button"
                                        aria-pressed={l.key === length.key}
                                        onClick={() => onLength(l.key)}
                                        className={`min-h-10 flex-1 rounded-lg px-2 transition-colors outline-none focus-visible:ring-2 focus-visible:ring-pri/40 ${
                                            l.key === length.key
                                                ? 'bg-card text-pri shadow-[0_1px_4px_rgb(0_0_0/.14)]'
                                                : 'text-mute hover:text-ink'
                                        }`}
                                    >
                                        {lengthName[l.key]}
                                    </button>
                                ))}
                            </div>
                        )}
                        <p className="flex items-baseline gap-2">
                            <span className="font-display text-4xl font-extrabold tabular-nums">
                                {taka(length.amount)}
                            </span>
                            <span className="text-mute">{t('for {0} days', length.days)}</span>
                        </p>
                        <p className="mt-1 mb-4 text-sm text-mute">
                            {perMonth(length, view.lengths) || t('Paid once. Nothing is taken by itself.')}
                        </p>
                    </>
                )}
                {action}
            </div>
        </section>
    );
}
