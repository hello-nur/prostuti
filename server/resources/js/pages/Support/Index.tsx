import { useForm, usePage } from '@inertiajs/react';
import { useEffect } from 'react';
import Pager from '@/components/Pager';
import { dateLocale, say, t } from '@/lib/lang';
import AppLayout from '@/layouts/AppLayout';
import { type Paginated, type SharedProps, type SupportTicket, type TicketCategory, ticketStatusText } from '@/types';

const when = (at: string) =>
    new Date(at).toLocaleString(dateLocale, { day: 'numeric', month: 'short', hour: 'numeric', minute: '2-digit' });

export default function SupportIndex({
    tickets,
    categories,
    page,
    category,
}: {
    tickets: Paginated<SupportTicket>;
    categories: TicketCategory[];
    page: string;
    category: string;
}) {
    const { site } = usePage<SharedProps>().props;
    const form = useForm({
        category: categories.some((c) => c.key === category) ? category : '',
        message: '',
        page: page ?? '',
    });
    const label = (key: string) => {
        const c = categories.find((c) => c.key === key);
        return c ? say(c.en, c.bn) : key;
    };

    // A notification about an answer opens this page at that report.
    useEffect(() => {
        const id = new URLSearchParams(window.location.search).get('ticket');
        if (id) document.getElementById(`ticket-${id}`)?.scrollIntoView({ block: 'center' });
    }, []);

    return (
        <AppLayout title={t('Report a problem')}>
            <h1 className="text-2xl font-bold">{t('Report a problem')}</h1>
            <p className="mt-1 text-sm text-mute">
                {t('Tell us what went wrong. We reply here, usually within a day.')}
            </p>

            {site.support_form ? (
                <form
                    className="card mt-4 space-y-3 p-5"
                    onSubmit={(e) => {
                        e.preventDefault();
                        form.post('/support', {
                            preserveScroll: true,
                            onSuccess: () => form.setData({ category: '', message: '', page: '' }),
                        });
                    }}
                >
                    <label className="block text-sm font-medium">
                        {t('What is it about?')}
                        <select
                            className="field mt-1"
                            value={form.data.category}
                            onChange={(e) => form.setData('category', e.target.value)}
                        >
                            <option value="">{t('Pick one')}</option>
                            {categories.map((c) => (
                                <option key={c.key} value={c.key}>
                                    {say(c.en, c.bn)}
                                </option>
                            ))}
                        </select>
                        {form.errors.category && <span className="text-xs text-bad">{form.errors.category}</span>}
                    </label>
                    <label className="block text-sm font-medium">
                        {t('What happened?')}
                        <textarea
                            className="field mt-1"
                            rows={4}
                            maxLength={3000}
                            value={form.data.message}
                            onChange={(e) => form.setData('message', e.target.value)}
                        />
                        {form.errors.message && <span className="text-xs text-bad">{form.errors.message}</span>}
                    </label>
                    {form.data.page && <p className="text-xs text-mute">{t('Page: {0}', form.data.page)}</p>}
                    <button className="btn-pri" disabled={form.processing}>
                        {t('Send')}
                    </button>
                </form>
            ) : (
                <p className="card mt-4 p-5 text-sm text-mute">
                    {t('Support is not taking new messages right now. Please try again later.')}
                </p>
            )}

            <h2 className="mt-8 font-semibold">{t('Your reports')}</h2>
            {tickets.data.length === 0 && <p className="card mt-3 p-5 text-sm text-mute">{t('No reports yet.')}</p>}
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
        <li id={`ticket-${ticket.id}`} className="card p-4">
            <div className="flex flex-wrap items-center gap-2 text-xs text-mute">
                <span
                    className={`chip ${ticket.status === 'waiting' ? 'bg-ok-soft text-ok' : ticket.status === 'open' ? 'bg-warn-soft text-warn' : 'bg-line text-mute'}`}
                >
                    {status}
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
                        {m.from_staff ? t('Prostuti team') : t('You')} · {when(m.created_at)}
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
                        placeholder={t('Write a reply')}
                        value={reply.data.body}
                        onChange={(e) => reply.setData('body', e.target.value)}
                    />
                    <button className="btn-soft" disabled={reply.processing || !reply.data.body}>
                        {t('Reply')}
                    </button>
                </form>
            )}
        </li>
    );
}
