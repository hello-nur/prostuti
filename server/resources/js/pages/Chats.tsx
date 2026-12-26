import { Link, router, usePage } from '@inertiajs/react';
import { useEffect, useLayoutEffect, useRef, useState } from 'react';
import ChatFile, { type ChatFileInfo } from '@/components/ChatFile';
import { confirmAction } from '@/components/confirm';
import { dateText } from '@/components/format';
import Icon from '@/components/Icon';
import AdminLayout from '@/layouts/AdminLayout';
import AppLayout from '@/layouts/AppLayout';
import TeacherLayout from '@/layouts/TeacherLayout';
import { acceptFiles, type FileRules, readyFile, sizeText } from '@/lib/chatFiles';
import { say, t } from '@/lib/lang';
import type { SharedProps } from '@/types';

type Kind = 'friends' | 'class' | 'staff';

interface Row {
    id: number;
    kind: Kind;
    name: string;
    /** Whether this person wrote the last message. */
    mine: boolean;
    type: 'text' | 'ready' | 'file';
    body: string;
    body_bn: string | null;
    last_at: string;
    unread: number;
    muted: boolean;
}

interface Contact {
    user_id: number;
    name: string;
    kind: Kind;
    about: string;
}

interface Message {
    id: number;
    mine: boolean;
    body: string;
    body_bn: string | null;
    /** True only for its writer: the other person does not see the message. */
    hidden: boolean;
    worry: boolean;
    file: ChatFileInfo | null;
    created_at: string;
}

interface Ready {
    en: string;
    bn: string;
}

interface Chat {
    id: number;
    kind: Kind;
    name: string;
    open: boolean;
    stopped: boolean;
    muted: boolean;
    typed: boolean;
    ready: Ready[];
    /** Missing where photos and files are off. */
    files: FileRules | null;
    /** The last message the other person has seen. */
    seen_id: number;
    help_en?: string;
    help_bn?: string;
    messages: Message[];
    more: boolean;
}

const quiet = { preserveScroll: true, preserveState: true };
const every = 3000;
const small = 'rounded px-1 text-xs text-mute hover:text-bad';

/** Private chats for students, teachers and other staff: the list on one side and the open chat on the other. */
export default function Chats({
    base,
    chats,
    chat,
    contacts,
    search,
}: {
    /** Where this person's chats are: the student site, the teacher panel or the admin panel. */
    base: string;
    chats: Row[];
    chat: Chat | null;
    contacts?: Contact[];
    search?: string;
}) {
    const Layout = base === '/chats' ? AppLayout : base === '/teacher/chats' ? TeacherLayout : AdminLayout;
    const shown = useRef(0);
    // While something is being sent the page does not look for news, so an older answer never hides the new message.
    const sending = useRef(false);
    const look = useRef<{ cancel: () => void } | null>(null);

    // Something new shows by itself while the page is in view.
    useEffect(() => {
        const id = setInterval(() => {
            if (document.visibilityState !== 'visible' || sending.current) return;
            router.reload({
                only: ['chats', 'chat', 'auth'],
                data: chat ? { shown: shown.current } : {},
                preserveUrl: true,
                showProgress: false,
                onCancelToken: (token) => {
                    look.current = token;
                },
                onFinish: () => {
                    look.current = null;
                },
            });
        }, every);
        return () => clearInterval(id);
    }, [chat?.id]);

    return (
        <Layout title={chat ? chat.name : t('Messages')}>
            <h1 className={`text-2xl font-bold ${chat ? 'hidden lg:block' : ''}`}>{t('Messages')}</h1>
            <div className="mt-3 grid gap-4 lg:grid-cols-[20rem_1fr]">
                <div className={chat ? 'hidden lg:block' : ''}>
                    <ChatList chats={chats} base={base} open={chat?.id} />
                    {chat && (
                        <Link href={base} className="btn-soft mt-3 w-full">
                            <Icon name="plus" className="size-4" /> {t('New chat')}
                        </Link>
                    )}
                </div>
                {chat ? (
                    <Room
                        key={chat.id}
                        chat={chat}
                        base={base}
                        onSending={(on) => {
                            sending.current = on;
                            if (on) look.current?.cancel();
                        }}
                        onOlder={() => {
                            shown.current = chat.messages.length;
                            router.reload({
                                only: ['chat'],
                                data: { shown: shown.current },
                                preserveUrl: true,
                            });
                        }}
                    />
                ) : (
                    <Contacts contacts={contacts ?? []} base={base} search={search ?? ''} />
                )}
            </div>
        </Layout>
    );
}

