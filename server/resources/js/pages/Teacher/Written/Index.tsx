import { Link } from '@inertiajs/react';
import Pager from '@/components/Pager';
import TeacherLayout from '@/layouts/TeacherLayout';
import { dateLocale, t } from '@/lib/lang';
import type { Paginated } from '@/types';

interface Row {
    id: number;
    status: string;
    created_at: string;
    user?: { name: string };
    question?: { stem: string };
}

export default function WrittenAnswers({ answers }: { answers: Paginated<Row> }) {
    return (
        <TeacherLayout title={t('Written answers')}>
            <h1 className="text-2xl font-bold">{t('Written answers')}</h1>
            <p className="mt-1 text-mute">
                {t('Your students’ creative answers. The AI gives a mark first, and you can change it.')}
            </p>
            <ul className="card mt-5 divide-y divide-line">
                {answers.data.map((a) => (
                    <li key={a.id}>
                        <Link
                            href={`/teacher/written-answers/${a.id}`}
                            className="flex flex-wrap items-center gap-x-3 gap-y-1 p-4 hover:bg-pri-soft/40"
                        >
                            <span className="min-w-0 flex-1 basis-60">
                                <b className="block">{a.user?.name}</b>
                                <span className="line-clamp-1 text-sm text-mute">{a.question?.stem}</span>
                            </span>
                            <span
                                className={`chip ${a.status === 'marked' ? 'bg-ok-soft text-ok' : 'bg-warn-soft text-warn'}`}
                            >
                                {a.status === 'marked' ? t('Marked') : t('Not marked yet')}
                            </span>
                            <span className="text-sm text-mute">
                                {new Date(a.created_at).toLocaleDateString(dateLocale, {
                                    day: 'numeric',
                                    month: 'short',
                                })}
                            </span>
                        </Link>
                    </li>
                ))}
                {answers.data.length === 0 && (
                    <li className="p-6 text-center text-mute">
                        {t('No written answers yet. They come here when your students answer creative questions.')}
                    </li>
                )}
            </ul>
            <Pager page={answers} />
        </TeacherLayout>
    );
}
