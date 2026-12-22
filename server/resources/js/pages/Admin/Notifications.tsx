import { useForm } from '@inertiajs/react';
import AdminLayout from '@/layouts/AdminLayout';

interface Wording {
    en: string;
    bn: string;
}

interface Notifications {
    quiet_start: string;
    quiet_end: string;
    reminder_time: string;
    stop_after_days: number;
    circular_days: number;
    exam_days: number;
    reminders: Wording[];
    firebase_app_id: string;
    firebase_api_key: string;
    firebase_sender_id: string;
    vapid_public: string;
}

export default function NotificationsPage({
    notifications: n,
    firebase_project,
    defaults,
}: {
    notifications: Notifications;
    firebase_project: string;
    defaults: Notifications;
}) {
    const form = useForm({
        quiet_start: n.quiet_start,
        quiet_end: n.quiet_end,
        reminder_time: n.reminder_time,
        stop_after_days: n.stop_after_days,
        circular_days: n.circular_days,
        exam_days: n.exam_days,
        reminders: n.reminders.length ? n.reminders : defaults.reminders,
        firebase_account: '',
        clear_firebase: false,
        firebase_app_id: n.firebase_app_id,
        firebase_api_key: n.firebase_api_key,
        firebase_sender_id: n.firebase_sender_id,
    });
    const setWording = (i: number, k: keyof Wording, v: string) =>
        form.setData(
            'reminders',
            form.data.reminders.map((w, j) => (j === i ? { ...w, [k]: v } : w)),
        );
    const err = (k: string) => (form.errors as Record<string, string>)[k];

    return (
        <AdminLayout title="Notifications">
            <h1 className="text-2xl font-bold">Notifications · নোটিফিকেশন</h1>
            <p className="mt-1 text-sm text-mute">
                Students get messages in their inbox, as a push on the Android app or the website, and by email for news
                and assignments. Each student picks what they get. Nothing is pushed during quiet hours; it waits until
                they end.
            </p>

            <form
                className="mt-6 grid gap-6"
                onSubmit={(e) => {
                    e.preventDefault();
                    form.put('/admin/notifications', { preserveScroll: true });
                }}
            >
                <section className="card grid gap-4 p-4 text-sm sm:grid-cols-4">
                    <label className="block">
                        <span className="font-medium">Quiet from · নীরব শুরু</span>
                        <input
                            type="time"
                            className="field mt-1"
                            value={form.data.quiet_start}
                            onChange={(e) => form.setData('quiet_start', e.target.value)}
                        />
                        {err('quiet_start') && <span className="text-xs text-bad">{err('quiet_start')}</span>}
                    </label>
                    <label className="block">
                        <span className="font-medium">Quiet until · নীরব শেষ</span>
                        <input
                            type="time"
                            className="field mt-1"
                            value={form.data.quiet_end}
                            onChange={(e) => form.setData('quiet_end', e.target.value)}
                        />
                        {err('quiet_end') && <span className="text-xs text-bad">{err('quiet_end')}</span>}
                    </label>
                    <label className="block">
                        <span className="font-medium">Default reminder · ডিফল্ট রিমাইন্ডার</span>
                        <input
                            type="time"
                            className="field mt-1"
                            value={form.data.reminder_time}
                            onChange={(e) => form.setData('reminder_time', e.target.value)}
                        />
                        <span className="text-xs text-mute">For students who did not pick a time. Empty: none.</span>
                    </label>
                    <label className="block">
                        <span className="font-medium">Stop after days idle · নিষ্ক্রিয় হলে বন্ধ</span>
                        <input
                            type="number"
                            className="field mt-1"
                            value={form.data.stop_after_days}
                            onChange={(e) => form.setData('stop_after_days', Number(e.target.value))}
                        />
                        <span className="text-xs text-mute">No daily reminders to a student away this long.</span>
                    </label>
                    <label className="block">
                        <span className="font-medium">Circular reminder · বিজ্ঞপ্তির রিমাইন্ডার</span>
                        <input
                            type="number"
                            min={0}
                            max={30}
                            className="field mt-1"
                            value={form.data.circular_days}
                            onChange={(e) => form.setData('circular_days', Number(e.target.value))}
                        />
                        <span className="text-xs text-mute">Days before a circular closes. 0: none.</span>
                        {err('circular_days') && <span className="block text-bad">{err('circular_days')}</span>}
                    </label>
                    <label className="block">
                        <span className="font-medium">Exam reminder · পরীক্ষার রিমাইন্ডার</span>
                        <input
                            type="number"
                            min={0}
                            max={30}
                            className="field mt-1"
                            value={form.data.exam_days}
                            onChange={(e) => form.setData('exam_days', Number(e.target.value))}
                        />
                        <span className="text-xs text-mute">
                            Days before an exam a student follows, and again the day before. They also hear about the
                            admit card and the result. 0: none.
                        </span>
                        {err('exam_days') && <span className="block text-bad">{err('exam_days')}</span>}
                    </label>
                </section>

                <section className="card p-4 text-sm">
                    <h2 className="font-semibold">Daily reminder wording · রিমাইন্ডারের ভাষা</h2>
                    <p className="text-xs text-mute">
                        One is used each day in turn. Keep them kind: no guilt, no streak threats.
                    </p>
                    {err('reminders') && <p className="text-xs text-bad">{err('reminders')}</p>}
                    <div className="mt-3 grid gap-2">
                        {form.data.reminders.map((w, i) => (
                            <div key={i} className="grid gap-2 sm:grid-cols-[1fr_1fr_auto]">
                                <input
                                    className="field"
                                    value={w.en}
                                    onChange={(e) => setWording(i, 'en', e.target.value)}
                                    placeholder="English"
                                />
                                <input
                                    className="field"
                                    value={w.bn}
                                    onChange={(e) => setWording(i, 'bn', e.target.value)}
                                    placeholder="বাংলা"
                                />
                                <button
                                    type="button"
                                    className="btn-soft"
                                    disabled={form.data.reminders.length < 2}
                                    onClick={() =>
                                        form.setData(
                                            'reminders',
                                            form.data.reminders.filter((_, j) => j !== i),
                                        )
                                    }
                                >
                                    Remove
                                </button>
                            </div>
                        ))}
                    </div>
                    <button
                        type="button"
                        className="btn-soft mt-2"
                        onClick={() => form.setData('reminders', [...form.data.reminders, { en: '', bn: '' }])}
                    >
                        + Add wording
                    </button>
                </section>

                <section className="card grid gap-3 p-4 text-sm">
                    <h2 className="font-semibold">Android push (Firebase) · অ্যান্ড্রয়েড পুশ</h2>
                    <p className="text-xs text-mute">
                        {firebase_project
                            ? `Sending through Firebase project “${firebase_project}”.`
                            : 'Not set up: the app keeps its inbox, but phones get no push until a service account is saved.'}{' '}
                        In the Firebase console: Project settings → Service accounts → Generate new private key, and
                        paste the file here. The app ID, web API key and sender ID are under Project settings → General
                        → Your apps.
                    </p>
                    <label className="block">
                        <span className="font-medium">
                            Service account JSON {firebase_project && '(leave empty to keep)'}
                        </span>
                        <textarea
                            className="field mt-1 h-28 font-mono text-xs"
                            value={form.data.firebase_account}
                            onChange={(e) => form.setData('firebase_account', e.target.value)}
                            placeholder='{"type": "service_account", ...}'
                        />
                        {err('firebase_account') && <span className="text-xs text-bad">{err('firebase_account')}</span>}
                    </label>
                    {firebase_project && (
                        <label className="flex items-center gap-2">
                            <input
                                type="checkbox"
                                checked={form.data.clear_firebase}
                                onChange={(e) => form.setData('clear_firebase', e.target.checked)}
                            />
                            Remove the saved service account
                        </label>
                    )}
                    <div className="grid gap-3 sm:grid-cols-3">
                        {(
                            [
                                ['firebase_app_id', 'App ID (1:…:android:…)'],
                                ['firebase_api_key', 'Web API key'],
                                ['firebase_sender_id', 'Sender ID'],
                            ] as const
                        ).map(([k, label]) => (
                            <label key={k} className="block">
                                <span className="font-medium">{label}</span>
                                <input
                                    className="field mt-1"
                                    value={form.data[k]}
                                    onChange={(e) => form.setData(k, e.target.value)}
                                />
                            </label>
                        ))}
                    </div>
                    <p className="text-xs text-mute">
                        Website push needs no setup: its key was made by the server. Public key:{' '}
                        <code className="break-all">{n.vapid_public}</code>
                    </p>
                </section>

                <div>
                    <button className="btn-pri" disabled={form.processing}>
                        Save
                    </button>
                </div>
            </form>
        </AdminLayout>
    );
}
