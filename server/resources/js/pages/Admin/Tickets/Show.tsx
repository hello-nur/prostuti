import { Link, useForm } from '@inertiajs/react';
import ReporterCard from '@/components/ReporterCard';
import AdminLayout from '@/layouts/AdminLayout';
import type { Reporter, SupportTicket, TicketCategory } from '@/types';
import { statusChip, statusName } from './Index';

export default function TicketShow({
    ticket,
    reporter,
    categories,
    statuses,
    staff,
}: {
    ticket: SupportTicket;
    reporter: Reporter | null;
    categories: TicketCategory[];
    statuses: string[];
    staff: { id: number; name: string }[] | null;
}) {
    const change = useForm({ status: ticket.status, assigned_to: ticket.assigned_to });
    const reply = useForm({ body: '' });
    const category = categories.find((c) => c.key === ticket.category);

    return (
        <AdminLayout title={`Problem report #${ticket.id}`}>
            <Link href="/admin/tickets" className="text-sm text-pri">
                ← Problem reports
            </Link>
            <div className="mt-2 flex flex-wrap items-center gap-2">
                <h1 className="text-2xl font-bold">#{ticket.id}</h1>
                <span className={`chip ${statusChip[ticket.status]}`}>{statusName[ticket.status]}</span>
            </div>

            <div className="mt-4 grid gap-6 lg:grid-cols-[minmax(0,1fr)_300px]">
                <div className="space-y-3">
                    <div className="card p-4">
                        <p className="text-xs text-mute">
                            {ticket.user?.name ?? ticket.guest_name} ·{' '}
                            {new Date(ticket.created_at).toLocaleString('en-GB')}
                        </p>
                        <p className="mt-2 text-sm whitespace-pre-line">{ticket.message}</p>
                    </div>
                    {(ticket.messages ?? []).map((m) => (
                        <div key={m.id} className={`card p-4 ${m.from_staff ? 'border-pri' : ''}`}>
                            <p className="text-xs text-mute">
                                {m.from_staff ? `${m.user?.name ?? 'Staff'} (staff)` : ticket.user?.name} ·{' '}
                                {new Date(m.created_at).toLocaleString('en-GB')}
                            </p>
                            <p className="mt-2 text-sm whitespace-pre-line">{m.body}</p>
                        </div>
                    ))}
                    {reporter && (
                        <form
                            className="card space-y-2 p-4"
                            onSubmit={(e) => {
                                e.preventDefault();
                                reply.post(`/admin/tickets/${ticket.id}/replies`, {
                                    preserveScroll: true,
                                    onSuccess: () => reply.reset(),
                                });
                            }}
                        >
                            <textarea
                                className="field"
                                rows={4}
                                placeholder="Write a reply. They get a notification and see it under Report a problem."
                                value={reply.data.body}
                                onChange={(e) => reply.setData('body', e.target.value)}
                            />
                            {reply.errors.body && <p className="text-xs text-bad">{reply.errors.body}</p>}
                            <button className="btn-pri" disabled={reply.processing || !reply.data.body}>
                                Send reply
                            </button>
                        </form>
                    )}
                </div>

                <aside className="space-y-3">
                    {reporter ? <ReporterCard reporter={reporter} /> : <VisitorCard ticket={ticket} />}
                    <dl className="card space-y-2 p-4 text-sm">
                        <div>
                            <dt className="text-xs text-mute">Category</dt>
                            <dd>{category ? `${category.en} · ${category.bn}` : ticket.category}</dd>
                        </div>
                        {ticket.page && (
                            <div>
                                <dt className="text-xs text-mute">Page or screen</dt>
                                <dd className="break-all">{ticket.page}</dd>
                            </div>
                        )}
                        {ticket.app_version && (
                            <div>
                                <dt className="text-xs text-mute">App version</dt>
                                <dd>{ticket.app_version}</dd>
                            </div>
                        )}
                    </dl>
                    <form
                        className="card space-y-3 p-4"
                        onSubmit={(e) => {
                            e.preventDefault();
                            change.put(`/admin/tickets/${ticket.id}`, { preserveScroll: true });
                        }}
                    >
                        <label className="block text-sm font-medium">
                            Status
                            <select
                                className="field mt-1"
                                value={change.data.status}
                                onChange={(e) => change.setData('status', e.target.value as SupportTicket['status'])}
                            >
                                {statuses.map((s) => (
                                    <option key={s} value={s}>
                                        {statusName[s] ?? s}
                                    </option>
                                ))}
                            </select>
                        </label>
                        <label className="block text-sm font-medium">
                            Assigned to
                            <select
                                className="field mt-1"
                                value={change.data.assigned_to ?? ''}
                                onChange={(e) =>
                                    change.setData('assigned_to', e.target.value ? Number(e.target.value) : null)
                                }
                            >
                                <option value="">Nobody</option>
                                {(staff ?? []).map((s) => (
                                    <option key={s.id} value={s.id}>
                                        {s.name}
                                    </option>
                                ))}
                            </select>
                            {change.errors.assigned_to && (
                                <span className="text-xs text-bad">{change.errors.assigned_to}</span>
                            )}
                        </label>
                        <button className="btn-soft" disabled={!change.isDirty || change.processing}>
                            Save
                        </button>
                    </form>
                </aside>
            </div>
        </AdminLayout>
    );
}

/** Who wrote with the public contact form. They have no account here, so staff call or email them. */
function VisitorCard({ ticket }: { ticket: SupportTicket }) {
    const contact = ticket.guest_contact ?? '';

    return (
        <section className="card p-4 text-sm">
            <h2 className="font-semibold">{ticket.guest_name}</h2>
            <p className="text-xs text-mute">Sent with the contact form, without signing in</p>
            <a
                href={`${contact.includes('@') ? 'mailto' : 'tel'}:${contact}`}
                className="mt-2 block break-all text-pri hover:underline"
            >
                {contact}
            </a>
            <p className="mt-3 rounded-lg bg-warn-soft p-3 text-xs text-warn">
                Call or email them, then set the status to Closed. Anyone can type any number here, so before you reset
                a password or change an account, call the number saved on that account.
            </p>
        </section>
    );
}