function Initial({ name }: { name: string }) {
    return (
        <span
            aria-hidden="true"
            className="grid size-10 shrink-0 place-items-center rounded-full bg-pri-soft font-bold text-pri"
        >
            {Array.from(name)[0]?.toUpperCase()}
        </span>
    );
}

function ChatList({ chats, base, open }: { chats: Row[]; base: string; open?: number }) {
    if (chats.length === 0)
        return (
            <p className="card p-6 text-center text-sm text-mute">
                {t('No messages yet. Choose someone to write to.')}
            </p>
        );
    return (
        <ul className="card divide-y divide-line overflow-hidden">
            {chats.map((c) => (
                <li key={c.id}>
                    <Link
                        href={`${base}/${c.id}`}
                        aria-current={c.id === open ? 'page' : undefined}
                        className={`flex items-center gap-3 p-3 ${c.id === open ? 'bg-pri-soft' : 'hover:bg-pri-soft/60'}`}
                    >
                        <Initial name={c.name} />
                        <span className="min-w-0 flex-1">
                            <span className="flex items-baseline gap-2">
                                <b className="min-w-0 flex-1 truncate">{c.name}</b>
                                <span className="shrink-0 text-xs text-mute">{dateText(c.last_at)}</span>
                            </span>
                            <span className={`block truncate text-sm ${c.unread > 0 ? 'font-semibold' : 'text-mute'}`}>
                                {c.mine && `${t('You')}: `}
                                {c.type === 'file' && (c.body ? '📎 ' : `📎 ${t('Photo or file')}`)}
                                {say(c.body, c.body_bn)}
                            </span>
                        </span>
                        {c.unread > 0 && (
                            <span className="grid h-5 min-w-5 place-items-center rounded-full bg-bad px-1 text-xs font-bold text-white">
                                {c.unread}
                            </span>
                        )}
                    </Link>
                </li>
            ))}
        </ul>
    );
}

const groupNames: Record<Kind, string> = {
    friends: t('Friends'),
    class: t('Classes'),
    staff: t('Staff'),
};

