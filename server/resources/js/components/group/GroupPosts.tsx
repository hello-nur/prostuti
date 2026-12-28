import { router, usePage } from '@inertiajs/react';
import { useRef, useState } from 'react';
import { confirmAction } from '@/components/confirm';
import { dateText } from '@/components/format';
import ChapterPicker from '@/components/group/ChapterPicker';
import Face from '@/components/group/Face';
import { RuleList } from '@/components/group/GroupCover';
import { RoleChip } from '@/components/group/Members';
import More, { type Choice } from '@/components/group/More';
import type { Group, GroupFile, Post, SubjectOption } from '@/components/group/types';
import Icon from '@/components/Icon';
import MathText from '@/components/MathText';
import PastExamBadges from '@/components/PastExamBadges';
import { acceptFiles, readyFile, sizeText } from '@/lib/chatFiles';
import { say, t } from '@/lib/lang';
import type { SharedProps } from '@/types';

const quiet = { preserveScroll: true, preserveState: true };
const action =
    'flex min-h-11 flex-1 items-center justify-center gap-1.5 rounded-xl px-2 text-sm font-semibold hover:bg-pri-soft';
const small = 'rounded-lg px-1.5 py-1 text-xs font-semibold text-mute hover:text-pri';

/** How long ago something was posted, or its date after a day. */
function ago(iso: string): string {
    const minutes = Math.floor((Date.now() - new Date(iso).getTime()) / 60000);
    if (minutes < 1) return t('Just now');
    if (minutes < 60) return t('{0} min ago', minutes);
    if (minutes < 24 * 60) return t('{0} h ago', Math.floor(minutes / 60));
    return dateText(iso);
}

