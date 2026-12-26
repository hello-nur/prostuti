import { router } from '@inertiajs/react';
import { useState } from 'react';
import { confirmAction } from '@/components/confirm';
import { dateText } from '@/components/format';
import ChapterPicker from '@/components/group/ChapterPicker';
import type { Group, Post, SubjectOption } from '@/components/group/types';
import Icon from '@/components/Icon';
import MathText from '@/components/MathText';
import { say, t } from '@/lib/lang';

const quiet = { preserveScroll: true, preserveState: true };
const small = 'rounded-lg px-2 py-1.5 text-xs font-medium text-mute hover:text-pri';

/** The group's posts: a box to write or tap a ready-made message, then the posts with their comments. */
export default function GroupPosts({ group, subjects }: { group: Group; subjects: SubjectOption[] }) {
    const { feed } = group;
    const url = `/groups/${group.id}/posts`;

    return (
        <section aria-labelledby="posts-title">
            <h2 id="posts-title" className="text-lg font-semibold">
                {t('Posts')}
            </h2>
            {feed.silenced ? (
                <p className="card mt-2 p-4 text-sm text-mute">
                    {t('The leader has stopped you from posting for now.')}
                </p>
            ) : (
                <Composer group={group} subjects={subjects} url={url} />
            )}
            {feed.posts.length === 0 && (
                <p className="card mt-3 p-6 text-center text-sm text-mute">
                    {t('No posts yet. Say hello to your group.')}
                </p>
            )}
            <ul className="mt-3 space-y-3">
                {feed.posts.map((p) => (
                    <li key={p.id} className="card p-4">
                        <PostView post={p} group={group} subjects={subjects} />
                        <ul className="mt-3 space-y-3 border-l-2 border-line pl-3">
                            {p.comments.map((c) => (
                                <li key={c.id}>
                                    <PostView post={c} parent={p} group={group} subjects={subjects} />
                                </li>
                            ))}
                        </ul>
                        {!feed.silenced && !p.hidden && <Reply group={group} post={p} url={url} />}
                    </li>
                ))}
            </ul>
            {feed.more && (
                <button
                    className="btn-soft mt-3 w-full"
                    onClick={() =>
                        router.reload({
                            data: { shown: feed.posts.length },
                            only: ['group'],
                            preserveUrl: true,
                        })
                    }
                >
                    {t('Show older posts')}
                </button>
            )}
        </section>
    );
}

/** The row of messages anyone can send with one tap. */
function Ready({ group, onPick }: { group: Group; onPick: (index: number) => void }) {
    return (
        <div className="flex flex-wrap gap-2">
            {group.feed.ready.map((m, i) => (
                <button key={i} type="button" className="btn-soft px-3 py-1.5 font-medium" onClick={() => onPick(i)}>
                    {say(m.en, m.bn)}
                </button>
            ))}
        </div>
    );
}

function Composer({ group, subjects, url }: { group: Group; subjects: SubjectOption[]; url: string }) {
    const { feed } = group;
    const [body, setBody] = useState('');
    const [attach, setAttach] = useState(false);
    const [subject, setSubject] = useState<number | null>(null);
    const [chapter, setChapter] = useState<number | null>(null);
    const [busy, setBusy] = useState(false);
    const picking = attach || !feed.typed;

    return (
        <form
            className="card mt-2 space-y-3 p-4"
            onSubmit={(e) => {
                e.preventDefault();
                setBusy(true);
                router.post(
                    url,
                    { body, chapter_id: chapter },
                    {
                        ...quiet,
                        onSuccess: () => {
                            setBody('');
                            setAttach(false);
                            setChapter(null);
                        },
                        onFinish: () => setBusy(false),
                    },
                );
            }}
        >
            {feed.typed && (
                <textarea
                    className="field"
                    rows={3}
                    maxLength={1000}
                    aria-label={t('Write to your group')}
                    placeholder={t('Ask a question or tell your group something…')}
                    value={body}
                    onChange={(e) => setBody(e.target.value)}
                />
            )}
            {feed.share && picking && (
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
            )}
            {(feed.typed || feed.share) && (
                <div className="flex flex-wrap items-center gap-2">
                    <button className="btn-pri" disabled={busy || (!body.trim() && !chapter)}>
                        {feed.typed ? t('Post') : t('Share this chapter')}
                    </button>
                    {feed.typed && feed.share && !attach && (
                        <button type="button" className="btn-soft" onClick={() => setAttach(true)}>
                            <Icon name="book" className="size-4" /> {t('Add a chapter')}
                        </button>
                    )}
                </div>
            )}
            <p className="text-sm text-mute">{t('Or send a ready-made message:')}</p>
            <Ready group={group} onPick={(ready) => router.post(url, { ready }, quiet)} />
            {feed.typed && (
                <p className="text-xs text-mute">
                    {t(
                        'No phone numbers, emails or links. A post that members report is hidden until our team checks it.',
                    )}
                </p>
            )}
        </form>
    );
}

