import { Link, router, useForm, usePage } from '@inertiajs/react';
import { useState } from 'react';
import { type PaymentFilter, PaymentFilters } from '@/components/admin/PaymentFilters';
import { confirmAction } from '@/components/confirm';
import Icon from '@/components/Icon';
import Pager from '@/components/Pager';
import AdminLayout from '@/layouts/AdminLayout';
import type { Paginated } from '@/types';

interface Receipt {
    id: number;
    method: string;
    trx_id: string;
    /** 100 make a taka. */
    poisha: number;
    sender: string;
    source: 'phone' | 'staff';
    payment_id: number | null;
    created_at: string;
    payment?: { user?: { name: string } | null } | null;
}

interface Phone {
    id: number;
    name: string;
    seen_at: string | null;
    unread_at: string | null;
}

interface Way {
    key: string;
    name: string;
}

interface Filters extends PaymentFilter {
    used: string;
    search: string;
}

const APP = 'https://f-droid.org/en/packages/tech.bogomolov.incomingsmsgateway';
const BODY = '{"from": "%from%", "text": "%text%"}';
const time = (at: string) =>
    new Date(at).toLocaleString('en-GB', { dateStyle: 'medium', timeStyle: 'short', timeZone: 'Asia/Dhaka' });

function CopyLine({ label, text }: { label: string; text: string }) {
    const [copied, setCopied] = useState(false);

    return (
        <div>
            <p className="text-sm font-medium">{label}</p>
            <div className="mt-1 flex items-center gap-2 rounded-xl bg-bg p-2 pl-3">
                <code className="min-w-0 flex-1 text-sm break-all">{text}</code>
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
                    <Icon name={copied ? 'check' : 'copy'} className="size-4" />
                    <span aria-live="polite">{copied ? 'Copied' : 'Copy'}</span>
                </button>
            </div>
        </div>
    );
}

function Phones({ phones }: { phones: Phone[] }) {
    const { flash } = usePage();
    const added = (flash as { phone?: { name: string; url: string; secret: string } }).phone;
    const form = useForm({ name: '' });
    const remove = async (phone: Phone) => {
        const sure = await confirmAction({
            title: `Remove ${phone.name}?`,
            text: 'Its messages are refused from then on. Money it already reported stays here.',
            confirm: 'Remove',
        });
        if (sure) router.delete(`/admin/payment-phones/${phone.id}`, { preserveScroll: true });
    };

    return (
        <section className="card p-5" aria-labelledby="phones">
            <h2 id="phones" className="text-lg font-semibold">
                Phone that reports payments · পেমেন্ট জানানোর ফোন
            </h2>
            <p className="mt-1 text-sm text-mute">
                An app on your Android phone passes on only the messages of bKash, Nagad, Rocket or your bank, day and
                night. An old phone at home with that SIM, on charge and Wi-Fi, works well.
            </p>
            {phones.length > 0 && (
                <ul className="mt-4 divide-y divide-line rounded-xl border border-line">
                    {phones.map((phone) => (
                        <li key={phone.id} className="flex flex-wrap items-center gap-3 p-3">
                            <div className="min-w-0 flex-1 basis-52">
                                <p className="font-semibold">{phone.name}</p>
                                <p className={`text-sm ${phone.seen_at ? 'text-mute' : 'text-warn'}`}>
                                    {phone.seen_at
                                        ? `Last message ${time(phone.seen_at)}`
                                        : 'Nothing came from it yet. Press Test in the app.'}
                                </p>
                                {phone.unread_at && (
                                    <p className="text-sm text-mute">
                                        A message on {time(phone.unread_at)} was not about money received, or we could
                                        not read it.
                                    </p>
                                )}
                            </div>
                            <button type="button" className="btn-soft" onClick={() => void remove(phone)}>
                                Remove
                            </button>
                        </li>
                    ))}
                </ul>
            )}
            {added ? (
                <div className="mt-4 grid gap-4 rounded-xl border border-pri p-4">
                    <p className="font-semibold">
                        Set up {added.name} now. The secret is shown only this once; never send it to anyone.
                    </p>
                    <ol className="list-decimal space-y-2 pl-5 text-sm">
                        <li>
                            On the phone, install{' '}
                            <a href={APP} target="_blank" rel="noreferrer" className="font-medium text-pri underline">
                                SMS to URL Forwarder
                            </a>
                            , a free app, and allow it to read SMS.
                        </li>
                        <li>
                            Add one rule for each service. The sender is the name its messages come from, such as bKash,
                            NAGAD or 16216. Do not use *, so your other messages stay on the phone.
                        </li>
                        <li>
                            Paste the address and the text below, turn on “Sign with HMAC-SHA-256”, paste the secret.
                        </li>
                        <li>Press Test. This page then shows when the phone last sent something.</li>
                    </ol>
                    <CopyLine label="Address (URL)" text={added.url} />
                    <CopyLine label="Secret" text={added.secret} />
                    <CopyLine label="Text (JSON template)" text={BODY} />
                </div>
            ) : (
                <form
                    className="mt-4 flex flex-wrap items-end gap-3"
                    onSubmit={(e) => {
                        e.preventDefault();
                        form.post('/admin/payment-phones', { preserveScroll: true, onSuccess: () => form.reset() });
                    }}
                >
                    <label className="block min-w-48 flex-1 text-sm sm:max-w-xs">
                        Name of the phone
                        <input
                            className="field mt-1"
                            maxLength={60}
                            placeholder="Old Samsung at home"
                            value={form.data.name}
                            onChange={(e) => form.setData('name', e.target.value)}
                        />
                    </label>
                    <button className={phones.length > 0 ? 'btn-soft' : 'btn-pri'} disabled={form.processing}>
                        Connect a phone
                    </button>
                    {form.errors.name && <p className="w-full text-sm text-bad">{form.errors.name}</p>}
                </form>
            )}
        </section>
    );
}