/** The group's posts: a box to write or tap a ready-made message, then the posts with their comments. */
export default function GroupPosts({ group, subjects }: { group: Group; subjects: SubjectOption[] }) {
    const { feed } = group;
    const url = `/groups/${group.id}/posts`;

    return (
        <section aria-labelledby="posts-title">
            <h2 id="posts-title" className="sr-only">
                {t('Posts')}
            </h2>
            {feed.silenced ? (
                <p className="card p-4 text-sm text-mute">{t('The leader has stopped you from posting for now.')}</p>
            ) : group.agreed ? (
                <Composer group={group} subjects={subjects} url={url} />
            ) : (
                <div className="card space-y-3 border-pri p-4 text-sm">
                    <h3 className="font-semibold">📜 {t('Agree to the rules to post here')}</h3>
                    <RuleList rules={group.rules} />
                    <button className="btn-pri" onClick={() => router.put(`/groups/${group.id}/agreement`, {}, quiet)}>
                        {t('I agree')}
                    </button>
                </div>
            )}
            {feed.posts.length === 0 && (
                <div className="card mt-4 px-5 py-8 text-center">
                    <p aria-hidden="true" className="text-4xl">
                        👋
                    </p>
                    <p className="mt-2 font-medium">{t('No posts yet. Say hello to your group.')}</p>
                </div>
            )}
            <ul className="mt-4 space-y-4">
                {feed.posts.map((p) => (
                    <li key={p.id}>
                        <PostCard post={p} group={group} subjects={subjects} comments />
                    </li>
                ))}
            </ul>
            {feed.more && (
                <button
                    className="btn-soft mt-4 w-full"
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

function Me({ className }: { className?: string }) {
    const { auth } = usePage<SharedProps>().props;
    return <Face name={auth.user?.name ?? ''} icon={auth.user?.avatar_icon} className={className} />;
}

/** The row of messages anyone can send with one tap. */
function Ready({ group, onPick }: { group: Group; onPick: (index: number) => void }) {
    return (
        <div className="flex flex-wrap gap-2">
            {group.feed.ready.map((m, i) => (
                <button
                    key={i}
                    type="button"
                    className="rounded-full bg-pri-soft px-3 py-2 text-sm font-medium text-pri hover:brightness-95"
                    onClick={() => onPick(i)}
                >
                    {say(m.en, m.bn)}
                </button>
            ))}
        </div>
    );
}

function Composer({ group, subjects, url }: { group: Group; subjects: SubjectOption[]; url: string }) {
    const { feed } = group;
    const [body, setBody] = useState('');
    const [writing, setWriting] = useState(false);
    const [open, setOpen] = useState<'chapter' | 'ready' | null>(feed.typed ? null : 'ready');
    const [subject, setSubject] = useState<ID | null>(null);
    const [chapter, setChapter] = useState<ID | null>(null);
    const [files, setFiles] = useState<File[]>([]);
    const [problem, setProblem] = useState('');
    const [sent, setSent] = useState<number | null>(null);
    const picker = useRef<HTMLInputElement>(null);
    const { attach } = feed;

    const add = async (chosen: File[]) => {
        if (!attach) return;
        setProblem('');
        const next = [...files];
        for (const file of chosen) {
            const got = await readyFile(file, { ...attach, hours: 0 });
            if (got === 'type') setProblem(t('This kind of file cannot be sent.'));
            else if (got === 'size') setProblem(t('The file can be up to {0} MB.', attach.mb));
            else if (next.length >= attach.most) setProblem(t('A post can have up to {0} files.', attach.most));
            else next.push(got);
        }
        setFiles(next);
        setWriting(true);
    };
    const toggle = (what: 'chapter' | 'ready') => setOpen(open === what ? null : what);
    const ready = Boolean(body.trim() || chapter || files.length);

    return (
        <form
            className="card p-4"
            onSubmit={(e) => {
                e.preventDefault();
                const data: Record<string, string | number | File[]> = { body };
                if (chapter) data.chapter_id = chapter;
                if (files.length) data.files = files;
                setSent(0);
                router.post(url, data, {
                    ...quiet,
                    forceFormData: files.length > 0,
                    onProgress: (p) => setSent(p?.percentage ?? 0),
                    onSuccess: () => {
                        setBody('');
                        setFiles([]);
                        setChapter(null);
                        setWriting(false);
                        setOpen(feed.typed ? null : 'ready');
                    },
                    onFinish: () => setSent(null),
                });
            }}
        >
            {feed.typed && (
                <div className="flex items-start gap-3">
                    <Me />
                    {writing ? (
                        <textarea
                            className="field"
                            rows={3}
                            maxLength={1000}
                            autoFocus
                            aria-label={t('Write to your group')}
                            placeholder={t('Ask a question or tell your group something…')}
                            value={body}
                            onChange={(e) => setBody(e.target.value)}
                        />
                    ) : (
                        <button
                            type="button"
                            className="min-h-11 flex-1 rounded-full bg-bg px-4 text-start text-mute hover:text-ink"
                            onClick={() => setWriting(true)}
                        >
                            {t('Write something to your group…')}
                        </button>
                    )}
                </div>
            )}
            {files.length > 0 && (
                <ul className="mt-3 flex flex-wrap gap-2 text-sm">
                    {files.map((f, i) => (
                        <li key={i} className="flex max-w-full items-center gap-2 rounded-xl bg-bg py-1.5 pr-1.5 pl-3">
                            <Icon name="paper" className="size-4 shrink-0 text-pri" />
                            <span className="min-w-0 truncate">{f.name}</span>
                            <span className="shrink-0 text-xs text-mute">{sizeText(f.size)}</span>
                            <button
                                type="button"
                                aria-label={t('Remove {0}', f.name)}
                                className="grid size-8 place-items-center rounded-lg text-mute hover:text-bad"
                                onClick={() => setFiles(files.filter((_, n) => n !== i))}
                            >
                                <Icon name="close" className="size-4" />
                            </button>
                        </li>
                    ))}
                </ul>
            )}
            {problem && (
                <p className="mt-2 text-sm text-bad" role="alert">
                    {problem}
                </p>
            )}
            {open === 'chapter' && (
                <div className="mt-3">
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
                </div>
            )}
            {open === 'ready' && (
                <div className={feed.typed ? 'mt-3' : ''}>
                    {!feed.typed && <p className="mb-2 text-sm font-semibold">{t('Send a quick message')}</p>}
                    <Ready group={group} onPick={(n) => router.post(url, { ready: n }, quiet)} />
                </div>
            )}
            {(writing || ready) && (
                <div className="mt-3 flex flex-wrap items-center gap-3">
                    <button className="btn-pri" disabled={sent !== null || !ready}>
                        {sent !== null && files.length > 0
                            ? `${t('Sending…')} ${Math.round(sent)}%`
                            : feed.typed
                              ? t('Post')
                              : t('Share this chapter')}
                    </button>
                    <p className="min-w-0 flex-1 text-xs text-mute">
                        {group.approve_posts && !group.runs && `${t('The leader reads it first.')} `}
                        {t('No phone numbers, emails or links.')}{' '}
                        {files.length > 0 &&
                            attach &&
                            attach.days > 0 &&
                            t('Photos and files are deleted after {0} days.', attach.days)}
                    </p>
                </div>
            )}
            {(feed.typed || feed.share) && (
                <div className="mt-3 flex gap-1 border-t border-line pt-2">
                    {attach && (
                        <button type="button" className={action} onClick={() => picker.current?.click()}>
                            📷 {t('Photo or file')}
                        </button>
                    )}
                    {feed.share && (
                        <button
                            type="button"
                            className={action}
                            aria-expanded={open === 'chapter'}
                            onClick={() => toggle('chapter')}
                        >
                            📖 {t('Chapter')}
                        </button>
                    )}
                    <button
                        type="button"
                        className={action}
                        aria-expanded={open === 'ready'}
                        onClick={() => toggle('ready')}
                    >
                        👋 {t('Quick message')}
                    </button>
                </div>
            )}
            {attach && (
                <input
                    ref={picker}
                    type="file"
                    multiple
                    hidden
                    accept={acceptFiles({ ...attach, hours: 0 })}
                    onChange={(e) => {
                        // A copy, because clearing the field empties its own list.
                        void add([...(e.target.files ?? [])]);
                        e.target.value = '';
                    }}
                />
            )}
        </form>
    );
}

/** The photos of a post side by side, and its other files under them. */
function Files({ files }: { files: GroupFile[] }) {
    const photos = files.filter((f) => f.image && !f.gone);
    const others = files.filter((f) => !f.image && !f.gone);
    const gone = files.length - photos.length - others.length;
    return (
        <div className="mt-3 space-y-2">
            {photos.length > 0 && (
                <div className={`grid gap-1 overflow-hidden rounded-xl ${photos.length > 1 ? 'grid-cols-2' : ''}`}>
                    {photos.map((f) => (
                        <a key={f.id} href={`/group-files/${f.id}`} target="_blank" rel="noopener">
                            <img
                                src={`/group-files/${f.id}`}
                                alt={f.name}
                                width={f.width}
                                height={f.height}
                                loading="lazy"
                                className={
                                    photos.length > 1
                                        ? 'aspect-square size-full object-cover'
                                        : 'mx-auto h-auto max-h-[28rem] w-auto max-w-full'
                                }
                            />
                        </a>
                    ))}
                </div>
            )}
            {others.map((f) => (
                <FileLink key={f.id} file={f} />
            ))}
            {gone > 0 && (
                <p className="flex items-center gap-2 text-sm text-mute italic">
                    <Icon name="timer" className="size-4" /> {t('Old photos and files were deleted.')}
                </p>
            )}
        </div>
    );
}

export function FileLink({ file }: { file: GroupFile }) {
    return (
        <a
            href={`/group-files/${file.id}`}
            download={file.name}
            className="flex items-center gap-3 rounded-xl border border-line p-3 text-sm hover:border-pri"
        >
            <Icon name="paper" className="size-6 shrink-0 text-pri" />
            <span className="min-w-0 flex-1">
                <b className="block break-all">{file.name}</b>
                <span className="text-xs text-mute">{sizeText(file.size)}</span>
            </span>
        </a>
    );
}

/** What someone may do with a post or comment besides reacting to it. */
function postChoices(post: Post, group: Group, parent: Post | undefined, onEdit: () => void, onAsk: () => void) {
    const url = `/groups/${group.id}/posts/${post.id}`;
    const list: Choice[] = [];
    if (post.hidden) return list;
    if (parent?.mine && parent.best_id !== post.id)
        list.push({
            text: t('Mark as best answer'),
            onClick: () => router.put(`/groups/${group.id}/posts/${parent.id}/answer`, { comment_id: post.id }, quiet),
        });
    if (!parent && group.runs && !post.waiting)
        list.push({
            text: post.pinned ? t('Unpin') : t('Pin'),
            onClick: () => router.put(`${url}/pin`, { pinned: !post.pinned }, quiet),
        });
    if (post.mine && post.kind === 'text') {
        if (!parent && !post.asked && post.body) list.push({ text: t('Ask a teacher'), onClick: onAsk });
        list.push({ text: t('Edit'), onClick: onEdit });
    }
    if (post.mine || (!post.waiting && group.runs && (group.is_owner || post.user_id !== group.owner_id)))
        list.push({
            text: t('Delete'),
            bad: true,
            onClick: async () => {
                const sure = await confirmAction({
                    title: t('Delete this post?'),
                    text: t('You cannot undo this.'),
                    confirm: t('Delete'),
                    tone: 'bad',
                });
                if (sure) router.delete(url, quiet);
            },
        });
    if (!post.mine && !post.waiting)
        list.push({
            text: t('Report'),
            onClick: () => {
                const reason = prompt(t('What is wrong with this post? (optional)'));
                if (reason !== null) router.post(`${url}/reports`, { reason }, quiet);
            },
        });
    return list;
}

const reactTo = (group: Group, post: Post, kind: 'helpful' | 'well_done') =>
    router.put(`/groups/${group.id}/posts/${post.id}/reaction`, { kind: post.reaction === kind ? '' : kind }, quiet);

function Words({ post, group, editing, onDone }: { post: Post; group: Group; editing: boolean; onDone: () => void }) {
    const [text, setText] = useState(post.body);
    if (!editing)
        return post.body || post.body_bn ? (
            <p className="break-words whitespace-pre-line">
                <MathText text={post.kind === 'ready' ? say(post.body, post.body_bn) : post.body} />
            </p>
        ) : null;
    return (
        <form
            className="space-y-2"
            onSubmit={(e) => {
                e.preventDefault();
                router.put(`/groups/${group.id}/posts/${post.id}`, { body: text }, { ...quiet, onSuccess: onDone });
            }}
        >
            <textarea
                className="field"
                rows={3}
                maxLength={1000}
                aria-label={t('Edit')}
                value={text}
                onChange={(e) => setText(e.target.value)}
            />
            <button className="btn-pri px-3 py-1.5">{t('Save')}</button>{' '}
            <button type="button" className="btn-soft px-3 py-1.5" onClick={onDone}>
                {t('Cancel')}
            </button>
        </form>
    );
}

function Held({ post, group }: { post: Post; group: Group }) {
    if (post.hidden)
        return (
            <div className="mt-3 rounded-xl bg-warn-soft p-3 text-sm">
                <p className="font-medium">{t('Only you can see this. Our team is checking it.')}</p>
                {post.worry && <p className="mt-2">{say(group.feed.help_en, group.feed.help_bn)}</p>}
            </div>
        );
    if (post.waiting && post.mine)
        return (
            <p className="mt-3 rounded-xl bg-warn-soft p-3 text-sm font-medium">
                ⏳ {t('Waiting for the leader. Only you can see it now.')}
            </p>
        );
    return null;
}

/** One post as a card. The children go under it, where a waiting post has its answers. */
export function PostCard({
    post,
    group,
    subjects,
    comments = false,
    children,
}: {
    post: Post;
    group: Group;
    subjects: SubjectOption[];
    comments?: boolean;
    children?: React.ReactNode;
}) {
    const [editing, setEditing] = useState(false);
    const [asking, setAsking] = useState(false);
    const url = `/groups/${group.id}/posts/${post.id}`;
    const choices = postChoices(
        post,
        group,
        undefined,
        () => setEditing(true),
        () => setAsking(true),
    );
    const live = comments && !post.hidden && !post.waiting;

    return (
        <article className={`card p-4 ${post.pinned ? 'border-sun' : ''}`}>
            {post.pinned && <p className="mb-2 text-xs font-semibold text-mute">📌 {t('Pinned')}</p>}
            <header className="flex items-center gap-3">
                <Face name={post.name} icon={post.avatar_icon} className="size-11" />
                <div className="min-w-0 flex-1">
                    <p className="flex flex-wrap items-center gap-x-2">
                        <b className="min-w-0 truncate">{post.mine ? t('You') : post.name}</b>
                        <RoleChip group={group} id={post.user_id} />
                    </p>
                    <p className="text-xs text-mute">
                        <time dateTime={post.created_at} title={dateText(post.created_at)}>
                            {ago(post.created_at)}
                        </time>
                        {post.edited && ` · ${t('edited')}`}
                    </p>
                </div>
                <More label={t('More about this post')} choices={choices} />
            </header>
            <Held post={post} group={group} />
            <div className="mt-3">
                <Words post={post} group={group} editing={editing} onDone={() => setEditing(false)} />
            </div>
            {post.chapter && <SharedChapter post={post} subjects={subjects} />}
            {post.question && <SharedQuestion question={post.question} />}
            {post.files && post.files.length > 0 && <Files files={post.files} />}
            {post.asked && <p className="mt-2 text-xs text-ok">{t('Sent to the Ask a question board.')}</p>}
            {asking && !post.asked && (
                <AskBoard post={post} subjects={subjects} url={url} onDone={() => setAsking(false)} />
            )}
            {live && <Talk post={post} group={group} />}
            {children}
        </article>
    );
}

/** The reactions and the comments under a post. */
function Talk({ post, group }: { post: Post; group: Group }) {
    const [all, setAll] = useState(false);
    const [writing, setWriting] = useState(false);
    const closed = group.feed.silenced || !group.agreed;
    // The best answer always shows, with the two newest comments.
    const shown = post.comments.filter((c, i) => all || c.id === post.best_id || i >= post.comments.length - 2);
    const folded = post.comments.length - shown.length;
    const look = (kind: string) => `${action} ${post.reaction === kind ? 'bg-pri-soft text-pri' : 'text-mute'}`;

    return (
        <>
            {(post.helpful > 0 || post.well_done > 0 || post.comments.length > 0) && (
                <p className="mt-3 flex items-center gap-3 text-sm text-mute tabular-nums">
                    {post.helpful > 0 && <span>💡 {post.helpful}</span>}
                    {post.well_done > 0 && <span>👏 {post.well_done}</span>}
                    <span className="ml-auto">
                        {post.comments.length === 1
                            ? t('1 comment')
                            : post.comments.length > 1 && t('{0} comments', post.comments.length)}
                    </span>
                </p>
            )}
            <div className="mt-2 flex gap-1 border-y border-line py-1">
                <button
                    className={look('helpful')}
                    aria-pressed={post.reaction === 'helpful'}
                    onClick={() => reactTo(group, post, 'helpful')}
                >
                    💡 {t('Helpful')}
                </button>
                <button
                    className={look('well_done')}
                    aria-pressed={post.reaction === 'well_done'}
                    onClick={() => reactTo(group, post, 'well_done')}
                >
                    👏 {t('Well done')}
                </button>
                {!closed && (
                    <button
                        className={`${action} text-mute`}
                        aria-expanded={writing}
                        onClick={() => setWriting(!writing)}
                    >
                        💬 {t('Comment')}
                    </button>
                )}
            </div>
            {folded > 0 && (
                <button className="mt-2 text-sm font-semibold text-mute hover:text-pri" onClick={() => setAll(true)}>
                    {t('See {0} more comments', folded)}
                </button>
            )}
            {shown.length > 0 && (
                <ul className="mt-3 space-y-3">
                    {shown.map((c) => (
                        <li key={c.id}>
                            <CommentRow comment={c} post={post} group={group} />
                        </li>
                    ))}
                </ul>
            )}
            {writing && <Reply group={group} post={post} onDone={() => setWriting(false)} />}
        </>
    );
}

function CommentRow({ comment: c, post, group }: { comment: Post; post: Post; group: Group }) {
    const [editing, setEditing] = useState(false);
    const best = post.best_id === c.id;
    const choices = postChoices(
        c,
        group,
        post,
        () => setEditing(true),
        () => {},
    );
    const look = (kind: string) => `${small} ${c.reaction === kind ? 'text-pri' : ''}`;

    return (
        <div className="flex items-start gap-2">
            <Face name={c.name} icon={c.avatar_icon} className="size-8 text-sm" />
            <div className="min-w-0 flex-1">
                <div className="flex items-start gap-1">
                    <div className={`min-w-0 rounded-2xl px-3 py-2 text-sm ${best ? 'bg-ok-soft' : 'bg-bg'}`}>
                        <p className="flex flex-wrap items-center gap-x-2">
                            <b>{c.mine ? t('You') : c.name}</b>
                            <RoleChip group={group} id={c.user_id} />
                            {best && <span className="text-xs font-semibold text-ok">✓ {t('Best answer')}</span>}
                        </p>
                        <Words post={c} group={group} editing={editing} onDone={() => setEditing(false)} />
                    </div>
                    <More label={t('More about this comment')} choices={choices} />
                </div>
                <Held post={c} group={group} />
                {!c.hidden && (
                    <p className="flex flex-wrap items-center gap-1 pl-2">
                        <span className="text-xs text-mute">
                            {ago(c.created_at)}
                            {c.edited && ` · ${t('edited')}`}
                        </span>
                        <button
                            className={look('helpful')}
                            aria-pressed={c.reaction === 'helpful'}
                            onClick={() => reactTo(group, c, 'helpful')}
                        >
                            💡 {t('Helpful')} {c.helpful > 0 && c.helpful}
                        </button>
                        <button
                            className={look('well_done')}
                            aria-pressed={c.reaction === 'well_done'}
                            onClick={() => reactTo(group, c, 'well_done')}
                        >
                            👏 {t('Well done')} {c.well_done > 0 && c.well_done}
                        </button>
                    </p>
                )}
            </div>
        </div>
    );
}

function Reply({ group, post, onDone }: { group: Group; post: Post; onDone: () => void }) {
    const [body, setBody] = useState('');
    const send = (data: { body?: string; ready?: number }) =>
        router.post(`/groups/${group.id}/posts`, { ...data, parent_id: post.id }, { ...quiet, onSuccess: onDone });
    return (
        <form
            className="mt-3 space-y-3"
            onSubmit={(e) => {
                e.preventDefault();
                send({ body });
            }}
        >
            {group.feed.typed && (
                <div className="flex items-center gap-2">
                    <Me className="size-8 text-sm" />
                    <input
                        className="field rounded-full"
                        maxLength={1000}
                        autoFocus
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
    const [subject, setSubject] = useState(subjects[0]?.id ?? '');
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
                    onChange={(e) => setSubject(e.target.value)}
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
            {question.sources && (
                <p className="mb-2 flex flex-wrap gap-2">
                    <PastExamBadges exams={question.sources} />
                </p>
            )}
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
