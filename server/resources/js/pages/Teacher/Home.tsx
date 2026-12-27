import { Link, usePage } from '@inertiajs/react';
import { type Homework, HomeworkRow } from '@/components/Homework';
import Icon from '@/components/Icon';
import OpenClassForm from '@/components/OpenClassForm';
import { focus } from '@/components/SiteNav';
import { teacherPages } from '@/components/TeacherNav';
import TeacherLayout from '@/layouts/TeacherLayout';
import { t } from '@/lib/lang';
import type { SharedProps } from '@/types';

const colours = [
    'bg-pri-soft text-pri',
    'bg-omr-ink/10 text-omr-ink',
    'bg-sky-soft text-sky',
    'bg-grape-soft text-grape',
    'bg-warn-soft text-warn',
];

export default function TeacherHome({
    classes,
    homework,
    waiting,
    offerPro,
}: {
    classes: { id: number; name: string; members_count?: number }[];
    homework: Homework[];
    /** Student questions nobody has answered yet. */
    waiting: number;
    /** Teacher Pro would add something for this teacher. */
    offerPro: boolean;
}) {
    const user = usePage<SharedProps>().props.auth.user!;

    return (
        <TeacherLayout title={t('Teacher panel')}>
            <h1 className="text-2xl font-bold">{t('Welcome, {0}', user.name)}</h1>
            <p className="mt-1 text-mute">{t('What do you want to do?')}</p>

            <div className="mt-5 grid grid-cols-2 gap-3 lg:grid-cols-5">
                {teacherPages.map((p, i) => (
                    <Link
                        key={p.href}
                        href={p.href}
                        className={`card flex flex-col p-4 last:odd:col-span-2 hover:border-pri lg:last:odd:col-span-1 ${focus}`}
                    >
                        <span className="flex items-start justify-between">
                            <span className={`grid size-13 place-items-center rounded-2xl ${colours[i]}`}>
                                <Icon name={p.icon} className="size-7" />
                            </span>
                            {p.href === '/teacher/questions' && waiting > 0 && (
                                <span className="chip bg-bad-soft text-bad">{t('{0} waiting', waiting)}</span>
                            )}
                        </span>
                        <span className="mt-3 font-semibold leading-tight">{p.label}</span>
                        <span className="mt-1 text-sm text-mute">{p.hint}</span>
                    </Link>
                ))}
            </div>

            {offerPro && (
                <Link
                    href="/teacher/plan"
                    className={`mt-3 flex items-center gap-4 rounded-2xl bg-board p-4 text-white hover:brightness-110 ${focus}`}
                >
                    <span className="grid size-11 shrink-0 place-items-center rounded-xl bg-sun text-sun-ink">
                        <Icon name="sparkles" className="size-6" />
                    </span>
                    <span className="min-w-0 flex-1">
                        <b>{t('Teacher Pro')}</b>
                        <span className="block text-sm text-board-mute">
                            {t('Print one paper as sets A, B, C and D')}
                        </span>
                    </span>
                    <Icon name="arrow" className="size-5" />
                </Link>
            )}

            {classes.length === 0 ? (
                <section className="card mt-6 p-5">
                    <h2 className="text-lg font-semibold">{t('Start here: open your first class')}</h2>
                    <ol className="mt-3 mb-5 grid gap-3 sm:grid-cols-3">
                        {[
                            t('Write the class name and press “Open class”.'),
                            t('Give your students the class code. They join with it.'),
                            t('Give homework and see everyone’s marks here.'),
                        ].map((step, i) => (
                            <li key={step} className="flex gap-3">
                                <span className="grid size-7 shrink-0 place-items-center rounded-full bg-pri-soft text-sm font-bold text-pri">
                                    {i + 1}
                                </span>
                                <span>{step}</span>
                            </li>
                        ))}
                    </ol>
                    <OpenClassForm />
                </section>
            ) : (
                <>
                    <h2 className="mt-8 text-lg font-semibold">{t('Give homework')}</h2>
                    <div className="mt-2 flex flex-wrap gap-2">
                        {classes.slice(0, 8).map((c) => (
                            <Link key={c.id} href={`/teacher/classes/${c.id}/homework/create`} className="btn-soft">
                                <Icon name="plus" className="size-4 text-pri" />
                                {c.name}
                            </Link>
                        ))}
                    </div>
                    <h2 className="mt-8 text-lg font-semibold">{t('Your latest homework')}</h2>
                    <ul className="card mt-2 divide-y divide-line overflow-hidden">
                        {homework.map((h) => (
                            <li key={h.id}>
                                <HomeworkRow
                                    homework={h}
                                    href={`/teacher/classes/${h.classroom_id}/homework/${h.id}`}
                                    withClass
                                />
                            </li>
                        ))}
                        {homework.length === 0 && (
                            <li className="p-6 text-center text-mute">
                                {t('No homework yet. Choose a class above to give the first one.')}
                            </li>
                        )}
                    </ul>
                </>
            )}
        </TeacherLayout>
    );
}
