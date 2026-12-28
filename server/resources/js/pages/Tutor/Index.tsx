import { Link, router, useForm, usePage } from '@inertiajs/react';
import { type ReactNode, useEffect, useId, useRef, useState } from 'react';
import { createPortal } from 'react-dom';
import AIText from '@/components/AIText';
import { dateLocale, say, t } from '@/lib/lang';
import Icon from '@/components/Icon';
import MathText from '@/components/MathText';
import { AIKeyNeeded, AskSupport } from '@/components/AIHelp';
import AppLayout from '@/layouts/AppLayout';
import type { SharedProps } from '@/types';

interface Message {
    id: ID;
    role: 'user' | 'assistant';
    content: string;
    bookmarked: boolean;
    created_at: string;
}

interface Chat {
    uuid: string;
    subject: string | null;
    topic: string | null;
    title: string;
    bookmarked: boolean;
    /** The random part of the share link, or null when the chat is not shared. Only the owner gets it. */
    share_token?: string | null;
}

interface ListedChat extends Chat {
    shared: boolean;
    messages: number;
    updated_at: string;
}

interface Friend {
    user_id: ID;
    name: string;
}

interface Subject {
    slug: string;
    name_en: string;
    name_bn: string;
    icon: string | null;
}

const SUGGESTIONS = [
    t("Explain Newton's third law with an everyday example"),
    t('How does photosynthesis work?'),
    t('Make me a 7-day study routine'),
    t('How do I write a good answer to a creative question?'),
];

const dateText = (iso: string) =>
    new Date(iso).toLocaleString(dateLocale, { day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit' });

/** Asks the tutor and passes the answer on as it grows. It returns what went wrong, or '' once the answer is saved. */
async function streamAnswer(
    chatId: string,
    message: string,
    onText: (text: string) => void,
    signal: AbortSignal,
): Promise<string> {
    const lost = t('The connection broke. If the answer is not here in a minute, ask again.');
    try {
        const token = document.cookie.match(/(?:^|;\s*)XSRF-TOKEN=([^;]+)/);
        const res = await fetch(`/tutor/chats/${chatId}/replies`, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
                Accept: 'application/json',
                'X-XSRF-TOKEN': token ? decodeURIComponent(token[1]) : '',
            },
            body: JSON.stringify({ message }),
            signal,
        });
        if (!res.ok || !res.body) {
            const body = (await res.json().catch(() => null)) as { message?: string } | null;
            return res.status === 422 && body?.message ? body.message : t('Something went wrong.');
        }
        const reader = res.body.pipeThrough(new TextDecoderStream()).getReader();
        let waiting = '';
        let text = '';
        for (;;) {
            const { done, value } = await reader.read();
            if (done) return lost;
            waiting += value;
            const events = waiting.split('\n\n');
            waiting = events.pop() ?? '';
            for (const event of events) {
                const lines = event.split('\n');
                const name = lines
                    .find((l) => l.startsWith('event:'))
                    ?.slice(6)
                    .trim();
                const data = lines
                    .filter((l) => l.startsWith('data:'))
                    .map((l) => l.slice(5))
                    .join('\n');
                if (name === 'done') return '';
                if (name === 'failed')
                    return (JSON.parse(data) as { message?: string }).message ?? t('Something went wrong.');
                if (name === 'restart') text = '';
                else if (name === 'update' && data.trim().startsWith('{'))
                    text += (JSON.parse(data) as { text?: string }).text ?? '';
                onText(text);
            }
        }
    } catch {
        return lost;
    }
}

