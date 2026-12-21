import { Link, router, useForm, usePage } from '@inertiajs/react';
import { type ReactNode, useEffect, useId, useRef, useState } from 'react';
import { createPortal } from 'react-dom';
import AIText from '@/components/AIText';
import Icon from '@/components/Icon';
import MathText from '@/components/MathText';
import AIKeySteps from '@/components/AIKeySteps';
import AppLayout from '@/layouts/AppLayout';
import type { SharedProps } from '@/types';

interface Message {
    id: number;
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
    user_id: number;
    name: string;
}

interface Subject {
    slug: string;
    name_en: string;
    name_bn: string;
    icon: string | null;
}

const SUGGESTIONS = [
    "Explain Newton's third law with an everyday example",
    'সালোকসংশ্লেষণ কীভাবে হয়?',
    'Make me a 7-day study routine',
    'How do I write a good answer to a creative question?',
];

const dateText = (iso: string) =>
    new Date(iso).toLocaleString('en-GB', { day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit' });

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
    const user = usePage<SharedProps>().props.auth.user!;
    const form = useForm({ message: '' });
    const [asking, setAsking] = useState('');
    const [newChatOpen, setNewChatOpen] = useState(false);
    const [listOpen, setListOpen] = useState(false);
    const [onlyBookmarked, setOnlyBookmarked] = useState(false);
    const [renaming, setRenaming] = useState(false);
    const [printing, setPrinting] = useState<'chat' | number | null>(null);
    const [shareOpen, setShareOpen] = useState(false);
    const end = useRef<HTMLDivElement>(null);
    const input = useRef<HTMLTextAreaElement>(null);
    const left = !ownKey && limit > 0 ? Math.max(0, limit - used) : null;
    const subjectName = (slug: string | null) => subjects.find((s) => s.slug === slug)?.name_en ?? slug ?? '';
    const shown = onlyBookmarked ? chats.filter((c) => c.bookmarked) : chats;
    const busy = form.processing || asking !== '';

    // Braces matter: newer browsers return a Promise from scrollIntoView, and an effect may only return a cleanup.
    useEffect(() => {
        end.current?.scrollIntoView({ block: 'end' });
    }, [messages.length, asking, chat?.uuid]);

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

    const ask = (text: string, chatId: string) => {
        setAsking(text);
        router.post(
            `/tutor/chats/${chatId}/messages`,
            { message: text },
            {
                preserveScroll: true,
                onSuccess: () => form.reset(),
                onError: (errors) => form.setError('message', errors.message ?? 'Something went wrong.'),
                onFinish: () => setAsking(''),
            },
        );
    };

    const send = (text = form.data.message) => {
        const message = text.trim();
        if (!message || busy) return;
        form.clearErrors();
        form.setData('message', message);
        if (chat) return ask(message, chat.uuid);
        // With no chat yet, the first question starts one.
        setAsking(message);
        router.post(
            '/tutor/chats',
            {},
            {
                preserveScroll: true,
                onSuccess: (page) => {
                    const created = (page.props as { chat?: Chat | null }).chat;
                    if (created) ask(message, created.uuid);
                    else setAsking('');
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
        if (!window.confirm(`Delete “${c.title}”? Its messages are removed for good.`)) return;
        router.delete(`/tutor/chats/${c.uuid}`);
    };

    const questionBefore = (index: number) =>
        messages
            .slice(0, index)
            .reverse()
            .find((m) => m.role === 'user');

    return (
        <AppLayout title={chat ? `${chat.title} · AI tutor` : 'AI tutor'}>
            <div className="grid gap-6 lg:grid-cols-[17rem_minmax(0,1fr)] lg:items-start print:block">
                {/* Chat list: a drawer on phones, a sidebar on wide screens. */}
                {/* Stays in view on wide screens while the chat scrolls. */}
                <aside className="print:hidden lg:sticky lg:top-20 lg:self-start" aria-label="Your chats">
                    <div className="flex gap-2 lg:block">
                        <button type="button" className="btn-pri flex-1 lg:w-full" onClick={() => setNewChatOpen(true)}>
                            <Icon name="plus" className="size-4" />
                            New chat · নতুন চ্যাট
                        </button>
                        <button
                            type="button"
                            className="btn-soft lg:hidden"
                            aria-expanded={listOpen}
                            onClick={() => setListOpen((open) => !open)}
                        >
                            <Icon name="list" className="size-4" />
                            Chats ({chats.length})
                        </button>
                    </div>
                    <div className={`${listOpen ? 'block' : 'hidden'} mt-3 lg:block`}>
                        <div className="flex items-center gap-1 rounded-xl bg-line/50 p-1 text-sm" role="group">
                            <FilterButton on={!onlyBookmarked} onClick={() => setOnlyBookmarked(false)}>
                                All
                            </FilterButton>
                            <FilterButton on={onlyBookmarked} onClick={() => setOnlyBookmarked(true)}>
                                Bookmarked
                            </FilterButton>
                        </div>
                        <ul className="mt-2 max-h-[60vh] space-y-1 overflow-y-auto lg:max-h-[calc(100dvh-16rem)]">
                            {shown.length === 0 && (
                                <li className="px-2 py-4 text-center text-sm text-mute">
                                    {onlyBookmarked
                                        ? 'No bookmarked chats. Tap the bookmark on a chat to keep it here.'
                                        : 'No chats yet. Ask your first question.'}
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
                                                    c.subject ? subjectName(c.subject) : 'General',
                                                    `${c.messages} messages`,
                                                    dateText(c.updated_at),
                                                ]
                                                    .concat(c.shared ? ['Shared'] : [])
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
                            Saved answers ({saved})
                        </Link>
                    </div>
                </aside>

                <section className="min-w-0" aria-labelledby="chat-title">
                    {/* Printed header: only on paper or in the PDF. */}
                    <div className="hidden print:block">
                        <p className="text-sm">Prostuti · AI tutor</p>
                        <p className="text-xs">
                            {user.name} ·{' '}
                            {new Date().toLocaleDateString('en-GB', { day: 'numeric', month: 'long', year: 'numeric' })}
                        </p>
                    </div>

                    <header className="flex flex-wrap items-start justify-between gap-3 border-b border-line pb-4 print:border-black">
                        <div className="min-w-0">
                            {renaming && chat ? (
                                <RenameForm chat={chat} onDone={() => setRenaming(false)} />
                            ) : (
                                <h1 id="chat-title" className="text-2xl font-bold break-words">
                                    {chat ? chat.title : 'AI tutor · AI শিক্ষক'}
                                </h1>
                            )}
                            <p className="mt-1 text-sm text-mute">
                                {chat
                                    ? [chat.subject ? subjectName(chat.subject) : 'General chat', chat.topic]
                                          .filter((part) => part && part !== chat.title)
                                          .join(' · ')
                                    : 'Ask about anything in your syllabus, in Bangla or English. Keep each subject or topic in its own chat.'}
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
                                    {chat.bookmarked ? 'Bookmarked' : 'Bookmark'}
                                </button>
                                <button
                                    type="button"
                                    className={`btn-soft py-1.5 ${chat.share_token ? 'text-pri' : ''}`}
                                    disabled={messages.length === 0}
                                    onClick={() => setShareOpen(true)}
                                >
                                    <Icon name="external" className="size-4" />
                                    {chat.share_token ? 'Shared' : 'Share'}
                                </button>
                                <button
                                    type="button"
                                    className="btn-soft py-1.5"
                                    disabled={messages.length === 0}
                                    onClick={() => setPrinting('chat')}
                                >
                                    <Icon name="upload" className="size-4 rotate-180" />
                                    Save chat as PDF
                                </button>
                                <button type="button" className="btn-soft py-1.5" onClick={() => setRenaming(true)}>
                                    <Icon name="pen" className="size-4" />
                                    Rename
                                </button>
                                <button
                                    type="button"
                                    className="btn-soft py-1.5 text-bad"
                                    onClick={() => deleteChat(chat)}
                                >
                                    Delete
                                </button>
                            </div>
                        )}
                    </header>

                    {!enabled ? (
                        <KeyGuide />
                    ) : (
                        <>
                            {!ownKey && (
                                <p className="mt-4 rounded-xl bg-pri-soft/60 px-4 py-3 text-sm print:hidden">
                                    <Icon name="key" className="mr-1 inline size-4 align-[-3px] text-pri" />
                                    You are using Prostuti’s shared tutor
                                    {left !== null ? `: ${left} of ${limit} questions left today` : ''}.{' '}
                                    <Link href="/profile#ai-keys" className="font-medium text-pri underline">
                                        Add your own free Groq or Gemini key
                                    </Link>{' '}
                                    for no daily limit.
                                </p>
                            )}

                            <div className="mt-5 space-y-4" aria-live="polite">
                                {messages.length === 0 && !asking && (
                                    <div className="card p-6 text-center print:hidden">
                                        <Icon name="chat" className="mx-auto size-8 text-pri" />
                                        <p className="mt-2 font-semibold">What do you want to learn?</p>
                                        <p className="mt-1 text-sm text-mute">
                                            Ask in Bangla, English or Banglish. The tutor explains step by step.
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
                                            <span className="sr-only">You asked: </span>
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
                                                    {m.bookmarked ? 'Saved' : 'Save'}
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
                                        <div className="card w-fit px-4 py-3 text-sm text-mute print:hidden">
                                            <span className="inline-block animate-pulse">Thinking…</span>
                                        </div>
                                    </>
                                )}
                                <div ref={end} />
                            </div>

                            <p className="mt-6 hidden border-t border-black pt-2 text-xs print:block">
                                Made with Prostuti. AI answers may contain mistakes — check with your textbook.
                            </p>

                            <form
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
                                        aria-label="Your question"
                                        placeholder={
                                            chat?.subject || chat?.topic
                                                ? `Ask about ${chat.topic || subjectName(chat.subject)}…`
                                                : 'Type your question…'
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
                                        Ask
                                    </button>
                                </div>
                                {form.errors.message && <p className="mt-1 text-sm text-bad">{form.errors.message}</p>}
                                <p className="mt-1 text-xs text-mute">
                                    Enter to send, Shift + Enter for a new line.
                                    {left !== null && ` ${left} questions left today.`}
                                    {ownKey && ' Using your own AI key.'}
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
    const [picked, setPicked] = useState<number[]>([]);
    const [sending, setSending] = useState(false);
    const sendError = usePage<{ errors: Record<string, string> }>().props.errors.friend_ids;
    const toggle = (id: number) => setPicked((ids) => (ids.includes(id) ? ids.filter((x) => x !== id) : [...ids, id]));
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
    const message = `Look at this Prostuti AI tutor chat: ${chat.title}`;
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
                        Share with friends · বন্ধুদের সাথে শেয়ার
                    </h2>
                    <button type="button" className="btn-soft py-1" onClick={onClose} aria-label="Close">
                        <Icon name="close" className="size-4" />
                    </button>
                </div>

                <section className="mt-3" aria-labelledby={`${titleId}-friends`}>
                    <h3 id={`${titleId}-friends`} className="text-sm font-semibold">
                        Send to your Prostuti friends
                    </h3>
                    {friends.length === 0 ? (
                        <p className="mt-1 text-sm text-mute">
                            You have no Prostuti friends yet.{' '}
                            <Link href="/friends" className="font-medium text-pri underline">
                                Add friends
                            </Link>{' '}
                            with their friend code, then send them your chats.
                        </p>
                    ) : (
                        <>
                            <p className="mt-1 text-sm text-mute">
                                They get it in their inbox and on their phone, and can save a copy to keep asking.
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
                                    ? 'Sending…'
                                    : picked.length === 0
                                      ? 'Pick friends to send to'
                                      : `Send to ${picked.length} friend${picked.length === 1 ? '' : 's'}`}
                            </button>
                            {sendError && <p className="mt-1 text-sm text-bad">{sendError}</p>}
                        </>
                    )}
                </section>

                <h3 className="mt-5 border-t border-line pt-4 text-sm font-semibold">Or share a link</h3>
                {!link ? (
                    <>
                        <p className="mt-2 text-sm text-mute">
                            Make a link to this chat. Friends who open it see the questions and answers, read-only, with
                            only your first name. They can save a copy to their own chats and keep asking. You can stop
                            sharing at any time.
                        </p>
                        <button
                            type="button"
                            className="btn-pri mt-4 w-full"
                            disabled={busy}
                            onClick={() => router.post(`/tutor/chats/${chat.uuid}/share`, {}, visit)}
                        >
                            Create share link
                        </button>
                    </>
                ) : (
                    <>
                        <p className="mt-2 text-sm text-mute">
                            Anyone signed in to Prostuti with this link can read this chat. New messages you add are
                            shared too.
                        </p>
                        <div className="mt-4 flex gap-2">
                            <input
                                className="field font-mono text-xs"
                                readOnly
                                value={link}
                                aria-label="Share link"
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
                                {copied ? 'Copied' : 'Copy'}
                            </button>
                        </div>
                        <div className="mt-3 grid gap-2 sm:grid-cols-3">
                            <a
                                className="btn-soft"
                                href={`https://wa.me/?text=${encodeURIComponent(`${message} ${link}`)}`}
                                target="_blank"
                                rel="noopener noreferrer"
                            >
                                WhatsApp
                            </a>
                            <a
                                className="btn-soft"
                                href={`https://www.facebook.com/sharer/sharer.php?u=${encodeURIComponent(link)}`}
                                target="_blank"
                                rel="noopener noreferrer"
                            >
                                Facebook
                            </a>
                            {typeof navigator.share === 'function' ? (
                                <button
                                    type="button"
                                    className="btn-soft"
                                    onClick={() =>
                                        navigator.share({ title: chat.title, text: message, url: link }).catch(() => {})
                                    }
                                >
                                    More…
                                </button>
                            ) : (
                                <a
                                    className="btn-soft"
                                    href={`mailto:?subject=${encodeURIComponent(chat.title)}&body=${encodeURIComponent(`${message}\n${link}`)}`}
                                >
                                    Email
                                </a>
                            )}
                        </div>
                        <button
                            type="button"
                            className="mt-4 text-sm text-bad underline"
                            disabled={busy}
                            onClick={() => router.delete(`/tutor/chats/${chat.uuid}/share`, visit)}
                        >
                            Stop sharing (the link and the chats you sent friends stop opening)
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
            {copied ? 'Copied' : 'Copy'}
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
                aria-label="Chat name"
                maxLength={120}
                autoFocus
                value={form.data.title}
                onChange={(e) => form.setData('title', e.target.value)}
                onKeyDown={(e) => e.key === 'Escape' && onDone()}
            />
            <button className="btn-pri py-2" disabled={form.processing}>
                Save
            </button>
            <button type="button" className="btn-soft py-2" onClick={onDone}>
                Cancel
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
                    New chat · নতুন চ্যাট
                </h2>
                <p className="mt-1 text-sm text-mute">
                    Keep each subject or topic in its own chat, so the tutor stays on it and you find it later.
                </p>

                <fieldset className="mt-4">
                    <legend className="label">Subject</legend>
                    <div className="flex flex-wrap gap-2">
                        {[{ slug: '', name_en: 'General', name_bn: 'সাধারণ' }, ...subjects].map((s) => (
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
                                {s.name_en}
                            </label>
                        ))}
                    </div>
                    {form.errors.subject && <p className="mt-1 text-sm text-bad">{form.errors.subject}</p>}
                </fieldset>

                <label className="mt-4 block">
                    <span className="label">
                        Topic <span className="font-normal text-mute">(optional)</span>
                    </span>
                    <input
                        className="field"
                        maxLength={120}
                        placeholder="e.g. Vectors, Organic chemistry, Exam routine"
                        value={form.data.topic}
                        onChange={(e) => form.setData('topic', e.target.value)}
                    />
                    {form.errors.topic && <p className="mt-1 text-sm text-bad">{form.errors.topic}</p>}
                </label>

                <div className="mt-5 flex justify-end gap-2">
                    <button type="button" className="btn-soft" onClick={onClose}>
                        Cancel
                    </button>
                    <button className="btn-pri" disabled={form.processing}>
                        Start chat
                    </button>
                </div>
            </form>
        </div>,
        document.body,
    );
}

/** Shown when the shared tutor is off and the student has no key of their own. */
function KeyGuide() {
    return (
        <div className="card mt-6 p-6">
            <h2 className="text-lg font-semibold">Turn on your AI tutor (free) · তোমার AI শিক্ষক চালু করো</h2>
            <p className="mt-1 text-sm text-mute">
                The shared tutor is off right now. Add your own free AI key once and the tutor works for you, with no
                daily limit.
            </p>
            <AIKeySteps />
            <Link href="/profile#ai-keys" className="btn-pri mt-4">
                <Icon name="key" className="size-4" />
                Add my key
            </Link>
        </div>
    );
}
