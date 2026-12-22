import { router, useForm } from '@inertiajs/react';
import EmptyState from '@/components/EmptyState';
import AppLayout from '@/layouts/AppLayout';

interface AssignmentState {
    id: number;
    kind: string;
    title: string;
    class_name: string;
    due_at: string;
    count: number;
    minutes: number | null;
    completed_at: string | null;
    late: boolean;
    chapter?: { name: string };
    subject?: { name_en: string };
}

const when = (iso: string) =>
    new Date(iso).toLocaleString('en-GB', {
        timeZone: 'Asia/Dhaka',
        weekday: 'short',
        day: 'numeric',
        month: 'short',
        hour: 'numeric',
        minute: '2-digit',
    });

export default function Classes({
    classes,
    assignments,
}: {
    classes: { id: number; name: string; teacher: string }[];
    assignments: AssignmentState[];
}) {
    const join = useForm({ code: '' });

    return (
        <AppLayout title="My classes">
            <h1 className="text-2xl font-bold">My classes · আমার ক্লাস</h1>
            <form
                className="card mt-4 flex gap-2 p-4"
                onSubmit={(e) => {
                    e.preventDefault();
                    join.post('/class-members', { preserveScroll: true, onSuccess: () => join.reset() });
                }}
            >
                <input
                    className="field"
                    placeholder="Class code from your teacher · শিক্ষকের দেওয়া কোড"
                    value={join.data.code}
                    onChange={(e) => join.setData('code', e.target.value)}
                />
                <button className="btn-pri" disabled={join.processing}>
                    Join
                </button>
            </form>
            {join.errors.code && <p className="mt-1 text-sm text-bad">{join.errors.code}</p>}

            {classes.length > 0 && (
                <p className="mt-3 text-sm text-mute">{classes.map((c) => `${c.name} (${c.teacher})`).join(' · ')}</p>
            )}

            <h2 className="mt-6 text-lg font-semibold">Assignments · বাড়ির কাজ</h2>
            <ul className="card mt-2 divide-y divide-line text-sm">
                {assignments.map((a) => (
                    <li key={a.id} className="flex flex-wrap items-center gap-3 p-3">
                        <span className="min-w-0 flex-1">
                            <b>{a.title}</b>
                            <span className="block text-xs text-mute">
                                {a.class_name} · {a.chapter?.name ?? a.subject?.name_en} · due {when(a.due_at)}
                            </span>
                        </span>
                        {a.completed_at ? (
                            <span className="text-ok">Done ✓</span>
                        ) : (
                            <button
                                className={a.late ? 'btn-soft px-3 py-1.5' : 'btn-pri px-3 py-1.5'}
                                onClick={() => router.post(`/assignments/${a.id}/attempt`)}
                            >
                                {a.late ? 'Start (late)' : 'Start'}
                            </button>
                        )}
                    </li>
                ))}
                {assignments.length === 0 && (
                    <li>
                        <EmptyState
                            icon="list"
                            text="No homework right now. Join a class with the code your teacher gives you."
                            bn="এখন কোনো কাজ নেই। শিক্ষকের দেওয়া কোড দিয়ে ক্লাসে যোগ দাও।"
                            href="/dashboard#subjects"
                            action="Practise a chapter · অনুশীলন করো"
                            className="border-0"
                        />
                    </li>
                )}
            </ul>
        </AppLayout>
    );
}
