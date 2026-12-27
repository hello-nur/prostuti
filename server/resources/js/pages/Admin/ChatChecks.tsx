import { Link, router } from '@inertiajs/react';
import Pager from '@/components/Pager';
import { useState } from 'react';
import { type Line, Lines } from '@/components/ChatLines';
import { dateText } from '@/components/format';
import AdminLayout from '@/layouts/AdminLayout';
import type { Paginated } from '@/types';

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

function Checks({ checks }: { checks: Paginated<Check> }) {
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
            {checks.data.map((c) => (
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
            {checks.data.length === 0 && <li className="p-6 text-center text-mute">No messages to check.</li>}
        </ul>
    );
}

export default function ChatChecks({
    checks,
    class_chats,
    search,
}: {
    checks: Paginated<Check>;
    class_chats: Paginated<ClassChat>;
    search: string;
}) {
    const [text, setText] = useState(search);

    return (
        <AdminLayout title="Chat checks">
            <h1 className="text-2xl font-bold">Chat checks · চ্যাট যাচাই</h1>
            <p className="mt-1 text-sm text-mute">
                Who can chat with whom, typing, files and limits are in{' '}
                <Link href="/admin/chat-settings" className="font-medium text-pri hover:underline">
                    Chat settings
                </Link>
                .
            </p>

            <h2 className="mt-6 text-lg font-semibold">Messages to check · যে বার্তা দেখতে হবে</h2>
            <section data-list>
                <Checks checks={checks} />
                <Pager page={checks} />
            </section>

            <section data-list>
                <h2 className="mt-8 text-lg font-semibold">Teachers and students · শিক্ষক ও শিক্ষার্থী</h2>
                <p className="text-sm text-mute">
                    You can read these to keep students safe, and both sides are told so. Chats between friends are
                    private: you see only the messages around a report.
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
                    {class_chats.data.map((c) => (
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
                    {class_chats.data.length === 0 && <li className="p-6 text-center text-mute">No chats yet.</li>}
                </ul>
                <Pager page={class_chats} />
            </section>
        </AdminLayout>
    );
}
