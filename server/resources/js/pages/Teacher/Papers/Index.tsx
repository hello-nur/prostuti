import { Link } from '@inertiajs/react';
import Pager from '@/components/Pager';
import { dayAndTime } from '@/components/Homework';
import Icon from '@/components/Icon';
import TeacherLayout from '@/layouts/TeacherLayout';
import { say, t } from '@/lib/lang';
import type { Paper } from '@/components/PaperSheet';
import type { Paginated } from '@/types';

export default function TeacherPapers({
    papers,
}: {
    papers: Paginated<Paper & { questions: number; created_at: string }>;
}) {
    return (
        <TeacherLayout title={t('Question papers')}>
            <div className="flex flex-wrap items-center justify-between gap-3">
                <h1 className="text-2xl font-bold">{t('Question papers')}</h1>
                <Link href="/teacher/papers/create" className="btn-pri px-5 py-3 text-base">
                    <Icon name="plus" />
                    {t('Make a question paper')}
                </Link>
            </div>
            {papers.data.length === 0 ? (
                <p className="card mt-5 p-6 text-center text-mute">
                    {t('No papers yet. Choose chapters, and we make a paper with your school’s name on it.')}
                </p>
            ) : (
                <ul className="mt-5 grid gap-3 sm:grid-cols-2">
                    {papers.data.map((p) => (
                        <li key={p.id}>
                            <Link
                                href={`/teacher/papers/${p.id}`}
                                className="card flex items-center gap-3 p-4 hover:border-pri"
                            >
                                <span className="grid size-13 shrink-0 place-items-center rounded-2xl bg-pri-soft text-pri">
                                    <Icon name="paper" className="size-7" />
                                </span>
                                <span className="min-w-0 flex-1">
                                    <span className="block truncate font-semibold">{p.title}</span>
                                    <span className="block truncate text-sm text-mute">
                                        {[
                                            p.level && say(p.level.name_en, p.level.name_bn),
                                            p.subject && say(p.subject.name_en, p.subject.name_bn),
                                            t('{0} questions', p.questions),
                                        ]
                                            .filter(Boolean)
                                            .join(' · ')}
                                    </span>
                                    <span className="block text-sm text-mute">{dayAndTime(p.created_at)}</span>
                                </span>
                                <Icon name="chevron" className="size-5 -rotate-90 text-mute" />
                            </Link>
                        </li>
                    ))}
                </ul>
            )}
            <Pager page={papers} />
        </TeacherLayout>
    );
}
