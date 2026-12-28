import { useEffect, useLayoutEffect, useRef, useState } from 'react';
import Icon from '@/components/Icon';
import { focus, usePopover } from '@/components/SiteNav';
import { acceptFiles, sizeText } from '@/lib/chatFiles';
import { say, t } from '@/lib/lang';
import type { Chat } from './types';

const faces = [...'😀😂😊😍😎🤔😅😢😮🥳😴🙏👍👏💪🤝❤️🔥⭐🎉✅📚✏️🏆'.matchAll(/\p{Emoji}\uFE0F?/gu)].map((m) => m[0]);
const round = `grid size-10 shrink-0 place-items-center rounded-full ${focus}`;

/** On a phone the return key starts a new line and the round button sends, as in other chat apps. */
const touch = () => matchMedia('(pointer: coarse)').matches;

/** Where a message is written: one line that grows, with the photo button, faces and ready-made messages around it. */
export default function Composer({
    chat,
    body,
    file,
    editing,
    onStopEdit,
    onBody,
    onFile,
    onAttach,
    onSend,
    onReady,
}: {
    chat: Chat;
    body: string;
    file: File | null;
    /** Whether the box holds a message sent before, to change it. */
    editing: boolean;
    onStopEdit: () => void;
    onBody: (text: string) => void;
    onFile: (file: File | null) => void;
    onAttach: (file: File | undefined) => void;
    onSend: () => void;
    onReady: (index: number) => void;
}) {
    const picker = useRef<HTMLInputElement>(null);
    const area = useRef<HTMLTextAreaElement>(null);
    const emoji = usePopover();
    const [preview, setPreview] = useState('');

    useEffect(() => {
        if (!file?.type.startsWith('image/')) return setPreview('');
        const url = URL.createObjectURL(file);
        setPreview(url);
        return () => URL.revokeObjectURL(url);
    }, [file]);
    useEffect(() => {
        if (editing) area.current?.focus();
    }, [editing]);
    useLayoutEffect(() => {
        const el = area.current;
        if (!el) return;
        el.style.height = 'auto';
        el.style.height = `${Math.min(el.scrollHeight, 128)}px`;
    }, [body]);

    const add = (face: string) => {
        const el = area.current!;
        const at = el.selectionStart;
        if (body.length + face.length > el.maxLength) return;
        onBody(body.slice(0, at) + face + body.slice(el.selectionEnd));
        requestAnimationFrame(() => {
            el.focus();
            el.setSelectionRange(at + face.length, at + face.length);
        });
    };

    return (
        <>
            {editing && (
                <p className="mb-2 flex items-center gap-2 rounded-2xl bg-card py-1 pr-1 pl-4 text-sm shadow-sm">
                    <Icon name="pen" className="size-4 text-pri" />
                    <span className="flex-1">{t('Change your message')}</span>
                    <button
                        type="button"
                        aria-label={t('Cancel')}
                        className={`${round} text-mute hover:text-bad`}
                        onClick={onStopEdit}
                    >
                        <Icon name="close" />
                    </button>
                </p>
            )}
            {chat.ready.length > 0 && !body && !file && !editing && (
                <div
                    className={
                        chat.typed
                            ? 'flex gap-2 overflow-x-auto pb-2 [scrollbar-width:none]'
                            : 'flex max-h-44 flex-wrap justify-end gap-2 overflow-y-auto'
                    }
                >
                    {!chat.typed && (
                        <p className="w-full text-center text-xs text-mute">{t('Tap a message to send it')}</p>
                    )}
                    {chat.ready.map((m, i) => (
                        <button
                            key={i}
                            type="button"
                            className={`shrink-0 rounded-full border border-pri/40 bg-card px-3.5 py-1.5 text-sm font-medium text-pri hover:bg-pri-soft ${focus}`}
                            onClick={() => onReady(i)}
                        >
                            {say(m.en, m.bn)}
                        </button>
                    ))}
                </div>
            )}
            {file && chat.files && (
                <div className="mb-2 flex items-center gap-3 rounded-2xl bg-card p-2 text-sm shadow-sm">
                    {preview ? (
                        <img src={preview} alt="" className="size-14 rounded-xl object-cover" />
                    ) : (
                        <span className="grid size-14 place-items-center rounded-xl bg-pri-soft text-pri">
                            <Icon name="paper" />
                        </span>
                    )}
                    <span className="min-w-0 flex-1">
                        <span className="block truncate font-medium">{file.name}</span>
                        <span className="block text-xs text-mute">
                            {sizeText(file.size)} ·{' '}
                            {t('Photos and files are deleted after {0} hours.', chat.files.hours)}
                        </span>
                    </span>
                    <button
                        type="button"
                        aria-label={t('Remove')}
                        className={`${round} text-mute hover:text-bad`}
                        onClick={() => onFile(null)}
                    >
                        <Icon name="close" />
                    </button>
                </div>
            )}
            {chat.typed && (
                <form
                    className="flex items-end gap-2"
                    onSubmit={(e) => {
                        e.preventDefault();
                        onSend();
                    }}
                >
                    <div className="flex min-w-0 flex-1 items-end rounded-3xl border border-line bg-card px-1 focus-within:border-pri">
                        <div ref={emoji.ref} className="relative hidden py-0.5 lg:block">
                            <button
                                type="button"
                                aria-label={t('Emoji')}
                                aria-expanded={emoji.open}
                                className={`${round} text-mute hover:text-pri`}
                                onClick={() => emoji.setOpen(!emoji.open)}
                            >
                                <Icon name="smile" />
                            </button>
                            {emoji.open && (
                                <div className="card absolute bottom-full left-0 z-10 mb-3 grid w-80 grid-cols-8 p-2">
                                    {faces.map((f) => (
                                        <button
                                            key={f}
                                            type="button"
                                            className={`grid size-9 place-items-center rounded-lg text-xl hover:bg-pri-soft ${focus}`}
                                            onClick={() => add(f)}
                                        >
                                            {f}
                                        </button>
                                    ))}
                                </div>
                            )}
                        </div>
                        <textarea
                            ref={area}
                            className="max-h-32 min-w-0 flex-1 resize-none bg-transparent px-2.5 py-2.5 text-base leading-6 outline-none placeholder:text-mute"
                            rows={1}
                            maxLength={1000}
                            enterKeyHint="enter"
                            aria-label={t('Write a message')}
                            placeholder={t('Write a message')}
                            value={body}
                            onChange={(e) => onBody(e.target.value)}
                            onPaste={(e) => {
                                const pasted = e.clipboardData.files[0];
                                if (!pasted || !chat.files || editing) return;
                                e.preventDefault();
                                onAttach(pasted);
                            }}
                            onKeyDown={(e) => {
                                if (e.key === 'Enter' && !e.shiftKey && !e.nativeEvent.isComposing && !touch()) {
                                    e.preventDefault();
                                    onSend();
                                }
                            }}
                        />
                        {chat.files && !editing && (
                            <div className="py-0.5">
                                <input
                                    ref={picker}
                                    type="file"
                                    hidden
                                    accept={acceptFiles(chat.files)}
                                    aria-label={t('Send a photo or file')}
                                    onChange={(e) => {
                                        onAttach(e.target.files?.[0]);
                                        e.target.value = '';
                                    }}
                                />
                                <button
                                    type="button"
                                    className={`${round} text-mute hover:text-pri`}
                                    aria-label={t('Send a photo or file')}
                                    onClick={() => picker.current?.click()}
                                >
                                    <Icon name="clip" />
                                </button>
                            </div>
                        )}
                    </div>
                    <button
                        aria-label={t('Send')}
                        disabled={!body.trim() && !file}
                        // Keeps the phone's keyboard open after sending.
                        onPointerDown={(e) => e.preventDefault()}
                        className={`grid size-11.5 shrink-0 place-items-center rounded-full bg-pri text-pri-ink disabled:opacity-40 ${focus}`}
                    >
                        <Icon name="send" />
                    </button>
                </form>
            )}
        </>
    );
}
