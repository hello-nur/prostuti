import { Link, router, usePage } from '@inertiajs/react';
import { useState } from 'react';
import AdminLayout from '@/layouts/AdminLayout';
import { useLive } from '@/lib/live';
import type { SharedProps, Subject } from '@/types';

type State = 'published' | 'draft' | 'ai' | '';

interface Row {
    id: ID;
    subject_id: ID;
    number: number;
    name: string;
    bn: State;
    en: State;
    bn_pages: boolean;
    en_pages: boolean;
    /** Whether the AI can write its lessons: it has no text yet and its pages are known. */
    can_draft: boolean;
    writing: '' | 'queued' | 'running' | 'done' | 'failed';
    problem: string;
}

const tone: Record<State, string> = {
    published: 'bg-ok-soft text-ok',
    draft: 'bg-warn-soft text-warn',
    ai: 'bg-warn-soft text-warn',
    '': 'bg-line text-mute',
};

const stateName: Record<State, string> = {
    published: 'published',
    draft: 'draft',
    ai: 'AI draft, check it',
    '': 'none',
};

const atWork = (c: Row) => c.writing === 'queued' || c.writing === 'running';

/** Every chapter with its textbook pages and reading text, so staff see what is still missing. */
export default function Index({
    subjects,
    chapters,
    canRead,
}: {
    subjects: Subject[];
    chapters: Row[];
    /** Whether there is a key for the AI that reads textbooks. */
    canRead: boolean;
}) {
    const { errors } = usePage<SharedProps & { errors: Record<string, string> }>().props;
    const [busy, setBusy] = useState(false);
    const write = (path: string) =>
        router.post(
            path,
            {},
            {
                preserveScroll: true,
                preserveState: true,
                onStart: () => setBusy(true),
                onFinish: () => setBusy(false),
            },
        );
    const writing = chapters.filter(atWork).length;
    const unchecked = chapters.filter((c) => c.bn === 'ai' || c.en === 'ai').length;
    useLive(writing > 0, ['chapters']);
    const [search, setSearch] = useState('');
    const [open, setOpen] = useState<ID | null>(null);
    const rows = (id: ID) => chapters.filter((c) => c.subject_id === id);
    const ready = (list: Row[], v: 'bn' | 'en') => list.filter((c) => c[v] === 'published').length;
    const paged = (list: Row[], v: 'bn' | 'en') => list.filter((c) => c[`${v}_pages`]).length;
    const wanted = search.trim().toLowerCase();
    const shown = subjects.filter((s) => `${s.name_en} ${s.name_bn} ${s.slug}`.toLowerCase().includes(wanted));
    const books = subjects.filter((s) => s.book_bn || s.book_en).length;

    return (
        <AdminLayout title="Reading">
            <h1 className="text-2xl font-bold">Reading · পড়ার অধ্যায়</h1>
            <p className="mt-1 text-sm text-mute">
                A chapter opens as our own lessons once its text is published, and as its pages of the NCTB textbook
                until then. Open a subject to set the pages, or to have the AI write drafts from them. Students see a
                draft only after you check and publish it.
            </p>
            {(writing > 0 || unchecked > 0) && (
                <p className="mt-3 rounded-lg bg-warn-soft px-4 py-2 text-sm text-warn" role="status">
                    {writing > 0 && <>The AI is writing {writing === 1 ? '1 chapter' : `${writing} chapters`}. </>}
                    {unchecked > 0 && (
                        <>
                            {unchecked === 1 ? '1 AI draft waits' : `${unchecked} AI drafts wait`} for a person to check
                            and publish.
                        </>
                    )}
                </p>
            )}
            {errors.lessons && <p className="mt-3 text-sm text-bad">{errors.lessons}</p>}
            <p className="mt-3 text-sm">
                Textbook pages are set for <b>{paged(chapters, 'bn')}</b> chapters in Bangla and{' '}
                <b>{paged(chapters, 'en')}</b> in English, of {chapters.length}. <b>{books}</b> of {subjects.length}{' '}
                subjects have a textbook address.{' '}
                <Link href="/admin/textbooks" className="font-semibold text-pri hover:underline">
                    Textbook files on this server
                </Link>
            </p>
            <input
                className="field mt-4 max-w-sm"
                placeholder="Find a subject, such as ssc_bio"
                aria-label="Find a subject"
                value={search}
                onChange={(e) => setSearch(e.target.value)}
            />
            <ul className="card mt-4 divide-y divide-line">
                {shown.map((s) => {
                    const list = rows(s.id);
                    const missing = list.filter((c) => c.can_draft && !atWork(c)).length;
                    return (
                        <li key={s.id}>
                            <button
                                type="button"
                                className="flex w-full flex-wrap items-center gap-x-3 gap-y-1 p-3 text-left"
                                aria-expanded={open === s.id}
                                onClick={() => setOpen(open === s.id ? null : s.id)}
                            >
                                <span className="min-w-48 flex-1 font-medium">
                                    {s.name_en} <span className="text-xs text-mute">({s.slug})</span>
                                </span>
                                <span className="text-sm text-mute">
                                    Pages: Bangla {paged(list, 'bn')}/{list.length} · English {paged(list, 'en')}/
                                    {list.length}
                                </span>
                                <span
                                    className={`chip ${s.book_bn || s.book_en ? 'bg-ok-soft text-ok' : 'bg-line text-mute'}`}
                                >
                                    {s.book_bn || s.book_en ? 'Textbook linked' : 'No textbook'}
                                </span>
                            </button>
                            {open === s.id && (
                                <ul className="space-y-1 bg-bg/60 px-3 pb-3">
                                    <li className="flex flex-wrap items-center gap-3 py-2">
                                        <Link href={`/admin/subjects/${s.id}/pages`} className="btn-pri">
                                            Textbook pages
                                        </Link>
                                        {missing > 0 && (
                                            <button
                                                type="button"
                                                className="btn-soft"
                                                disabled={busy || !canRead}
                                                onClick={() => write(`/admin/subjects/${s.id}/lesson-drafts`)}
                                            >
                                                Write {missing} drafts with AI
                                            </button>
                                        )}
                                        {missing > 0 && !canRead && (
                                            <span className="text-sm text-warn">
                                                This needs a Gemini key in{' '}
                                                <Link href="/admin/ai-services" className="font-semibold underline">
                                                    AI services
                                                </Link>
                                                .
                                            </span>
                                        )}
                                        <span className="text-sm text-mute">
                                            Our own texts: Bangla {ready(list, 'bn')}, English {ready(list, 'en')}.
                                            Press a chapter to edit its text.
                                        </span>
                                    </li>
                                    {list.map((c) => (
                                        <li key={c.id} className="flex flex-wrap items-center gap-2">
                                            <Link
                                                href={`/admin/chapters/${c.id}/reading`}
                                                className="flex min-w-0 flex-1 basis-72 flex-wrap items-center gap-2 rounded-lg bg-card p-2.5 text-sm ring-1 ring-line hover:ring-pri/60"
                                            >
                                                <span className="min-w-40 flex-1">
                                                    {c.number}. {c.name}
                                                </span>
                                                {(['bn', 'en'] as const).map((v) => (
                                                    <span
                                                        key={v}
                                                        className={`chip ${c[`${v}_pages`] ? 'bg-ok-soft text-ok' : 'bg-line text-mute'}`}
                                                    >
                                                        {v === 'bn' ? 'Bangla' : 'English'} book:{' '}
                                                        {c[`${v}_pages`] ? 'pages set' : 'no pages'}
                                                    </span>
                                                ))}
                                                <span className={`chip ${tone[c.bn]}`}>
                                                    Bangla text: {stateName[c.bn]}
                                                </span>
                                                <span className={`chip ${tone[c.en]}`}>
                                                    English text: {stateName[c.en]}
                                                </span>
                                                {c.writing === 'queued' && c.problem && (
                                                    <span className="basis-full text-warn">
                                                        The AI service is busy. It tries again by itself every 10
                                                        minutes.
                                                    </span>
                                                )}
                                                {c.writing === 'failed' && (
                                                    <span className="basis-full text-bad">
                                                        The AI could not write it: {c.problem}
                                                    </span>
                                                )}
                                            </Link>
                                            {atWork(c) ? (
                                                <span className="chip bg-pri-soft text-pri">
                                                    {c.writing === 'running' ? 'AI is writing…' : 'Waiting for AI'}
                                                </span>
                                            ) : (
                                                c.can_draft && (
                                                    <button
                                                        type="button"
                                                        className="btn-soft"
                                                        disabled={busy || !canRead}
                                                        aria-label={`Write a draft of chapter ${c.number} with AI`}
                                                        onClick={() => write(`/admin/chapters/${c.id}/lesson-draft`)}
                                                    >
                                                        Write with AI
                                                    </button>
                                                )
                                            )}
                                        </li>
                                    ))}
                                </ul>
                            )}
                        </li>
                    );
                })}
            </ul>
        </AdminLayout>
    );
}