function Contacts({ contacts, base, search }: { contacts: Contact[]; base: string; search: string }) {
    const { errors } = usePage<SharedProps & { errors: Record<string, string> }>().props;
    const [text, setText] = useState(search);
    const kinds = (['friends', 'class', 'staff'] as const).filter((k) => contacts.some((c) => c.kind === k));

    return (
        <section aria-labelledby="new-chat" className="card h-fit p-4">
            <h2 id="new-chat" className="text-lg font-semibold">
                {t('New chat')}
            </h2>
            <form
                role="search"
                className="mt-2 flex gap-2"
                onSubmit={(e) => {
                    e.preventDefault();
                    router.get(base, text.trim() ? { q: text.trim() } : {}, {
                        ...quiet,
                        only: ['contacts', 'search'],
                    });
                }}
            >
                <input
                    type="search"
                    className="field"
                    maxLength={100}
                    aria-label={t('Search by name')}
                    placeholder={t('Search by name')}
                    value={text}
                    onChange={(e) => setText(e.target.value)}
                />
                <button className="btn-soft">{t('Search')}</button>
            </form>
            {errors.chat && <p className="mt-2 text-sm text-bad">{errors.chat}</p>}
            {kinds.map((k) => (
                <div key={k} className="mt-4">
                    <h3 className="text-sm font-semibold text-mute">{groupNames[k]}</h3>
                    <ul className="divide-y divide-line">
                        {contacts
                            .filter((c) => c.kind === k)
                            .map((c) => (
                                <li key={c.user_id} className="flex items-center gap-3 py-2.5">
                                    <Initial name={c.name} />
                                    <span className="min-w-0 flex-1">
                                        <span className="block truncate font-medium">{c.name}</span>
                                        {c.about && <span className="block truncate text-xs text-mute">{c.about}</span>}
                                    </span>
                                    <button
                                        className="btn-pri shrink-0 px-3 py-1.5"
                                        aria-label={t('Write to {0}', c.name)}
                                        onClick={() => router.post(base, { user_id: c.user_id })}
                                    >
                                        {t('Write')}
                                    </button>
                                </li>
                            ))}
                    </ul>
                </div>
            ))}
            {contacts.length === 0 && (
                <p className="mt-4 text-sm text-mute">
                    {base === '/chats'
                        ? t('You can write to your friends and to the teachers of your classes.')
                        : t('Nobody found.')}{' '}
                    {base === '/chats' && (
                        <Link href="/friends" className="font-medium text-pri hover:underline">
                            {t('Find friends')}
                        </Link>
                    )}
                </p>
            )}
        </section>
    );
}

/** A message on its way to the server, shown at once. */
interface Pending {
    key: number;
    body?: string;
    ready?: number;
    file?: File;
    /** The picture shown until the server has it. */
    preview?: string;
    failed?: boolean;
}

/** The messages being sent, one after another so that they arrive in order. */
function useOutbox(url: string, onSending: (on: boolean) => void, onRefused: (item: Pending) => void) {
    const [list, setList] = useState<Pending[]>([]);
    const [percent, setPercent] = useState(0);
    const busy = useRef(false);
    const next = list.find((p) => !p.failed);
    const drop = (p: Pending) => {
        if (p.preview) URL.revokeObjectURL(p.preview);
        setList((all) => all.filter((x) => x.key !== p.key));
    };

    useEffect(() => {
        if (!next || busy.current) return;
        busy.current = true;
        onSending(true);
        setPercent(0);
        let sent = false;
        let refused = false;
        const data: Record<string, string | number | File> = {};
        if (next.ready !== undefined) data.ready = next.ready;
        if (next.body) data.body = next.body;
        if (next.file) data.file = next.file;
        router.post(`${url}/messages`, data, {
            ...quiet,
            async: true,
            showProgress: false,
            only: ['chat', 'chats', 'auth'],
            onProgress: (p) => setPercent(p?.percentage ?? 0),
            onSuccess: () => {
                sent = true;
            },
            onError: () => {
                refused = true;
            },
            // Without a network, or when the server is busy, the message stays with its own "Send again".
            onNetworkError: () => false,
            onHttpException: () => false,
            onFinish: () => {
                busy.current = false;
                onSending(false);
                if (refused) onRefused(next);
                if (sent || refused) drop(next);
                else setList((all) => all.map((x) => (x.key === next.key ? { ...x, failed: true } : x)));
            },
        });
    });

    return {
        list,
        percent,
        drop,
        add: (p: Omit<Pending, 'key'>) => setList((all) => [...all, { ...p, key: Date.now() + Math.random() }]),
        retry: (p: Pending) => setList((all) => all.map((x) => (x.key === p.key ? { ...x, failed: false } : x))),
    };
}

