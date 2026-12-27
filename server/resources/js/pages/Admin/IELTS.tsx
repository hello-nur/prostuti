import { Link, router, useForm, usePage } from '@inertiajs/react';
import { useState } from 'react';
import AdminLayout from '@/layouts/AdminLayout';

interface Part {
    subject_id: number;
    chapter_id: number;
    slug: string;
    number: number;
    name: string;
    published: number;
    waiting: number;
    type: 'writing' | 'speaking';
}

interface Limits {
    ielts_per_day: number;
    speaking_per_day: number;
    speaking_seconds: number;
    transcribe_model: string;
    ielts_for_all: boolean;
}

interface Use {
    total: number;
    failed: number;
}

interface Props {
    parts: Part[];
    limits: Limits;
    uses: { writing: Use; speaking: Use };
    group: { name_en: string; active: boolean; gaps: number } | null;
    ai: { on: boolean; speech: boolean };
    can: { add: boolean; load: boolean; limits: boolean; settings: boolean };
}

const skills = [
    { type: 'writing', title: 'Writing · রাইটিং', page: '/ielts/writing', used: 'answers scored' },
    { type: 'speaking', title: 'Speaking · স্পিকিং', page: '/ielts/speaking', used: 'tests taken' },
] as const;

export default function AdminIELTS({ parts, limits, uses, group, ai, can }: Props) {
    const [loading, setLoading] = useState(false);
    const errors = usePage<{ errors: Record<string, string> }>().props.errors;
    const empty = parts.length === 0 || parts.some((p) => p.published === 0);

    return (
        <AdminLayout title="IELTS practice">
            <h1 className="text-2xl font-bold">IELTS practice · আইইএলটিএস অনুশীলন</h1>
            <p className="mt-1 text-sm text-mute">
                Students write or speak an answer and the AI estimates their band. Here you add the questions, set the
                daily limits and choose who sees IELTS in the menu.
            </p>

            <ul className="card mt-5 divide-y divide-line text-sm">
                <Check ok={!empty}>
                    {empty
                        ? 'Some parts have no published question yet, so students see “coming soon”.'
                        : 'Every part has questions: students can practise.'}
                </Check>
                <Check ok={ai.on}>
                    {ai.on ? 'The AI can score answers.' : 'The AI is off, so IELTS is hidden from the student menu.'}
                    {!ai.on && can.settings && <SettingsLink />}
                </Check>
                <Check ok={ai.speech}>
                    {ai.speech
                        ? 'Speech-to-text for Speaking is ready (Groq key set).'
                        : 'Speaking needs a Groq key to turn speech into text.'}
                    {!ai.speech && can.settings && <SettingsLink />}
                </Check>
            </ul>

            {empty && (
                <section className="card mt-5 border-l-4 border-l-warn p-5 text-sm">
                    <h2 className="font-semibold">Start with ready questions · তৈরি প্রশ্ন দিয়ে শুরু করুন</h2>
                    <p className="mt-1 text-mute">
                        Adds 5 Writing tasks and 14 Speaking questions, published at once. You can edit or hide them
                        later, and pressing it twice adds nothing twice.
                    </p>
                    {can.load ? (
                        <button
                            type="button"
                            className="btn-pri mt-3"
                            disabled={loading}
                            onClick={() =>
                                router.post(
                                    '/admin/ielts/starters',
                                    {},
                                    {
                                        preserveScroll: true,
                                        onStart: () => setLoading(true),
                                        onFinish: () => setLoading(false),
                                    },
                                )
                            }
                        >
                            {loading ? 'Adding…' : 'Add the starter questions'}
                        </button>
                    ) : (
                        <p className="mt-2 text-warn">Someone who may publish questions has to do this.</p>
                    )}
                    {Object.values(errors).map((e) => (
                        <p key={e} className="mt-2 text-bad">
                            {e}
                        </p>
                    ))}
                </section>
            )}

            {skills.map((s) => (
                <section key={s.type} className="mt-7">
                    <div className="flex flex-wrap items-baseline justify-between gap-2">
                        <h2 className="text-lg font-semibold">{s.title}</h2>
                        <p className="text-xs text-mute">
                            Last 7 days: {uses[s.type].total} {s.used}, {uses[s.type].failed} failed ·{' '}
                            <Link href={s.page} className="text-pri hover:underline">
                                Open the student page
                            </Link>
                        </p>
                    </div>
                    <div className="mt-2 grid gap-3 md:grid-cols-3">
                        {parts
                            .filter((p) => p.type === s.type)
                            .map((p) => (
                                <PartCard key={p.chapter_id} part={p} canAdd={can.add} />
                            ))}
                    </div>
                </section>
            ))}

            {can.limits && <LimitsForm limits={limits} />}

            {group && (
                <section className="card mt-7 p-5 text-sm">
                    <h2 className="font-semibold">IELTS as a study group</h2>
                    <p className="mt-1 text-mute">
                        {group.active
                            ? `${group.name_en} is open: students can pick it as their class.`
                            : `${group.name_en} is hidden from the class list: ${group.gaps} chapters, mostly Reading and Listening, are below the question target. Writing and Speaking practice works without it.`}{' '}
                        <Link href="/admin/coverage" className="text-pri hover:underline">
                            Open or hide it in Questions per chapter
                        </Link>
                    </p>
                </section>
            )}
        </AdminLayout>
    );
}

