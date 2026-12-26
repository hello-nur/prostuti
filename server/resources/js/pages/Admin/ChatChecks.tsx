import { Link, router, useForm } from '@inertiajs/react';
import { useState } from 'react';
import { type Line, Lines } from '@/components/ChatLines';
import { dateText } from '@/components/format';
import AdminLayout from '@/layouts/AdminLayout';

interface Check {
    id: number;
    kind: string;
    name: string;
    /** Whether the writer is a teacher. */
    staff: boolean;
    other: string;
    hidden: boolean;
    worry: boolean;
    reasons: string | null;
    /** Only for words about self-harm, so staff can call. */
    phone: string | null;
    guardian_phone: string | null;
    around: Line[];
}

interface ClassChat {
    id: number;
    teacher: string;
    student: string;
    messages: number;
    last_at: string;
}

interface Ready {
    en: string;
    bn: string;
}

interface Plan {
    per_day: number;
    files: boolean;
    files_per_day: number;
    file_mb: number;
    file_hours: number;
    message_days: number;
}

type PlanName = 'free' | 'premium' | 'team';

interface Rules {
    friends: boolean;
    teachers: boolean;
    admins: boolean;
    staff: boolean;
    typed_friends: boolean;
    typed_teachers: boolean;
    files_friends: boolean;
    files_teachers: boolean;
    keep_reported: boolean;
    free: Plan;
    premium: Plan;
    team: Plan;
    ready_friends: Ready[];
    ready_student: Ready[];
    ready_teacher: Ready[];
}

function Checks({ checks }: { checks: Check[] }) {
    const act = (c: Check, action: 'restore' | 'delete' | 'warn') => {
        const asks = {
            restore: c.hidden ? `Show this message to ${c.other}?` : 'Close the reports and keep this message?',
            delete: `Delete this message by ${c.name}?`,
            warn: `Delete this message and send ${c.name} a warning?`,
        };
        if (confirm(asks[action])) router.put(`/admin/chat-checks/${c.id}`, { action }, { preserveScroll: true });
    };

    return (
        <ul className="card mt-2 divide-y divide-line text-sm">
            {checks.map((c) => (
                <li key={c.id} className={`p-3 ${c.worry ? 'bg-bad-soft/40' : ''}`}>
                    {c.worry && (
                        <p className="mb-1 font-semibold text-bad">
                            This student may need help now. Call them or their guardian first.
                        </p>
                    )}
                    <p>
                        <b>{c.name}</b>
                        {c.staff && ' (teacher)'} wrote to <b>{c.other}</b>
                        {c.hidden && <span className="text-mute"> · hidden from {c.other}</span>}
                    </p>
                    {c.reasons && <p className="mt-1">Why it was reported: {c.reasons}</p>}
                    {c.worry && (
                        <p className="mt-1">
                            {c.phone && <>Student: {c.phone} </>}
                            {c.guardian_phone && <>Guardian: {c.guardian_phone}</>}
                            {!c.phone && !c.guardian_phone && 'No phone number is saved. Call their school.'}
                        </p>
                    )}
                    <div className="mt-2 rounded-xl border border-line p-2">
                        <Lines lines={c.around} mark={c.id} />
                    </div>
                    <div className="mt-2 flex flex-wrap gap-2">
                        <button className="btn-soft px-3 py-1.5" onClick={() => act(c, 'restore')}>
                            {c.hidden ? 'Show it' : 'Keep it'}
                        </button>
                        <button className="btn-soft px-3 py-1.5 text-bad" onClick={() => act(c, 'delete')}>
                            Delete
                        </button>
                        {!c.worry && (
                            <button className="btn-soft px-3 py-1.5 text-bad" onClick={() => act(c, 'warn')}>
                                Delete and warn
                            </button>
                        )}
                        <Link
                            href={`/admin/users?search=${encodeURIComponent(c.name)}`}
                            className="btn-soft px-3 py-1.5"
                        >
                            Open account
                        </Link>
                    </div>
                </li>
            ))}
            {checks.length === 0 && <li className="p-6 text-center text-mute">No messages to check.</li>}
        </ul>
    );
}

const toText = (list: Ready[]) => list.map((m) => `${m.en} | ${m.bn}`).join('\n');
const toList = (text: string) =>
    text
        .split('\n')
        .filter((line) => line.trim())
        .map((line) => {
            const [en, bn = ''] = line.split('|');
            return { en: en.trim(), bn: bn.trim() };
        });

