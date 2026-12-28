import { Link, router, usePage } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';
import { dayText, presenceText, timeText } from '@/components/chat/Bubble';
import Face from '@/components/chat/Face';
import Room from '@/components/chat/Room';
import PrivacyDialog from '@/components/chat/PrivacyDialog';
import type { Chat, Contact, Kind, Privacy, Row } from '@/components/chat/types';
import Icon from '@/components/Icon';
import AdminLayout from '@/layouts/AdminLayout';
import AppLayout from '@/layouts/AppLayout';
import TeacherLayout from '@/layouts/TeacherLayout';
import { say, t } from '@/lib/lang';
import { can, type SharedProps } from '@/types';

const quiet = { preserveScroll: true, preserveState: true };
const every = 3000;
const round =
    'grid size-10 place-items-center rounded-full bg-pri-soft text-pri outline-none hover:bg-pri hover:text-pri-ink focus-visible:ring-2 focus-visible:ring-pri/40';

/** Private chats for students, teachers and other staff: the list on one side and the open chat on the other. */
export default function Chats({
    base,
    chats,
    chat,
    contacts,
    search,
    finds_students: findsStudents,
    privacy,
    team_reads: teamReads,
}: {
    /** Where this person's chats are: the student site, the teacher panel or the admin panel. */
    base: string;
    chats: Row[];
    chat: Chat | null;
    contacts?: Contact[];
    search?: string;
    /** Whether this is an admin, who finds any student by name. */
    finds_students: boolean;
    privacy: Privacy;
    /** Whether admins can read every chat. */
    team_reads: boolean;
}) {
    const { auth } = usePage<SharedProps>().props;
    const [choosing, setChoosing] = useState(false);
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
            <div className="gap-4 max-lg:space-y-4 lg:card lg:grid lg:h-[calc(100dvh-7rem)] lg:min-h-120 lg:grid-cols-[20rem_minmax(0,1fr)] lg:grid-rows-[minmax(0,1fr)] lg:gap-0 lg:overflow-hidden">
                <div className={`flex-col lg:flex lg:min-h-0 lg:border-r lg:border-line ${chat ? 'hidden' : 'flex'}`}>
                    <div className="flex h-16 shrink-0 items-center justify-between lg:px-4">
                        <h1 className="text-2xl font-bold">{t('Messages')}</h1>
                        <div className="flex gap-2">
                            <button
                                type="button"
                                aria-label={t('My chat privacy')}
                                title={t('My chat privacy')}
                                className={round}
                                onClick={() => setChoosing(true)}
                            >
                                <Icon name="gear" />
                            </button>
                            {chat && (
                                <Link href={base} aria-label={t('New chat')} title={t('New chat')} className={round}>
                                    <Icon name="plus" />
                                </Link>
                            )}
                        </div>
                    </div>
                    {auth.user && can(auth.user, 'chats.check') && (
                        <p className="flex flex-wrap gap-x-4 pb-3 text-sm font-medium text-pri lg:px-4">
                            <Link href="/admin/chat-settings" className="hover:underline">
                                {t('Chat settings for everyone')}
                            </Link>
                            <Link href="/admin/chat-checks" className="hover:underline">
                                {t("Read users' chats")}
                            </Link>
                        </p>
                    )}
                    <ChatList chats={chats} base={base} open={chat?.id} />
                </div>
                {chat ? (
                    <Room
                        key={chat.id}
                        chat={chat}
                        base={base}
                        onPrivacy={() => setChoosing(true)}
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
                    <Contacts
                        contacts={contacts ?? []}
                        base={base}
                        search={search ?? ''}
                        findsStudents={findsStudents}
                    />
                )}
            </div>
            {choosing && (
                <PrivacyDialog privacy={privacy} base={base} teamReads={teamReads} onClose={() => setChoosing(false)} />
            )}
        </Layout>
    );
}

/** The time of a message today, and the day of an older one. */
const lastText = (iso: string) => (dayText(iso) === t('Today') ? timeText(iso) : dayText(iso));

function ChatList({ chats, base, open }: { chats: Row[]; base: string; open?: ID }) {
    if (chats.length === 0)
        return (
            <p className="p-6 text-center text-sm text-mute max-lg:card">
                {t('No messages yet. Choose someone to write to.')}
            </p>
        );
    return (
        <ul className="min-h-0 overflow-y-auto max-lg:-mx-2 lg:flex-1 lg:px-2 lg:pb-2">
            {chats.map((c) => (
                <li key={c.id}>
                    <Link
                        href={`${base}/${c.id}`}
                        aria-current={c.id === open ? 'page' : undefined}
                        className={`flex items-center gap-3 rounded-2xl p-2.5 ${c.id === open ? 'bg-pri-soft' : 'hover:bg-pri-soft/60'}`}
                    >
                        <Face name={c.name} online={c.online} />
                        <span className="min-w-0 flex-1">
                            <span className="flex items-baseline gap-2">
                                <b className="min-w-0 flex-1 truncate">{c.name}</b>
                                <span className="shrink-0 text-xs text-mute">{lastText(c.last_at)}</span>
                            </span>
                            <span className={`block truncate text-sm ${c.unread > 0 ? 'font-semibold' : 'text-mute'}`}>
                                {c.mine && `${t('You')}: `}
                                {c.type === 'file' && (c.body ? '📎 ' : `📎 ${t('Photo or file')}`)}
                                {say(c.body, c.body_bn)}
                            </span>
                            <span className={`block truncate text-xs ${c.online ? 'text-pri' : 'text-mute'}`}>
                                {presenceText(c)}
                            </span>
                        </span>
                        {c.unread > 0 && (
                            <span className="grid h-5 min-w-5 place-items-center rounded-full bg-pri px-1.5 text-xs font-bold text-pri-ink">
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

function Contacts({
    contacts,
    base,
    search,
    findsStudents,
}: {
    contacts: Contact[];
    base: string;
    search: string;
    findsStudents: boolean;
}) {
    const { errors } = usePage<SharedProps & { errors: Record<string, string> }>().props;
    const [text, setText] = useState(search);
    const kinds = (['friends', 'class', 'staff'] as const).filter((k) => contacts.some((c) => c.kind === k));

    return (
        <section aria-labelledby="new-chat" className="p-4 max-lg:card lg:min-h-0 lg:overflow-y-auto lg:p-5">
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
            {findsStudents && !search && (
                <p className="mt-2 text-sm text-mute">{t('Search a name to find any student.')}</p>
            )}
            {errors.chat && <p className="mt-2 text-sm text-bad">{errors.chat}</p>}
            {kinds.map((k) => (
                <div key={k} className="mt-4">
                    <h3 className="text-sm font-semibold text-mute">
                        {k === 'class' && base !== '/chats' ? t('Students') : groupNames[k]}
                    </h3>
                    <ul className="divide-y divide-line">
                        {contacts
                            .filter((c) => c.kind === k)
                            .map((c) => (
                                <li key={c.user_id} className="flex items-center gap-3 py-2.5">
                                    <Face name={c.name} />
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
                        : findsStudents
                          ? t('Nobody found.')
                          : t('Nobody found. Here you find staff and the students of your classes.')}{' '}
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
