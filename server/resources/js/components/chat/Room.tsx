import { Link, router, usePage } from '@inertiajs/react';
import { Fragment, type RefObject, useEffect, useLayoutEffect, useRef, useState } from 'react';
import type { ChatFileInfo } from '@/components/ChatFile';
import { confirmAction } from '@/components/confirm';
import Icon from '@/components/Icon';
import { focus, usePopover } from '@/components/SiteNav';
import { readyFile } from '@/lib/chatFiles';
import { say, t } from '@/lib/lang';
import { send } from '@/lib/notifications';
import { can, type SharedProps } from '@/types';
import { dayText, MessageBubble, Outgoing, presenceText, together, TypingBubble } from './Bubble';
import Composer from './Composer';
import Face from './Face';
import { useOutbox } from './outbox';
import type { Chat, Message } from './types';

const quiet = { preserveScroll: true, preserveState: true };
const typingEvery = 3000;
const round = `grid size-10 shrink-0 place-items-center rounded-full ${focus}`;

/** On a phone the chat fills what the keyboard leaves of the screen, so the last message stays in sight while typing. */
function usePhoneScreen(ref: RefObject<HTMLElement | null>, onResize: () => void) {
    useEffect(() => {
        const phone = matchMedia('(width < 64rem)');
        const view = window.visualViewport;
        const fit = () => {
            const el = ref.current;
            if (!el) return;
            document.documentElement.style.overflow = phone.matches ? 'hidden' : '';
            el.style.height = phone.matches && view ? `${view.height}px` : '';
            el.style.top = phone.matches && view ? `${view.offsetTop}px` : '';
            onResize();
        };
        fit();
        view?.addEventListener('resize', fit);
        view?.addEventListener('scroll', fit);
        phone.addEventListener('change', fit);
        return () => {
            document.documentElement.style.overflow = '';
            view?.removeEventListener('resize', fit);
            view?.removeEventListener('scroll', fit);
            phone.removeEventListener('change', fit);
        };
    }, []);
}

/** A photo over the whole screen, with a way to keep it. */
function Viewer({ file, src, onClose }: { file: ChatFileInfo; src: string; onClose: () => void }) {
    const box = useRef<HTMLDialogElement>(null);
    useEffect(() => box.current?.showModal(), []);
    const button =
        'grid size-11 place-items-center rounded-full bg-black/50 text-white outline-none focus-visible:ring-2';
    return (
        <dialog
            ref={box}
            aria-label={file.name}
            onClose={onClose}
            onClick={() => box.current?.close()}
            className="m-0 h-dvh max-h-none w-screen max-w-none bg-black/90 p-0 backdrop:bg-transparent"
        >
            <img src={src} alt={file.name} className="size-full object-contain" />
            <div className="absolute top-3 right-3 flex gap-2">
                <a
                    href={src}
                    download={file.name}
                    aria-label={t('Save the photo')}
                    className={button}
                    onClick={(e) => e.stopPropagation()}
                >
                    <Icon name="upload" className="size-5 rotate-180" />
                </a>
                <button type="button" aria-label={t('Close')} className={button}>
                    <Icon name="close" />
                </button>
            </div>
        </dialog>
    );
}