export default function Index({
    chats,
    chat,
    messages,
    subjects,
    enabled,
    ownKey,
    limit,
    used,
    saved,
    friends = [],
}: {
    chats: ListedChat[];
    chat: Chat | null;
    messages: Message[];
    subjects: Subject[];
    enabled: boolean;
    ownKey: boolean;
    limit: number;
    used: number;
    saved: number;
    friends?: Friend[];
}) {
    const { auth, aiState, aiPending, keyServices } = usePage<SharedProps>().props;
    const user = auth.user!;
    const form = useForm({ message: '' });
    const [asking, setAsking] = useState('');
    // The answer so far, while the tutor writes it.
    const [answer, setAnswer] = useState('');
    // Leaving the chat closes the connection. The tutor writes on, and the server then sends a notification.
    const stream = useRef<{ chat: string; stop: AbortController } | null>(null);
    useEffect(() => {
        if (stream.current && stream.current.chat !== chat?.uuid) stream.current.stop.abort();
    }, [chat?.uuid]);
    useEffect(() => () => stream.current?.stop.abort(), []);
    const [newChatOpen, setNewChatOpen] = useState(false);
    const [listOpen, setListOpen] = useState(false);
    const [onlyBookmarked, setOnlyBookmarked] = useState(false);
    const [renaming, setRenaming] = useState(false);
    const [printing, setPrinting] = useState<ID | null>(null);
    const [shareOpen, setShareOpen] = useState(false);
    const end = useRef<HTMLDivElement>(null);
    const input = useRef<HTMLTextAreaElement>(null);
    const left = !ownKey && limit > 0 ? Math.max(0, limit - used) : null;
    const subjectName = (slug: string | null) => {
        const subject = subjects.find((s) => s.slug === slug);
        return subject ? say(subject.name_en, subject.name_bn) : (slug ?? '');
    };
    const shown = onlyBookmarked ? chats.filter((c) => c.bookmarked) : chats;
    const busy = form.processing || asking !== '';

    // Braces matter: newer browsers return a Promise from scrollIntoView, and an effect may only return a cleanup.
    useEffect(() => {
        end.current?.scrollIntoView({ block: 'end' });
    }, [messages.length, asking, answer, chat?.uuid]);

    useEffect(() => {
        if (printing === null) return;
        const done = () => setPrinting(null);
        window.addEventListener('afterprint', done);
        const id = window.setTimeout(() => window.print(), 50);
        return () => {
            window.clearTimeout(id);
            window.removeEventListener('afterprint', done);
        };
    }, [printing]);

    const ask = async (text: string, chatId: string) => {
        setAsking(text);
        setAnswer('');
        form.setData('message', '');
        const stop = new AbortController();
        stream.current = { chat: chatId, stop };
        const failed = await streamAnswer(chatId, text, setAnswer, stop.signal);
        if (stop.signal.aborted) {
            setAsking('');
            setAnswer('');
            return;
        }
        if (failed) {
            // The question goes back in the box, unless the student is already typing the next one.
            form.setData((data) => ({ ...data, message: data.message || text }));
            form.setError('message', failed);
            setAsking('');
            setAnswer('');
            return;
        }
        router.reload({
            onFinish: () => {
                setAsking('');
                setAnswer('');
            },
        });
    };

    const send = (text = form.data.message) => {
        const message = text.trim();
        if (!message || busy) return;
        form.clearErrors();
        form.setData('message', message);
        if (chat) return void ask(message, chat.uuid);
        // With no chat yet, the first question starts one.
        setAsking(message);
        router.post(
            '/tutor/chats',
            {},
            {
                preserveScroll: true,
                onSuccess: (page) => {
                    const created = (page.props as { chat?: Chat | null }).chat;
                    if (created) {
                        void ask(message, created.uuid);
                    } else setAsking('');
                },
                onError: () => setAsking(''),
            },
        );
    };

    const toggleChatBookmark = (c: Chat) =>
        router.put(
            `/tutor/chats/${c.uuid}`,
            { bookmarked: !c.bookmarked },
            { preserveScroll: true, preserveState: true },
        );

    const toggleAnswerBookmark = (m: Message) =>
        router.put(
            `/tutor/messages/${m.id}`,
            { bookmarked: !m.bookmarked },
            { preserveScroll: true, preserveState: true, only: ['messages', 'saved'] },
        );

    const deleteChat = (c: Chat) => {
        if (!window.confirm(t('Delete “{0}”? Its messages are removed for good.', c.title))) return;
        router.delete(`/tutor/chats/${c.uuid}`);
    };

    const questionBefore = (index: number) =>
        messages
            .slice(0, index)
            .reverse()
            .find((m) => m.role === 'user');

    return (
        <AppLayout title={chat ? t('{0} · AI tutor', chat.title) : t('AI tutor')}>
            <div className="grid gap-6 lg:grid-cols-[17rem_minmax(0,1fr)] lg:items-start print:block">
                {/* Chat list: a drawer on phones, a sidebar on wide screens. */}
                {/* Stays in view on wide screens while the chat scrolls. */}
                <aside className="print:hidden lg:sticky lg:top-20 lg:self-start" aria-label={t('Your chats')}>
                    <div className="flex gap-2 lg:block">
                        <button type="button" className="btn-pri flex-1 lg:w-full" onClick={() => setNewChatOpen(true)}>
                            <Icon name="plus" className="size-4" />
                            {t('New chat')}
                        </button>
                        <button
                            type="button"
                            className="btn-soft lg:hidden"
                            aria-expanded={listOpen}
                            onClick={() => setListOpen((open) => !open)}
                        >
                            <Icon name="list" className="size-4" />
                            {t('Chats ({0})', chats.length)}
                        </button>
                    </div>
                    <div className={`${listOpen ? 'block' : 'hidden'} mt-3 lg:block`}>
                        <div className="flex items-center gap-1 rounded-xl bg-line/50 p-1 text-sm" role="group">
                            <FilterButton on={!onlyBookmarked} onClick={() => setOnlyBookmarked(false)}>
                                {t('All')}
                            </FilterButton>
                            <FilterButton on={onlyBookmarked} onClick={() => setOnlyBookmarked(true)}>
                                {t('Bookmarked')}
                            </FilterButton>
                        </div>
                        <ul className="mt-2 max-h-[60vh] space-y-1 overflow-y-auto lg:max-h-[calc(100dvh-16rem)]">
                            {shown.length === 0 && (
                                <li className="px-2 py-4 text-center text-sm text-mute">
                                    {onlyBookmarked
                                        ? t('No bookmarked chats. Tap the bookmark on a chat to keep it here.')
                                        : t('No chats yet. Ask your first question.')}
                                </li>
                            )}
                            {shown.map((c) => (
                                <li key={c.uuid}>
                                    <Link
                                        href={`/tutor?chat=${c.uuid}`}
                                        preserveScroll
                                        onClick={() => setListOpen(false)}
                                        className={`flex items-start gap-2 rounded-xl px-3 py-2 text-sm ${
                                            chat?.uuid === c.uuid ? 'bg-pri-soft text-pri' : 'hover:bg-line/60'
                                        }`}
                                        aria-current={chat?.uuid === c.uuid ? 'page' : undefined}
                                    >
                                        <span className="min-w-0 flex-1">
                                            <span className="block truncate font-medium">{c.title}</span>
                                            <span className="block truncate text-xs text-mute">
                                                {[
                                                    c.subject ? subjectName(c.subject) : t('General'),
                                                    t('{0} messages', c.messages),
                                                    dateText(c.updated_at),
                                                ]
                                                    .concat(c.shared ? [t('Shared')] : [])
                                                    .filter(Boolean)
                                                    .join(' · ')}
                                            </span>
                                        </span>
                                        {c.bookmarked && (
                                            <Icon
                                                name="bookmark"
                                                className="mt-0.5 size-4 shrink-0 fill-current text-warn"
                                            />
                                        )}
                                    </Link>
                                </li>
                            ))}
                        </ul>
                        <Link href="/tutor/saved" className="btn-soft mt-3 w-full">
                            <Icon name="bookmark" className="size-4" />
                            {t('Saved answers ({0})', saved)}
                        </Link>
                    </div>
                </aside>

                <section className="min-w-0" aria-labelledby="chat-title">
                    {/* Printed header: only on paper or in the PDF. */}
                    <div className="hidden print:block">
                        <p className="text-sm">{t('Prostuti · AI tutor')}</p>
                        <p className="text-xs">
                            {user.name} ·{' '}
                            {new Date().toLocaleDateString(dateLocale, {
                                day: 'numeric',
                                month: 'long',
                                year: 'numeric',
                            })}
                        </p>
                    </div>

                    <header className="flex flex-wrap items-start justify-between gap-3 border-b border-line pb-4 print:border-black">
                        <div className="min-w-0">
                            {renaming && chat ? (
                                <RenameForm chat={chat} onDone={() => setRenaming(false)} />
                            ) : (
                                <h1 id="chat-title" className="text-2xl font-bold break-words">
                                    {chat ? chat.title : t('AI tutor')}
                                </h1>
                            )}
                            <p className="mt-1 text-sm text-mute">
                                {chat
                                    ? [chat.subject ? subjectName(chat.subject) : t('General chat'), chat.topic]
                                          .filter((part) => part && part !== chat.title)
                                          .join(' · ')
                                    : t(
                                          'Ask about anything in your syllabus, in Bangla or English. Keep each subject or topic in its own chat.',
                                      )}
                            </p>
                        </div>
                        {chat && (
                            <div className="flex flex-wrap gap-2 print:hidden">
                                <button
                                    type="button"
                                    className={`btn-soft py-1.5 ${chat.bookmarked ? 'text-warn' : ''}`}
                                    aria-pressed={chat.bookmarked}
                                    onClick={() => toggleChatBookmark(chat)}
                                >
                                    <Icon
                                        name="bookmark"
                                        className={`size-4 ${chat.bookmarked ? 'fill-current' : ''}`}
                                    />
                                    {chat.bookmarked ? t('Bookmarked') : t('Bookmark')}
                                </button>
                                <button
                                    type="button"
                                    className={`btn-soft py-1.5 ${chat.share_token ? 'text-pri' : ''}`}
                                    disabled={messages.length === 0}
                                    onClick={() => setShareOpen(true)}
                                >
                                    <Icon name="external" className="size-4" />
                                    {chat.share_token ? t('Shared') : t('Share')}
                                </button>
                                <button
                                    type="button"
                                    className="btn-soft py-1.5"
                                    disabled={messages.length === 0}
                                    onClick={() => setPrinting('chat')}
                                >
                                    <Icon name="upload" className="size-4 rotate-180" />
                                    {t('Save chat as PDF')}
                                </button>
                                <button type="button" className="btn-soft py-1.5" onClick={() => setRenaming(true)}>
                                    <Icon name="pen" className="size-4" />
                                    {t('Rename')}
                                </button>
                                <button
                                    type="button"
                                    className="btn-soft py-1.5 text-bad"
                                    onClick={() => deleteChat(chat)}
                                >
                                    {t('Delete')}
                                </button>
                            </div>
                        )}
                    </header>

                    {aiState === 'needs_key' ? (
                        <AIKeyNeeded />
                    ) : !enabled ? (
                        <p className="card mt-6 p-6 text-center text-mute">{t('AI is turned off right now')}</p>
                    ) : (
                        <>
                            {!ownKey && (
                                <p className="mt-4 rounded-xl bg-pri-soft/60 px-4 py-3 text-sm print:hidden">
                                    <Icon name="key" className="mr-1 inline size-4 align-[-3px] text-pri" />
                                    {t(
                                        'You are using Prostuti’s shared tutor{0}.',
                                        left !== null ? t(': {0} of {1} questions left today', left, limit) : '',
                                    )}{' '}
                                    {!!keyServices?.length && (
                                        <>
                                            <Link href="/profile?section=ai" className="font-medium text-pri underline">
                                                {t('Add your own AI key')}
                                            </Link>{' '}
                                            {t('for no daily limit.')}
                                        </>
                                    )}
                                </p>
                            )}

                            <div className="mt-5 space-y-4" aria-live="polite">
                                {messages.length === 0 && !asking && (
                                    <div className="card p-6 text-center print:hidden">
                                        <Icon name="chat" className="mx-auto size-8 text-pri" />
                                        <p className="mt-2 font-semibold">{t('What do you want to learn?')}</p>
                                        <p className="mt-1 text-sm text-mute">
                                            {t('Ask in Bangla, English or Banglish. The tutor explains step by step.')}
                                        </p>
                                        <div className="mt-4 flex flex-wrap justify-center gap-2">
                                            {SUGGESTIONS.map((s) => (
                                                <button
                                                    key={s}
                                                    type="button"
                                                    className="chip border border-line bg-card py-1.5 text-sm hover:bg-pri-soft"
                                                    onClick={() => send(s)}
                                                    disabled={busy || left === 0}
                                                >
                                                    {s}
                                                </button>
                                            ))}
                                        </div>
                                    </div>
                                )}

                                {messages.map((m) => {
                                    const partOfPrint =
                                        printing === null ||
                                        printing === 'chat' ||
                                        printing === m.id ||
                                        (m.role === 'user' &&
                                            typeof printing === 'number' &&
                                            questionBefore(messages.findIndex((x) => x.id === printing))?.id === m.id);

                                    return m.role === 'user' ? (
                                        <div
                                            key={m.id}
                                            className={`ml-auto w-fit max-w-[85%] rounded-2xl bg-pri px-4 py-3 text-sm leading-relaxed text-pri-ink print:max-w-full print:border print:border-black print:bg-transparent print:text-black ${
                                                partOfPrint ? '' : 'print:hidden'
                                            }`}
                                        >
                                            <span className="sr-only">{t('You asked:')}</span>
                                            <MathText text={m.content} />
                                        </div>
                                    ) : (
                                        <article
                                            key={m.id}
                                            className={`card max-w-[92%] px-4 py-3 text-sm leading-relaxed print:max-w-full print:break-inside-avoid print:shadow-none ${
                                                partOfPrint ? '' : 'print:hidden'
                                            }`}
                                        >
                                            <AIText text={m.content} />
                                            <div className="mt-3 flex flex-wrap gap-1 border-t border-line pt-2 print:hidden">
                                                <AnswerAction
                                                    onClick={() => toggleAnswerBookmark(m)}
                                                    pressed={m.bookmarked}
                                                    className={m.bookmarked ? 'text-warn' : ''}
                                                >
                                                    <Icon
                                                        name="bookmark"
                                                        className={`size-4 ${m.bookmarked ? 'fill-current' : ''}`}
                                                    />
                                                    {m.bookmarked ? t('Saved') : t('Save')}
                                                </AnswerAction>
                                                <AnswerAction onClick={() => setPrinting(m.id)}>
                                                    <Icon name="upload" className="size-4 rotate-180" />
                                                    PDF
                                                </AnswerAction>
                                                <CopyButton text={m.content} />
                                            </div>
                                        </article>
                                    );
                                })}

                                {asking && (
                                    <>
                                        <div className="ml-auto w-fit max-w-[85%] rounded-2xl bg-pri/80 px-4 py-3 text-sm text-pri-ink print:hidden">
                                            {asking}
                                        </div>
                                        {answer ? (
                                            <article
                                                aria-busy="true"
                                                className="card max-w-[92%] px-4 py-3 text-sm leading-relaxed print:hidden"
                                            >
                                                <AIText text={answer} />
                                            </article>
                                        ) : (
                                            <div className="card w-fit px-4 py-3 text-sm text-mute print:hidden">
                                                <span className="inline-block animate-pulse">{t('Thinking…')}</span>
                                            </div>
                                        )}
                                    </>
                                )}
                                {!asking && (aiPending ?? 0) > 0 && messages.at(-1)?.role === 'user' && (
                                    <div className="card w-fit px-4 py-3 text-sm text-mute print:hidden">
                                        <span className="inline-block animate-pulse">{t('Thinking…')}</span>
                                    </div>
                                )}
                                <div ref={end} />
                            </div>

                            <p className="mt-6 hidden border-t border-black pt-2 text-xs print:block">
                                {t('Made with Prostuti. AI answers may contain mistakes — check with your textbook.')}
                            </p>

                            <form
                                data-bottom-bar
                                className="sticky bottom-[var(--tabbar)] mt-4 border-t border-line bg-bg py-3 print:hidden"
                                onSubmit={(e) => {
                                    e.preventDefault();
                                    send();
                                }}
                            >
                                <div className="flex gap-2">
                                    <textarea
                                        ref={input}
                                        className="field min-h-12 resize-none"
                                        rows={2}
                                        maxLength={2000}
                                        aria-label={t('Your question')}
                                        placeholder={
                                            chat?.subject || chat?.topic
                                                ? t('Ask about {0}…', chat.topic || subjectName(chat.subject))
                                                : t('Type your question…')
                                        }
                                        value={form.data.message}
                                        onChange={(e) => form.setData('message', e.target.value)}
                                        onKeyDown={(e) => {
                                            if (e.key === 'Enter' && !e.shiftKey) {
                                                e.preventDefault();
                                                send();
                                            }
                                        }}
                                    />
                                    <button className="btn-pri self-end" disabled={busy || left === 0}>
                                        {t('Ask')}
                                    </button>
                                </div>
                                {form.errors.message && (
                                    <p className="mt-1 text-sm text-bad">
                                        {form.errors.message}{' '}
                                        <AskSupport className="inline-flex items-center gap-1 font-medium text-pri underline" />
                                    </p>
                                )}
                                <p className="mt-1 text-xs text-mute">
                                    {t(
                                        'Enter to send, Shift + Enter for a new line.{0}{1}',
                                        left !== null && t('{0} questions left today.', left),
                                        ownKey && t('Using your own AI key.'),
                                    )}
                                </p>
                            </form>
                        </>
                    )}
                </section>
            </div>

            {shareOpen && chat && <ShareChat chat={chat} friends={friends} onClose={() => setShareOpen(false)} />}
            {newChatOpen && (
                <NewChat
                    subjects={subjects}
                    onClose={() => {
                        setNewChatOpen(false);
                        setTimeout(() => input.current?.focus(), 50);
                    }}
                />
            )}
        </AppLayout>
    );
}

