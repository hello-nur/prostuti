import { router, useForm, usePage } from '@inertiajs/react';
import { usePages } from '@/components/Pager';
import EmptyState from '@/components/EmptyState';
import { dateLocale, say, t } from '@/lib/lang';
import AppLayout from '@/layouts/AppLayout';
import type { SharedProps } from '@/types';

interface AssignmentState {
    id: ID;
    kind: string;
    title: string;
    class_name: string;
    due_at: string;
    count: number;
    minutes: number | null;
    completed_at: string | null;
    late: boolean;
    chapter?: { name: string };
    subject?: { name_en: string; name_bn: string };
}

const when = (iso: string) =>
    new Date(iso).toLocaleString(dateLocale, {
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
    classes: { id: ID; name: string; teacher: string; teacher_id: ID }[];
    assignments: AssignmentState[];
}) {
    const { loginAs } = usePage<SharedProps>().props;
    const { shown, pager } = usePages(assignments, 20);
    const join = useForm({ code: '' });

    return (
        <AppLayout title={t('My classes')}>
            <h1 className="text-2xl font-bold">{t('My classes')}</h1>
            <form
                className="card mt-4 flex gap-2 p-4"
                onSubmit={(e) => {
                    e.preventDefault();
                    join.post('/class-members', {
                        preserveScroll: true,
                        onSuccess: () => join.reset(),
                    });
                }}
            >
                <input
                    className="field"
                    placeholder={t('Class code from your teacher')}
                    value={join.data.code}
                    onChange={(e) => join.setData('code', e.target.value)}
                />
                <button className="btn-pri" disabled={join.processing}>
                    {t('Join')}
                </button>
            </form>
            {join.errors.code && <p className="mt-1 text-sm text-bad">{join.errors.code}</p>}

            {classes.length > 0 && (
                <ul className="card mt-3 divide-y divide-line px-4 text-sm">
                    {classes.map((c) => (
                        <li key={c.id} className="flex items-center gap-3 py-2.5">
                            <span className="min-w-0 flex-1">
                                <b>{c.name}</b> <span className="text-mute">{c.teacher}</span>
                            </span>
                            {c.teacher_id && loginAs?.full !== false && (
                                <button
                                    className="btn-soft px-3 py-1.5"
                                    aria-label={t('Write to {0}', c.teacher)}
                                    onClick={() => router.post('/chats', { user_id: c.teacher_id })}
                                >
                                    {t('Message')}
                                </button>
                            )}
                        </li>
                    ))}
                </ul>
            )}

            <section data-list>
                <h2 className="mt-6 text-lg font-semibold">{t('Assignments')}</h2>
                <ul className="card mt-2 divide-y divide-line text-sm">
                    {shown.map((a) => (
                        <li key={a.id} className="flex flex-wrap items-center gap-3 p-3">
                            <span className="min-w-0 flex-1">
                                <b>{a.title}</b>
                                <span className="block text-xs text-mute">
                                    {t(
                                        '{0} · {1} · due {2}',
                                        a.class_name,
                                        a.chapter?.name ?? say(a.subject?.name_en, a.subject?.name_bn),
                                        when(a.due_at),
                                    )}
                                </span>
                            </span>
                            {a.completed_at ? (
                                <span className="text-ok">{t('Done ✓')}</span>
                            ) : (
                                <button
                                    className={a.late ? 'btn-soft px-3 py-1.5' : 'btn-pri px-3 py-1.5'}
                                    onClick={() => router.post(`/assignments/${a.id}/attempt`)}
                                >
                                    {a.late ? t('Start (late)') : t('Start')}
                                </button>
                            )}
                        </li>
                    ))}
                    {assignments.length === 0 && (
                        <li>
                            <EmptyState
                                icon="list"
                                text={t('No homework right now. Join a class with the code your teacher gives you.')}
                                href="/dashboard#subjects"
                                action={t('Practise a chapter')}
                                className="border-0"
                            />
                        </li>
                    )}
                </ul>
                {pager}
            </section>
        </AppLayout>
    );
}