function Reply({ group, post, url }: { group: Group; post: Post; url: string }) {
    const [open, setOpen] = useState(false);
    const [body, setBody] = useState('');
    const send = (data: { body?: string; ready?: number }) =>
        router.post(
            url,
            { ...data, parent_id: post.id },
            {
                ...quiet,
                onSuccess: () => {
                    setBody('');
                    setOpen(false);
                },
            },
        );
    if (!open)
        return (
            <button className="btn-soft mt-3 px-3 py-1.5" onClick={() => setOpen(true)}>
                {t('Comment')}
            </button>
        );
    return (
        <form
            className="mt-3 space-y-2"
            onSubmit={(e) => {
                e.preventDefault();
                send({ body });
            }}
        >
            {group.feed.typed && (
                <div className="flex gap-2">
                    <input
                        className="field"
                        maxLength={1000}
                        aria-label={t('Write a comment')}
                        placeholder={t('Write a comment')}
                        value={body}
                        onChange={(e) => setBody(e.target.value)}
                    />
                    <button className="btn-pri" disabled={!body.trim()}>
                        {t('Send')}
                    </button>
                </div>
            )}
            <Ready group={group} onPick={(ready) => send({ ready })} />
        </form>
    );
}

/** One post, or a comment when it has a parent. */
function PostView({
    post,
    parent,
    group,
    subjects,
}: {
    post: Post;
    parent?: Post;
    group: Group;
    subjects: SubjectOption[];
}) {
    const [editing, setEditing] = useState<string | null>(null);
    const [asking, setAsking] = useState(false);
    const url = `/groups/${group.id}/posts/${post.id}`;
    const best = parent?.best_id === post.id;

    const react = (kind: 'helpful' | 'well_done') =>
        router.put(`${url}/reaction`, { kind: post.reaction === kind ? '' : kind }, quiet);
    const remove = async () => {
        const sure = await confirmAction({
            title: t('Delete this post?'),
            text: t('You cannot undo this.'),
            confirm: t('Delete'),
            tone: 'bad',
        });
        if (sure) router.delete(url, quiet);
    };
    const report = () => {
        const reason = prompt(t('What is wrong with this post? (optional)'));
        if (reason !== null) router.post(`${url}/reports`, { reason }, quiet);
    };

    return (
        <article className={best ? 'rounded-xl bg-ok-soft p-3' : ''}>
            {best && <p className="mb-1 text-xs font-semibold text-ok">✓ {t('Best answer')}</p>}
            <p className="flex flex-wrap items-baseline gap-x-2 text-sm">
                {post.pinned && <span className="chip bg-pri-soft text-pri">📌 {t('Pinned')}</span>}
                <b>{post.mine ? t('You') : post.name}</b>
                <span className="text-xs text-mute">
                    {dateText(post.created_at)}
                    {post.edited && ` · ${t('edited')}`}
                </span>
            </p>
            {post.hidden && (
                <div className="mt-2 rounded-xl bg-warn-soft p-3 text-sm">
                    <p className="font-medium">{t('Only you can see this. Our team is checking it.')}</p>
                    {post.worry && <p className="mt-2">{say(group.feed.help_en, group.feed.help_bn)}</p>}
                </div>
            )}
            {editing === null ? (
                (post.body || post.body_bn) && (
                    <p className="mt-1 break-words">
                        <MathText text={post.kind === 'ready' ? say(post.body, post.body_bn) : post.body} />
                    </p>
                )
            ) : (
                <form
                    className="mt-2 space-y-2"
                    onSubmit={(e) => {
                        e.preventDefault();
                        router.put(url, { body: editing }, { ...quiet, onSuccess: () => setEditing(null) });
                    }}
                >
                    <textarea
                        className="field"
                        rows={3}
                        maxLength={1000}
                        aria-label={t('Edit')}
                        value={editing}
                        onChange={(e) => setEditing(e.target.value)}
                    />
                    <button className="btn-pri px-3 py-1.5">{t('Save')}</button>{' '}
                    <button type="button" className="btn-soft px-3 py-1.5" onClick={() => setEditing(null)}>
                        {t('Cancel')}
                    </button>
                </form>
            )}
            {post.chapter && <SharedChapter post={post} subjects={subjects} />}
            {post.question && <SharedQuestion question={post.question} />}
            {!post.hidden && (
                <div className="mt-2 flex flex-wrap items-center gap-1">
                    <Reaction on={post.reaction === 'helpful'} count={post.helpful} onClick={() => react('helpful')}>
                        💡 {t('Helpful')}
                    </Reaction>
                    <Reaction
                        on={post.reaction === 'well_done'}
                        count={post.well_done}
                        onClick={() => react('well_done')}
                    >
                        👏 {t('Well done')}
                    </Reaction>
                    {parent?.mine && !best && (
                        <button
                            className={small}
                            onClick={() =>
                                router.put(
                                    `/groups/${group.id}/posts/${parent.id}/answer`,
                                    { comment_id: post.id },
                                    quiet,
                                )
                            }
                        >
                            {t('Mark as best answer')}
                        </button>
                    )}
                    {!parent && group.is_owner && (
                        <button
                            className={small}
                            onClick={() => router.put(`${url}/pin`, { pinned: !post.pinned }, quiet)}
                        >
                            {post.pinned ? t('Unpin') : t('Pin')}
                        </button>
                    )}
                    {!parent && post.mine && post.kind === 'text' && !post.asked && (
                        <button className={small} onClick={() => setAsking(!asking)}>
                            {t('Ask a teacher')}
                        </button>
                    )}
                    {post.mine && post.kind === 'text' && editing === null && (
                        <button className={small} onClick={() => setEditing(post.body)}>
                            {t('Edit')}
                        </button>
                    )}
                    {(post.mine || group.is_owner) && (
                        <button className={small} onClick={remove}>
                            {t('Delete')}
                        </button>
                    )}
                    {!post.mine && (
                        <button className={small} onClick={report}>
                            {t('Report')}
                        </button>
                    )}
                </div>
            )}
            {post.asked && <p className="mt-1 text-xs text-ok">{t('Sent to the Ask a question board.')}</p>}
            {asking && !post.asked && (
                <AskBoard post={post} subjects={subjects} url={url} onDone={() => setAsking(false)} />
            )}
        </article>
    );
}

