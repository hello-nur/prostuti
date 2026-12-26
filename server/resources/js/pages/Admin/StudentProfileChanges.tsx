import { router, usePage } from '@inertiajs/react';
import { type ReactNode, useEffect, useId, useRef, useState } from 'react';
import { createPortal } from 'react-dom';
import Swal from 'sweetalert2';
import 'sweetalert2/dist/sweetalert2.min.css';
import Pager from '@/components/Pager';
import AdminLayout from '@/layouts/AdminLayout';
import type { Level, Paginated } from '@/types';

type Status = 'pending' | 'approved' | 'rejected' | 'applied' | 'cancelled';
type Decision = 'approved' | 'rejected';

interface Person {
    id: number;
    name: string;
    email: string | null;
    phone?: string | null;
}

interface Request {
    id: number;
    user_id: number;
    from_track: string;
    from_class_no: number | null;
    to_track: string;
    to_class_no: number | null;
    reason: string;
    status: Status;
    review_note: string | null;
    reviewed_at: string | null;
    created_at: string;
    user?: Person;
    reviewer?: Person;
}

interface Filters {
    status: Status | 'all';
    search: string;
    track: string;
}

const PATH = '/admin/student-profile-changes';

const STATUS: Record<Status, { label: string; className: string }> = {
    pending: { label: 'Pending', className: 'bg-warn-soft text-warn' },
    approved: { label: 'Approved', className: 'bg-ok-soft text-ok' },
    rejected: { label: 'Rejected', className: 'bg-bad-soft text-bad' },
    applied: { label: 'Changed by student', className: 'bg-pri-soft text-pri' },
    cancelled: { label: 'Cancelled', className: 'bg-line text-mute' },
};

const dateTime = (iso: string) => new Date(iso).toLocaleString('en-GB', { dateStyle: 'medium', timeStyle: 'short' });

const swalStyle = (confirmButton: string) => ({
    buttonsStyling: false,
    reverseButtons: true,
    showCancelButton: true,
    cancelButtonText: 'Cancel',
    background: 'var(--color-card)',
    color: 'var(--color-ink)',
    customClass: {
        popup: 'card',
        title: 'text-ink',
        htmlContainer: 'text-mute',
        input: 'field !mx-6 !w-auto min-h-24',
        validationMessage: '!bg-bad-soft !text-bad',
        actions: 'gap-2',
        confirmButton,
        cancelButton: 'btn-soft',
    },
});

/** Asks the admin to confirm a decision, with a note that a rejection must have. Resolves to the note, or null if cancelled. */
async function confirmDecision(status: Decision, studentName: string, note = '') {
    const approve = status === 'approved';
    const result = await Swal.fire({
        ...swalStyle(approve ? 'btn-pri' : 'btn-bad'),
        title: approve ? 'Approve this study change?' : 'Reject this study change?',
        text: approve
            ? `${studentName}'s class and subjects will change immediately.`
            : `${studentName} will keep their current class and subjects.`,
        icon: 'warning',
        input: 'textarea',
        inputValue: note,
        inputLabel: approve ? 'Note to the student (optional)' : 'Why are you rejecting it? (required)',
        inputPlaceholder: approve ? 'Add a note if you like.' : 'The student sees this note.',
        inputAttributes: { maxlength: '1000' },
        inputValidator: (value) =>
            !approve && !value.trim() ? 'Add a note explaining why this request is rejected.' : undefined,
        confirmButtonText: approve ? 'Approve request' : 'Reject request',
    });

    return result.isConfirmed ? String(result.value ?? '').trim() : null;
}

const DEFAULT_FILTERS: Filters = { status: 'all', search: '', track: '' };
const ALL_STATUSES = Object.keys(STATUS) as Status[];

