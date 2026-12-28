import { Link, useForm } from '@inertiajs/react';
import { useMemo, useState } from 'react';
import BookPaper, { BookFont } from '@/components/BookPaper';
import AdminLayout from '@/layouts/AdminLayout';
import { bookPages } from '@/lib/bookText';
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
    max,
}: {
    chapter: Chapter & { subject: Subject };
    texts: Text[];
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
                    <Editor chapter={chapter} version={v} text={texts.find((x) => x.version === v)} max={max} />
                </div>
            ))}
        </AdminLayout>
    );
}

function Editor({ chapter, version, text, max }: { chapter: Chapter; version: Version; text?: Text; max: number }) {
    const form = useForm({ version, body: text?.body ?? '', published: text?.published ?? true });
    const pages = useMemo(() => bookPages(form.data.body), [form.data.body]);
    const [at, setAt] = useState(0);
    const page = Math.min(at, Math.max(0, pages.length - 1));
    const name = (version === 'bn' ? chapter.name_bn : chapter.name_en) ?? chapter.name;

    return (
        <div className="mt-4 grid gap-6 xl:grid-cols-2">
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
                    {form.data.body.length} / {max} characters · {pages.length} pages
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
                </div>
                <details className="mt-4 text-mute">
                    <summary className="cursor-pointer font-medium">How to write a chapter</summary>
                    <ul className="mt-2 list-disc space-y-1 pl-5">
                        <li>The lines before the first “## ” are the chapter&apos;s opening page.</li>
                        <li>“## Name” starts a section on a new page. “---” turns the page.</li>
                        <li>“### Name” is a small heading. “- ” makes a bullet and “1. ” a numbered list.</li>
                        <li>Wrap words in ** for bold and in * for italic, as in *Oryza sativa*.</li>
                        <li>Start lines with “&gt; ” for a coloured box, such as an activity.</li>
                        <li>Write a table with | between the cells and a line of | --- | under the first row.</li>
                        <li>
                            A picture is ![what it shows](address), from this site or an https address. Use your own
                            drawings or free ones.
                        </li>
                        <li>
                            For tabs with a moving picture, write ```steps on a line, then for each step “# Name”, its
                            text and its picture (a picture line or an &lt;svg&gt; drawing), and close with ```.
                        </li>
                        <li>Maths goes between dollar signs, as in $v = u + at$.</li>
                        <li>Save an empty text to remove this version.</li>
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
                            aria-label="Page before"
                            disabled={page === 0}
                            onClick={() => setAt(page - 1)}
                        >
                            ←
                        </button>
                        <button
                            type="button"
                            className="btn-soft py-1"
                            aria-label="Page after"
                            disabled={page + 1 >= pages.length}
                            onClick={() => setAt(page + 1)}
                        >
                            →
                        </button>
                    </span>
                </div>
                {pages[page] ? (
                    <div
                        className="rounded-lg shadow ring-1 ring-line"
                        style={{ fontFamily: "'Noto Serif', 'Noto Serif Bengali', serif", lineHeight: 1.75 }}
                    >
                        <BookPaper
                            page={pages[page]}
                            number={String(page + 1)}
                            total={String(pages.length)}
                            head={`${chapter.number} · ${name}`}
                        />
                    </div>
                ) : (
                    <p className="card p-6 text-center text-mute">Nothing written yet.</p>
                )}
            </div>
        </div>
    );
}
