import { Link, router, useForm, usePage } from '@inertiajs/react';
import { usePages } from '@/components/Pager';
import { useEffect, useState } from 'react';
import MathText from '@/components/MathText';
import AdminLayout from '@/layouts/AdminLayout';
import type { ChapterChoice, SubjectChoice } from '@/types';
import type { Duplicate } from '@/types/admin';

interface Parsed {
    number: number;
    stem: string;
    options: string[];
    correct: number;
    explanation: string;
    problems: string[];
    duplicates: Duplicate[];
}

interface Item extends Parsed {
    /** 0 is the chapter chosen for the whole import. */
    chapter_id: number;
    merge_into: number;
}

const letters = ['A', 'B', 'C', 'D'];

export default function PaperImport({
    subjects,
    chapters,
    boards,
    exams,
    paper,
}: {
    /** The recorded paper the questions go on, when staff came from its page. */
    paper: { id: number; name: string; subject_id: number | null } | null;
    subjects: SubjectChoice[];
    chapters: ChapterChoice[];
    boards: string[];
    exams: string[];
}) {
    const { flash } = usePage();
    const form = useForm<{
        subject_id: number | '';
        chapter_id: number | '';
        exam: string;
        board: string;
        year: number | '';
        institution: string;
        unit: string;
        text: string;
        pdf: File | null;
    }>({
        subject_id: paper?.subject_id ?? '',
        chapter_id: '',
        exam: 'SSC',
        board: '',
        year: '',
        institution: '',
        unit: '',
        text: '',
        pdf: null,
    });
    const { data, setData, errors } = form;
    const [items, setItems] = useState<Item[]>([]);
    const { shown, start, pager } = usePages(items, 20);
    const [saveErrors, setSaveErrors] = useState<Record<string, string>>({});
    const [saving, setSaving] = useState(false);

    useEffect(() => {
        if (Array.isArray(flash.paper)) {
            setItems(
                (flash.paper as Parsed[]).map((p) => ({
                    ...p,
                    chapter_id: 0,
                    merge_into: 0,
                })),
            );
        }
    }, [flash.paper]);

    const chapterList = chapters.filter((c) => c.subject_id === data.subject_id);
    const update = (i: number, change: Partial<Item>) =>
        setItems(items.map((it, j) => (j === i ? { ...it, ...change } : it)));

    const read = () =>
        form.post('/admin/paper-previews', {
            forceFormData: !!data.pdf,
            preserveScroll: true,
            preserveState: true,
        });

    const save = () => {
        setSaving(true);
        router.post(
            '/admin/paper-imports',
            {
                chapter_id: data.chapter_id,
                paper_id: paper?.id ?? 0,
                source: {
                    exam: data.exam,
                    board: data.board,
                    year: data.year === '' ? 0 : data.year,
                    institution: data.institution,
                    unit: data.unit,
                },
                items: items.map((it) => ({
                    number: it.number,
                    chapter_id: it.chapter_id,
                    stem: it.stem,
                    options: it.options,
                    correct: it.correct,
                    explanation: it.explanation,
                    merge_into: it.merge_into,
                })),
            },
            { onError: (e) => setSaveErrors(e), onFinish: () => setSaving(false) },
        );
    };

    const unanswered = items.filter((it) => it.merge_into === 0 && it.correct < 0).length;

    return (
        <AdminLayout title="Import a past paper">
            {paper && (
                <Link href={`/admin/question-papers/${paper.id}`} className="text-sm text-mute hover:text-ink">
                    ← {paper.name}
                </Link>
            )}
            <h1 className="text-2xl font-bold">
                {paper ? `MCQs of ${paper.name}` : 'Import a past paper · পুরনো প্রশ্ন আমদানি'}
            </h1>
            <p className="mt-1 max-w-2xl text-sm text-mute">
                Paste the text of a board, admission or BCS paper, or upload a PDF that has text (not a scan). Each
                question should start with its number, like “1.” or “১।”, and its options with (a) or (ক). Answers can
                follow each question (“Ans: b”, “উত্তর: খ”) or come in an answer key at the end. You check every question
                before anything is saved, and saved questions go to the review queue.
                {paper && ' Each one keeps its number on the paper.'}
            </p>
            {!paper && (
                <p className="mt-2 max-w-2xl text-sm text-mute">
                    To let students open the whole paper, add it in{' '}
                    <Link href="/admin/question-papers" className="text-pri hover:underline">
                        Past papers
                    </Link>{' '}
                    first and import from its page.
                </p>
            )}

            <form
                className="card mt-4 grid gap-4 p-4 sm:grid-cols-2"
                onSubmit={(e) => {
                    e.preventDefault();
                    read();
                }}
            >
                <label className="text-sm">
                    Subject
                    <select
                        className="field mt-1"
                        value={data.subject_id}
                        disabled={paper?.subject_id != null}
                        onChange={(e) => {
                            setData((d) => ({
                                ...d,
                                subject_id: Number(e.target.value),
                                chapter_id: '',
                            }));
                        }}
                    >
                        <option value="">Choose…</option>
                        {subjects.map((s) => (
                            <option key={s.id} value={s.id}>
                                {s.name_en} · {s.name_bn}
                            </option>
                        ))}
                    </select>
                </label>
                <label className="text-sm">
                    {paper ? 'Chapter (you can change it for each question below)' : 'Chapter'}
                    <select
                        className="field mt-1"
                        value={data.chapter_id}
                        onChange={(e) => setData('chapter_id', Number(e.target.value))}
                    >
                        <option value="">Choose…</option>
                        {chapterList.map((c) => (
                            <option key={c.id} value={c.id}>
                                {c.number}. {c.name}
                            </option>
                        ))}
                    </select>
                    {errors.chapter_id && <span className="text-bad">{errors.chapter_id}</span>}
                </label>
                {!paper && (
                    <>
                        <label className="text-sm">
                            Exam
                            <select
                                className="field mt-1"
                                value={data.exam}
                                onChange={(e) => setData('exam', e.target.value)}
                            >
                                {exams.map((x) => (
                                    <option key={x}>{x}</option>
                                ))}
                            </select>
                        </label>
                        <label className="text-sm">
                            Board
                            <select
                                className="field mt-1"
                                value={data.board}
                                onChange={(e) => setData('board', e.target.value)}
                            >
                                <option value="">None</option>
                                {boards.map((b) => (
                                    <option key={b}>{b}</option>
                                ))}
                            </select>
                        </label>
                        <label className="text-sm">
                            Year
                            <input
                                type="number"
                                className="field mt-1"
                                value={data.year}
                                min={1990}
                                max={2100}
                                onChange={(e) => setData('year', e.target.value === '' ? '' : Number(e.target.value))}
                            />
                        </label>
                        <div className="grid grid-cols-2 gap-2">
                            <label className="text-sm">
                                Institution
                                <input
                                    className="field mt-1"
                                    placeholder="DU, BUET, PSC…"
                                    value={data.institution}
                                    onChange={(e) => setData('institution', e.target.value)}
                                />
                            </label>
                            <label className="text-sm">
                                Unit
                                <input
                                    className="field mt-1"
                                    placeholder="A, Ka…"
                                    value={data.unit}
                                    onChange={(e) => setData('unit', e.target.value)}
                                />
                            </label>
                        </div>
                    </>
                )}
                <label className="text-sm sm:col-span-2">
                    Paper text
                    <textarea
                        className="field mt-1 font-mono"
                        rows={10}
                        value={data.text}
                        placeholder={
                            '1. What is the SI unit of force?\n(a) Joule (b) Newton (c) Watt (d) Pascal\nAns: b'
                        }
                        onChange={(e) => setData('text', e.target.value)}
                    />
                    {errors.text && <span className="text-bad">{errors.text}</span>}
                </label>
                <label className="text-sm sm:col-span-2">
                    …or a PDF with text
                    <input
                        type="file"
                        accept="application/pdf"
                        className="field mt-1"
                        onChange={(e) => setData('pdf', e.target.files?.[0] ?? null)}
                    />
                    {errors.pdf && <span className="text-bad">{errors.pdf}</span>}
                </label>
                <div className="sm:col-span-2">
                    <button className="btn-pri" disabled={form.processing || !data.chapter_id}>
                        {form.processing ? 'Reading…' : 'Read questions'}
                    </button>
                </div>
            </form>

            {items.length > 0 && (
                <section className="mt-6 space-y-3" data-list>
                    <div className="flex flex-wrap items-center justify-between gap-3">
                        <h2 className="text-lg font-semibold">Check {items.length} questions · যাচাই করুন</h2>
                        <button className="btn-pri" type="button" disabled={saving || unanswered > 0} onClick={save}>
                            {unanswered > 0 ? `Pick answers for ${unanswered} questions` : 'Send to review queue'}
                        </button>
                    </div>
                    {Object.values(saveErrors).map((e) => (
                        <p key={e} className="text-sm text-bad">
                            {e}
                        </p>
                    ))}
                    {shown.map((it, k) => {
                        const i = start + k;
                        return (
                            <div key={i} className={`card space-y-2 p-4 ${it.problems.length ? 'border-warn' : ''}`}>
                                <div className="flex items-center justify-between gap-2 text-xs text-mute">
                                    <span className="flex flex-wrap items-center gap-2">
                                        {paper ? (
                                            <label className="flex items-center gap-1">
                                                MCQ
                                                <input
                                                    type="number"
                                                    min={1}
                                                    className="field w-20 py-1"
                                                    value={it.number}
                                                    onChange={(e) => update(i, { number: Number(e.target.value) })}
                                                />
                                            </label>
                                        ) : (
                                            `Question ${it.number}`
                                        )}
                                        {it.merge_into === 0 && (
                                            <ChapterSelect
                                                value={it.chapter_id}
                                                subjects={
                                                    paper && paper.subject_id === null
                                                        ? subjects
                                                        : subjects.filter((s) => s.id === data.subject_id)
                                                }
                                                chapters={chapters}
                                                same={chapterList.find((c) => c.id === data.chapter_id)?.name}
                                                onChange={(chapter_id) => update(i, { chapter_id })}
                                            />
                                        )}
                                    </span>
                                    <button
                                        type="button"
                                        className="text-bad hover:underline"
                                        onClick={() => setItems(items.filter((_, j) => j !== i))}
                                    >
                                        Remove
                                    </button>
                                </div>
                                {it.problems.map((p) => (
                                    <p key={p} className="text-xs text-warn">
                                        {p}
                                    </p>
                                ))}
                                {it.duplicates.length > 0 && (
                                    <div className="rounded-lg bg-warn-soft/40 p-2 text-sm">
                                        <p className="text-xs font-semibold text-warn">Already in this chapter?</p>
                                        {it.duplicates.map((d) => (
                                            <label key={d.id} className="mt-1 flex items-start gap-2">
                                                <input
                                                    type="checkbox"
                                                    checked={it.merge_into === d.id}
                                                    onChange={(e) =>
                                                        update(i, { merge_into: e.target.checked ? d.id : 0 })
                                                    }
                                                />
                                                <span>
                                                    Same as #{d.id} ({Math.round(d.score * 100)}% alike): add this paper
                                                    to it instead · <MathText text={d.stem} />
                                                </span>
                                            </label>
                                        ))}
                                    </div>
                                )}
                                {it.merge_into === 0 && (
                                    <>
                                        <textarea
                                            className="field"
                                            rows={2}
                                            value={it.stem}
                                            aria-label="Question"
                                            onChange={(e) => update(i, { stem: e.target.value })}
                                        />
                                        <div className="grid gap-2 sm:grid-cols-2">
                                            {it.options.map((o, k) => (
                                                <label key={k} className="flex items-center gap-2 text-sm">
                                                    <input
                                                        type="radio"
                                                        name={`correct-${i}`}
                                                        checked={it.correct === k}
                                                        aria-label={`Option ${letters[k]} is correct`}
                                                        onChange={() => update(i, { correct: k })}
                                                    />
                                                    <span className="w-4 font-semibold">{letters[k]}</span>
                                                    <input
                                                        className="field"
                                                        value={o}
                                                        onChange={(e) =>
                                                            update(i, {
                                                                options: it.options.map((x, m) =>
                                                                    m === k ? e.target.value : x,
                                                                ),
                                                            })
                                                        }
                                                    />
                                                </label>
                                            ))}
                                        </div>
                                        <input
                                            className="field"
                                            placeholder="Explanation (optional)"
                                            value={it.explanation}
                                            onChange={(e) => update(i, { explanation: e.target.value })}
                                        />
                                    </>
                                )}
                            </div>
                        );
                    })}
                    {pager}
                </section>
            )}
        </AdminLayout>
    );
}

/** ChapterSelect moves one question to its own chapter; papers across subjects list every subject's chapters. */
function ChapterSelect({
    value,
    subjects,
    chapters,
    same,
    onChange,
}: {
    value: number;
    subjects: SubjectChoice[];
    chapters: ChapterChoice[];
    same?: string;
    onChange: (id: number) => void;
}) {
    return (
        <select
            className="field w-56 max-w-full py-1"
            aria-label="Chapter of this question"
            value={value}
            onChange={(e) => onChange(Number(e.target.value))}
        >
            <option value={0}>{same ?? 'Chapter chosen above'}</option>
            {subjects.map((s) => (
                <optgroup key={s.id} label={s.name_en}>
                    {chapters
                        .filter((c) => c.subject_id === s.id)
                        .map((c) => (
                            <option key={c.id} value={c.id}>
                                {c.number}. {c.name}
                            </option>
                        ))}
                </optgroup>
            ))}
        </select>
    );
}