/** An open chat, laid out as in the messaging apps people know. On a phone it covers the whole screen. */
export default function Room({
    chat,
    base,
    onOlder,
    onSending,
    onPrivacy,
}: {
    chat: Chat;
    base: string;
    onOlder: () => void;
    onSending: (on: boolean) => void;
    onPrivacy: () => void;
}) {
    const { errors, auth } = usePage<SharedProps & { errors: Record<string, string> }>().props;
    const url = `${base}/${chat.id}`;
    const [body, setBody] = useState('');
    const [file, setFile] = useState<File | null>(null);
    // The message being changed, and what was in the box before.
    const [editing, setEditing] = useState<{ id: ID; draft: string } | null>(null);
    const [problem, setProblem] = useState('');
    const [dragging, setDragging] = useState(false);
    const [open, setOpen] = useState<ID>('');
    const [picture, setPicture] = useState<{ file: ChatFileInfo; src: string } | null>(null);
    const [below, setBelow] = useState(false);
    const [fresh, setFresh] = useState(false);
    const out = useOutbox(url, onSending, (p) => {
        // What the rules refuse goes back in the box to be put right.
        setBody((now) => now || (p.body ?? ''));
        setFile((now) => now ?? p.file ?? null);
    });
    const menu = usePopover();
    const room = useRef<HTMLElement>(null);
    const box = useRef<HTMLDivElement>(null);
    const low = useRef(true);
    const height = useRef(0);
    const told = useRef(0);
    const first = chat.messages[0];
    const last = chat.messages.at(-1);
    const safe = chat.kind !== 'staff';

    const toEnd = () => {
        if (box.current) box.current.scrollTop = box.current.scrollHeight;
    };
    usePhoneScreen(room, () => low.current && toEnd());
    useLayoutEffect(() => {
        // Someone reading older messages is not pulled down by a new one, only by their own.
        if (low.current || out.list.length > 0) toEnd();
        else setFresh(true);
    }, [last?.id, out.list.length]);
    useLayoutEffect(() => {
        if (low.current) toEnd();
    }, [chat.typing, open, body, file]);
    useLayoutEffect(() => {
        // Older messages come in above, and what was in sight stays there.
        const el = box.current!;
        if (!low.current) el.scrollTop += el.scrollHeight - height.current;
    }, [first?.id]);
    useLayoutEffect(() => {
        height.current = box.current!.scrollHeight;
    });

    const type = (text: string) => {
        setBody(text);
        if (!text || Date.now() - told.current < typingEvery) return;
        told.current = Date.now();
        // Nobody misses it when it does not arrive.
        void send('POST', `${url}/typing`);
    };
    const edit = (m: Message) => {
        setOpen('');
        setFile(null);
        setEditing({ id: m.id, draft: editing?.draft ?? body });
        setBody(say(m.body, m.body_bn));
    };
    const stopEdit = () => {
        setBody(editing?.draft ?? '');
        setEditing(null);
    };
    const write = () => {
        if (editing) {
            router.put(
                `${url}/messages/${editing.id}`,
                { body: body.trim() },
                { ...quiet, onStart: () => onSending(true), onSuccess: stopEdit, onFinish: () => onSending(false) },
            );
            return;
        }
        if (!body.trim() && !file) return;
        low.current = true;
        told.current = 0;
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
        if (!chosen || !chat.files || editing) return;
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
    const set = (data: { muted?: boolean; stopped?: boolean }) => {
        menu.setOpen(false);
        router.put(url, data, quiet);
    };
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
            text: chat.team_reads
                ? t('It goes away for both of you. Prostuti admins can still read it.')
                : t('It goes away for both of you.'),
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
    const row = `flex w-full items-center gap-3 rounded-lg px-3 py-2.5 text-left text-sm font-medium hover:bg-pri-soft/60 ${focus}`;

    return (
        <section
            ref={room}
            aria-label={chat.name}
            className={`fixed inset-x-0 top-0 z-50 flex h-dvh min-w-0 flex-col bg-bg lg:static lg:z-auto lg:h-auto lg:min-h-0 ${dragging ? 'ring-2 ring-pri ring-inset' : ''}`}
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
            <header className="flex h-16 shrink-0 items-center gap-2 border-b border-line bg-card px-2 lg:px-4">
                <Link href={base} aria-label={t('Messages')} className={`${round} text-pri lg:hidden`}>
                    <Icon name="arrow" className="size-5 rotate-180" />
                </Link>
                <Face name={chat.name} online={chat.online} />
                <div className="ml-1 min-w-0 flex-1">
                    <h2 className="truncate text-base leading-tight font-semibold">{chat.name}</h2>
                    <p className={`truncate text-xs ${chat.typing || chat.online ? 'text-pri' : 'text-mute'}`}>
                        {chat.typing
                            ? t('typing…')
                            : [chat.team && t('Prostuti team'), !chat.stopped && presenceText(chat)]
                                  .filter(Boolean)
                                  .join(' · ')}
                    </p>
                </div>
                <div ref={menu.ref} className="relative">
                    <button
                        type="button"
                        aria-label={t('Chat options')}
                        aria-expanded={menu.open}
                        className={`${round} text-mute hover:bg-pri-soft hover:text-ink`}
                        onClick={() => menu.setOpen(!menu.open)}
                    >
                        <Icon name="more" />
                    </button>
                    {menu.open && (
                        <div className="card absolute top-full right-0 z-10 mt-1 w-64 p-1.5">
                            <button type="button" className={row} onClick={() => set({ muted: !chat.muted })}>
                                <Icon name="bell" className="size-5 text-mute" />
                                {chat.muted ? t('Turn notifications on') : t('Mute')}
                            </button>
                            <button
                                type="button"
                                className={row}
                                onClick={() => {
                                    menu.setOpen(false);
                                    onPrivacy();
                                }}
                            >
                                <Icon name="gear" className="size-5 text-mute" />
                                {t('My chat privacy')}
                            </button>
                            {auth.user && can(auth.user, 'chats.check') && (
                                <>
                                    <Link href="/admin/chat-settings" className={row}>
                                        <Icon name="gear" className="size-5 text-mute" />
                                        {t('Chat settings for everyone')}
                                    </Link>
                                    <Link
                                        href={`/admin/chat-settings?tab=people&q=${encodeURIComponent(chat.name)}`}
                                        className={row}
                                    >
                                        <Icon name="paper" className="size-5 text-mute" />
                                        {t('Files for this person')}
                                    </Link>
                                    <Link href="/admin/chat-checks" className={row}>
                                        <Icon name="search" className="size-5 text-mute" />
                                        {t("Read users' chats")}
                                    </Link>
                                </>
                            )}
                            {safe && !chat.stopped && (
                                <button type="button" className={`${row} text-bad`} onClick={stop}>
                                    <Icon name="lock" className="size-5" />
                                    {t('Stop messages')}
                                </button>
                            )}
                        </div>
                    )}
                </div>
            </header>
            <div className="relative min-h-0 flex-1">
                <div
                    ref={box}
                    className="flex h-full flex-col overflow-y-auto overscroll-contain px-3 py-3 lg:px-5"
                    onScroll={(e) => {
                        const el = e.currentTarget;
                        low.current = el.scrollHeight - el.scrollTop - el.clientHeight < 80;
                        setBelow(!low.current);
                        if (low.current) setFresh(false);
                    }}
                >
                    {chat.more && (
                        <button type="button" className="btn-soft mx-auto mb-3 px-4 py-1.5 text-sm" onClick={onOlder}>
                            {t('Show older messages')}
                        </button>
                    )}
                    {(safe || chat.team_reads) && (
                        <p className="mx-auto mb-3 max-w-md rounded-xl bg-warn-soft px-3 py-2 text-center text-xs">
                            {chat.team_reads
                                ? t('To keep everyone safe, Prostuti admins can read the messages in this chat.')
                                : chat.kind === 'class'
                                  ? t(
                                        'To keep students safe, the Prostuti team can read chats between teachers and students.',
                                    )
                                  : t('If someone reports a message, the Prostuti team can read it.')}
                            {safe && chat.typed && ` ${t('No phone numbers, emails or links.')}`}
                        </p>
                    )}
                    <ol aria-live="polite" className="mt-auto">
                        {chat.messages.map((m, i) => {
                            const before = chat.messages[i - 1];
                            const day = dayText(m.created_at);
                            return (
                                <Fragment key={m.id}>
                                    {(!before || dayText(before.created_at) !== day) && (
                                        <li className="my-3 flex justify-center">
                                            <span className="rounded-full bg-card px-3 py-1 text-xs font-medium text-mute shadow-sm">
                                                {day}
                                            </span>
                                        </li>
                                    )}
                                    <MessageBubble
                                        message={m}
                                        src={`${url}/messages/${m.id}/file`}
                                        end={!together(m, chat.messages[i + 1])}
                                        help={say(chat.help_en, chat.help_bn)}
                                        open={open === m.id}
                                        onToggle={() => setOpen(open === m.id ? '' : m.id)}
                                        onPicture={(f, src) => setPicture({ file: f, src })}
                                        onEdit={m.editable ? () => edit(m) : undefined}
                                        onDelete={m.mine ? () => remove(m) : undefined}
                                        onReport={!m.mine && safe ? () => report(m) : undefined}
                                    />
                                </Fragment>
                            );
                        })}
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
                    {chat.typing && <TypingBubble />}
                </div>
                {below && (
                    <button
                        type="button"
                        aria-label={fresh ? t('New messages below') : t('Go to the last message')}
                        className={`absolute right-4 bottom-3 grid size-11 place-items-center rounded-full border border-line bg-card text-pri shadow-md ${focus}`}
                        onClick={toEnd}
                    >
                        <Icon name="chevron" />
                        {fresh && <span className="absolute -top-0.5 right-0 size-3.5 rounded-full bg-bad" />}
                    </button>
                )}
            </div>
            <footer className="shrink-0 px-2 pt-1 pb-[max(0.5rem,env(safe-area-inset-bottom))] lg:px-4 lg:pb-3">
                {(problem || errors.chat) && (
                    <p role="alert" className="mb-2 rounded-xl bg-bad-soft px-3 py-2 text-sm text-bad">
                        {problem || errors.chat}
                    </p>
                )}
                {chat.stopped ? (
                    <p className="flex flex-wrap items-center gap-3 rounded-2xl bg-card p-3 text-sm">
                        <span className="flex-1">{t('You stopped messages in this chat.')}</span>
                        <button className="btn-soft" onClick={() => set({ stopped: false })}>
                            {t('Allow again')}
                        </button>
                    </p>
                ) : !chat.open ? (
                    <p className="rounded-2xl bg-card p-3 text-center text-sm text-mute">
                        {t('You cannot write in this chat right now.')}
                    </p>
                ) : (
                    <Composer
                        chat={chat}
                        body={body}
                        file={file}
                        editing={!!editing}
                        onStopEdit={stopEdit}
                        onBody={type}
                        onFile={setFile}
                        onAttach={(f) => void attach(f)}
                        onSend={write}
                        onReady={(i) => {
                            low.current = true;
                            out.add({ ready: i });
                        }}
                    />
                )}
            </footer>
            {picture && <Viewer {...picture} onClose={() => setPicture(null)} />}
        </section>
    );
}