function Check({ ok, children }: { ok: boolean; children: React.ReactNode }) {
    return (
        <li className="flex items-start gap-3 p-3">
            <span className={ok ? 'text-ok' : 'text-warn'} aria-hidden="true">
                {ok ? '✓' : '!'}
            </span>
            <span>{children}</span>
        </li>
    );
}

function SettingsLink() {
    return (
        <>
            {' '}
            <Link href="/admin/settings?section=ai" className="text-pri hover:underline">
                Open Settings
            </Link>
        </>
    );
}

function PartCard({ part, canAdd }: { part: Part; canAdd: boolean }) {
    const where = `subject_id=${part.subject_id}&chapter_id=${part.chapter_id}&type=${part.type}`;

    return (
        <div className={`card p-4 text-sm ${part.published === 0 ? 'border-warn' : ''}`}>
            <p className="font-medium">{part.name}</p>
            <p className="mt-1 text-2xl font-bold">{part.published}</p>
            <p className="text-xs text-mute">
                published{part.waiting > 0 && ` · ${part.waiting} drafts or waiting for review`}
            </p>
            <div className="mt-3 flex flex-wrap gap-3">
                {canAdd && (
                    <Link href={`/admin/questions/create?${where}`} className="font-medium text-pri hover:underline">
                        Add a question
                    </Link>
                )}
                <Link href={`/admin/questions?${where}`} className="text-pri hover:underline">
                    See and edit
                </Link>
            </div>
        </div>
    );
}

function LimitsForm({ limits }: { limits: Limits }) {
    const form = useForm<Limits>(limits);
    const number = (key: 'ielts_per_day' | 'speaking_per_day' | 'speaking_seconds', label: string) => (
        <label className="block">
            <span className="font-medium">{label}</span>
            <input
                type="number"
                className="field mt-1"
                value={form.data[key]}
                onChange={(e) => form.setData(key, Number(e.target.value))}
            />
            {form.errors[key] && <span className="text-xs text-bad">{form.errors[key]}</span>}
        </label>
    );

    return (
        <form
            className="card mt-7 grid gap-4 p-5 text-sm sm:grid-cols-2"
            onSubmit={(e) => {
                e.preventDefault();
                form.put('/admin/ielts', { preserveScroll: true });
            }}
        >
            <h2 className="text-lg font-semibold sm:col-span-2">Limits and menu · সীমা ও মেনু</h2>
            <label className="flex items-start gap-2 sm:col-span-2">
                <input
                    type="checkbox"
                    className="mt-1"
                    checked={form.data.ielts_for_all}
                    onChange={(e) => form.setData('ielts_for_all', e.target.checked)}
                />
                <span>
                    <span className="font-medium">Show IELTS in the menu of every student from SSC up</span>
                    <span className="block text-xs text-mute">
                        Off: only students whose group is IELTS see it. Class 1 to 8 and madrasah groups never do.
                    </span>
                </span>
            </label>
            <p className="text-xs text-mute sm:col-span-2">
                Daily limits count only for students who use the site's key; 0 turns the feature off for everyone.
            </p>
            {number('ielts_per_day', 'Writing answers scored per student a day (0 = off)')}
            {number('speaking_per_day', 'Speaking tests per student a day (0 = off)')}
            {number('speaking_seconds', 'Longest Speaking recording, in seconds (30 to 180)')}
            <label className="block">
                <span className="font-medium">Speech-to-text model (Groq)</span>
                <input
                    className="field mt-1"
                    value={form.data.transcribe_model}
                    onChange={(e) => form.setData('transcribe_model', e.target.value)}
                />
                {form.errors.transcribe_model && (
                    <span className="text-xs text-bad">{form.errors.transcribe_model}</span>
                )}
            </label>
            <div className="sm:col-span-2">
                <button className="btn-pri" disabled={form.processing}>
                    Save
                </button>
            </div>
        </form>
    );
}