export default function StudentProfileChanges({
    requests,
    filters = DEFAULT_FILTERS,
    statuses = ALL_STATUSES,
    pending = 0,
    levels,
    freeLimit,
    windowDays,
}: {
    requests: Paginated<Request>;
    // Optional so a page served by a server started before these props existed still renders.
    filters?: Filters;
    statuses?: Status[];
    pending?: number;
    levels: Level[];
    freeLimit: number;
    windowDays: number;
}) {
    const errors = usePage<{ errors: Record<string, string> }>().props.errors;
    const refused = errors.status || errors.review_note;
    const [search, setSearch] = useState(filters.search ?? '');
    const [refreshing, setRefreshing] = useState(false);
    const [busy, setBusy] = useState(false);
    const [detailsFor, setDetailsFor] = useState<Request | null>(null);
    const [menu, setMenu] = useState<{ id: number; anchor: HTMLButtonElement } | null>(null);
    const [menuPosition, setMenuPosition] = useState({ top: 0, left: 0 });
    const menuRef = useRef<HTMLDivElement>(null);
    const menuId = useId();

    const tracks = levels.flatMap((level) =>
        (level.tracks ?? []).map((track) => ({ ...track, label: `${level.name_en} · ${track.name_en}` })),
    );
    const groupName = (slug: string, classNo: number | null) =>
        (tracks.find((track) => track.slug === slug)?.label ?? slug) + (classNo ? ` · Class ${classNo}` : '');
    const studentName = (request: Request) => request.user?.name ?? `Student #${request.user_id}`;
    const filtered = filters.status !== 'all' || !!filters.search || !!filters.track;

    const apply = (change: Partial<Filters>) => {
        const next = { ...filters, search, ...change };
        router.get(
            PATH,
            {
                status: next.status === 'all' ? undefined : next.status,
                search: next.search || undefined,
                track: next.track || undefined,
            },
            { preserveState: true, preserveScroll: true, replace: true },
        );
    };

    const refresh = () =>
        router.reload({
            only: ['requests', 'pending'],
            onStart: () => setRefreshing(true),
            onFinish: () => setRefreshing(false),
        });

    const decide = async (request: Request, status: Decision, note = '') => {
        setMenu(null);
        const reviewNote = await confirmDecision(status, studentName(request), note);
        if (reviewNote === null) return;
        router.put(
            `${PATH}/${request.id}${window.location.search}`,
            { status, review_note: reviewNote },
            {
                preserveScroll: true,
                onStart: () => setBusy(true),
                onSuccess: () => setDetailsFor(null),
                onFinish: () => setBusy(false),
            },
        );
    };

    useEffect(() => {
        if (!menu || !menuRef.current) return;
        const anchor = menu.anchor.getBoundingClientRect();
        const box = menuRef.current.getBoundingClientRect();
        setMenuPosition({
            left: Math.max(8, Math.min(anchor.right - box.width, window.innerWidth - box.width - 8)),
            top:
                anchor.bottom + box.height + 8 <= window.innerHeight
                    ? anchor.bottom + 4
                    : Math.max(8, anchor.top - box.height - 4),
        });
    }, [menu]);

    useEffect(() => {
        if (!menu) return;
        const close = () => setMenu(null);
        const outside = (event: PointerEvent) => {
            if (!(event.target instanceof Node)) return;
            if (menu.anchor.contains(event.target) || menuRef.current?.contains(event.target)) return;
            close();
        };
        const onKeyDown = (event: KeyboardEvent) => event.key === 'Escape' && close();
        document.addEventListener('pointerdown', outside);
        document.addEventListener('keydown', onKeyDown);
        window.addEventListener('scroll', close, true);
        window.addEventListener('resize', close);
        return () => {
            document.removeEventListener('pointerdown', outside);
            document.removeEventListener('keydown', onKeyDown);
            window.removeEventListener('scroll', close, true);
            window.removeEventListener('resize', close);
        };
    }, [menu]);

    const menuRequest = menu ? requests.data.find((request) => request.id === menu.id) : undefined;

    return (
        <AdminLayout title="Class change requests">
            <div className="flex flex-wrap items-start justify-between gap-3">
                <div className="max-w-3xl">
                    <h1 className="flex flex-wrap items-center gap-2 text-2xl font-bold">
                        Class change requests · ক্লাস বদলের অনুরোধ
                        {pending > 0 && <span className="chip bg-warn-soft text-warn">{pending} pending</span>}
                    </h1>
                    <p className="mt-1 text-sm text-mute">
                        Review a student’s reason before changing their class or study group. Their current subjects
                        stay active until you approve, and they get a message when you approve or reject.{' '}
                        {freeLimit === 0
                            ? 'Every change comes here.'
                            : `Students change on their own ${freeLimit} time${freeLimit === 1 ? '' : 's'}${windowDays === 0 ? '' : ` per ${windowDays} days`}; only later changes come here.`}{' '}
                        <a href="/admin/settings?section=changes" className="text-pri underline">
                            Change this in Settings
                        </a>
                        .
                    </p>
                </div>
                <button type="button" className="btn-soft" onClick={refresh} disabled={refreshing}>
                    <span aria-hidden="true" className={refreshing ? 'inline-block animate-spin' : 'inline-block'}>
                        ↻
                    </span>
                    {refreshing ? 'Refreshing…' : 'Refresh'}
                </button>
            </div>

            {refused && <p className="card mt-4 border-bad p-3 text-sm text-bad">{refused}</p>}

            <div className="mt-4 flex flex-wrap items-center gap-2">
                <form
                    className="min-w-56 flex-1"
                    onSubmit={(event) => {
                        event.preventDefault();
                        apply({});
                    }}
                >
                    <input
                        className="field"
                        type="search"
                        aria-label="Search students"
                        placeholder="Search student name, email or phone… (press Enter)"
                        value={search}
                        onChange={(event) => setSearch(event.target.value)}
                    />
                </form>
                <select
                    className="field w-auto"
                    aria-label="Filter by status"
                    value={filters.status}
                    onChange={(event) => apply({ status: event.target.value as Filters['status'] })}
                >
                    <option value="all">All requests</option>
                    {statuses.map((status) => (
                        <option key={status} value={status}>
                            {STATUS[status].label}
                        </option>
                    ))}
                </select>
                <select
                    className="field w-auto"
                    aria-label="Filter by requested group"
                    value={filters.track ?? ''}
                    onChange={(event) => apply({ track: event.target.value })}
                >
                    <option value="">All requested groups</option>
                    {levels.map((level) => (
                        <optgroup key={level.slug} label={level.name_en}>
                            {(level.tracks ?? []).map((track) => (
                                <option key={track.slug} value={track.slug}>
                                    {track.name_en}
                                </option>
                            ))}
                        </optgroup>
                    ))}
                </select>
                {filtered && (
                    <button
                        type="button"
                        className="btn-soft"
                        onClick={() => {
                            setSearch('');
                            apply({ status: 'all', search: '', track: '' });
                        }}
                    >
                        Clear filters
                    </button>
                )}
            </div>

            <div className="card mt-4 overflow-x-auto">
                <table className="w-full text-left text-sm">
                    <thead className="border-b border-line text-xs uppercase tracking-wide text-mute">
                        <tr>
                            <th className="p-3 font-medium">Student</th>
                            <th className="p-3 font-medium">Change</th>
                            <th className="p-3 font-medium">Reason</th>
                            <th className="p-3 font-medium">Requested</th>
                            <th className="p-3 font-medium">Status</th>
                            <th className="p-3 text-right font-medium">Actions</th>
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-line">
                        {requests.data.length === 0 && (
                            <tr>
                                <td colSpan={6} className="p-8 text-center">
                                    <p className="font-semibold">
                                        {filtered ? 'No requests match these filters' : 'No study change requests yet'}
                                    </p>
                                    <p className="mt-1 text-mute">
                                        {filtered
                                            ? 'Try another status or group, or clear the filters.'
                                            : 'New student requests will appear here.'}
                                    </p>
                                </td>
                            </tr>
                        )}
                        {requests.data.map((request) => (
                            <tr key={request.id} className="align-top">
                                <td className="p-3">
                                    <span className="block font-medium">{studentName(request)}</span>
                                    {request.user?.email && (
                                        <span className="block text-xs text-mute">{request.user.email}</span>
                                    )}
                                </td>
                                <td className="min-w-56 p-3">
                                    <span className="block text-mute">
                                        {groupName(request.from_track, request.from_class_no)}
                                    </span>
                                    <span className="block font-medium">
                                        <span aria-hidden="true" className="text-pri">
                                            →{' '}
                                        </span>
                                        <span className="sr-only">to </span>
                                        {groupName(request.to_track, request.to_class_no)}
                                    </span>
                                </td>
                                <td className="max-w-72 p-3 text-mute">
                                    <span className="line-clamp-2 break-words" title={request.reason}>
                                        {request.reason || '–'}
                                    </span>
                                </td>
                                <td className="whitespace-nowrap p-3 text-mute">
                                    <time dateTime={request.created_at}>{dateTime(request.created_at)}</time>
                                </td>
                                <td className="p-3">
                                    <span className={`chip whitespace-nowrap ${STATUS[request.status].className}`}>
                                        {STATUS[request.status].label}
                                    </span>
                                </td>
                                <td className="p-3 text-right">
                                    <button
                                        type="button"
                                        className="btn-soft inline-grid size-9 place-items-center p-0"
                                        aria-label={`Actions for ${studentName(request)}'s request`}
                                        aria-haspopup="menu"
                                        aria-expanded={menu?.id === request.id}
                                        aria-controls={menu?.id === request.id ? menuId : undefined}
                                        onClick={(event) =>
                                            setMenu(
                                                menu?.id === request.id
                                                    ? null
                                                    : { id: request.id, anchor: event.currentTarget },
                                            )
                                        }
                                    >
                                        <span aria-hidden="true" className="flex flex-col gap-0.5">
                                            <span className="size-1 rounded-full bg-current" />
                                            <span className="size-1 rounded-full bg-current" />
                                            <span className="size-1 rounded-full bg-current" />
                                        </span>
                                    </button>
                                </td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>

            <div className="flex flex-wrap items-center justify-between gap-3">
                {requests.total > 0 && (
                    <p className="mt-6 text-sm text-mute">
                        {requests.total} request{requests.total === 1 ? '' : 's'}
                    </p>
                )}
                <div className="flex-1">
                    <Pager page={requests} />
                </div>
            </div>

            {menu &&
                menuRequest &&
                createPortal(
                    <div
                        id={menuId}
                        ref={menuRef}
                        role="menu"
                        style={{ position: 'fixed', top: menuPosition.top, left: menuPosition.left }}
                        className="card z-50 w-52 p-1.5 text-sm shadow-lg"
                    >
                        <MenuItem
                            onClick={() => {
                                setMenu(null);
                                setDetailsFor(menuRequest);
                            }}
                        >
                            View details
                        </MenuItem>
                        {menuRequest.status === 'pending' && (
                            <>
                                <MenuItem className="text-pri" onClick={() => decide(menuRequest, 'approved')}>
                                    Approve
                                </MenuItem>
                                <MenuItem className="text-bad" onClick={() => decide(menuRequest, 'rejected')}>
                                    Reject
                                </MenuItem>
                            </>
                        )}
                    </div>,
                    document.body,
                )}

            {detailsFor && (
                <Details
                    request={detailsFor}
                    groupName={groupName}
                    studentName={studentName(detailsFor)}
                    busy={busy}
                    onClose={() => setDetailsFor(null)}
                    onDecide={(status, note) => decide(detailsFor, status, note)}
                />
            )}
        </AdminLayout>
    );
}

function MenuItem({
    className = '',
    onClick,
    children,
}: {
    className?: string;
    onClick: () => void;
    children: ReactNode;
}) {
    return (
        <button
            type="button"
            role="menuitem"
            className={`block w-full rounded-lg px-3 py-2 text-left font-medium hover:bg-pri-soft ${className}`}
            onClick={onClick}
        >
            {children}
        </button>
    );
}

function Details({
    request,
    groupName,
    studentName,
    busy,
    onClose,
    onDecide,
}: {
    request: Request;
    groupName: (slug: string, classNo: number | null) => string;
    studentName: string;
    busy: boolean;
    onClose: () => void;
    onDecide: (status: Decision, note: string) => void;
}) {
    const titleId = useId();
    const noteId = useId();
    const [note, setNote] = useState('');
    const pending = request.status === 'pending';

    useEffect(() => {
        const onKeyDown = (event: KeyboardEvent) => {
            if (event.key === 'Escape' && !Swal.isVisible()) onClose();
        };
        document.addEventListener('keydown', onKeyDown);
        return () => document.removeEventListener('keydown', onKeyDown);
    }, [onClose]);

    return createPortal(
        <div
            className="fixed inset-0 z-[60] grid place-items-center bg-black/50 p-4"
            onMouseDown={(event) => {
                if (event.target === event.currentTarget) onClose();
            }}
        >
            <div
                className="card max-h-[90vh] w-full max-w-2xl overflow-y-auto p-5 sm:p-6"
                role="dialog"
                aria-modal="true"
                aria-labelledby={titleId}
            >
                <header className="flex items-start justify-between gap-4">
                    <div>
                        <h2 id={titleId} className="text-lg font-semibold">
                            {studentName}
                        </h2>
                        <p className="text-sm text-mute">
                            {[request.user?.email, request.user?.phone].filter(Boolean).join(' · ') ||
                                `Student #${request.user_id}`}
                        </p>
                    </div>
                    <button type="button" className="btn-soft py-1.5" onClick={onClose}>
                        Close
                    </button>
                </header>

                <dl className="mt-4 flex flex-wrap gap-x-6 gap-y-1 text-sm">
                    <div className="flex gap-2">
                        <dt className="text-mute">Status</dt>
                        <dd>
                            <span className={`chip ${STATUS[request.status].className}`}>
                                {STATUS[request.status].label}
                            </span>
                        </dd>
                    </div>
                    <div className="flex gap-2">
                        <dt className="text-mute">Requested</dt>
                        <dd>{dateTime(request.created_at)}</dd>
                    </div>
                </dl>

                <div className="mt-4 grid gap-3 sm:grid-cols-2">
                    <div className="rounded-xl bg-line/60 p-3">
                        <p className="text-xs font-medium uppercase tracking-wide text-mute">Current</p>
                        <p className="mt-1 font-medium">{groupName(request.from_track, request.from_class_no)}</p>
                    </div>
                    <div className="rounded-xl bg-pri-soft p-3">
                        <p className="text-xs font-medium uppercase tracking-wide text-pri">Requested</p>
                        <p className="mt-1 font-medium">{groupName(request.to_track, request.to_class_no)}</p>
                    </div>
                </div>

                <section className="mt-4">
                    <h3 className="text-sm font-semibold">Student’s reason</h3>
                    <p className="mt-1 whitespace-pre-wrap break-words text-sm text-mute">{request.reason || '–'}</p>
                </section>

                {request.reviewed_at && (
                    <section className="mt-4 rounded-xl border border-line p-3">
                        <h3 className="text-sm font-semibold">Review</h3>
                        <p className="mt-1 text-sm text-mute">
                            {STATUS[request.status].label} by {request.reviewer?.name ?? 'an admin'} on{' '}
                            {dateTime(request.reviewed_at)}
                        </p>
                        {request.review_note && (
                            <p className="mt-2 whitespace-pre-wrap break-words text-sm">{request.review_note}</p>
                        )}
                    </section>
                )}

                {pending && (
                    <>
                        <div className="mt-4">
                            <label className="label" htmlFor={noteId}>
                                Review note <span className="font-normal text-mute">(required to reject)</span>
                            </label>
                            <textarea
                                id={noteId}
                                className="field min-h-20"
                                maxLength={1000}
                                value={note}
                                onChange={(event) => setNote(event.target.value)}
                                placeholder="The student sees this note."
                            />
                        </div>
                        <div className="mt-4 flex flex-wrap justify-end gap-2">
                            <button
                                type="button"
                                className="btn-bad py-2"
                                disabled={busy}
                                onClick={() => onDecide('rejected', note)}
                            >
                                Reject request
                            </button>
                            <button
                                type="button"
                                className="btn-pri py-2"
                                disabled={busy}
                                onClick={() => onDecide('approved', note)}
                            >
                                Approve and update profile
                            </button>
                        </div>
                    </>
                )}
            </div>
        </div>,
        document.body,
    );
}
