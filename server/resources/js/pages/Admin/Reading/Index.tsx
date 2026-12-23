import { Link } from '@inertiajs/react';
import { useState } from 'react';
import AdminLayout from '@/layouts/AdminLayout';
import type { Subject } from '@/types';

type State = 'published' | 'draft' | '';

interface Row {
    id: number;
    subject_id: number;
    number: number;
    name: string;
    bn: State;
    en: State;
    bn_pages: boolean;
    en_pages: boolean;
}

const tone: Record<State, string> = {
    published: 'bg-ok-soft text-ok',
    draft: 'bg-warn-soft text-warn',
    '': 'bg-line text-mute',
};

/** Every chapter with its textbook pages and reading text, so staff see what is still missing. */
export default function Index({ subjects, chapters }: { subjects: Subject[]; chapters: Row[] }) {
    const [search, setSearch] = useState('');
    const [open, setOpen] = useState<number | null>(null);
    const rows = (id: number) => chapters.filter((c) => c.subject_id === id);
    const ready = (list: Row[], v: 'bn' | 'en') => list.filter((c) => c[v] === 'published').length;
    const paged = (list: Row[], v: 'bn' | 'en') => list.filter((c) => c[`${v}_pages`]).length;
    const wanted = search.trim().toLowerCase();
    const shown = subjects.filter((s) => `${s.name_en} ${s.name_bn} ${s.slug}`.toLowerCase().includes(wanted));
    const books = subjects.filter((s) => s.book_bn || s.book_en).length;

    return (
        <AdminLayout title="Reading">
            <h1 className="text-2xl font-bold">Reading · পড়ার অধ্যায়</h1>
            <p className="mt-1 text-sm text-mute">
                Read opens the chapter&apos;s own pages of the NCTB textbook. Open a subject and press Textbook pages to
                enter or correct them. A chapter without pages opens our own text when it has one, and has no Read
                button otherwise. Set the textbooks&apos; addresses in Syllabus.
            </p>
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
                                        <span className="text-sm text-mute">
                                            Our own texts: Bangla {ready(list, 'bn')}, English {ready(list, 'en')}.
                                            Press a chapter to edit its text.
                                        </span>
                                    </li>
                                    {list.map((c) => (
                                        <li key={c.id}>
                                            <Link
                                                href={`/admin/chapters/${c.id}/reading`}
                                                className="flex flex-wrap items-center gap-2 rounded-lg bg-card p-2.5 text-sm ring-1 ring-line hover:ring-pri/60"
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
                                                    Bangla text: {c.bn || 'none'}
                                                </span>
                                                <span className={`chip ${tone[c.en]}`}>
                                                    English text: {c.en || 'none'}
                                                </span>
                                            </Link>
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
