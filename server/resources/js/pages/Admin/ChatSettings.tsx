import { siteName } from '@/lib/brand';
import { Link, useForm } from '@inertiajs/react';
import { useState } from 'react';
import AdminLayout from '@/layouts/AdminLayout';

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
    students: boolean;
    admins: boolean;
    staff: boolean;
    typed_friends: boolean;
    typed_teachers: boolean;
    files_friends: boolean;
    files_teachers: boolean;
    keep_reported: boolean;
    read_all: boolean;
    free: Plan;
    premium: Plan;
    team: Plan;
    ready_friends: Ready[];
    ready_student: Ready[];
    ready_teacher: Ready[];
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
    ['team', 'Teachers, staff and admins · শিক্ষক, স্টাফ ও অ্যাডমিন'],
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
                New times apply to what is sent after you save. Premium students are those with {siteName} Plus, which
                you set in{' '}
                <Link href="/admin/plans" className="font-medium text-pri hover:underline">
                    Plans and prices
                </Link>
                .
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
            | 'students'
            | 'admins'
            | 'staff'
            | 'typed_friends'
            | 'typed_teachers'
            | 'files_friends'
            | 'files_teachers'
            | 'keep_reported'
            | 'read_all',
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
                {tick(
                    'students',
                    'Admins with any student',
                    'The admin starts the chat and the student can answer. Staff who check chats can read it.',
                )}
                {tick('staff', 'Staff and staff', 'Panel staff with each other, and teachers of the same school.')}
            </fieldset>
            <fieldset>
                <legend className="mb-2 font-semibold">Who can read chats · কে চ্যাট পড়তে পারবে</legend>
                {tick(
                    'read_all',
                    'Admins can read every chat',
                    'Each chat tells its people so. Messages sent before that, or from an older app, stay private unless reported. Off: only chats of teachers with students, and reported messages.',
                )}
                <p className="mt-2 text-xs text-mute">
                    Each person chooses on their own chat page who sees them online, who sees what they read and whether
                    friends or students can write to them. Admins always see everything.
                </p>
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
                    Turn on typing and files only when someone checks reported messages every day. Phone numbers inside
                    a photo cannot be found by the computer. Class 1–5 students never type or send files, whatever you
                    choose here.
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

export default function ChatSettings({ rules }: { rules: Rules }) {
    return (
        <AdminLayout title="Chat settings">
            <h1 className="text-2xl font-bold">Chat settings · চ্যাটের সেটিংস</h1>
            <p className="mt-1 text-sm text-mute">
                Reported messages are in{' '}
                <Link href="/admin/chat-checks" className="font-medium text-pri hover:underline">
                    Chat checks
                </Link>
                .
            </p>
            <RulesForm rules={rules} />
        </AdminLayout>
    );
}
