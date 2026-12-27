import { Link, router, usePage } from '@inertiajs/react';
import Pager from '@/components/Pager';
import { useState } from 'react';
import { confirmAction } from '@/components/confirm';
import { type Homework, HomeworkRow } from '@/components/Homework';
import Icon from '@/components/Icon';
import TeacherLayout from '@/layouts/TeacherLayout';
import { t } from '@/lib/lang';
import type { SharedProps, Paginated } from '@/types';

interface Student {
    user_id: number;
    name: string;
    week_xp: number;
    practised: number;
    mastered: number;
    done: number;
}

export default function TeacherClass({
    classroom,
    homework,
    students,
    chat_on,
}: {
    classroom: { id: number; name: string; invite_code: string };
    homework: Paginated<Homework>;
    students: Student[];
    /** Whether staff let teachers and students chat. */
    chat_on: boolean;
}) {
    const { auth } = usePage<SharedProps>().props;
    const [copied, setCopied] = useState(false);
    const at = `/teacher/classes/${classroom.id}`;
    const copy = () => {
        const text = t(
            'Join my class “{0}” on Prostuti: open {1}, write the code {2} and press Join.',
            classroom.name,
            `${window.location.origin}/classes`,
            classroom.invite_code,
        );
        void navigator.clipboard.writeText(text).then(() => {
            setCopied(true);
            setTimeout(() => setCopied(false), 2000);
        });
    };
    const close = async () => {
        const sure = await confirmAction({
            title: t('Close {0}?', classroom.name),
            text: t('Its homework and marks are removed too. You cannot undo this.'),
            confirm: t('Close class'),
            tone: 'bad',
        });
        if (sure) router.delete(at);
    };

    return (
        <TeacherLayout title={classroom.name} back={{ href: '/teacher/classes', label: t('My classes') }}>
            <div className="flex flex-wrap items-center justify-between gap-3">
                <h1 className="text-2xl font-bold">{classroom.name}</h1>
                <Link href={`${at}/homework/create`} className="btn-pri px-5 py-3 text-base">
                    <Icon name="plus" />
                    {t('Give homework')}
                </Link>
            </div>

            <section className="card mt-5 flex flex-wrap items-center gap-x-5 gap-y-3 p-4">
                <div>
                    <p className="text-sm text-mute">{t('Class code')}</p>
                    <p className="font-mono text-3xl font-bold tracking-widest">{classroom.invite_code}</p>
                </div>
                <p className="min-w-52 flex-1 text-sm text-mute">
                    {t('Give this code to your students. They open “My classes” on Prostuti, write it and press Join.')}
                </p>
                <button type="button" className="btn-soft" onClick={copy}>
                    <Icon name={copied ? 'check' : 'external'} className="size-4" />
                    {copied ? t('Copied') : t('Copy to send')}
                </button>
            </section>

            <section data-list>
                <h2 className="mt-8 text-lg font-semibold">{t('Homework')}</h2>
                <ul className="card mt-2 divide-y divide-line overflow-hidden">
                    {homework.data.map((h) => (
                        <li key={h.id}>
                            <HomeworkRow homework={h} href={`${at}/homework/${h.id}`} />
                        </li>
                    ))}
                    {homework.data.length === 0 && (
                        <li className="p-6 text-center text-mute">
                            {t('No homework yet. Press “Give homework” to give the first one.')}
                        </li>
                    )}
                </ul>
                <Pager page={homework} />
            </section>

            <h2 className="mt-8 text-lg font-semibold">{t('Students: {0}', students.length)}</h2>
            <ul className="card mt-2 divide-y divide-line">
                {students.map((s) => (
                    <li key={s.user_id} className="flex flex-wrap items-center gap-x-5 gap-y-1 p-4 text-sm">
                        <span className="min-w-0 flex-1 basis-40 text-base font-semibold">{s.name}</span>
                        <span>
                            <b className="tabular-nums">
                                {s.done}/{homework.total}
                            </b>{' '}
                            <span className="text-mute">{t('homework finished')}</span>
                        </span>
                        <span>
                            <b className="tabular-nums">{s.practised}</b>{' '}
                            <span className="text-mute">{t('chapters done well')}</span>
                        </span>
                        {chat_on && (
                            <button
                                type="button"
                                className="btn-soft px-3 py-1.5"
                                aria-label={t('Write to {0}', s.name)}
                                onClick={() => router.post(auth.user!.chat_home, { user_id: s.user_id })}
                            >
                                {t('Message')}
                            </button>
                        )}
                    </li>
                ))}
                {students.length === 0 && (
                    <li className="p-6 text-center text-mute">{t('No students yet. Give them the class code.')}</li>
                )}
            </ul>

            <button type="button" className="btn-soft mt-8 text-bad" onClick={close}>
                {t('Close class')}
            </button>
        </TeacherLayout>
    );
}
