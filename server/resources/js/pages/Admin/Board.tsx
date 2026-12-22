import { Link, router, useForm } from '@inertiajs/react';
import { useState } from 'react';
import AdminLayout from '@/layouts/AdminLayout';
import { type BoardAnswer, type BoardItem, when } from '@/components/board/types';

interface TopicOption {
    id: number;
    name: string;
    subject_id: number;
    chapter_id: number;
    chapter_no: number;
    has_card: boolean;
}

interface Board {
    questions_per_day: number;
    video_mb: number;
}

type Tab = 'pending' | 'answer' | 'answered';

export default function AdminBoard({
    tab,
    items,
    counts,
    can,
    topics,
    board,
    defaults,
}: {
    tab: Tab;
    items: BoardItem[];
    counts: { pending: number; answer: number };
    can: { moderate: boolean; answer: boolean; card: boolean };
    topics: TopicOption[];
    board: Board;
    defaults: Board;
}) {
    const tabs: [Tab, string, boolean][] = [
        ['pending', `To check (${counts.pending})`, can.moderate],
        ['answer', `To answer (${counts.answer})`, true],
        ['answered', 'Answered', true],
    ];

    return (
        <AdminLayout title="Ask a teacher">
            <h1 className="text-2xl font-bold">Ask a teacher · শিক্ষককে প্রশ্ন</h1>
            <p className="mt-1 text-sm text-mute">
                Students ask about their subjects. Moderators let each question through or reject it; approved teachers
                answer; a good answer can become the topic’s concept card.
            </p>

            <div className="mt-4 flex gap-1 rounded-xl bg-card p-1 ring-1 ring-line" role="tablist">
                {tabs
                    .filter(([, , show]) => show)
                    .map(([key, label]) => (
                        <Link
                            key={key}
                            href={`/admin/board?tab=${key}`}
                            role="tab"
                            aria-selected={tab === key}
                            className={`flex-1 rounded-lg px-3 py-2 text-center text-sm ${tab === key ? 'bg-pri text-white' : 'text-mute hover:text-ink'}`}
                        >
                            {label}
                        </Link>
                    ))}
            </div>

            <div className="mt-4 space-y-3">
                {items.length === 0 && <p className="card p-4 text-sm text-mute">Nothing here just now.</p>}
                {items.map((item) => (
                    <Row key={item.id} item={item} tab={tab} can={can} topics={topics} />
                ))}
            </div>

            {can.moderate && <Settings board={board} defaults={defaults} />}
        </AdminLayout>
    );
}

function Row({
    item,
    tab,
    can,
    topics,
}: {
    item: BoardItem;
    tab: Tab;
    can: { moderate: boolean; answer: boolean; card: boolean };
    topics: TopicOption[];
}) {
    const answer = useForm({ body: '' });

    return (
        <article className="card p-4 text-sm">
            <p className="text-xs text-mute">
                #{item.id} · {item.subject}
                {item.chapter_no !== null && ` · Chapter ${item.chapter_no}: ${item.chapter}`} · {item.asker} ·{' '}
                {when(item.created_at)}
            </p>
            <p className="mt-2 whitespace-pre-line">{item.body}</p>

            {tab === 'pending' && (
                <div className="mt-3 flex gap-2">
                    <button
                        className="btn-pri py-1.5"
                        onClick={() =>
                            router.put(`/admin/board/${item.id}`, { approve: true }, { preserveScroll: true })
                        }
                    >
                        Approve
                    </button>
                    <button
                        className="btn-soft py-1.5 text-bad"
                        onClick={() =>
                            router.put(`/admin/board/${item.id}`, { approve: false }, { preserveScroll: true })
                        }
                    >
                        Reject
                    </button>
                </div>
            )}

            {item.answers.map((a) => (
                <AnswerRow key={a.id} answer={a} item={item} can={can} topics={topics} />
            ))}

            {tab !== 'pending' && can.answer && (
                <form
                    className="mt-3 grid gap-2"
                    onSubmit={(e) => {
                        e.preventDefault();
                        answer.post(`/admin/board/${item.id}/answers`, {
                            preserveScroll: true,
                            onSuccess: () => answer.reset(),
                        });
                    }}
                >
                    <textarea
                        className="field"
                        rows={3}
                        aria-label="Your answer"
                        placeholder="Your answer, in Bangla or English"
                        value={answer.data.body}
                        onChange={(e) => answer.setData('body', e.target.value)}
                    />
                    {answer.errors.body && <p className="text-bad">{answer.errors.body}</p>}
                    <div>
                        <button className="btn-pri py-1.5" disabled={answer.processing || answer.data.body.length < 10}>
                            {item.answers.length ? 'Add another answer' : 'Post answer'}
                        </button>
                    </div>
                </form>
            )}
        </article>
    );
}