function Reaction({
    on,
    count,
    onClick,
    children,
}: {
    on: boolean;
    count: number;
    onClick: () => void;
    children: React.ReactNode;
}) {
    return (
        <button
            aria-pressed={on}
            className={`rounded-full border px-3 py-1.5 text-xs font-medium ${
                on ? 'border-pri bg-pri-soft text-pri' : 'border-line text-mute hover:text-pri'
            }`}
            onClick={onClick}
        >
            {children}
            {count > 0 && <span className="ml-1 tabular-nums">{count}</span>}
        </button>
    );
}

/** Sends a question the group could not answer to the public board. A post with no chapter needs a subject first. */
function AskBoard({
    post,
    subjects,
    url,
    onDone,
}: {
    post: Post;
    subjects: SubjectOption[];
    url: string;
    onDone: () => void;
}) {
    const [subject, setSubject] = useState(subjects[0]?.id ?? 0);
    return (
        <div className="mt-2 space-y-2 rounded-xl bg-pri-soft p-3 text-sm">
            <p>
                {t('This puts your question on the Ask a question board, where students of this subject can read it.')}
            </p>
            {!post.chapter_id && (
                <select
                    className="field"
                    aria-label={t('Subject')}
                    value={subject}
                    onChange={(e) => setSubject(Number(e.target.value))}
                >
                    {subjects.map((s) => (
                        <option key={s.id} value={s.id}>
                            {say(s.name_en, s.name_bn)}
                        </option>
                    ))}
                </select>
            )}
            <button
                className="btn-pri px-3 py-1.5"
                onClick={() =>
                    router.post(`${url}/question`, post.chapter_id ? {} : { subject_id: subject }, {
                        ...quiet,
                        onSuccess: onDone,
                    })
                }
            >
                {t('Send to the board')}
            </button>
        </div>
    );
}

function SharedChapter({ post, subjects }: { post: Post; subjects: SubjectOption[] }) {
    const subject = subjects.find((s) => s.chapters.some((c) => c.id === post.chapter_id));
    const text = (
        <>
            <Icon name="book" className="size-5 text-pri" />
            <span className="min-w-0">
                <span className="block text-xs text-mute">{say(post.subject_en, post.subject_bn)}</span>
                <b className="block">{post.chapter}</b>
            </span>
        </>
    );
    const look = 'mt-2 flex items-center gap-3 rounded-xl border border-line p-3 text-sm';
    return subject ? (
        <a href={`/subjects/${subject.slug}`} className={`${look} hover:border-pri`}>
            {text}
        </a>
    ) : (
        <div className={look}>{text}</div>
    );
}

function SharedQuestion({ question }: { question: NonNullable<Post['question']> }) {
    const [open, setOpen] = useState(false);
    return (
        <div className="mt-2 rounded-xl border border-line p-3 text-sm">
            <p className="font-medium">
                <MathText text={question.stem} />
            </p>
            <ol className="mt-2 grid gap-1 sm:grid-cols-2">
                {question.options.map((o, i) => (
                    <li key={i} className={open && o.is_correct ? 'font-semibold text-ok' : ''}>
                        {'ABCDEF'[i]}. <MathText text={o.text} /> {open && o.is_correct && '✓'}
                    </li>
                ))}
            </ol>
            {open && question.explanation && (
                <p className="mt-2 text-mute">
                    <MathText text={question.explanation} />
                </p>
            )}
            <button className="mt-2 font-semibold text-pri" aria-expanded={open} onClick={() => setOpen(!open)}>
                {open ? t('Hide the answer') : t('Show the answer')}
            </button>
        </div>
    );
}
