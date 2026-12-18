import { useForm } from '@inertiajs/react';
import Pager from '@/components/Pager';
import AppLayout from '@/layouts/AppLayout';
import { type Paginated, type SupportTicket, type TicketCategory, ticketStatusText } from '@/types';

const when = (at: string) =>
    new Date(at).toLocaleString('en-GB', { day: 'numeric', month: 'short', hour: 'numeric', minute: '2-digit' });

export default function SupportIndex({
    tickets,
    categories,
    page,
}: {
    tickets: Paginated<SupportTicket>;
    categories: TicketCategory[];
    page: string;
}) {
    const form = useForm({ category: '', message: '', page: page ?? '' });
    const label = (key: string) => {
        const c = categories.find((c) => c.key === key);
        return c ? `${c.en} · ${c.bn}` : key;
    };

    return (
        <AppLayout title="Report a problem">
            <h1 className="text-2xl font-bold">Report a problem · সমস্যা জানাও</h1>
            <p className="mt-1 text-sm text-mute">
                Tell us what went wrong. We reply here, usually within a day. · কী সমস্যা হয়েছে লেখো, আমরা এখানেই উত্তর দেব।
            </p>

            <form
                className="card mt-4 space-y-3 p-5"
                onSubmit={(e) => {
                    e.preventDefault();
                    form.post('/support', { preserveScroll: true, onSuccess: () => form.reset('message', 'category') });
                }}
            >
                <label className="block text-sm font-medium">
                    What is it about? · কী নিয়ে?
                    <select
                        className="field mt-1"
                        value={form.data.category}
                        onChange={(e) => form.setData('category', e.target.value)}
                    >
                        <option value="">Pick one · একটি বেছে নাও</option>
                        {categories.map((c) => (
                            <option key={c.key} value={c.key}>
                                {c.en} · {c.bn}
                            </option>
                        ))}
                    </select>
                    {form.errors.category && <span className="text-xs text-bad">{form.errors.category}</span>}
                </label>
                <label className="block text-sm font-medium">
                    What happened? · কী হয়েছে?
                    <textarea
                        className="field mt-1"
                        rows={4}
                        maxLength={3000}
                        value={form.data.message}
                        onChange={(e) => form.setData('message', e.target.value)}
                    />
                    {form.errors.message && <span className="text-xs text-bad">{form.errors.message}</span>}
                </label>
                {form.data.page && <p className="text-xs text-mute">Page: {form.data.page}</p>}
                <button className="btn-pri" disabled={form.processing}>
                    Send · পাঠাও
                </button>
            </form>

            <h2 className="mt-8 font-semibold">Your reports · তোমার রিপোর্ট</h2>
            {tickets.data.length === 0 && (
                <p className="card mt-3 p-5 text-sm text-mute">No reports yet. · এখনো কোনো রিপোর্ট নেই।</p>
            )}
            <ul className="mt-3 space-y-3">
                {tickets.data.map((t) => (
                    <Ticket key={t.id} ticket={t} label={label(t.category)} />
                ))}
            </ul>
            <Pager page={tickets} />
        </AppLayout>
    );
}

function Ticket({ ticket, label }: { ticket: SupportTicket; label: string }) {
    const reply = useForm({ body: '' });
    const status = ticketStatusText[ticket.status];

    return (
        <li className="card p-4">
            <div className="flex flex-wrap items-center gap-2 text-xs text-mute">
                <span
                    className={`chip ${ticket.status === 'waiting' ? 'bg-ok-soft text-ok' : ticket.status === 'open' ? 'bg-warn-soft text-warn' : 'bg-line text-mute'}`}
                >
                    {status.en} · {status.bn}
                </span>
                <span>{label}</span>
                <span>· {when(ticket.created_at)}</span>
            </div>
            <p className="mt-2 text-sm whitespace-pre-line">{ticket.message}</p>
            {(ticket.messages ?? []).map((m) => (
                <div
                    key={m.id}
                    className={`mt-2 rounded-lg p-3 text-sm whitespace-pre-line ${m.from_staff ? 'bg-pri-soft' : 'bg-bg'}`}
                >
                    <p className="mb-1 text-xs text-mute">
                        {m.from_staff ? 'Prostuti team · প্রস্তুতি টিম' : 'You · তুমি'} · {when(m.created_at)}
                    </p>
                    {m.body}
                </div>
            ))}
            {ticket.status !== 'closed' && (
                <form
                    className="mt-3 flex gap-2"
                    onSubmit={(e) => {
                        e.preventDefault();
                        reply.post(`/support/${ticket.id}/replies`, {
                            preserveScroll: true,
                            onSuccess: () => reply.reset(),
                        });
                    }}
                >
                    <input
                        className="field"
                        placeholder="Write a reply · উত্তর লেখো"
                        value={reply.data.body}
                        onChange={(e) => reply.setData('body', e.target.value)}
                    />
                    <button className="btn-soft" disabled={reply.processing || !reply.data.body}>
                        Reply
                    </button>
                </form>
            )}
        </li>
    );
}