/** The chat's share link: make it, copy or send it, or stop sharing so the old link stops working. */
function ShareChat({ chat, friends, onClose }: { chat: Chat; friends: Friend[]; onClose: () => void }) {
    const titleId = useId();
    const [picked, setPicked] = useState<ID[]>([]);
    const [sending, setSending] = useState(false);
    const sendError = usePage<{ errors: Record<string, string> }>().props.errors.friend_ids;
    const toggle = (id: ID) => setPicked((ids) => (ids.includes(id) ? ids.filter((x) => x !== id) : [...ids, id]));
    const send = () =>
        router.post(
            `/tutor/chats/${chat.uuid}/sends`,
            { friend_ids: picked },
            {
                preserveScroll: true,
                onStart: () => setSending(true),
                onSuccess: () => setPicked([]),
                onFinish: () => setSending(false),
            },
        );
    const [copied, setCopied] = useState(false);
    const [busy, setBusy] = useState(false);
    const link = chat.share_token ? `${window.location.origin}/tutor/shared/${chat.share_token}` : '';
    const message = t('Look at this Prostuti AI tutor chat: {0}', chat.title);
    const visit = { preserveScroll: true, onStart: () => setBusy(true), onFinish: () => setBusy(false) };

    useEffect(() => {
        const onKeyDown = (e: KeyboardEvent) => {
            if (e.key === 'Escape') onClose();
        };
        document.addEventListener('keydown', onKeyDown);
        return () => document.removeEventListener('keydown', onKeyDown);
    }, [onClose]);

    return createPortal(
        <div
            className="fixed inset-0 z-[60] grid place-items-center bg-black/50 p-4"
            onMouseDown={(e) => {
                if (e.target === e.currentTarget) onClose();
            }}
        >
            <div className="card w-full max-w-lg p-5" role="dialog" aria-modal="true" aria-labelledby={titleId}>
                <div className="flex items-start justify-between gap-3">
                    <h2 id={titleId} className="text-lg font-semibold">
                        {t('Share with friends')}
                    </h2>
                    <button type="button" className="btn-soft py-1" onClick={onClose} aria-label={t('Close')}>
                        <Icon name="close" className="size-4" />
                    </button>
                </div>

                <section className="mt-3" aria-labelledby={`${titleId}-friends`}>
                    <h3 id={`${titleId}-friends`} className="text-sm font-semibold">
                        {t('Send to your Prostuti friends')}
                    </h3>
                    {friends.length === 0 ? (
                        <p className="mt-1 text-sm text-mute">
                            {t('You have no Prostuti friends yet.')}{' '}
                            <Link href="/friends" className="font-medium text-pri underline">
                                {t('Add friends')}
                            </Link>{' '}
                            {t('with their friend code, then send them your chats.')}
                        </p>
                    ) : (
                        <>
                            <p className="mt-1 text-sm text-mute">
                                {t(
                                    'They get it in their inbox and on their phone, and can save a copy to keep asking.',
                                )}
                            </p>
                            <ul className="mt-2 max-h-48 space-y-1 overflow-y-auto rounded-xl border border-line p-1">
                                {friends.map((f) => (
                                    <li key={f.user_id}>
                                        <label className="flex items-center gap-3 rounded-lg px-3 py-2 text-sm hover:bg-line/60">
                                            <input
                                                type="checkbox"
                                                className="size-4 accent-pri"
                                                checked={picked.includes(f.user_id)}
                                                onChange={() => toggle(f.user_id)}
                                            />
                                            <span className="grid size-7 place-items-center rounded-full bg-pri-soft text-xs font-semibold text-pri">
                                                {f.name.trim().charAt(0).toUpperCase()}
                                            </span>
                                            {f.name}
                                        </label>
                                    </li>
                                ))}
                            </ul>
                            <button
                                type="button"
                                className="btn-pri mt-2 w-full"
                                disabled={sending || picked.length === 0}
                                onClick={send}
                            >
                                {sending
                                    ? t('Sending…')
                                    : picked.length === 0
                                      ? t('Pick friends to send to')
                                      : t('Send to {0} friend{1}', picked.length, picked.length === 1 ? '' : 's')}
                            </button>
                            {sendError && <p className="mt-1 text-sm text-bad">{sendError}</p>}
                        </>
                    )}
                </section>

                <h3 className="mt-5 border-t border-line pt-4 text-sm font-semibold">{t('Or share a link')}</h3>
                {!link ? (
                    <>
                        <p className="mt-2 text-sm text-mute">
                            {t(
                                'Make a link to this chat. Friends who open it see the questions and answers, read-only, with only your first name. They can save a copy to their own chats and keep asking. You can stop sharing at any time.',
                            )}
                        </p>
                        <button
                            type="button"
                            className="btn-pri mt-4 w-full"
                            disabled={busy}
                            onClick={() => router.post(`/tutor/chats/${chat.uuid}/share`, {}, visit)}
                        >
                            {t('Create share link')}
                        </button>
                    </>
                ) : (
                    <>
                        <p className="mt-2 text-sm text-mute">
                            {t(
                                'Anyone signed in to Prostuti with this link can read this chat. New messages you add are shared too.',
                            )}
                        </p>
                        <div className="mt-4 flex gap-2">
                            <input
                                className="field font-mono text-xs"
                                readOnly
                                value={link}
                                aria-label={t('Share link')}
                                onFocus={(e) => e.target.select()}
                            />
                            <button
                                type="button"
                                className="btn-pri shrink-0"
                                onClick={() =>
                                    navigator.clipboard.writeText(link).then(() => {
                                        setCopied(true);
                                        setTimeout(() => setCopied(false), 1500);
                                    })
                                }
                            >
                                {copied ? t('Copied') : t('Copy')}
                            </button>
                        </div>
                        <div className="mt-3 grid gap-2 sm:grid-cols-3">
                            <a
                                className="btn-soft"
                                href={`https://wa.me/?text=${encodeURIComponent(`${message} ${link}`)}`}
                                target="_blank"
                                rel="noopener noreferrer"
                            >
                                {t('WhatsApp')}
                            </a>
                            <a
                                className="btn-soft"
                                href={`https://www.facebook.com/sharer/sharer.php?u=${encodeURIComponent(link)}`}
                                target="_blank"
                                rel="noopener noreferrer"
                            >
                                {t('Facebook')}
                            </a>
                            {typeof navigator.share === 'function' ? (
                                <button
                                    type="button"
                                    className="btn-soft"
                                    onClick={() =>
                                        navigator.share({ title: chat.title, text: message, url: link }).catch(() => {})
                                    }
                                >
                                    {t('More…')}
                                </button>
                            ) : (
                                <a
                                    className="btn-soft"
                                    href={`mailto:?subject=${encodeURIComponent(chat.title)}&body=${encodeURIComponent(`${message}\n${link}`)}`}
                                >
                                    {t('Email')}
                                </a>
                            )}
                        </div>
                        <button
                            type="button"
                            className="mt-4 text-sm text-bad underline"
                            disabled={busy}
                            onClick={() => router.delete(`/tutor/chats/${chat.uuid}/share`, visit)}
                        >
                            {t('Stop sharing (the link and the chats you sent friends stop opening)')}
                        </button>
                    </>
                )}
            </div>
        </div>,
        document.body,
    );
}

