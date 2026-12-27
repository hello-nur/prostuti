import { router, usePoll } from '@inertiajs/react';
import { type ReactNode, useEffect, useRef, useState } from 'react';
import { confirmAction } from '@/components/confirm';
import Icon from '@/components/Icon';
import { t } from '@/lib/lang';
import PayForm from './PayForm';
import PlanHero from './PlanHero';
import PlanTable from './PlanTable';
import { fullDay, statusLook, statusText, taka, wayName } from './text';
import type { PlanLength, PlanPayment, PlanView } from './types';

function PaymentRow({ payment }: { payment: PlanPayment }) {
    const takeBack = async () => {
        const sure = await confirmAction({
            title: t('Take this payment back?'),
            text: t('Do this only if you typed something wrong. It does not return money.'),
            confirm: t('Take back'),
        });
        if (sure) router.delete(`/plan-payments/${payment.id}`, { preserveScroll: true });
    };

    return (
        <li className="flex flex-wrap items-center gap-x-4 gap-y-1 p-4">
            <span className="min-w-0 flex-1 basis-56">
                <b className="tabular-nums">{taka(payment.amount)}</b> · {t('{0} days', payment.days)}
                <span className="block text-sm text-mute">
                    {fullDay(payment.sent_at)} · {wayName[payment.method]}
                    {payment.trx_id && <span className="font-mono"> · {payment.trx_id}</span>}
                    {!payment.mine && ` · ${t('Paid by a parent')}`}
                </span>
                {payment.note && <span className="mt-1 block text-sm">{payment.note}</span>}
            </span>
            <span className={`chip ${statusLook[payment.status]}`}>{statusText[payment.status]}</span>
            {payment.status === 'waiting' && payment.mine && (
                <button type="button" className="btn-soft" onClick={() => void takeBack()}>
                    {t('Take back')}
                </button>
            )}
        </li>
    );
}

/** A whole plan page below its layout: the price, the comparison, paying, past payments and common questions. */
export default function PlanBody({
    view,
    title,
    text,
    forChild,
    children,
}: {
    view: PlanView;
    title: string;
    text: string;
    forChild?: string;
    /** What only this page has, between the comparison and the questions. */
    children?: ReactNode;
}) {
    const [key, setKey] = useState<PlanLength['key']>(view.lengths[0]?.key ?? 'month');
    const [paying, setPaying] = useState(false);
    const pay = useRef<HTMLElement>(null);
    const length = view.lengths.find((l) => l.key === key) ?? view.lengths[0];
    const waiting = view.payments.some((p) => p.status === 'waiting');
    // The answer can come any second, so the page looks for it.
    const { start, stop } = usePoll(10_000, { only: ['view'] }, { autoStart: false });
    useEffect(() => {
        if (!waiting) return;
        start();
        return stop;
    }, [waiting, start, stop]);
    const open = paying && view.can_pay && !waiting && !!length;

    useEffect(() => {
        if (!open) return;
        const calm = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
        pay.current?.scrollIntoView({ behavior: calm ? 'auto' : 'smooth', block: 'start' });
    }, [open]);

    const questions: [string, string][] = [
        [
            t('Is money taken every month by itself?'),
            t('No. Each payment is for a number of days. When they end, the free plan is back until the next payment.'),
        ],
        [
            t('What happens to my work when the plan ends?'),
            t('Nothing is deleted. Answers, progress and papers all stay.'),
        ],
        ...(view.refund_days > 0
            ? ([
                  [
                      t('Can I get my money back?'),
                      t(
                          'Yes, within {0} days of paying. Write to support with the transaction ID, and we send it back.',
                          view.refund_days,
                      ),
                  ],
              ] as [string, string][])
            : []),
    ];

    return (
        <>
            <PlanHero
                view={view}
                title={title}
                text={text}
                length={length}
                onLength={setKey}
                onPay={() => setPaying(true)}
                paying={open}
            />

            {open && (
                <section ref={pay} className="mt-8 scroll-mt-20" aria-labelledby="pay">
                    <h2 id="pay" className="mb-3 font-display text-2xl font-bold">
                        {t('Pay in three steps')}
                    </h2>
                    <PayForm view={view} length={length} forChild={forChild} />
                </section>
            )}

            {view.payments.length > 0 && (
                <section className="mt-8" aria-labelledby="payments">
                    <h2 id="payments" className="font-display text-2xl font-bold">
                        {t('Payments')}
                    </h2>
                    <ul className="card mt-3 divide-y divide-line">
                        {view.payments.map((p) => (
                            <PaymentRow key={p.id} payment={p} />
                        ))}
                    </ul>
                </section>
            )}

            <PlanTable view={view} />
            {children}

            <section className="mt-8" aria-labelledby="questions">
                <h2 id="questions" className="font-display text-2xl font-bold">
                    {t('Good to know')}
                </h2>
                <div className="card mt-3 divide-y divide-line">
                    {questions.map(([q, a]) => (
                        <details key={q} className="group">
                            <summary className="flex min-h-12 list-none items-center gap-3 px-4 py-3 font-semibold outline-none focus-visible:ring-2 focus-visible:ring-pri/40 [&::-webkit-details-marker]:hidden">
                                <span className="flex-1">{q}</span>
                                <Icon name="chevron" className="size-4 text-mute transition group-open:rotate-180" />
                            </summary>
                            <p className="px-4 pb-4 text-mute">{a}</p>
                        </details>
                    ))}
                </div>
            </section>
        </>
    );
}