function AnswerRow({
    answer,
    item,
    can,
    topics,
}: {
    answer: BoardAnswer;
    item: BoardItem;
    can: { moderate: boolean; card: boolean };
    topics: TopicOption[];
}) {
    const [carding, setCarding] = useState(false);

    return (
        <div className={`mt-3 rounded-lg p-3 ${answer.hidden ? 'bg-bad-soft/40' : 'bg-pri-soft/40'}`}>
            <p className="text-xs font-semibold text-pri">
                {answer.teacher} · {when(answer.created_at)}
                {answer.hidden && ' · hidden from students'}
                {answer.card_topic_id && ' · made into a concept card'}
            </p>
            <p className="mt-1 whitespace-pre-line">{answer.body}</p>
            <div className="mt-2 flex gap-3 text-xs">
                {can.moderate && (
                    <button
                        className="text-mute hover:text-bad"
                        onClick={() =>
                            router.put(
                                `/admin/board-answers/${answer.id}`,
                                { hidden: !answer.hidden },
                                { preserveScroll: true },
                            )
                        }
                    >
                        {answer.hidden ? 'Show to students' : 'Hide from students'}
                    </button>
                )}
                {can.card && !answer.hidden && (
                    <button className="text-pri hover:underline" onClick={() => setCarding(!carding)}>
                        Make concept card
                    </button>
                )}
            </div>
            {carding && (
                <CardForm
                    answer={answer}
                    topics={topics.filter(
                        (t) =>
                            t.subject_id === item.subject_id && (!item.chapter_id || t.chapter_id === item.chapter_id),
                    )}
                    onDone={() => setCarding(false)}
                />
            )}
        </div>
    );
}

function CardForm({ answer, topics, onDone }: { answer: BoardAnswer; topics: TopicOption[]; onDone: () => void }) {
    const bangla = /[\u0980-\u09FF]/.test(answer.body);
    const form = useForm({
        topic_id: topics[0]?.id ?? 0,
        body_en: bangla ? '' : answer.body,
        body_bn: bangla ? answer.body : '',
    });
    const chosen = topics.find((t) => t.id === form.data.topic_id);

    if (topics.length === 0) {
        return (
            <p className="mt-2 text-xs text-mute">This chapter has no topics yet. Add one on the Syllabus screen.</p>
        );
    }

    return (
        <form
            className="mt-2 grid gap-2"
            onSubmit={(e) => {
                e.preventDefault();
                form.post(`/admin/board-answers/${answer.id}/card`, { preserveScroll: true, onSuccess: onDone });
            }}
        >
            <label className="block">
                Topic
                <select
                    className="field mt-1"
                    value={form.data.topic_id}
                    onChange={(e) => form.setData('topic_id', Number(e.target.value))}
                >
                    {topics.map((t) => (
                        <option key={t.id} value={t.id}>
                            Chapter {t.chapter_no}: {t.name}
                            {t.has_card ? ' (has a card)' : ''}
                        </option>
                    ))}
                </select>
            </label>
            {chosen?.has_card && (
                <p className="text-xs text-warn">This replaces the topic’s card text; its picture and formula stay.</p>
            )}
            <label className="block">
                Bangla · বাংলা
                <textarea
                    className="field mt-1"
                    rows={3}
                    value={form.data.body_bn}
                    onChange={(e) => form.setData('body_bn', e.target.value)}
                />
            </label>
            <label className="block">
                English
                <textarea
                    className="field mt-1"
                    rows={3}
                    value={form.data.body_en}
                    onChange={(e) => form.setData('body_en', e.target.value)}
                />
            </label>
            {Object.values(form.errors).map((e) => (
                <p key={e} className="text-bad">
                    {e}
                </p>
            ))}
            <div>
                <button className="btn-pri py-1.5" disabled={form.processing}>
                    Save concept card
                </button>
            </div>
        </form>
    );
}

function Settings({ board, defaults }: { board: Board; defaults: Board }) {
    const form = useForm<Board>({ ...defaults, ...board });

    return (
        <form
            className="card mt-8 grid gap-3 p-4 text-sm sm:grid-cols-3 sm:items-end"
            onSubmit={(e) => {
                e.preventDefault();
                form.put('/admin/board-settings', { preserveScroll: true });
            }}
        >
            <label className="block">
                Questions a student may ask a day (0 closes the board)
                <input
                    type="number"
                    min={0}
                    max={20}
                    className="field mt-1"
                    value={form.data.questions_per_day}
                    onChange={(e) => form.setData('questions_per_day', Number(e.target.value))}
                />
            </label>
            <label className="block">
                Largest topic video upload, MB
                <input
                    type="number"
                    min={5}
                    max={200}
                    className="field mt-1"
                    value={form.data.video_mb}
                    onChange={(e) => form.setData('video_mb', Number(e.target.value))}
                />
            </label>
            <div>
                <button className="btn-pri" disabled={form.processing}>
                    Save settings
                </button>
            </div>
            {Object.values(form.errors).map((e) => (
                <p key={e} className="text-bad sm:col-span-3">
                    {e}
                </p>
            ))}
        </form>
    );
}