function Outgoing({
    item,
    ready,
    percent,
    onRetry,
    onDrop,
}: {
    item: Pending;
    ready: Ready[];
    percent: number;
    onRetry: () => void;
    onDrop: () => void;
}) {
    const m = item.ready === undefined ? null : ready[item.ready];
    return (
        <li className="flex flex-col items-end">
            <div className="max-w-[85%] rounded-2xl bg-pri-soft px-3.5 py-2 break-words whitespace-pre-line opacity-70">
                {item.preview && <img src={item.preview} alt="" className="max-h-80 max-w-full rounded-xl" />}
                {item.file && !item.preview && `📎 ${item.file.name}`}
                {(item.body || m) && <p>{m ? say(m.en, m.bn) : item.body}</p>}
            </div>
            <span className="mt-0.5 flex items-center gap-2 text-xs text-mute">
                {item.failed ? (
                    <>
                        <span className="text-bad">{t('Not sent')}</span>
                        <button className="font-semibold text-pri" onClick={onRetry}>
                            {t('Send again')}
                        </button>
                        <button className={small} onClick={onDrop}>
                            {t('Remove')}
                        </button>
                    </>
                ) : (
                    <>
                        {t('Sending…')} {item.file && percent > 0 && `${Math.round(percent)}%`}
                    </>
                )}
            </span>
        </li>
    );
}