const planNames: [PlanName, string][] = [
    ['free', 'Free students · ফ্রি'],
    ['premium', 'Premium students · প্রিমিয়াম'],
    ['team', 'Teachers and staff · শিক্ষক ও স্টাফ'],
];

const planRows: [Exclude<keyof Plan, 'files'>, string][] = [
    ['per_day', 'Messages a day'],
    ['files_per_day', 'Photos and files a day'],
    ['file_mb', 'Largest file (MB)'],
    ['file_hours', 'Photos and files stay (hours)'],
    ['message_days', 'Messages stay (days, 0 = always)'],
];

/** The limits of each plan side by side. */
function Plans({ plans, onChange }: { plans: Rules; onChange: (name: PlanName, plan: Plan) => void }) {
    return (
        <fieldset>
            <legend className="mb-2 font-semibold">Free and premium limits · ফ্রি ও প্রিমিয়াম সীমা</legend>
            <div className="grid gap-3 lg:grid-cols-3">
                {planNames.map(([name, title]) => (
                    <div
                        key={name}
                        role="group"
                        aria-label={title}
                        className="space-y-2 rounded-xl border border-line p-3"
                    >
                        <p className="font-medium">{title}</p>
                        <label className="flex items-center gap-2">
                            <input
                                type="checkbox"
                                checked={plans[name].files}
                                onChange={(e) => onChange(name, { ...plans[name], files: e.target.checked })}
                            />
                            Can send photos and files
                        </label>
                        {planRows.map(([key, label]) => (
                            <label key={key} className="flex items-center gap-2">
                                <span className="flex-1">{label}</span>
                                <input
                                    type="number"
                                    min={key === 'message_days' ? 0 : 1}
                                    className="field w-24"
                                    value={plans[name][key]}
                                    onChange={(e) =>
                                        onChange(name, {
                                            ...plans[name],
                                            [key]: Number(e.target.value),
                                        })
                                    }
                                />
                            </label>
                        ))}
                    </div>
                ))}
            </div>
            <p className="mt-2 text-xs text-mute">
                New times apply to what is sent after you save. Nobody has premium yet, because Prostuti has no premium
                plan to join; until then every student gets the free limits.
            </p>
        </fieldset>
    );
}

function RulesForm({ rules }: { rules: Rules }) {
    const form = useForm(rules);
    const [text, setText] = useState({
        ready_friends: toText(rules.ready_friends),
        ready_student: toText(rules.ready_student),
        ready_teacher: toText(rules.ready_teacher),
    });
    const tick = (
        key:
            | 'friends'
            | 'teachers'
            | 'admins'
            | 'staff'
            | 'typed_friends'
            | 'typed_teachers'
            | 'files_friends'
            | 'files_teachers'
            | 'keep_reported',
        label: string,
        hint: string,
    ) => (
        <label className="flex items-start gap-2">
            <input
                type="checkbox"
                className="mt-1"
                checked={form.data[key]}
                onChange={(e) => form.setData(key, e.target.checked)}
            />
            <span>
                {label}
                <span className="block text-xs text-mute">{hint}</span>
            </span>
        </label>
    );
    const ready = (key: keyof typeof text, label: string) => (
        <label className="block">
            <span className="font-medium">{label}</span>
            <span className="block text-xs text-mute">One per line: English | বাংলা</span>
            <textarea
                className="field mt-1 h-44"
                value={text[key]}
                onChange={(e) => {
                    setText({ ...text, [key]: e.target.value });
                    form.setData(key, toList(e.target.value));
                }}
            />
        </label>
    );

    return (
        <form
            className="card mt-2 space-y-5 p-4 text-sm"
            onSubmit={(e) => {
                e.preventDefault();
                form.put('/admin/chat-rules', { preserveScroll: true });
            }}
        >
            <fieldset className="grid gap-3 sm:grid-cols-2">
                <legend className="mb-2 font-semibold">Who can write to whom · কে কাকে লিখতে পারবে</legend>
                {tick(
                    'friends',
                    'Student and student',
                    'Only friends of about the same age. Class 1–5 students only with each other.',
                )}
                {tick('teachers', 'Student and teacher', 'Only a teacher and the students who joined their class.')}
                {tick(
                    'admins',
                    'Teachers and staff with admins',
                    'Admins are those whose role has “Get messages from teachers”.',
                )}
                {tick('staff', 'Staff and staff', 'Panel staff with each other, and teachers of the same school.')}
            </fieldset>
            <fieldset className="grid gap-3 sm:grid-cols-2">
                <legend className="mb-2 font-semibold">Writing their own words · নিজের ভাষায় লেখা</legend>
                {tick(
                    'typed_friends',
                    'Friends can type to each other',
                    'Off: they send the ready-made messages only.',
                )}
                {tick(
                    'typed_teachers',
                    'Students and teachers can type to each other',
                    'Off: they send the ready-made messages only.',
                )}
            </fieldset>
            <fieldset className="grid gap-3 sm:grid-cols-2">
                <legend className="mb-2 font-semibold">Photos and files · ছবি ও ফাইল</legend>
                {tick('files_friends', 'Friends can send photos and files', 'Works only while friends can type.')}
                {tick(
                    'files_teachers',
                    'Students and teachers can send photos and files',
                    'Works only while they can type.',
                )}
                {tick(
                    'keep_reported',
                    'Keep a reported message or file until staff check it',
                    'For 7 days more at most, and only checking staff can open it. Off: it goes at its normal time.',
                )}
                <p className="rounded-xl bg-warn-soft p-3 sm:col-span-2">
                    Turn on typing and files only when someone checks this page every day. Phone numbers inside a photo
                    cannot be found by the computer. Class 1–5 students never type or send files, whatever you choose
                    here.
                </p>
            </fieldset>
            <Plans plans={form.data} onChange={(name, plan) => form.setData(name, plan)} />
            <div className="grid gap-3 lg:grid-cols-3">
                {ready('ready_friends', 'Ready-made: between friends')}
                {ready('ready_student', 'Ready-made: student to teacher')}
                {ready('ready_teacher', 'Ready-made: teacher to student')}
            </div>
            <p className="text-xs text-mute">
                Rude words, the words that may mean a student needs help, and the help text are the same as for study
                groups. Change them in{' '}
                <Link href="/admin/study-groups" className="text-pri hover:underline">
                    Community
                </Link>
                .
            </p>
            <button className="btn-pri" disabled={form.processing}>
                Save chat rules
            </button>
            {Object.values(form.errors).length > 0 && (
                <p className="text-bad">{Object.values(form.errors).join(' ')}</p>
            )}
        </form>
    );
}

