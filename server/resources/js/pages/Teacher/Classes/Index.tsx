import { Link } from '@inertiajs/react';
import Icon from '@/components/Icon';
import OpenClassForm from '@/components/OpenClassForm';
import TeacherLayout from '@/layouts/TeacherLayout';
import { t } from '@/lib/lang';

export default function TeacherClasses({
    classes,
}: {
    classes: { id: number; name: string; invite_code: string; members_count?: number }[];
}) {
    return (
        <TeacherLayout title={t('My classes')}>
            <h1 className="text-2xl font-bold">{t('My classes')}</h1>
            {classes.length > 0 && (
                <ul className="mt-5 grid gap-3 sm:grid-cols-2">
                    {classes.map((c) => (
                        <li key={c.id}>
                            <Link
                                href={`/teacher/classes/${c.id}`}
                                className="card flex items-center gap-3 p-4 hover:border-pri"
                            >
                                <span className="grid size-13 shrink-0 place-items-center rounded-2xl bg-pri-soft text-pri">
                                    <Icon name="book" className="size-7" />
                                </span>
                                <span className="min-w-0 flex-1">
                                    <span className="block truncate font-semibold">{c.name}</span>
                                    <span className="block text-sm text-mute">
                                        {t('Students: {0}', c.members_count ?? 0)} · {t('Code: {0}', c.invite_code)}
                                    </span>
                                </span>
                                <Icon name="chevron" className="size-5 -rotate-90 text-mute" />
                            </Link>
                        </li>
                    ))}
                </ul>
            )}
            <section className="card mt-5 p-5">
                <h2 className="mb-3 text-lg font-semibold">
                    {classes.length ? t('Open another class') : t('Open your first class')}
                </h2>
                <OpenClassForm />
            </section>
        </TeacherLayout>
    );
}
