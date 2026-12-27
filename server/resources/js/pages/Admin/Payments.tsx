import { Link, router, useForm } from '@inertiajs/react';
import { useState } from 'react';
import { confirmAction } from '@/components/confirm';
import Pager from '@/components/Pager';
import AdminLayout from '@/layouts/AdminLayout';
import type { Paginated } from '@/types';

type Status = 'waiting' | 'approved' | 'refused' | 'refunded';

interface Person {
    id: number;
    name: string;
    email: string | null;
    phone: string | null;
}

interface Payment {
    id: number;
    plan: 'student' | 'teacher';
    days: number;
    amount: number;
    method: 'bkash' | 'nagad' | 'bank';
    sender: string;
    trx_id: string;
    status: Status;
    note: string | null;
    checked_at: string | null;
    created_at: string;
    user?: Person | null;
    payer?: Person | null;
    checker?: Person | null;
}

interface Filters {
    status: string;
    search: string;
}

const statuses: [string, string][] = [
    ['', 'All'],
    ['waiting', 'To check'],
    ['approved', 'Approved'],
    ['refused', 'Refused'],
    ['refunded', 'Returned'],
];
const look: Record<Status, string> = {
    waiting: 'bg-warn-soft text-warn',
    approved: 'bg-ok-soft text-ok',
    refused: 'bg-bad-soft text-bad',
    refunded: 'bg-line text-mute',
};
const planName = { student: 'Prostuti Plus', teacher: 'Teacher Pro' };
const wayName = { bkash: 'bKash', nagad: 'Nagad', bank: 'Bank' };
const time = (at: string) =>
    new Date(at).toLocaleString('en-GB', { dateStyle: 'medium', timeStyle: 'short', timeZone: 'Asia/Dhaka' });

function PaymentCard({ payment: p }: { payment: Payment }) {
    // Which answer needs a reason first.
    const [asking, setAsking] = useState<'refused' | 'refunded' | null>(null);
    const form = useForm({ status: '', note: '' });
    const send = (status: Status) => {
        form.transform((data) => ({ ...data, status }));
        form.put(`/admin/payments/${p.id}`, { preserveScroll: true, onSuccess: () => setAsking(null) });
    };
    const approve = async () => {
        const sure = await confirmAction({
            title: `Approve Tk ${p.amount}?`,
            text: `Only if ${p.trx_id} is in your own ${wayName[p.method]} statement with this amount. ${p.user?.name ?? 'The person'} gets ${p.days} days of ${planName[p.plan]}.`,
            confirm: 'Approve',
            icon: 'question',
        });
        if (sure) send('approved');
    };

    return (
        <li className="card p-4">
            <div className="flex flex-wrap items-start gap-x-6 gap-y-3">
                <div className="min-w-0 flex-1 basis-56">
                    <p className="flex flex-wrap items-center gap-2">
                        <span className="font-semibold">{p.user?.name ?? 'Deleted account'}</span>
                        <span className={`chip ${look[p.status]}`}>
                            {statuses.find(([key]) => key === p.status)?.[1]}
                        </span>
                    </p>
                    <p className="text-sm break-words text-mute">
                        {p.user?.phone ?? p.user?.email}
                        {p.payer && p.payer.id !== p.user?.id && ` · paid by ${p.payer.name}, a parent`}
                    </p>
                    <p className="mt-1 text-sm">
                        {planName[p.plan]}, {p.days} days
                    </p>
                </div>
                <dl className="grid grid-cols-[auto_1fr] gap-x-3 gap-y-0.5 text-sm">
                    <dt className="text-mute">Amount</dt>
                    <dd className="font-semibold tabular-nums">Tk {p.amount.toLocaleString('en-US')}</dd>
                    <dt className="text-mute">Transaction</dt>
                    <dd className="font-mono font-semibold break-all">{p.trx_id}</dd>
                    <dt className="text-mute">{wayName[p.method]} from</dt>
                    <dd className="tabular-nums">{p.sender || 'removed'}</dd>
                    <dt className="text-mute">Sent</dt>
                    <dd>{time(p.created_at)}</dd>
                </dl>
            </div>
            {p.checked_at && (
                <p className="mt-3 text-sm text-mute">
                    Checked {time(p.checked_at)}
                    {p.checker && ` by ${p.checker.name}`}
                    {p.note && `: ${p.note}`}
                </p>
            )}
            {asking ? (
                <form
                    className="mt-3"
                    onSubmit={(e) => {
                        e.preventDefault();
                        send(asking);
                    }}
                >
                    <label className="block text-sm font-medium">
                        {asking === 'refused'
                            ? 'Why? They read this.'
                            : 'Send the money back first, then write how. They read this.'}
                        <input
                            className="field mt-1"
                            maxLength={300}
                            placeholder={
                                asking === 'refused'
                                    ? 'We did not find this transaction.'
                                    : 'Sent back to the same number.'
                            }
                            value={form.data.note}
                            onChange={(e) => form.setData('note', e.target.value)}
                        />
                    </label>
                    {form.errors.note && <p className="mt-1 text-sm text-bad">{form.errors.note}</p>}
                    <div className="mt-2 flex gap-2">
                        <button className="btn-bad" disabled={form.processing}>
                            {asking === 'refused' ? 'Refuse' : 'Mark as returned'}
                        </button>
                        <button type="button" className="btn-soft" onClick={() => setAsking(null)}>
                            Cancel
                        </button>
                    </div>
                </form>
            ) : (
                <div className="mt-3 flex flex-wrap gap-2 empty:hidden">
                    {p.status === 'waiting' && (
                        <>
                            <button
                                type="button"
                                className="btn-pri"
                                disabled={form.processing}
                                onClick={() => void approve()}
                            >
                                Approve
                            </button>
                            <button type="button" className="btn-soft" onClick={() => setAsking('refused')}>
                                Refuse
                            </button>
                        </>
                    )}
                    {p.status === 'approved' && (
                        <button type="button" className="btn-soft" onClick={() => setAsking('refunded')}>
                            Money returned
                        </button>
                    )}
                </div>
            )}
            {form.errors.status && <p className="mt-2 text-sm text-bad">{form.errors.status}</p>}
        </li>
    );
}

