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
}

const tone: Record<State, string> = {
    published: 'bg-ok-soft text-ok',
    draft: 'bg-warn-soft text-warn',
    '': 'bg-line text-mute',
};

/** Every chapter with the state of its reading text, so staff see what is still missing. */
export default function Index({ subjects, chapters }: { subjects: Subject[]; chapters: Row[] }) {
    const [search, setSearch] = useState('');
    const [open, setOpen] = useState<number | null>(null);
    const rows = (id: number) => chapters.filter((c) => c.subject_id === id);
    const ready = (list: Row[], v: 'bn' | 'en') => list.filter((c) => c[v] === 'published').length;
    const wanted = search.trim().toLowerCase();
    const shown = subjects.filter((s) => `${s.name_en} ${s.name_bn} ${s.slug}`.toLowerCase().includes(wanted));
    const books = subjects.filter((s) => s.book_bn || s.book_en).length;

    return (
        <AdminLayout title="Reading">
            <h1 className="text-2xl font-bold">Reading · পড়ার অধ্যায়</h1>
            <p className="mt-1 text-sm text-mute">
                The chapters students open with the Read button. A chapter without a text has no Read button. Full
                textbooks are apart, in the Books menu: set their addresses in Syllabus and show or hide the menu in
                Student portal.
            </p>
            <p className="mt-3 text-sm">
                Written: <b>{ready(chapters, 'bn')}</b> in Bangla and <b>{ready(chapters, 'en')}</b> in English, of{' '}
                {chapters.length} chapters. <b>{books}</b> of {subjects.length} subjects have a textbook address.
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
                                    Bangla {ready(list, 'bn')}/{list.length} · English {ready(list, 'en')}/{list.length}
                                </span>
                                <span
                                    className={`chip ${s.book_bn || s.book_en ? 'bg-ok-soft text-ok' : 'bg-line text-mute'}`}
                                >
                                    {s.book_bn || s.book_en ? 'Textbook linked' : 'No textbook'}
                                </span>
                            </button>
                            {open === s.id && (
                                <ul className="space-y-1 bg-bg/60 px-3 pb-3">
                                    {list.map((c) => (
                                        <li key={c.id}>
                                            <Link
                                                href={`/admin/chapters/${c.id}/reading`}
                                                className="flex flex-wrap items-center gap-2 rounded-lg bg-card p-2.5 text-sm ring-1 ring-line hover:ring-pri/60"
                                            >
                                                <span className="min-w-40 flex-1">
                                                    {c.number}. {c.name}
                                                </span>
                                                <span className={`chip ${tone[c.bn]}`}>
                                                    Bangla: {c.bn || 'missing'}
                                                </span>
                                                <span className={`chip ${tone[c.en]}`}>
                                                    English: {c.en || 'missing'}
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