function FilterButton({ on, onClick, children }: { on: boolean; onClick: () => void; children: ReactNode }) {
    return (
        <button
            type="button"
            aria-pressed={on}
            className={`flex-1 rounded-lg px-3 py-1.5 font-medium ${on ? 'bg-card shadow-sm' : 'text-mute hover:text-ink'}`}
            onClick={onClick}
        >
            {children}
        </button>
    );
}

function AnswerAction({
    onClick,
    pressed,
    className = '',
    children,
}: {
    onClick: () => void;
    pressed?: boolean;
    className?: string;
    children: ReactNode;
}) {
    return (
        <button
            type="button"
            aria-pressed={pressed}
            className={`inline-flex items-center gap-1 rounded-lg px-2 py-1 text-xs font-medium text-mute hover:bg-line/60 hover:text-ink ${className}`}
            onClick={onClick}
        >
            {children}
        </button>
    );
}

function CopyButton({ text }: { text: string }) {
    const [copied, setCopied] = useState(false);

    return (
        <AnswerAction
            onClick={() =>
                navigator.clipboard.writeText(text).then(() => {
                    setCopied(true);
                    setTimeout(() => setCopied(false), 1500);
                })
            }
        >
            <Icon name={copied ? 'check' : 'list'} className="size-4" />
            {copied ? t('Copied') : t('Copy')}
        </AnswerAction>
    );
}

