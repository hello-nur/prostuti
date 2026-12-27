import { Link, router } from '@inertiajs/react';
import { useState } from 'react';
import { dateText } from '@/components/format';
import ChapterPicker from '@/components/group/ChapterPicker';
import type { Group, Practice, SubjectOption } from '@/components/group/types';
import { say, t } from '@/lib/lang';

const quiet = { preserveScroll: true, preserveState: true };

export function Practices({ group, subjects }: { group: Group; subjects: SubjectOption[] }) {
    const url = `/groups/${group.id}`;
    const [subject, setSubject] = useState<number | null>(subjects[0]?.id ?? null);
    const [chapter, setChapter] = useState<number | null>(null);

    return (
        <section className="card p-4">
            <h2 className="text-lg font-semibold">{t('Study together')}</h2>
            <p className="mt-1 text-sm text-mute">
                {t(
                    'Group practice gives everyone the same questions, each in their own time. A live battle starts now.',
                )}
            </p>
            <div className="mt-3 space-y-2">
                <ChapterPicker
                    subjects={subjects}
                    subject={subject}
                    chapter={chapter}
                    anyChapter={t('All chapters')}
                    onChange={(s, c) => {
                        setSubject(s);
                        setChapter(c);
                    }}
                />
                <div className="flex flex-wrap gap-2">
                    {group.is_owner && (
                        <button
                            className="btn-pri"
                            onClick={() =>
                                router.post(`${url}/practices`, { subject_id: subject, chapter_id: chapter }, quiet)
                            }
                        >
                            {t('Start a group practice')}
                        </button>
                    )}
                    <button
                        className="btn-soft"
                        onClick={() => router.post(`${url}/battles`, { subject_id: subject }, quiet)}
                    >
                        ⚔️ {t('Open a live battle')}
                    </button>
                </div>
                {!group.is_owner && <p className="text-xs text-mute">{t('The leader starts the group practice.')}</p>}
            </div>
            {group.practices.length > 0 && (
                <ul className="mt-4 divide-y divide-line border-t border-line">
                    {group.practices.map((p) => (
                        <PracticeRow key={p.id} practice={p} url={url} />
                    ))}
                </ul>
            )}
        </section>
    );
}

function PracticeRow({ practice: p, url }: { practice: Practice; url: string }) {
    return (
        <li className="py-3 text-sm">
            <div className="flex flex-wrap items-center gap-2">
                <span className="min-w-0 flex-1">
                    <b className="block">
                        {say(p.subject_en, p.subject_bn)}
                        {p.chapter && ` · ${p.chapter}`}
                    </b>
                    <span className="block text-xs text-mute">
                        {t('{0} questions · {1} finished', p.questions, p.done)} · {dateText(p.created_at)}
                    </span>
                </span>
                {p.finished ? (
                    <Link href={`/tests/${p.attempt_id}`} className="btn-soft px-3 py-1.5">
                        {t('See answers')}
                    </Link>
                ) : (
                    <button
                        className="btn-pri px-3 py-1.5"
                        onClick={() => router.post(`${url}/practices/${p.id}/attempt`)}
                    >
                        {p.attempt_id ? t('Continue') : t('Practise')}
                    </button>
                )}
            </div>
            {p.top.length > 0 && (
                <ol className="mt-2 space-y-1">
                    {p.top.map((r) => (
                        <li
                            key={r.user_id}
                            className={`flex gap-2 rounded-lg px-2 py-1 ${r.me ? 'bg-pri-soft font-semibold' : ''}`}
                        >
                            <span className="w-6 tabular-nums">{r.rank}.</span>
                            <span className="min-w-0 flex-1 truncate">{r.me ? t('You') : r.name}</span>
                            <span className="tabular-nums">
                                {r.correct}/{p.questions}
                            </span>
                        </li>
                    ))}
                </ol>
            )}
        </li>
    );
}

export function Plan({ group, subjects }: { group: Group; subjects: SubjectOption[] }) {
    const url = `/groups/${group.id}/tasks`;
    const [subject, setSubject] = useState<number | null>(subjects[0]?.id ?? null);
    const [chapter, setChapter] = useState<number | null>(null);

    return (
        <section className="card p-4">
            <h2 className="text-lg font-semibold">{t("This week's plan")}</h2>
            {group.tasks.length === 0 && (
                <p className="mt-1 text-sm text-mute">
                    {group.is_owner
                        ? t('Add the chapters your group will finish this week.')
                        : t('The leader has not added chapters for this week yet.')}
                </p>
            )}
            <ul className="divide-y divide-line">
                {group.tasks.map((task) => (
                    <li key={task.id} className="flex items-center gap-3 py-3 text-sm">
                        <label className="flex min-w-0 flex-1 items-start gap-3">
                            <input
                                type="checkbox"
                                className="mt-1 size-5 accent-pri"
                                checked={task.mine}
                                onChange={(e) => router.put(`${url}/${task.id}`, { done: e.target.checked }, quiet)}
                            />
                            <span className="min-w-0">
                                <b className="block">
                                    {task.number}. {task.chapter}
                                </b>
                                <span className="text-xs text-mute">
                                    {say(task.subject_en, task.subject_bn)} ·{' '}
                                    {t('{0} of {1} members finished', task.done, group.people.length)}
                                </span>
                            </span>
                        </label>
                        {group.is_owner && (
                            <button
                                className="px-2 py-2 text-xs text-mute hover:text-bad"
                                aria-label={t('Remove {0} from the plan', task.chapter)}
                                onClick={() => router.delete(`${url}/${task.id}`, quiet)}
                            >
                                {t('Remove')}
                            </button>
                        )}
                    </li>
                ))}
            </ul>
            {group.is_owner && (
                <div className="mt-3 space-y-2">
                    <ChapterPicker
                        subjects={subjects}
                        subject={subject}
                        chapter={chapter}
                        anyChapter={t('Choose a chapter')}
                        onChange={(s, c) => {
                            setSubject(s);
                            setChapter(c);
                        }}
                    />
                    <button
                        className="btn-soft"
                        disabled={!chapter}
                        onClick={() =>
                            router.post(url, { chapter_id: chapter }, { ...quiet, onSuccess: () => setChapter(null) })
                        }
                    >
                        {t('Add to the plan')}
                    </button>
                </div>
            )}
        </section>
    );
}

export function Weak({ group }: { group: Group }) {
    return (
        <section className="card p-4">
            <h2 className="text-lg font-semibold">{t('Chapters your group finds hard')}</h2>
            <p className="mt-1 text-sm text-mute">{t('From everyone’s answers together. No names are shown.')}</p>
            <ul className="mt-2 divide-y divide-line">
                {group.weak.map((w) => (
                    <li key={w.chapter_id} className="flex flex-wrap items-center gap-2 py-3 text-sm">
                        <span className="min-w-0 flex-1">
                            <b className="block">{w.chapter}</b>
                            <span className="text-xs text-mute">
                                {say(w.subject_en, w.subject_bn)} · {t('{0}% of answers wrong', w.wrong)}
                            </span>
                        </span>
                        {group.is_owner && (
                            <button
                                className="btn-soft px-3 py-1.5"
                                onClick={() =>
                                    router.post(
                                        `/groups/${group.id}/practices`,
                                        { subject_id: w.subject_id, chapter_id: w.chapter_id },
                                        quiet,
                                    )
                                }
                            >
                                {t('Practise together')}
                            </button>
                        )}
                    </li>
                ))}
            </ul>
        </section>
    );
}
