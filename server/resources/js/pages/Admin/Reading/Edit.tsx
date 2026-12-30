import { Link, useForm } from '@inertiajs/react';
import { useMemo, useState } from 'react';
import BookPaper, { BookFont } from '@/components/BookPaper';
import AdminLayout from '@/layouts/AdminLayout';
import { bookLessons } from '@/lib/bookText';
import type { Chapter, Subject } from '@/types';

type Version = 'bn' | 'en';

interface Text {
    version: Version;
    body: string;
    published: boolean;
    /** Written by the AI and not saved by a person yet. */
    by_ai: boolean;
}

export default function Edit({
    chapter,
    texts,
    files,
    max,
}: {
    chapter: Chapter & { subject: Subject };
    texts: Text[];
    /** The chapter's text in the project's files, "" when it has none. */
    files: Record<Version, string>;
    max: number;
}) {
    const [version, setVersion] = useState<Version>('bn');

    return (
        <AdminLayout title="Chapter text">
            <BookFont />
            <Link href="/admin/reading" className="text-sm text-pri hover:underline">
                ← Reading
            </Link>
            <h1 className="mt-2 text-2xl font-bold">Chapter text · অধ্যায়ের লেখা</h1>
            <p className="mt-1 text-sm text-mute">
                {chapter.subject.name_en} · Chapter {chapter.number}: {chapter.name}. Follow the textbook&apos;s order
                of topics, but write in your own words: the text and pictures of NCTB books belong to NCTB.
            </p>
            <div className="mt-4 flex gap-1 rounded-xl bg-line/60 p-1 sm:max-w-sm" role="tablist">
                {(['bn', 'en'] as const).map((v) => (
                    <button
                        key={v}
                        type="button"
                        role="tab"
                        aria-selected={version === v}
                        onClick={() => setVersion(v)}
                        className={`flex-1 rounded-lg px-3 py-1.5 text-sm font-semibold ${version === v ? 'bg-card text-pri shadow-sm' : 'text-mute'}`}
                    >
                        {v === 'bn' ? 'Bangla version' : 'English version'}
                    </button>
                ))}
            </div>
            {(['bn', 'en'] as const).map((v) => (
                <div key={v} hidden={version !== v}>
                    <Editor
                        chapter={chapter}
                        version={v}
                        text={texts.find((x) => x.version === v)}
                        file={files[v]}
                        max={max}
                    />
                </div>
            ))}
        </AdminLayout>
    );
}

/** Saves the text as the file that the project keeps this chapter in, such as 12.bn.md. */
function download(name: string, body: string) {
    const link = document.createElement('a');
    link.href = URL.createObjectURL(new Blob([`${body.trim()}\n`], { type: 'text/markdown' }));
    link.download = name;
    link.click();
    URL.revokeObjectURL(link.href);
}

