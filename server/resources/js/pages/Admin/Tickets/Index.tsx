import { Link, router } from '@inertiajs/react';
import { useState } from 'react';
import Pager from '@/components/Pager';
import AdminLayout from '@/layouts/AdminLayout';
import type { Paginated, SupportTicket, TicketCategory } from '@/types';

interface Filters {
    status: string;
    category: string;
    assigned: string;
    search: string;
}

export const statusChip: Record<string, string> = {
    open: 'bg-warn-soft text-warn',
    waiting: 'bg-pri-soft text-pri',
    closed: 'bg-line text-mute',
};

export const statusName: Record<string, string> = {
    open: 'Needs a reply',
    waiting: 'Waiting for student',
    closed: 'Closed',
};

export default function TicketsIndex({
    tickets,
    filters,
    categories,
    statuses,
}: {
    tickets: Paginated<SupportTicket>;
    filters: Filters;
    categories: TicketCategory[];
    statuses: string[];
}) {
    const [search, setSearch] = useState(filters.search ?? '');
    const apply = (changes: Partial<Filters>) => {
        const next = { ...filters, ...changes };
        const query = Object.fromEntries(Object.entries(next).filter(([, v]) => v));
        router.get('/admin/tickets', query, { preserveState: true, replace: true });
    };
    const category = (key: string) => categories.find((c) => c.key === key)?.en ?? key;

    return (
        <AdminLayout title="Problem reports">
            <h1 className="text-2xl font-bold">Problem reports</h1>
            <p className="mt-1 text-sm text-mute">
                What students sent with “Report a problem”, and what visitors sent with the contact form.
            </p>

            <div className="card mt-4 grid gap-3 p-4 md:grid-cols-4">
                <select
                    className="field"
                    aria-label="Status"
                    value={filters.status ?? ''}
                    onChange={(e) => apply({ status: e.target.value })}
                >
                    <option value="">Every status</option>
                    {statuses.map((s) => (
                        <option key={s} value={s}>
                            {statusName[s] ?? s}
                        </option>
                    ))}
                </select>
                <select
                    className="field"
                    aria-label="Category"
                    value={filters.category ?? ''}
                    onChange={(e) => apply({ category: e.target.value })}
                >
                    <option value="">Every category</option>
                    {categories.map((c) => (
                        <option key={c.key} value={c.key}>
                            {c.en}
                        </option>
                    ))}
                </select>
                <select
                    className="field"
                    aria-label="Assigned"
                    value={filters.assigned ?? ''}
                    onChange={(e) => apply({ assigned: e.target.value })}
                >
                    <option value="">Anyone's</option>
                    <option value="me">Assigned to me</option>
                    <option value="none">Not assigned</option>
                </select>
                <form
                    onSubmit={(e) => {
                        e.preventDefault();
                        apply({ search });
                    }}
                >
                    <input
                        className="field"
                        placeholder="Search message or student…"
                        value={search}
                        onChange={(e) => setSearch(e.target.value)}
                    />
                </form>
            </div>

            <p className="mt-4 text-sm text-mute">{tickets.total} reports</p>
            <ul className="mt-2 space-y-2">
                {tickets.data.map((t) => (
                    <li key={t.id}>
                        <Link href={`/admin/tickets/${t.id}`} className="card block p-4 hover:border-pri">
                            <div className="flex flex-wrap items-center gap-2 text-xs text-mute">
                                <span className={`chip ${statusChip[t.status]}`}>{statusName[t.status]}</span>
                                <span>#{t.id}</span>
                                <span>· {category(t.category)}</span>
                                <span>· {t.user?.name ?? `${t.guest_name} (no account)`}</span>
                                <span>· {new Date(t.updated_at).toLocaleString('en-GB')}</span>
                                {t.assignee && <span>· assigned to {t.assignee.name}</span>}
                            </div>
                            <p className="mt-2 line-clamp-2 text-sm">{t.message}</p>
                        </Link>
                    </li>
                ))}
            </ul>
            <Pager page={tickets} />
        </AdminLayout>
    );
}
