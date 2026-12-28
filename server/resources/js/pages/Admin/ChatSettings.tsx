import { siteName } from '@/lib/brand';
import { Link, router, useForm, usePage } from '@inertiajs/react';
import { type ReactNode, useState } from 'react';
import Pager from '@/components/Pager';
import AdminLayout from '@/layouts/AdminLayout';
import type { Paginated, SharedProps } from '@/types';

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

type PlanName = 'free' | 'premium' | 'team' | 'admin';
type FileKind = 'photos' | 'pdf' | 'office' | 'text';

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
    admin_young: boolean;
    types_students: FileKind[];
    types_staff: FileKind[];
    keep_reported: boolean;
    keep_days: number;
    read_all: boolean;
    free: Plan;
    premium: Plan;
    team: Plan;
    admin: Plan;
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
    ['team', 'Teachers and staff · শিক্ষক ও স্টাফ'],
    ['admin', 'Admins · অ্যাডমিন'],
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
            <legend className="mb-2 font-semibold">How much each group can send · কে কতটা পাঠাতে পারবে</legend>
            <div className="grid gap-3 sm:grid-cols-2">
                {planNames.map(([name, title]) => (
                    <div
                        key={name}
                        role="group"
                        aria-label={title}
                        className="space-y-2 rounded-xl border border-line p-3"
                    >
                        <p className="font-medium">{title}</p>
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

type Tab = 'people' | 'write' | 'files' | 'limits' | 'safety' | 'ready';

const tabs: [Tab, string, string][] = [
    ['write', 'Who can chat', 'কে চ্যাট করবে'],
    ['files', 'Photos and files', 'ছবি ও ফাইল'],
    ['people', 'Chosen people', 'বাছাই করা মানুষ'],
    ['limits', 'Limits', 'সীমা'],
    ['safety', 'Safety', 'নিরাপত্তা'],
    ['ready', 'Ready-made messages', 'তৈরি বার্তা'],
];

const fileKinds: [FileKind, string][] = [
    ['photos', 'Photos'],
    ['pdf', 'PDF'],
    ['office', 'Word, Excel, PowerPoint'],
    ['text', 'Text files'],
];

function Tick({
    label,
    hint,
    checked,
    onChange,
}: {
    label: string;
    hint?: string;
    checked: boolean;
    onChange: (on: boolean) => void;
}) {
    return (
        <label className="flex items-start gap-2">
            <input type="checkbox" className="mt-1" checked={checked} onChange={(e) => onChange(e.target.checked)} />
            <span>
                {label}
                {hint && <span className="block text-xs text-mute">{hint}</span>}
            </span>
        </label>
    );
}

function Group({ title, children }: { title: string; children: ReactNode }) {
    return (
        <fieldset className="card p-4">
            <legend className="float-left mb-3 w-full font-semibold">{title}</legend>
            <div className="clear-both grid gap-3 sm:grid-cols-2">{children}</div>
        </fieldset>
    );
}

type Switch = { [K in keyof Rules]: Rules[K] extends boolean ? K : never }[keyof Rules];

function RulesForm({ rules, tab }: { rules: Rules; tab: Tab }) {
    const form = useForm(rules);
    const [text, setText] = useState({
        ready_friends: toText(rules.ready_friends),
        ready_student: toText(rules.ready_student),
        ready_teacher: toText(rules.ready_teacher),
    });
    const tick = (key: Switch, label: string, hint: string) => (
        <Tick label={label} hint={hint} checked={form.data[key]} onChange={(on) => form.setData(key, on)} />
    );
    const sends = (name: PlanName, label: string, hint?: string) => (
        <Tick
            label={label}
            hint={hint}
            checked={form.data[name].files}
            onChange={(on) => form.setData(name, { ...form.data[name], files: on })}
        />
    );
    const kinds = (key: 'types_students' | 'types_staff', title: string) => (
        <Group title={title}>
            {fileKinds.map(([kind, label]) => (
                <Tick
                    key={kind}
                    label={label}
                    checked={form.data[key].includes(kind)}
                    onChange={(on) =>
                        form.setData(key, on ? [...form.data[key], kind] : form.data[key].filter((k) => k !== kind))
                    }
                />
            ))}
        </Group>
    );
    const ready = (key: keyof typeof text, label: string) => (
        <label className="card block p-4">
            <span className="font-medium">{label}</span>
            <span className="block text-xs text-mute">One per line: English | বাংলা</span>
            <textarea
                className="field mt-1 h-64"
                value={text[key]}
                onChange={(e) => {
                    setText({ ...text, [key]: e.target.value });
                    form.setData(key, toList(e.target.value));
                }}
            />
        </label>
    );
    const errors = Object.values(form.errors);

    return (
        <form
            className={`mt-4 space-y-4 text-sm ${tab === 'people' ? 'hidden' : ''}`}
            onSubmit={(e) => {
                e.preventDefault();
                form.put('/admin/chat-rules', { preserveScroll: true, onSuccess: () => form.setDefaults() });
            }}
        >
            {tab === 'write' && (
                <>
                    <Group title="Who can write to whom · কে কাকে লিখতে পারবে">
                        {tick(
                            'friends',
                            'Student and student',
                            'Only friends of about the same age. Class 1–5 students only with each other.',
                        )}
                        {tick(
                            'teachers',
                            'Student and teacher',
                            'Only a teacher and the students who joined their class.',
                        )}
                        {tick(
                            'students',
                            'Admins with any student',
                            'The admin starts the chat and the student can answer. Staff who check chats can read it.',
                        )}
                        {tick(
                            'admins',
                            'Teachers and staff with admins',
                            'Admins are those whose role has “Get messages from teachers”.',
                        )}
                        {tick(
                            'staff',
                            'Staff and staff',
                            'Panel staff with each other, and teachers of the same school.',
                        )}
                    </Group>
                    <Group title="Writing their own words · নিজের ভাষায় লেখা">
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
                        {tick(
                            'admin_young',
                            'Admins can type and send files to Class 1–5 students',
                            'Those students still answer with ready-made messages only.',
                        )}
                        <p className="text-xs text-mute">Admins, teachers and staff always type to each other.</p>
                    </Group>
                </>
            )}
            {tab === 'files' && (
                <>
                    <Group title="Who can send photos and files · কে ছবি ও ফাইল পাঠাতে পারবে">
                        {sends(
                            'admin',
                            'Admins can send photos and files',
                            'In every chat of theirs. The student or teacher can always open them.',
                        )}
                        {sends(
                            'team',
                            'Teachers and staff',
                            'To each other and to admins. To students only with the switch below.',
                        )}
                        {sends('premium', 'Premium students', 'In the chats switched on below.')}
                        {sends('free', 'Free students', 'In the chats switched on below.')}
                    </Group>
                    <Group title="In which chats of students · শিক্ষার্থীদের কোন চ্যাটে">
                        {tick(
                            'files_friends',
                            'Friends can send photos and files',
                            'Works only while friends can type.',
                        )}
                        {tick(
                            'files_teachers',
                            'Students and teachers can send photos and files',
                            'Works only while they can type. Students answering an admin follow this too.',
                        )}
                    </Group>
                    {kinds('types_students', 'What students can send · শিক্ষার্থীরা কী পাঠাতে পারবে')}
                    {kinds('types_staff', 'What teachers, staff and admins can send · শিক্ষক, স্টাফ ও অ্যাডমিন')}
                    <p className="rounded-xl bg-warn-soft p-3">
                        To let only some students or teachers send files, leave the switches off and pick them under
                        Chosen people. Turn on typing and files only when someone checks reported messages every day:
                        the computer cannot find a phone number inside a photo. Class 1–5 students never type or send
                        files, whatever you choose here.
                    </p>
                </>
            )}
            {tab === 'limits' && (
                <div className="card p-4">
                    <Plans plans={form.data} onChange={(name, plan) => form.setData(name, plan)} />
                </div>
            )}
            {tab === 'safety' && (
                <>
                    <Group title="Who can read chats · কে চ্যাট পড়তে পারবে">
                        {tick(
                            'read_all',
                            'Admins can read every chat',
                            'Each chat tells its people so. Messages sent before that, or from an older app, stay private unless reported. Off: only chats of teachers with students, and reported messages.',
                        )}
                        <p className="text-xs text-mute">
                            Each person chooses on their own chat page who sees them online, who sees what they read and
                            whether friends or students can write to them. Admins always see everything.
                        </p>
                    </Group>
                    <Group title="Reported messages · রিপোর্ট করা বার্তা">
                        {tick(
                            'keep_reported',
                            'Keep a reported message or file until staff check it',
                            'Only checking staff can open it. Off: it goes at its normal time.',
                        )}
                        <label className="flex items-center gap-2">
                            <span className="flex-1">Keep it at most this many days more (1 to 7)</span>
                            <input
                                type="number"
                                min={1}
                                max={7}
                                className="field w-24"
                                value={form.data.keep_days}
                                onChange={(e) => form.setData('keep_days', Number(e.target.value))}
                            />
                        </label>
                    </Group>
                    <p className="text-xs text-mute">
                        Rude words, the words that may mean a student needs help, and the help text are the same as for
                        study groups. Change them in{' '}
                        <Link href="/admin/study-groups" className="text-pri hover:underline">
                            Community
                        </Link>
                        .
                    </p>
                </>
            )}
            {tab === 'ready' && (
                <div className="grid gap-3 lg:grid-cols-3">
                    {ready('ready_friends', 'Between friends')}
                    {ready('ready_student', 'Student to teacher or admin')}
                    {ready('ready_teacher', 'Teacher or admin to student')}
                </div>
            )}
            <div
                data-bottom-bar
                className="sticky bottom-20 z-10 card flex flex-wrap items-center gap-3 p-3 shadow-md lg:bottom-3"
            >
                <button className="btn-pri" disabled={form.processing}>
                    Save chat rules
                </button>
                {errors.length > 0 ? (
                    <p role="alert" className="text-bad">
                        {errors.join(' ')}
                    </p>
                ) : (
                    form.isDirty && <p className="text-mute">You have changes that are not saved yet.</p>
                )}
            </div>
        </form>
    );
}

interface Person {
    user_id: ID;
    name: string;
    about: string;
    /** Missing while they follow the rule for everyone. */
    files: boolean | null;
    files_per_day: number | null;
    file_mb: number | null;
    file_hours: number | null;
}

const limits: ['files_per_day' | 'file_mb' | 'file_hours', string, number][] = [
    ['files_per_day', 'Files a day', 500],
    ['file_mb', 'Largest file (MB)', 20],
    ['file_hours', 'Files stay (hours)', 720],
];

/** One person, and what an admin decides about their photos and files. */
function PersonRow({ person }: { person: Person }) {
    const [choice, setChoice] = useState(person.files === null ? '' : person.files ? 'yes' : 'no');
    const [own, setOwn] = useState({
        files_per_day: person.files_per_day?.toString() ?? '',
        file_mb: person.file_mb?.toString() ?? '',
        file_hours: person.file_hours?.toString() ?? '',
    });
    const quiet = { preserveScroll: true, preserveState: true };
    const url = `/admin/chat-people/${person.user_id}`;
    const save = () => {
        if (!choice) return router.delete(url, quiet);
        const numbers = Object.fromEntries(
            limits.map(([key]) => [key, choice === 'yes' && own[key] ? Number(own[key]) : null]),
        );
        router.put(url, { files: choice === 'yes', ...numbers }, quiet);
    };

    return (
        <li className="flex flex-wrap items-end gap-3 p-3">
            <span className="min-w-48 flex-1 self-center">
                <b className="block">{person.name}</b>
                <span className="text-xs text-mute">{person.about}</span>
            </span>
            <label>
                <span className="block text-xs text-mute">Photos and files</span>
                <select
                    className="field w-52"
                    aria-label={`Photos and files of ${person.name}`}
                    value={choice}
                    onChange={(e) => setChoice(e.target.value)}
                >
                    <option value="">Follows the rule for everyone</option>
                    <option value="yes">Can send</option>
                    <option value="no">Cannot send</option>
                </select>
            </label>
            {choice === 'yes' &&
                limits.map(([key, label, most]) => (
                    <label key={key}>
                        <span className="block text-xs text-mute">{label}</span>
                        <input
                            type="number"
                            min={1}
                            max={most}
                            placeholder="As plan"
                            className="field w-28"
                            value={own[key]}
                            onChange={(e) => setOwn({ ...own, [key]: e.target.value })}
                        />
                    </label>
                ))}
            <button type="button" className="btn-soft" aria-label={`Save ${person.name}`} onClick={save}>
                Save
            </button>
        </li>
    );
}

const rowKey = (p: Person) => [p.user_id, p.files, p.files_per_day, p.file_mb, p.file_hours].join();

function People({ people, found, search }: { people: Paginated<Person>; found: Person[]; search: string }) {
    const { errors } = usePage<SharedProps & { errors: Record<string, string> }>().props;
    const [text, setText] = useState(search);

    return (
        <div className="mt-4 space-y-4 text-sm">
            <section className="card p-4">
                <h2 className="font-semibold">Find a student or teacher · শিক্ষার্থী বা শিক্ষক খোঁজো</h2>
                <p className="mt-1 text-xs text-mute">
                    What you choose for one person comes before the rules for everyone. Someone who “Can send” may also
                    type in their chats. An empty limit follows their plan. Class 1–5 students cannot be chosen.
                </p>
                <form
                    role="search"
                    className="mt-3 flex max-w-md gap-2"
                    onSubmit={(e) => {
                        e.preventDefault();
                        router.get(
                            '/admin/chat-settings',
                            { tab: 'people', ...(text.trim() && { q: text.trim() }) },
                            { preserveScroll: true, preserveState: true },
                        );
                    }}
                >
                    <input
                        type="search"
                        className="field"
                        maxLength={100}
                        aria-label="Search by name"
                        placeholder="Search by name"
                        value={text}
                        onChange={(e) => setText(e.target.value)}
                    />
                    <button className="btn-pri">Search</button>
                </form>
                {errors.person && (
                    <p role="alert" className="mt-2 text-bad">
                        {errors.person}
                    </p>
                )}
                {search && (
                    <ul className="mt-3 divide-y divide-line rounded-xl border border-line">
                        {found.map((p) => (
                            <PersonRow key={rowKey(p)} person={p} />
                        ))}
                        {found.length === 0 && <li className="p-4 text-center text-mute">Nobody has this name.</li>}
                    </ul>
                )}
            </section>
            <section className="card p-4" data-list>
                <h2 className="font-semibold">People you have chosen · যাদের বেছে নিয়েছ</h2>
                <ul className="mt-2 divide-y divide-line">
                    {people.data.map((p) => (
                        <PersonRow key={rowKey(p)} person={p} />
                    ))}
                    {people.data.length === 0 && (
                        <li className="p-4 text-center text-mute">Nobody yet. Everyone follows the same rules.</li>
                    )}
                </ul>
                <Pager page={people} />
            </section>
        </div>
    );
}

export default function ChatSettings({
    rules,
    people,
    found,
    search,
}: {
    rules: Rules;
    people: Paginated<Person>;
    found: Person[];
    search: string;
}) {
    const query = new URLSearchParams(usePage().url.split('?')[1]);
    const [tab, setTab] = useState<Tab>(
        query.has('q') || query.has('page') || query.get('tab') === 'people' ? 'people' : 'write',
    );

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
            <div
                className="mt-4 grid grid-cols-2 gap-1 rounded-xl bg-card p-1 ring-1 ring-line sm:grid-cols-3 xl:grid-cols-6"
                role="tablist"
            >
                {tabs.map(([key, label, labelBn]) => (
                    <button
                        key={key}
                        type="button"
                        role="tab"
                        id={`chat-tab-${key}`}
                        aria-selected={tab === key}
                        aria-controls="chat-panel"
                        onClick={() => setTab(key)}
                        className={`rounded-lg px-2 py-2 text-center text-sm font-medium ${tab === key ? 'bg-pri text-pri-ink' : 'text-mute hover:text-ink'}`}
                    >
                        {label}
                        <span className="block text-xs font-normal">{labelBn}</span>
                    </button>
                ))}
            </div>
            <div role="tabpanel" id="chat-panel" aria-labelledby={`chat-tab-${tab}`}>
                {/* It stays while people are chosen, so that changes not saved yet are kept. */}
                <RulesForm rules={rules} tab={tab} />
                {tab === 'people' && <People people={people} found={found} search={search} />}
            </div>
        </AdminLayout>
    );
}
