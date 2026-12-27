import { Link, useForm } from '@inertiajs/react';
import Pager from '@/components/Pager';
import { useState } from 'react';
import { type BoardAnswer, type BoardItem, when } from '@/components/board/types';
import TeacherLayout from '@/layouts/TeacherLayout';
import { say, t } from '@/lib/lang';
import type { Paginated } from '@/types';

function AnswerForm({ item, onDone }: { item: BoardItem; onDone: () => void }) {
    const form = useForm({ body: '' });

    return (
        <form
            className="mt-3 grid gap-2"
            onSubmit={(e) => {
                e.preventDefault();
                form.post(`/teacher/questions/${item.id}/answers`, {
                    preserveScroll: true,
                    onSuccess: onDone,
                });
            }}
        >
            <textarea
                className="field"
                rows={4}
                autoFocus
                aria-label={t('Your answer')}
                placeholder={t('Write the answer in Bangla or English')}
                value={form.data.body}
                onChange={(e) => form.setData('body', e.target.value)}
            />
            {form.errors.body && <p className="text-sm text-bad">{form.errors.body}</p>}
            <div>
                <button className="btn-pri" disabled={form.processing || form.data.body.trim().length < 10}>
                    {t('Send the answer')}
                </button>
            </div>
        </form>
    );
}

/** An answer students can read. A teacher corrects the AI tutor's, or saves it as it is to say it is right. */
function Answer({ answer }: { answer: BoardAnswer }) {
    const [open, setOpen] = useState(false);
    const form = useForm({ body: answer.body });

    return (
        <div className="mt-3 rounded-xl bg-pri-soft/40 p-3 text-sm">
            <p className="font-semibold text-pri">
                {answer.by_ai ? t('AI tutor') : answer.teacher}
                {answer.checked_by && ` · ${t('checked by {0}', answer.checked_by)}`}
            </p>
            {open ? (
                <form
                    className="mt-2 grid gap-2"
                    onSubmit={(e) => {
                        e.preventDefault();
                        form.put(`/teacher/question-answers/${answer.id}/check`, {
                            preserveScroll: true,
                            onSuccess: () => setOpen(false),
                        });
                    }}
                >
                    <textarea
                        className="field"
                        rows={8}
                        aria-label={t('Your answer')}
                        value={form.data.body}
                        onChange={(e) => form.setData('body', e.target.value)}
                    />
                    {form.errors.body && <p className="text-bad">{form.errors.body}</p>}
                    <div className="flex gap-2">
                        <button className="btn-pri" disabled={form.processing || form.data.body.trim().length < 10}>
                            {t('Save: this answer is right')}
                        </button>
                        <button type="button" className="btn-soft" onClick={() => setOpen(false)}>
                            {t('Cancel')}
                        </button>
                    </div>
                </form>
            ) : (
                <>
                    <p className="mt-1 whitespace-pre-line">{answer.body}</p>
                    {answer.by_ai && !answer.checked_by && (
                        <button type="button" className="btn-soft mt-3" onClick={() => setOpen(true)}>
                            {t('Check this answer')}
                        </button>
                    )}
                </>
            )}
        </div>
    );
}

function Question({ item }: { item: BoardItem }) {
    const [open, setOpen] = useState(false);
    const about = [
        say(item.subject, item.subject_bn),
        item.chapter && `${item.chapter_no}. ${item.chapter}`,
        item.asker,
        when(item.created_at),
    ];

    return (
        <article className="card p-4">
            <p className="text-sm text-mute">{about.filter(Boolean).join(' · ')}</p>
            <p className="mt-2 font-medium whitespace-pre-line">{item.body}</p>
            {item.answers.map((a) => (
                <Answer key={a.id} answer={a} />
            ))}
            {open ? (
                <AnswerForm item={item} onDone={() => setOpen(false)} />
            ) : (
                <button
                    type="button"
                    className={`${item.answers.length ? 'btn-soft' : 'btn-pri'} mt-3`}
                    onClick={() => setOpen(true)}
                >
                    {item.answers.length ? t('Add your own answer') : t('Answer')}
                </button>
            )}
        </article>
    );
}

export default function TeacherQuestions({
    answered,
    items,
    waiting,
}: {
    answered: boolean;
    items: Paginated<BoardItem>;
    waiting: number;
}) {
    const tab = (on: boolean) =>
        `flex-1 rounded-lg px-3 py-2.5 text-center text-sm font-semibold ${on ? 'bg-pri text-pri-ink' : 'text-mute hover:text-ink'}`;

    return (
        <TeacherLayout title={t('Student questions')}>
            <h1 className="text-2xl font-bold">{t('Student questions')}</h1>
            <p className="mt-1 text-mute">
                {t('Your answer goes to the student, and others who study the subject can read it.')}
            </p>
            <nav className="mt-4 flex max-w-md gap-1 rounded-xl bg-card p-1 ring-1 ring-line">
                <Link href="/teacher/questions" aria-current={answered ? undefined : 'page'} className={tab(!answered)}>
                    {t('Needs an answer ({0})', waiting)}
                </Link>
                <Link
                    href="/teacher/questions?tab=answered"
                    aria-current={answered ? 'page' : undefined}
                    className={tab(answered)}
                >
                    {t('Answered')}
                </Link>
            </nav>
            <div className="mt-4 grid gap-3">
                {items.data.map((i) => (
                    <Question key={i.id} item={i} />
                ))}
                {items.data.length === 0 && (
                    <p className="card p-6 text-center text-mute">
                        {answered ? t('No answers yet.') : t('No question is waiting. Thank you!')}
                    </p>
                )}
            </div>
            <Pager page={items} />
        </TeacherLayout>
    );
}