function Editor({
    chapter,
    version,
    text,
    file,
    max,
}: {
    chapter: Chapter & { subject: Subject };
    version: Version;
    text?: Text;
    file: string;
    max: number;
}) {
    const form = useForm({ version, body: text?.body ?? '', published: text?.published ?? true });
    const lessons = useMemo(() => bookLessons(form.data.body), [form.data.body]);
    const [at, setAt] = useState(0);
    const page = Math.min(at, Math.max(0, lessons.length - 1));
    const name = (version === 'bn' ? chapter.name_bn : chapter.name_en) ?? chapter.name;

    const fileName = `${chapter.number}.${version}.md`;

    return (
        <div className="mt-4 grid gap-6 xl:grid-cols-2">
            {file && text && file !== text.body && (
                <div className="rounded-lg bg-warn-soft px-4 py-3 text-sm text-warn xl:col-span-2">
                    <p>
                        This text was changed here, so it is not the same as the one in the project files. An update of
                        the site does not replace it. To use the project&apos;s text, put it in the box, check it and
                        save.
                    </p>
                    <button
                        type="button"
                        className="btn-soft mt-2 py-1"
                        disabled={form.data.body === file}
                        onClick={() => form.setData('body', file)}
                    >
                        Put the project&apos;s text in the box
                    </button>
                </div>
            )}
            {text?.by_ai && (
                <p className="rounded-lg bg-warn-soft px-4 py-3 text-sm text-warn xl:col-span-2">
                    The AI wrote this draft. Compare its facts, numbers and pictures with the textbook, correct what is
                    wrong, then tick “Students can read it” and save.
                </p>
            )}
            <form
                className="card p-4 text-sm"
                onSubmit={(e) => {
                    e.preventDefault();
                    form.put(`/admin/chapters/${chapter.id}/reading`, { preserveScroll: true, preserveState: true });
                }}
            >
                <label className="block">
                    <span className="font-medium">Text</span>
                    <textarea
                        className="field mt-2 h-[32rem] font-mono"
                        lang={version}
                        value={form.data.body}
                        onChange={(e) => form.setData('body', e.target.value)}
                    />
                </label>
                <p className={`mt-1 text-xs ${form.data.body.length > max ? 'text-bad' : 'text-mute'}`}>
                    {form.data.body.length} / {max} characters · {lessons.length} parts
                </p>
                {form.errors.body && <p className="mt-1 text-bad">{form.errors.body}</p>}
                <div className="mt-3 flex flex-wrap items-center gap-4">
                    <label className="flex items-center gap-2">
                        <input
                            type="checkbox"
                            checked={form.data.published}
                            onChange={(e) => form.setData('published', e.target.checked)}
                        />
                        Students can read it
                    </label>
                    <button className="btn-pri" disabled={form.processing || !form.isDirty}>
                        Save {version === 'bn' ? 'Bangla' : 'English'} text
                    </button>
                    {form.data.body.trim() && (
                        <button type="button" className="btn-soft" onClick={() => download(fileName, form.data.body)}>
                            Download as a file
                        </button>
                    )}
                </div>
                <details className="mt-4 text-mute">
                    <summary className="cursor-pointer font-medium">How to write a chapter</summary>
                    <ul className="mt-2 list-disc space-y-1 pl-5">
                        <li>The lines before the first “## ” are the chapter&apos;s opening.</li>
                        <li>“## Name” starts a lesson, which students read on a page of its own.</li>
                        <li>“### Name” is a small heading. “- ” makes a bullet and “1. ” a numbered list.</li>
                        <li>Wrap words in ** for bold and in * for italic, as in *Oryza sativa*.</li>
                        <li>Start lines with “&gt; ” for a coloured box, such as an activity.</li>
                        <li>Write a table with | between the cells and a line of | --- | under the first row.</li>
                        <li>
                            A picture is ![what it shows](address), from this site or an https address. Use your own
                            drawings or free ones.
                        </li>
                        <li>
                            An activity goes beside the idea it explains, between a line of ```steps, ```try, ```slider
                            or ```tap and a line of ```. Each “# Name” in it starts a part, followed by its text and its
                            picture: a picture line or an &lt;svg&gt; drawing. The first lines, before any “# ”, are its
                            question and its first picture.
                        </li>
                        <li>```steps shows a tab for each step of a process.</li>
                        <li>```try lets students choose: each part is a choice and shows what comes of it.</li>
                        <li>
                            ```slider needs a line such as “range: 0 14 1 days” (from, to, step, unit). “# 5 | Name” is
                            what students read from 5 on. In its drawing, {'{10..200}'} moves from 10 to 200 with the
                            slider.
                        </li>
                        <li>
                            ```tap puts places to tap on its picture: “# 50 20 | Name” is 50% from the left and 20% from
                            the top.
                        </li>
                        <li>Maths goes between dollar signs, as in $v = u + at$.</li>
                        <li>Save an empty text to remove this version.</li>
                        <li>
                            To change it in a code editor, download it and put the file in
                            server/database/seeders/data/reading/{chapter.subject.slug}/. The guide is
                            docs/writing-lessons.md.
                        </li>
                    </ul>
                </details>
            </form>
            <div>
                <div className="mb-2 flex items-center justify-between text-sm">
                    <span className="font-medium">How students see it</span>
                    <span className="flex gap-2">
                        <button
                            type="button"
                            className="btn-soft py-1"
                            aria-label="Lesson before"
                            disabled={page === 0}
                            onClick={() => setAt(page - 1)}
                        >
                            ←
                        </button>
                        <button
                            type="button"
                            className="btn-soft py-1"
                            aria-label="Lesson after"
                            disabled={page + 1 >= lessons.length}
                            onClick={() => setAt(page + 1)}
                        >
                            →
                        </button>
                    </span>
                </div>
                {lessons[page] ? (
                    <div
                        className="rounded-lg shadow ring-1 ring-line"
                        style={{ fontFamily: "'Noto Serif', 'Noto Serif Bengali', serif", lineHeight: 1.75 }}
                    >
                        <BookPaper key={page} lesson={lessons[page]} head={`${chapter.number} · ${name}`} />
                    </div>
                ) : (
                    <p className="card p-6 text-center text-mute">Nothing written yet.</p>
                )}
            </div>
        </div>
    );
}