export default function ChatChecks({
    rules,
    checks,
    class_chats,
    search,
}: {
    rules: Rules;
    checks: Check[];
    class_chats: ClassChat[];
    search: string;
}) {
    const [text, setText] = useState(search);

    return (
        <AdminLayout title="Chat checks and rules">
            <h1 className="text-2xl font-bold">Chat checks and rules · চ্যাট যাচাই ও নিয়ম</h1>

            <h2 className="mt-6 text-lg font-semibold">Messages to check · যে বার্তা দেখতে হবে</h2>
            <Checks checks={checks} />

            <h2 className="mt-8 text-lg font-semibold">Chat rules · চ্যাটের নিয়ম</h2>
            <RulesForm rules={rules} />

            <h2 className="mt-8 text-lg font-semibold">Teachers and students · শিক্ষক ও শিক্ষার্থী</h2>
            <p className="text-sm text-mute">
                You can read these to keep students safe, and both sides are told so. Chats between friends are private:
                you see only the messages around a report.
            </p>
            <form
                role="search"
                className="mt-2 flex max-w-md gap-2"
                onSubmit={(e) => {
                    e.preventDefault();
                    router.get('/admin/chat-checks', text ? { q: text } : {}, {
                        preserveScroll: true,
                        preserveState: true,
                    });
                }}
            >
                <input
                    type="search"
                    className="field"
                    aria-label="Search by name"
                    placeholder="Search by name"
                    value={text}
                    onChange={(e) => setText(e.target.value)}
                />
                <button className="btn-soft">Search</button>
            </form>
            <ul className="card mt-2 divide-y divide-line text-sm">
                {class_chats.map((c) => (
                    <li key={c.id}>
                        <Link
                            href={`/admin/class-chats/${c.id}`}
                            className="flex flex-wrap gap-x-4 p-3 hover:bg-pri-soft/60"
                        >
                            <b className="flex-1">
                                {c.teacher} and {c.student}
                            </b>
                            <span className="text-mute">
                                {c.messages} messages · {dateText(c.last_at)}
                            </span>
                        </Link>
                    </li>
                ))}
                {class_chats.length === 0 && <li className="p-6 text-center text-mute">No chats yet.</li>}
            </ul>
        </AdminLayout>
    );
}