function Paste({ ways }: { ways: Way[] }) {
    const form = useForm({ method: ways[0].key, text: '' });

    return (
        <details className="card mt-4 p-5">
            <summary className="font-semibold">Paste messages or a statement · নিজে যোগ করুন</summary>
            <form
                className="mt-4 grid gap-3"
                onSubmit={(e) => {
                    e.preventDefault();
                    form.post('/admin/payments/received', {
                        preserveScroll: true,
                        onSuccess: () => form.reset('text'),
                    });
                }}
            >
                <label className="block text-sm sm:max-w-xs">
                    Where it arrived
                    <select
                        className="field mt-1"
                        value={form.data.method}
                        onChange={(e) => form.setData('method', e.target.value)}
                    >
                        {ways.map((w) => (
                            <option key={w.key} value={w.key}>
                                {w.name}
                            </option>
                        ))}
                    </select>
                </label>
                <label className="block text-sm">
                    Whole messages, or one line for each: transaction ID, amount, sender
                    <textarea
                        className="field mt-1 h-32 font-mono text-sm"
                        placeholder={'DHA3B6TKY3  99  01812345678\nDHB1C2D3E4  249'}
                        value={form.data.text}
                        aria-invalid={!!form.errors.text}
                        onChange={(e) => form.setData('text', e.target.value)}
                    />
                </label>
                {form.errors.text && (
                    <p role="alert" className="text-sm break-words text-bad">
                        {form.errors.text}
                    </p>
                )}
                <div>
                    <button className="btn-pri" disabled={form.processing}>
                        Add and check
                    </button>
                </div>
            </form>
        </details>
    );
}

export default function Receipts({
    receipts,
    filters,
    phones,
    auto,
    ways,
}: {
    receipts: Paginated<Receipt>;
    filters: Filters;
    phones: Phone[];
    auto: boolean;
    ways: Way[];
}) {
    const [search, setSearch] = useState(filters.search);
    const apply = (changes: Partial<Filters>) =>
        router.get(
            '/admin/payments/received',
            Object.fromEntries(Object.entries({ ...filters, ...changes }).filter(([, v]) => v)),
            { preserveState: true, preserveScroll: true, replace: true },
        );
    const remove = async (r: Receipt) => {
        const sure = await confirmAction({
            title: `Remove ${r.trx_id}?`,
            text: 'Do this only if it was typed wrongly.',
            confirm: 'Remove',
        });
        if (sure) router.delete(`/admin/payments/received/${r.id}`, { preserveScroll: true });
    };

    return (
        <AdminLayout title="Money received">
            <h1 className="text-2xl font-bold">Money received · পাওয়া টাকা</h1>
            <p className="mt-1 mb-4 text-sm text-mute">
                What really arrived. The system compares every{' '}
                <Link href="/admin/payments" className="font-medium text-pri hover:underline">
                    payment
                </Link>{' '}
                with this list{auto ? ' and turns the plan on when it matches.' : '. Automatic approval is off in '}
                {!auto && (
                    <Link href="/admin/plans" className="font-medium text-pri hover:underline">
                        Plans and prices.
                    </Link>
                )}
            </p>
            <Phones phones={phones} />
            <Paste ways={ways} />

            <div className="mt-6 flex flex-wrap items-center gap-2">
                {[
                    ['', 'All'],
                    ['yes', 'Paid for a plan'],
                    ['no', 'Not used'],
                ].map(([key, label]) => (
                    <button
                        key={key}
                        type="button"
                        aria-pressed={filters.used === key}
                        onClick={() => apply({ used: key })}
                        className={filters.used === key ? 'btn-pri' : 'btn-soft'}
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
                        aria-label="Search money received"
                        placeholder="Transaction or number"
                        value={search}
                        onChange={(e) => setSearch(e.target.value)}
                    />
                </form>
            </div>
            <PaymentFilters ways={ways} filters={filters} onChange={apply} />

            {receipts.data.length === 0 ? (
                <p className="card mt-4 p-8 text-center text-mute">Nothing here yet.</p>
            ) : (
                <ul className="card mt-4 divide-y divide-line">
                    {receipts.data.map((r) => (
                        <li key={r.id} className="flex flex-wrap items-center gap-x-4 gap-y-1 p-4">
                            <div className="min-w-0 flex-1 basis-56">
                                <p>
                                    <b className="tabular-nums">Tk {(r.poisha / 100).toLocaleString('en-US')}</b>
                                    <span className="text-mute"> · {ways.find((w) => w.key === r.method)?.name}</span>
                                </p>
                                <p className="text-sm break-words text-mute">
                                    <span className="font-mono text-ink">{r.trx_id}</span>
                                    {r.sender && ` · from ${r.sender}`}
                                </p>
                                <p className="text-sm text-mute">
                                    {time(r.created_at)} · {r.source === 'phone' ? 'by the phone' : 'added by staff'}
                                </p>
                            </div>
                            {r.payment_id ? (
                                <Link
                                    href={`/admin/payments?search=${r.trx_id}`}
                                    className="chip bg-ok-soft text-ok outline-none hover:underline focus-visible:ring-2 focus-visible:ring-pri/40"
                                >
                                    Paid for {r.payment?.user?.name ?? 'a plan'}
                                </Link>
                            ) : (
                                <span className="chip bg-line text-mute">Not used</span>
                            )}
                            {r.source === 'staff' && !r.payment_id && (
                                <button type="button" className="btn-soft" onClick={() => void remove(r)}>
                                    Remove
                                </button>
                            )}
                        </li>
                    ))}
                </ul>
            )}
            <Pager page={receipts} />
        </AdminLayout>
    );
}
