import { useForm } from '@inertiajs/react';
import { useEffect, useState } from 'react';
import EmptyState from '@/components/EmptyState';
import { dateLocale, say, t } from '@/lib/lang';
import AppLayout from '@/layouts/AppLayout';

interface Message {
    id: number;
    kind: string;
    title_en: string;
    title_bn: string;
    body_en: string;
    body_bn: string;
    url: string | null;
    read_at: string | null;
    created_at: string;
}

interface Prefs {
    reminder_time: string | null;
    reminders: boolean;
    news: boolean;
    social: boolean;
    classes: boolean;
    push: boolean;
    email: boolean;
}

const kinds: Record<string, string> = {
    reminder: '⏰',
    news: '📣',
    social: '🤝',
    classes: '🧑‍🏫',
    account: '🔒',
};

const when = (iso: string) =>
    new Date(iso).toLocaleString(dateLocale, {
        timeZone: 'Asia/Dhaka',
        day: 'numeric',
        month: 'short',
        hour: 'numeric',
        minute: '2-digit',
    });

/** The base64url VAPID key as the bytes PushManager.subscribe wants. */
function keyBytes(key: string) {
    const raw = atob((key + '='.repeat((4 - (key.length % 4)) % 4)).replace(/-/g, '+').replace(/_/g, '/'));
    return Uint8Array.from(raw, (c) => c.charCodeAt(0));
}

function xsrf() {
    const hit = document.cookie.split('; ').find((c) => c.startsWith('XSRF-TOKEN='));
    return hit ? decodeURIComponent(hit.slice('XSRF-TOKEN='.length)) : '';
}

type BrowserState = 'unsupported' | 'off' | 'on' | 'blocked' | 'working';

function BrowserPush({ vapid }: { vapid: string }) {
    const [state, setState] = useState<BrowserState>('off');
    const supported = typeof window !== 'undefined' && 'serviceWorker' in navigator && 'PushManager' in window;

    useEffect(() => {
        if (!supported) return setState('unsupported');
        if (Notification.permission === 'denied') return setState('blocked');
        navigator.serviceWorker.ready
            .then((reg) => reg.pushManager.getSubscription())
            .then((sub) => setState(sub ? 'on' : 'off'))
            .catch(() => setState('off'));
    }, [supported]);

    const turnOn = async () => {
        setState('working');
        try {
            const reg = await navigator.serviceWorker.ready;
            const sub = await reg.pushManager.subscribe({
                userVisibleOnly: true,
                applicationServerKey: keyBytes(vapid),
            });
            const json = sub.toJSON();
            const res = await fetch('/push-subscriptions', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json', Accept: 'application/json', 'X-XSRF-TOKEN': xsrf() },
                body: JSON.stringify({ platform: 'web', token: json.endpoint, keys: json.keys }),
            });
            setState(res.ok ? 'on' : 'off');
        } catch {
            setState(Notification.permission === 'denied' ? 'blocked' : 'off');
        }
    };

    if (state === 'unsupported')
        return <p className="text-sm text-mute">{t('This browser cannot show notifications.')}</p>;
    if (state === 'blocked')
        return (
            <p className="text-sm text-mute">
                {t("Notifications are blocked for this site. Allow them in your browser's site settings.")}
            </p>
        );
    if (state === 'on') return <p className="text-sm text-ok">{t('✓ This browser gets notifications.')}</p>;

    return (
        <button type="button" className="btn-pri" onClick={turnOn} disabled={state === 'working'}>
            {t('Turn on notifications in this browser')}
        </button>
    );
}

export default function Inbox({
    messages,
    prefs,
    quiet,
    vapid_public,
}: {
    messages: Message[];
    unread: number;
    prefs: Prefs;
    quiet: { start: string; end: string };
    vapid_public: string;
}) {
    const form = useForm<Prefs>({ ...prefs, reminder_time: prefs.reminder_time ?? '' });
    const toggle = (key: keyof Omit<Prefs, 'reminder_time'>, label: string) => (
        <label className="flex items-center gap-2 text-sm">
            <input type="checkbox" checked={form.data[key]} onChange={(e) => form.setData(key, e.target.checked)} />
            {label}
        </label>
    );

    return (
        <AppLayout title={t('Inbox')}>
            <h1 className="text-2xl font-bold">{t('Inbox')}</h1>

            {messages.length === 0 ? (
                <EmptyState
                    icon="mail"
                    text={t('No messages yet. Reminders, challenges and results arrive here.')}
                    href="/dashboard"
                    action={t('Go to Home')}
                    className="mt-4"
                />
            ) : (
                <ul className="card mt-4 divide-y divide-line">
                    {messages.map((m) => (
                        <li key={m.id} className={`flex gap-3 p-4 ${m.read_at ? '' : 'bg-pri-soft/40'}`}>
                            <span aria-hidden className="text-xl">
                                {kinds[m.kind] ?? '✉️'}
                            </span>
                            <span className="min-w-0 flex-1">
                                <b className="block">{say(m.title_en, m.title_bn)}</b>
                                <span className="block text-sm">{say(m.body_en, m.body_bn)}</span>
                                <span className="mt-1 block text-xs text-mute">
                                    {when(m.created_at)}
                                    {m.url && (
                                        <>
                                            {' · '}
                                            <a className="font-medium text-pri hover:underline" href={m.url}>
                                                {t('Open')}
                                            </a>
                                        </>
                                    )}
                                </span>
                            </span>
                        </li>
                    ))}
                </ul>
            )}

            <h2 className="mt-8 text-lg font-semibold">{t('What you get')}</h2>
            <form
                className="card mt-2 grid gap-3 p-4"
                onSubmit={(e) => {
                    e.preventDefault();
                    form.put('/notification-prefs', { preserveScroll: true });
                }}
            >
                <label className="grid gap-1 text-sm">
                    {t('Daily reminder time')}
                    <input
                        type="time"
                        className="field w-40"
                        value={form.data.reminder_time ?? ''}
                        onChange={(e) => form.setData('reminder_time', e.target.value)}
                    />
                    <span className="text-xs text-mute">
                        {t('Only on days you have not practised yet. Leave empty for no reminder.')}
                    </span>
                    {form.errors.reminder_time && <span className="text-xs text-bad">{form.errors.reminder_time}</span>}
                </label>
                {toggle('reminders', t('Daily reminder'))}
                {toggle('news', t('News and exams from Prostuti'))}
                {toggle('social', t('Friends and challenges'))}
                {toggle('classes', t("My teachers' assignments"))}
                <hr className="border-line" />
                {toggle('push', t('Phone and browser notifications'))}
                {toggle('email', t('Emails for news and assignments'))}
                <p className="text-xs text-mute">
                    {t('Nothing arrives between {0} and {1}; it waits until morning.', quiet.start, quiet.end)}
                </p>
                <div>
                    <button className="btn-pri" disabled={form.processing}>
                        {t('Save')}
                    </button>
                </div>
            </form>

            <div className="card mt-4 p-4">
                <BrowserPush vapid={vapid_public} />
            </div>
        </AppLayout>
    );
}