function Room({
    chat,
    base,
    onOlder,
    onSending,
}: {
    chat: Chat;
    base: string;
    onOlder: () => void;
    onSending: (on: boolean) => void;
}) {
    const { errors } = usePage<SharedProps & { errors: Record<string, string> }>().props;
    const url = `${base}/${chat.id}`;
    const [body, setBody] = useState('');
    const [file, setFile] = useState<File | null>(null);
    const [problem, setProblem] = useState('');
    const [dragging, setDragging] = useState(false);
    const out = useOutbox(url, onSending, (p) => {
        // What the rules refuse goes back in the box to be put right.
        setBody((now) => now || (p.body ?? ''));
        setFile((now) => now ?? p.file ?? null);
    });
    const picker = useRef<HTMLInputElement>(null);
    const low = useRef(true);
    const box = useRef<HTMLDivElement>(null);
    const last = chat.messages.at(-1);
    const safe = chat.kind !== 'staff';

    useLayoutEffect(() => {
        // Someone reading older messages is not pulled down by a new one, only by their own.
        if (box.current && (low.current || last?.mine)) box.current.scrollTop = box.current.scrollHeight;
    }, [last?.id, out.list.length]);

    const write = () => {
        if (!body.trim() && !file) return;
        low.current = true;
        out.add({
            body: body.trim(),
            file: file ?? undefined,
            preview: file?.type.startsWith('image/') ? URL.createObjectURL(file) : undefined,
        });
        setBody('');
        setFile(null);
        setProblem('');
    };
    const attach = async (chosen: File | undefined) => {
        if (!chosen || !chat.files) return;
        const got = await readyFile(chosen, chat.files);
        setProblem(
            got === 'type'
                ? t('This kind of file cannot be sent.')
                : got === 'size'
                  ? t('The file can be up to {0} MB.', chat.files.mb)
                  : '',
        );
        if (got instanceof File) setFile(got);
    };
    const set = (data: { muted?: boolean; stopped?: boolean }) => router.put(url, data, quiet);
    const stop = async () => {
        const sure = await confirmAction({
            title: t('Stop messages with {0}?', chat.name),
            text: t('Nobody can write in this chat until you allow it again. We do not tell them.'),
            confirm: t('Stop messages'),
            tone: 'bad',
        });
        if (sure) set({ stopped: true });
    };
    const remove = async (m: Message) => {
        const sure = await confirmAction({
            title: t('Delete this message?'),
            text: t('It goes away for both of you.'),
            confirm: t('Delete'),
            tone: 'bad',
        });
        if (sure) router.delete(`${url}/messages/${m.id}`, quiet);
    };
    const report = (m: Message) => {
        const reason = prompt(
            t(
                'Report this message to the Prostuti team? This also stops messages in this chat. What is wrong? (optional)',
            ),
        );
        if (reason !== null) router.post(`${url}/messages/${m.id}/reports`, { reason: reason.slice(0, 300) }, quiet);
    };

    return (
        <section
            aria-label={chat.name}
            className={`card flex h-[calc(100dvh-11rem)] min-h-96 flex-col overflow-hidden lg:h-[calc(100dvh-10rem)] ${dragging ? 'ring-2 ring-pri' : ''}`}
            onDragOver={(e) => {
                if (!chat.files || !chat.open) return;
                e.preventDefault();
                setDragging(true);
            }}
            onDragLeave={() => setDragging(false)}
            onDrop={(e) => {
                if (!chat.files || !chat.open) return;
                e.preventDefault();
                setDragging(false);
                void attach(e.dataTransfer.files[0]);
            }}
        >
            <header className="flex items-center gap-3 border-b border-line p-3">
                <Link href={base} aria-label={t('Messages')} className="text-pri lg:hidden">
                    <Icon name="arrow" className="size-5 rotate-180" />
                </Link>
                <Initial name={chat.name} />
                <h2 className="min-w-0 flex-1 truncate text-lg font-semibold">{chat.name}</h2>
                <button className={small} aria-pressed={chat.muted} onClick={() => set({ muted: !chat.muted })}>
                    {chat.muted ? t('Turn notifications on') : t('Mute')}
                </button>
                {safe && !chat.stopped && (
                    <button className={small} onClick={stop}>
                        {t('Stop messages')}
                    </button>
                )}
            </header>
            <div
                ref={box}
                className="min-h-0 flex-1 space-y-2 overflow-y-auto p-3"
                onScroll={(e) => {
                    const el = e.currentTarget;
                    low.current = el.scrollHeight - el.scrollTop - el.clientHeight < 80;
                }}
            >
                {chat.more && (
                    <button className="btn-soft w-full" onClick={onOlder}>
                        {t('Show older messages')}
                    </button>
                )}
                {safe && (
                    <p className="text-center text-xs text-mute">
                        {chat.kind === 'class'
                            ? t(
                                  'To keep students safe, the Prostuti team can read chats between teachers and students.',
                              )
                            : t('If someone reports a message, the Prostuti team can read it.')}
                    </p>
                )}
                <ol aria-live="polite" className="space-y-2">
                    {chat.messages.map((m) => (
                        <li key={m.id} className={`flex flex-col ${m.mine ? 'items-end' : 'items-start'}`}>
                            <div
                                className={`max-w-[85%] rounded-2xl px-3.5 py-2 break-words whitespace-pre-line ${m.mine ? 'bg-pri-soft' : 'border border-line bg-bg'}`}
                            >
                                {m.file && <ChatFile file={m.file} src={`${url}/messages/${m.id}/file`} />}
                                {m.body && <p>{say(m.body, m.body_bn)}</p>}
                            </div>
                            {m.hidden && (
                                <p className="mt-1 max-w-[85%] text-xs text-warn">
                                    {t('Only you can see this. Our team is checking it.')}
                                </p>
                            )}
                            {m.worry && (
                                <p className="mt-1 max-w-[85%] rounded-xl bg-warn-soft p-3 text-sm">
                                    {say(chat.help_en, chat.help_bn)}
                                </p>
                            )}
                            <span className="mt-0.5 flex items-center gap-1 text-xs text-mute">
                                {dateText(m.created_at)}
                                {m.mine && m === last && chat.seen_id >= m.id && ` · ${t('Seen')}`}
                                {m.mine ? (
                                    <button className={small} onClick={() => remove(m)}>
                                        {t('Delete')}
                                    </button>
                                ) : (
                                    safe && (
                                        <button className={small} onClick={() => report(m)}>
                                            {t('Report')}
                                        </button>
                                    )
                                )}
                            </span>
                        </li>
                    ))}
                    {out.list.map((p) => (
                        <Outgoing
                            key={p.key}
                            item={p}
                            ready={chat.ready}
                            percent={out.percent}
                            onRetry={() => out.retry(p)}
                            onDrop={() => out.drop(p)}
                        />
                    ))}
                </ol>
            </div>
            <footer className="border-t border-line p-3">
                {(problem || errors.chat) && (
                    <p role="alert" className="mb-2 text-sm text-bad">
                        {problem || errors.chat}
                    </p>
                )}
                {chat.stopped ? (
                    <p className="flex flex-wrap items-center gap-3 text-sm">
                        <span className="flex-1">{t('You stopped messages in this chat.')}</span>
                        <button className="btn-soft" onClick={() => set({ stopped: false })}>
                            {t('Allow again')}
                        </button>
                    </p>
                ) : !chat.open ? (
                    <p className="text-sm text-mute">{t('You cannot write in this chat right now.')}</p>
                ) : (
                    <>
                        {chat.ready.length > 0 && (
                            <div
                                className={
                                    chat.typed
                                        ? 'flex gap-2 overflow-x-auto pb-2'
                                        : 'flex max-h-40 flex-wrap gap-2 overflow-y-auto'
                                }
                            >
                                {chat.ready.map((m, i) => (
                                    <button
                                        key={i}
                                        type="button"
                                        className="btn-soft shrink-0 px-3 py-1.5 font-medium"
                                        onClick={() => out.add({ ready: i })}
                                    >
                                        {say(m.en, m.bn)}
                                    </button>
                                ))}
                            </div>
                        )}
                        {file && (
                            <p className="mb-2 flex items-center gap-2 rounded-xl bg-pri-soft px-3 py-2 text-sm">
                                <Icon name="clip" className="size-4" />
                                <span className="min-w-0 flex-1 truncate">{file.name}</span>
                                <span className="text-xs text-mute">{sizeText(file.size)}</span>
                                <button type="button" aria-label={t('Remove')} onClick={() => setFile(null)}>
                                    <Icon name="close" className="size-4" />
                                </button>
                            </p>
                        )}
                        {chat.typed && (
                            <form
                                className="flex items-end gap-2"
                                onSubmit={(e) => {
                                    e.preventDefault();
                                    write();
                                }}
                            >
                                {chat.files && (
                                    <>
                                        <input
                                            ref={picker}
                                            type="file"
                                            hidden
                                            accept={acceptFiles(chat.files)}
                                            aria-label={t('Send a photo or file')}
                                            onChange={(e) => {
                                                void attach(e.target.files?.[0]);
                                                e.target.value = '';
                                            }}
                                        />
                                        <button
                                            type="button"
                                            className="btn-soft px-3"
                                            aria-label={t('Send a photo or file')}
                                            onClick={() => picker.current?.click()}
                                        >
                                            <Icon name="clip" />
                                        </button>
                                    </>
                                )}
                                <textarea
                                    className="field"
                                    rows={2}
                                    maxLength={1000}
                                    aria-label={t('Write a message')}
                                    placeholder={t('Write a message')}
                                    value={body}
                                    onChange={(e) => setBody(e.target.value)}
                                    onPaste={(e) => {
                                        const pasted = e.clipboardData.files[0];
                                        if (!pasted || !chat.files) return;
                                        e.preventDefault();
                                        void attach(pasted);
                                    }}
                                    onKeyDown={(e) => {
                                        if (e.key === 'Enter' && !e.shiftKey && !e.nativeEvent.isComposing) {
                                            e.preventDefault();
                                            write();
                                        }
                                    }}
                                />
                                <button className="btn-pri" disabled={!body.trim() && !file}>
                                    {t('Send')}
                                </button>
                            </form>
                        )}
                        {chat.typed && safe && (
                            <p className="mt-1 text-xs text-mute">{t('No phone numbers, emails or links.')}</p>
                        )}
                        {chat.files && (
                            <p className="mt-1 text-xs text-mute">
                                {t('Photos and files are deleted after {0} hours.', chat.files.hours)}
                            </p>
                        )}
                    </>
                )}
            </footer>
        </section>
    );
}
