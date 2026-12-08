import { router, useForm } from '@inertiajs/react';
import { useState } from 'react';
import AdminLayout from '@/layouts/AdminLayout';
import type { Chapter, Level, Subject } from '@/types';

type SubjectWithChapters = Subject & { chapters: Chapter[] };

export default function Syllabus({ levels, subjects }: { levels: Level[]; subjects: SubjectWithChapters[] }) {
    const [open, setOpen] = useState<number | null>(null);

    return (
        <AdminLayout title="Syllabus">
            <h1 className="text-2xl font-bold">Syllabus</h1>
            <p className="mt-1 text-sm text-mute">
                {levels.map((l) => `${l.name_en}: ${l.tracks?.length ?? 0} groups`).join(' · ')} · {subjects.length}{' '}
                subjects
            </p>
            <ul className="card mt-4 divide-y divide-line">
                {subjects.map((s) => (
                    <li key={s.id}>
                        <button
                            className="flex w-full items-center gap-3 p-3 text-left"
                            onClick={() => setOpen(open === s.id ? null : s.id)}
                        >
                            <span className="grid size-9 place-items-center rounded-lg bg-pri-soft text-pri">
                                {s.icon}
                            </span>
                            <span className="flex-1">
                                <span className="block font-medium">
                                    {s.name_en} <span className="text-xs text-mute">({s.slug})</span>
                                </span>
                                <span className="text-xs text-mute">
                                    {s.chapters.length} chapters · {s.questions_count ?? 0} questions
                                </span>
                            </span>
                            <span className="text-mute">{open === s.id ? '−' : '+'}</span>
                        </button>
                        {open === s.id && <Chapters subject={s} />}
                    </li>
                ))}
            </ul>
        </AdminLayout>
    );
}

function Chapters({ subject }: { subject: SubjectWithChapters }) {
    const add = useForm({ subject_id: subject.id, name: '' });

    return (
        <div className="space-y-1 bg-bg/60 px-4 pb-4">
            {subject.chapters.map((c) => (
                <ChapterRow key={c.id} chapter={c} />
            ))}
            <form
                className="flex gap-2 pt-2"
                onSubmit={(e) => {
                    e.preventDefault();
                    add.post('/admin/chapters', { preserveScroll: true, onSuccess: () => add.reset('name') });
                }}
            >
                <input
                    className="field"
                    placeholder="New chapter name"
                    value={add.data.name}
                    onChange={(e) => add.setData('name', e.target.value)}
                />
                <button className="btn-pri" disabled={add.processing || !add.data.name}>
                    Add
                </button>
            </form>
        </div>
    );
}

function ChapterRow({ chapter }: { chapter: Chapter }) {
    const [name, setName] = useState(chapter.name);

    return (
        <div className="flex items-center gap-2 text-sm">
            <span className="w-7 text-mute">{chapter.number}</span>
            <input
                className="field py-1.5"
                value={name}
                onChange={(e) => setName(e.target.value)}
                aria-label={`Chapter ${chapter.number} name`}
            />
            <span className="w-16 shrink-0 text-right text-xs text-mute">{chapter.questions_count ?? 0} Q</span>
            <button
                className="btn-soft py-1.5"
                disabled={name === chapter.name || !name}
                onClick={() => router.put(`/admin/chapters/${chapter.id}`, { name }, { preserveScroll: true })}
            >
                Save
            </button>
        </div>
    );
}
