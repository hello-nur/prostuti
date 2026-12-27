import { Link, useForm } from '@inertiajs/react';
import { useState } from 'react';
import Icon from '@/components/Icon';
import { choice, Step } from '@/components/Step';
import { say, t } from '@/lib/lang';
import { lengthName, taka } from './text';
import type { PlanLength, PlanView } from './types';

function CopyNumber({ text }: { text: string }) {
    const [copied, setCopied] = useState(false);

    return (
        <button
            type="button"
            className="btn-soft shrink-0"
            onClick={() =>
                void navigator.clipboard.writeText(text).then(
                    () => {
                        setCopied(true);
                        setTimeout(() => setCopied(false), 2000);
                    },
                    () => {},
                )
            }
        >
            <Icon name={copied ? 'check' : 'copy'} className="size-4 text-pri" />
            <span aria-live="polite">{copied ? t('Copied') : t('Copy')}</span>
        </button>
    );
}

/** Three steps from top to bottom: where to pay, send the money, tell us the transaction. */
export default function PayForm({
    view,
    length,
    forChild,
}: {
    view: PlanView;
    length: PlanLength;
    /** The child's name, when a parent pays. */
    forChild?: string;
}) {
    const form = useForm({ method: view.ways[0].key, sender: '', trx_id: '', agree: false });
    const errors = form.errors as Record<string, string | undefined>;
    const way = view.ways.find((w) => w.key === form.data.method) ?? view.ways[0];
    // A bank account, or another way that may have no mobile number.
    const bank = way.key === 'bank' || way.key === 'other';
    const note = say(way.note_en, way.note_bn);
    const problem = (field: string) =>
        errors[field] && (
            <span id={`${field}-error`} role="alert" className="mt-1 block text-sm text-bad">
                {errors[field]}
            </span>
        );

    return (
        <form
            className="grid gap-4 lg:grid-cols-2"
            onSubmit={(e) => {
                e.preventDefault();
                form.transform((data) => ({ ...data, length: length.key, amount: length.amount }));
                form.post(view.post_to, { preserveScroll: true, onSuccess: () => form.reset() });
            }}
        >
            <div className="grid content-start gap-4">
                <Step n={1} title={t('How to pay')}>
                    <div className="flex flex-wrap gap-2">
                        {view.ways.map((w) => (
                            <button
                                key={w.key}
                                type="button"
                                aria-pressed={w.key === way.key}
                                onClick={() => form.setData('method', w.key)}
                                className={`${choice(w.key === way.key)} min-w-24`}
                            >
                                {say(w.name_en, w.name_bn)}
                            </button>
                        ))}
                    </div>
                </Step>
                <Step n={2} title={t('Send {0}', taka(length.amount))}>
                    <p className="text-sm text-mute">
                        {way.key === 'bank'
                            ? t('To this bank account:')
                            : way.key === 'other'
                              ? t('To this account:')
                              : way.business
                                ? t('Open {0}, choose “Payment”, and pay to:', say(way.name_en, way.name_bn))
                                : t('Open {0}, choose “Send Money”, and send to:', say(way.name_en, way.name_bn))}
                    </p>
                    <div className="mt-2 flex items-center gap-3 rounded-xl bg-bg p-3">
                        <span
                            className={`min-w-0 flex-1 font-semibold break-words whitespace-pre-line ${bank ? '' : 'text-xl tracking-wide tabular-nums'}`}
                        >
                            {way.number}
                        </span>
                        <CopyNumber text={way.number} />
                    </div>
                    {note && <p className="mt-3 text-sm whitespace-pre-line">{note}</p>}
                </Step>
            </div>
            <Step n={3} title={t('Tell us about the payment')}>
                <label className="block text-sm font-medium">
                    {bank ? t('Name or number of the account it came from') : t('Mobile number it was sent from')}
                    <input
                        className="field mt-1"
                        inputMode={bank ? 'text' : 'tel'}
                        autoComplete="off"
                        maxLength={60}
                        value={form.data.sender}
                        aria-invalid={!!errors.sender}
                        aria-describedby={errors.sender ? 'sender-error' : undefined}
                        onChange={(e) => form.setData('sender', e.target.value)}
                    />
                    {problem('sender')}
                </label>
                <label className="mt-4 block text-sm font-medium">
                    {t('Transaction ID (TrxID)')}
                    <input
                        className="field mt-1 font-mono uppercase"
                        autoComplete="off"
                        autoCapitalize="characters"
                        spellCheck={false}
                        maxLength={60}
                        value={form.data.trx_id}
                        aria-invalid={!!errors.trx_id}
                        aria-describedby={errors.trx_id ? 'trx_id-error' : undefined}
                        onChange={(e) => form.setData('trx_id', e.target.value)}
                    />
                    <span className="mt-1 block text-xs font-normal text-mute">
                        {t('It is in the message that came after paying.')}
                    </span>
                    {problem('trx_id')}
                </label>
                <label className="mt-4 flex items-start gap-3 text-sm">
                    <input
                        type="checkbox"
                        className="mt-0.5 size-5 shrink-0 accent-pri"
                        checked={form.data.agree}
                        onChange={(e) => form.setData('agree', e.target.checked)}
                    />
                    <span>
                        {forChild || view.plan === 'teacher'
                            ? t('I am 18 or older, and I read the')
                            : t('I am 18 or older, or my parent said yes, and I read the')}{' '}
                        <Link href="/terms#paid-plans" className="font-semibold text-pri hover:underline">
                            {t('terms of paid plans')}
                        </Link>
                        {problem('agree')}
                    </span>
                </label>
                {problem('payment')}
                <button className="btn-pri mt-5 w-full py-3 text-base" disabled={form.processing}>
                    {form.processing ? t('Sending…') : t('Send for {0}', lengthName[length.key])}
                </button>
                <p className="mt-2 text-xs text-mute">
                    {view.auto
                        ? t('We look for the payment by itself, day and night. If it is not found, a person checks it.')
                        : t('A person checks every payment.')}
                </p>
            </Step>
        </form>
    );
}