function GiveDays() {
    const form = useForm({ who: '', days: 30, note: '' });

    return (
        <details className="card mt-4 p-4">
            <summary className="font-semibold">Give someone free days · ফ্রি দিন দিন</summary>
            <form
                className="mt-3 grid items-start gap-3 sm:grid-cols-[2fr_1fr_2fr_auto]"
                onSubmit={(e) => {
                    e.preventDefault();
                    form.post('/admin/plan-days', { preserveScroll: true, onSuccess: () => form.reset() });
                }}
            >
                <label className="block text-sm">
                    Email or mobile number
                    <input
                        className="field mt-1"
                        value={form.data.who}
                        onChange={(e) => form.setData('who', e.target.value)}
                    />
                    {form.errors.who && <span className="text-bad">{form.errors.who}</span>}
                </label>
                <label className="block text-sm">
                    Days
                    <input
                        type="number"
                        min={1}
                        max={366}
                        className="field mt-1"
                        value={form.data.days}
                        onChange={(e) => form.setData('days', Number(e.target.value))}
                    />
                    {form.errors.days && <span className="text-bad">{form.errors.days}</span>}
                </label>
                <label className="block text-sm">
                    Reason, for the staff history
                    <input
                        className="field mt-1"
                        maxLength={300}
                        value={form.data.note}
                        onChange={(e) => form.setData('note', e.target.value)}
                    />
                    {form.errors.note && <span className="text-bad">{form.errors.note}</span>}
                </label>
                <button className="btn-pri sm:mt-6" disabled={form.processing}>
                    Give days
                </button>
            </form>
            <p className="mt-2 text-xs text-mute">A student gets Plus and a teacher gets Teacher Pro.</p>
        </details>
    );
}

export default function Payments({
    payments,
    filters,
    totals,
    open,
}: {
    payments: Paginated<Payment>;
    filters: Filters;
    totals: { month: number; payments: number; plus: number; pro: number };
    open: boolean;
}) {
    const [search, setSearch] = useState(filters.search ?? '');
    const apply = (changes: Partial<Filters>) => {
        const next = { ...filters, ...changes };
        router.get('/admin/payments', Object.fromEntries(Object.entries(next).filter(([, v]) => v)), {
            preserveState: true,
            replace: true,
        });
    };
    const numbers: [string, string][] = [
        ['Approved this month', `Tk ${totals.month.toLocaleString('en-US')}`],
        ['Payments this month', String(totals.payments)],
        ['Students with Plus now', String(totals.plus)],
        ['Teachers with Pro now', String(totals.pro)],
    ];

    return (
        <AdminLayout title="Payments">
            <h1 className="text-2xl font-bold">Payments · পেমেন্ট</h1>
            <p className="mt-1 text-sm text-mute">
                Find each transaction in your own bKash, Nagad or bank statement, then approve it. Prices are in{' '}
                <Link href="/admin/plans" className="font-medium text-pri hover:underline">
                    Plans and prices
                </Link>
                .
            </p>

            <dl className="mt-4 grid grid-cols-2 gap-3 lg:grid-cols-4">
                {numbers.map(([label, value]) => (
                    <div key={label} className="card flex flex-col-reverse justify-end p-4">
                        <dt className="text-sm text-mute">{label}</dt>
                        <dd className="text-2xl font-bold tabular-nums">{value}</dd>
                    </div>
                ))}
            </dl>
            <GiveDays />

            <div className="mt-6 flex flex-wrap items-center gap-2">
                {statuses.map(([key, label]) => (
                    <button
                        key={key}
                        type="button"
                        aria-pressed={(filters.status ?? '') === key}
                        onClick={() => apply({ status: key })}
                        className={(filters.status ?? '') === key ? 'btn-pri' : 'btn-soft'}
                    >
                        {label}
                    </button>
                ))}
                <form
                    className="w-full sm:ml-auto sm:w-72"
                    onSubmit={(e) => {
                        e.preventDefault();
                        apply({ search });
                    }}
                >
                    <input
                        className="field"
                        type="search"
                        aria-label="Search payments"
                        placeholder="Transaction, number or name"
                        value={search}
                        onChange={(e) => setSearch(e.target.value)}
                    />
                </form>
            </div>
            {payments.data.length === 0 ? (
                <div className="card mt-3 p-8 text-center">
                    <p className="font-semibold">No payments here</p>
                    <p className="mt-1 text-sm text-mute">
                        {open
                            ? 'New ones come here, and the bell tells you.'
                            : 'Nobody can pay yet. Turn on a way to pay in Plans and prices.'}
                    </p>
                </div>
            ) : (
                <ul className="mt-3 grid gap-3">
                    {payments.data.map((p) => (
                        <PaymentCard key={`${p.id}-${p.status}`} payment={p} />
                    ))}
                </ul>
            )}
            <Pager page={payments} />
        </AdminLayout>
    );
}