function RenameForm({ chat, onDone }: { chat: Chat; onDone: () => void }) {
    const form = useForm({ title: chat.title });

    return (
        <form
            className="flex flex-wrap items-center gap-2"
            onSubmit={(e) => {
                e.preventDefault();
                form.put(`/tutor/chats/${chat.uuid}`, { preserveScroll: true, onSuccess: onDone });
            }}
        >
            <input
                className="field w-72 max-w-full"
                aria-label={t('Chat name')}
                maxLength={120}
                autoFocus
                value={form.data.title}
                onChange={(e) => form.setData('title', e.target.value)}
                onKeyDown={(e) => e.key === 'Escape' && onDone()}
            />
            <button className="btn-pri py-2" disabled={form.processing}>
                {t('Save')}
            </button>
            <button type="button" className="btn-soft py-2" onClick={onDone}>
                {t('Cancel')}
            </button>
            {form.errors.title && <p className="w-full text-sm text-bad">{form.errors.title}</p>}
        </form>
    );
}

function NewChat({ subjects, onClose }: { subjects: Subject[]; onClose: () => void }) {
    const titleId = useId();
    const form = useForm({ subject: '', topic: '' });

    useEffect(() => {
        const onKeyDown = (e: KeyboardEvent) => e.key === 'Escape' && onClose();
        document.addEventListener('keydown', onKeyDown);
        return () => document.removeEventListener('keydown', onKeyDown);
    }, [onClose]);

    return createPortal(
        <div
            className="fixed inset-0 z-[60] grid place-items-center bg-black/50 p-4"
            onMouseDown={(e) => e.target === e.currentTarget && onClose()}
        >
            <form
                className="card max-h-[90vh] w-full max-w-lg overflow-y-auto p-5"
                role="dialog"
                aria-modal="true"
                aria-labelledby={titleId}
                onSubmit={(e) => {
                    e.preventDefault();
                    form.post('/tutor/chats', { onSuccess: onClose });
                }}
            >
                <h2 id={titleId} className="text-lg font-semibold">
                    {t('New chat')}
                </h2>
                <p className="mt-1 text-sm text-mute">
                    {t('Keep each subject or topic in its own chat, so the tutor stays on it and you find it later.')}
                </p>

                <fieldset className="mt-4">
                    <legend className="label">{t('Subject')}</legend>
                    <div className="flex flex-wrap gap-2">
                        {[{ slug: '', name_en: t('General'), name_bn: t('General') }, ...subjects].map((s) => (
                            <label
                                key={s.slug || 'general'}
                                className={`chip cursor-pointer border py-1.5 text-sm has-[:focus-visible]:ring-2 has-[:focus-visible]:ring-pri/40 ${
                                    form.data.subject === s.slug
                                        ? 'border-pri bg-pri-soft text-pri'
                                        : 'border-line bg-card hover:bg-line/60'
                                }`}
                            >
                                <input
                                    type="radio"
                                    name="subject"
                                    className="sr-only"
                                    checked={form.data.subject === s.slug}
                                    onChange={() => form.setData('subject', s.slug)}
                                />
                                {say(s.name_en, s.name_bn)}
                            </label>
                        ))}
                    </div>
                    {form.errors.subject && <p className="mt-1 text-sm text-bad">{form.errors.subject}</p>}
                </fieldset>

                <label className="mt-4 block">
                    <span className="label">
                        {t('Topic')} <span className="font-normal text-mute">{t('(optional)')}</span>
                    </span>
                    <input
                        className="field"
                        maxLength={120}
                        placeholder={t('e.g. Vectors, Organic chemistry, Exam routine')}
                        value={form.data.topic}
                        onChange={(e) => form.setData('topic', e.target.value)}
                    />
                    {form.errors.topic && <p className="mt-1 text-sm text-bad">{form.errors.topic}</p>}
                </label>

                <div className="mt-5 flex justify-end gap-2">
                    <button type="button" className="btn-soft" onClick={onClose}>
                        {t('Cancel')}
                    </button>
                    <button className="btn-pri" disabled={form.processing}>
                        {t('Start chat')}
                    </button>
                </div>
            </form>
        </div>,
        document.body,
    );
}

/** Shown when the shared tutor is off and the student has no key of their own. */
