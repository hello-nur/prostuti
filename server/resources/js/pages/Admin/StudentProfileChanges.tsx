import { useForm } from '@inertiajs/react';
import { useState } from 'react';
import Swal from 'sweetalert2';
import 'sweetalert2/dist/sweetalert2.min.css';
import Pager from '@/components/Pager';
import AdminLayout from '@/layouts/AdminLayout';
import type { Level, Paginated } from '@/types';

interface Request {
    id: number;
    user_id: number;
    from_track: string;
    from_class_no: number | null;
    to_track: string;
    to_class_no: number | null;
    reason: string;
    created_at: string;
    user?: { id: number; name: string; email: string | null };
}

export default function StudentProfileChanges({
    requests,
    levels,
    freeLimit,
    windowDays,
}: {
    requests: Paginated<Request>;
    levels: Level[];
    freeLimit: number;
    windowDays: number;
}) {
    return (
        <AdminLayout title="Study change requests">
            <h1 className="text-2xl font-bold">Study change requests</h1>
            <p className="mt-1 text-sm text-mute">
                Review a student’s reason before changing their class or study group. Their current subjects remain
                active until approval, and they get a message when you approve or reject.
            </p>
            <p className="mt-1 text-sm text-mute">
                {freeLimit === 0
                    ? 'Every change comes here.'
                    : `Students change on their own ${freeLimit} time${freeLimit === 1 ? '' : 's'}${windowDays === 0 ? '' : ` per ${windowDays} days`}; only later changes come here.`}{' '}
                <a href="/admin/settings" className="text-pri underline">
                    Change this in Settings
                </a>
                .
            </p>

            {requests.data.length === 0 ? (
                <div className="card mt-5 p-8 text-center">
                    <p className="font-semibold">No pending requests</p>
                    <p className="mt-1 text-sm text-mute">New student requests will appear here.</p>
                </div>
            ) : (
                <div className="mt-5 space-y-4">
                    {requests.data.map((request) => (
                        <RequestCard key={request.id} request={request} levels={levels} />
                    ))}
                </div>
            )}

            <Pager page={requests} />
        </AdminLayout>
    );
}

function RequestCard({ request, levels }: { request: Request; levels: Level[] }) {
    const form = useForm<{ status: 'approved' | 'rejected'; review_note: string }>({
        status: 'approved',
        review_note: '',
    });
    const [localError, setLocalError] = useState('');
    const trackName = (slug: string) =>
        levels.flatMap((level) => level.tracks ?? []).find((track) => track.slug === slug)?.name_en ?? slug;

    const decide = async (status: 'approved' | 'rejected') => {
        if (status === 'rejected' && !form.data.review_note.trim()) {
            setLocalError('Add a note explaining why this request should be rejected.');
            return;
        }

        const approval = status === 'approved';
        const result = await Swal.fire({
            title: approval ? 'Approve this study change?' : 'Reject this study change?',
            text: approval
                ? 'The student’s class and subjects will change immediately.'
                : 'The student will keep their current class and subjects.',
            icon: 'warning',
            showCancelButton: true,
            confirmButtonText: approval ? 'Approve request' : 'Reject request',
            cancelButtonText: 'Cancel',
            reverseButtons: true,
            buttonsStyling: false,
            background: 'var(--color-card)',
            color: 'var(--color-ink)',
            customClass: {
                popup: 'card',
                title: 'text-ink',
                htmlContainer: 'text-mute',
                confirmButton: approval ? 'btn-pri' : 'btn-bad',
                cancelButton: 'btn-soft',
            },
        });
        if (!result.isConfirmed) return;

        setLocalError('');
        form.transform((data) => ({ ...data, status }));
        form.put(`/admin/student-profile-changes/${request.id}`, {
            preserveScroll: true,
            onFinish: () => form.transform((data) => data),
        });
    };

    return (
        <article className="card p-5 sm:p-6">
            <header className="flex flex-wrap items-start justify-between gap-3">
                <div>
                    <h2 className="font-semibold">{request.user?.name ?? `Student #${request.user_id}`}</h2>
                    {request.user?.email && <p className="text-sm text-mute">{request.user.email}</p>}
                </div>
                <time className="text-sm text-mute" dateTime={request.created_at}>
                    {new Date(request.created_at).toLocaleString('en-GB')}
                </time>
            </header>

            <div className="mt-4 grid gap-3 sm:grid-cols-2">
                <div className="rounded-xl bg-line p-3">
                    <p className="text-xs font-medium uppercase tracking-wide text-mute">Current</p>
                    <p className="mt-1 font-medium">
                        {trackName(request.from_track)}
                        {request.from_class_no ? ` · Class ${request.from_class_no}` : ''}
                    </p>
                </div>
                <div className="rounded-xl bg-pri-soft p-3">
                    <p className="text-xs font-medium uppercase tracking-wide text-pri">Requested</p>
                    <p className="mt-1 font-medium">
                        {trackName(request.to_track)}
                        {request.to_class_no ? ` · Class ${request.to_class_no}` : ''}
                    </p>
                </div>
            </div>

            <div className="mt-4">
                <h3 className="text-sm font-semibold">Student’s reason</h3>
                <p className="mt-1 whitespace-pre-wrap text-sm text-mute">{request.reason}</p>
            </div>

            <div className="mt-4">
                <label className="label" htmlFor={`review-note-${request.id}`}>
                    Review note <span className="font-normal text-mute">(required to reject)</span>
                </label>
                <textarea
                    id={`review-note-${request.id}`}
                    className="field min-h-20"
                    maxLength={1000}
                    value={form.data.review_note}
                    onChange={(event) => {
                        form.setData('review_note', event.target.value);
                        setLocalError('');
                    }}
                    placeholder="Explain the decision, especially if rejecting."
                />
                {(localError || form.errors.review_note) && (
                    <p className="mt-1 text-sm text-bad">{localError || form.errors.review_note}</p>
                )}
            </div>

            <div className="mt-4 flex flex-wrap justify-end gap-2">
                <button
                    type="button"
                    className="btn-bad py-2"
                    disabled={form.processing}
                    onClick={() => decide('rejected')}
                >
                    Reject request
                </button>
                <button
                    type="button"
                    className="btn-pri py-2"
                    disabled={form.processing}
                    onClick={() => decide('approved')}
                >
                    Approve and update profile
                </button>
            </div>
        </article>
    );
}
