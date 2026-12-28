import { siteName } from '@/lib/brand';
import { Link, router, useForm } from '@inertiajs/react';
import { useRef, useState } from 'react';
import DuplicateList from '@/components/DuplicateList';
import OtherVersionFields from '@/components/OtherVersionFields';
import QuestionTypeFields, { blankFor } from '@/components/QuestionTypeFields';
import MathText from '@/components/MathText';
import AdminLayout from '@/layouts/AdminLayout';
import type { ChapterChoice, SubjectChoice, TopicChoice } from '@/types';
import type { AdminQuestion, Duplicate, Report } from '@/types/admin';
import type { QuestionKind } from '@/types/admin';
import { flagText, kindText, reasonText, statusTone } from '@/types/admin';

interface Props {
    question: AdminQuestion | null;
    reports?: Report[] | null;
    duplicates: Duplicate[];
    canReview: boolean;
    subjects: SubjectChoice[];
    chapters: ChapterChoice[];
    topics: TopicChoice[];
    boards: string[];
    exams: string[];
    statuses: string[];
    initialSources: Source[];
    /** What the link to a new question filled in: its type, subject and chapter. */
    start: { type: QuestionKind | ''; subject_id: ID; chapter_id: ID };
}

interface Source {
    exam: string;
    board: string;
    year: number | '';
    institution: string;
    unit: string;
    paper_id: ID | null;
    paper_item: string | null;
}

const letters = ['A', 'B', 'C', 'D'];
const levelNames = ['', 'Very easy', 'Easy', 'Board standard', 'Hard', 'Admission level'];
const mathHelp =
    'Maths: write LaTeX between $…$ (in a line) or $$…$$ (on its own line), such as $x^2$ or $\\frac{a}{b}$. Chemistry: $\\ce{H2SO4}$. LaTeX with a mistake shows as plain text.';
const partLabels = ['ক', 'খ', 'গ', 'ঘ'];
const partHints = ['Knowledge', 'Understanding', 'Application', 'Higher skills'];
const structuredLabels = ['(a)', '(b)', '(c)', '(d)', '(e)', '(f)', '(g)', '(h)'];
const cqParts = () => partLabels.map((_, i) => ({ prompt: '', model_answer: '', marks: i + 1 }));
const mathMarks = [2, 4, 4];
const isWritten = (t: string) => t === 'cq' || t === 'structured';

export default function Edit({
    question,
    reports,
    duplicates,
    canReview,
    subjects,
    chapters,
    topics,
    boards,
    exams,
    statuses,
    initialSources,
    start,
}: Props) {
    const options = question?.options ?? [];
    const correct = options.findIndex((o) => o.is_correct);
    const kind: QuestionKind = question?.type ?? (start.type || 'mcq');
    const fresh = blankFor(kind);
    const form = useForm({
        type: kind,
        subject_id: question?.subject_id ?? start.subject_id,
        chapter_id: question?.chapter_id ?? start.chapter_id,
        topic_id: question?.topic_id ?? '',
        stem: question?.stem ?? '',
        options:
            kind === 'mcq'
                ? options.length === 4
                    ? options.map((o) => o.text)
                    : ['', '', '', '']
                : options.length
                  ? options.map((o) => o.text)
                  : fresh.options,
        correct: correct < 0 ? 0 : correct,
        images: options.length ? options.map((o) => o.image_path ?? '') : fresh.images,
        image_urls: options.length ? options.map((_, i) => question?.option_images?.[i] ?? '') : fresh.image_urls,
        pairs: options.length ? options.map((o) => o.match_text ?? '') : fresh.pairs,
        audio: question?.audio_path ?? '',
        audio_url: question?.audio_url ?? '',
        parts:
            question?.parts?.length || kind === 'structured'
                ? (question?.parts ?? []).map((p) => ({
                      prompt: p.prompt,
                      model_answer: p.model_answer ?? '',
                      marks: p.marks,
                  }))
                : cqParts(),
        sources: question
            ? (question.sources ?? []).map((s): Source => ({
                  exam: s.exam,
                  board: s.board ?? '',
                  year: s.year ?? '',
                  institution: s.institution ?? '',
                  unit: s.unit ?? '',
                  paper_id: s.paper_id,
                  paper_item: s.paper_item,
              }))
            : initialSources,
        explanation: question?.explanation ?? '',
        translation: {
            stem: question?.translation?.stem ?? '',
            options: question?.translation?.options ?? [],
            pairs: question?.translation?.pairs ?? [],
            parts: question?.translation?.parts ?? [],
            explanation: question?.translation?.explanation ?? '',
        },
        difficulty: question?.difficulty_set ? question.difficulty : 0,
        status: question?.status ?? (statuses.includes('published') ? 'published' : 'review'),
        source_note: question?.source_note ?? '',
    });
    const { data, setData } = form;
    const mcq = data.type === 'mcq';
    const subjectChapters = chapters.filter((c) => c.subject_id === data.subject_id);
    const chapterTopics = topics.filter((t) => t.chapter_id === data.chapter_id);
    const err = form.errors as Record<string, string | undefined>;
    const [preview, setPreview] = useState(true);

    const save = (e: React.FormEvent) => {
        e.preventDefault();
        form.transform((d) => ({
            ...d,
            topic_id: d.topic_id || null,
            options: isWritten(d.type) || d.type === 'writing' || d.type === 'speaking' ? [] : d.options,
            images: d.type === 'picture' ? d.images : [],
            pairs: d.type === 'match' ? d.pairs : [],
            audio: d.type === 'listening' ? d.audio : '',
            parts: isWritten(d.type) ? d.parts : [],
            sources: d.sources.map((s) => ({ ...s, year: Number(s.year) || 0 })),
        }));
        if (question) form.put(`/admin/questions/${question.id}`, { preserveScroll: true });
        else form.post('/admin/questions');
    };
    const setSource = (i: number, change: Partial<Source>) =>
        setData(
            'sources',
            data.sources.map((s, j) => (j === i ? { ...s, ...change } : s)),
        );
    const fieldError = (prefix: string) =>
        Object.entries(err).find(([k]) => k === prefix || k.startsWith(`${prefix}.`))?.[1];

    return (
        <AdminLayout title={question ? `Question #${question.id}` : 'New question'}>
            <div className="mb-4 flex flex-wrap items-center gap-3">
                <Link href="/admin/questions" className="text-sm text-mute hover:text-ink">
                    ← Questions
                </Link>
                <h1 className="text-2xl font-bold">{question ? `Question #${question.id}` : 'New question'}</h1>
                {question && <span className={`chip ${statusTone[question.status]}`}>{question.status}</span>}
                {question?.stats_flag && (
                    <span className="chip bg-warn-soft text-warn">{flagText[question.stats_flag]}</span>
                )}
            </div>

            <div className="grid gap-6 xl:grid-cols-[1fr_340px]">
                <form onSubmit={save} className="card space-y-5 p-5">
                    {!question && (
                        <label className="block sm:w-96">
                            <span className="label">Question type</span>
                            <select
                                className="field"
                                value={data.type}
                                onChange={(e) => {
                                    const t = e.target.value as QuestionKind;
                                    const parts =
                                        t === 'structured'
                                            ? [{ prompt: '', model_answer: '', marks: 2 }]
                                            : t === 'cq'
                                              ? cqParts()
                                              : data.parts;
                                    setData({
                                        ...data,
                                        type: t,
                                        correct: 0,
                                        parts,
                                        ...blankFor(t),
                                    });
                                }}
                            >
                                {(Object.keys(kindText) as QuestionKind[]).map((t) => (
                                    <option key={t} value={t}>
                                        {kindText[t]}
                                    </option>
                                ))}
                            </select>
                        </label>
                    )}

                    <div className="grid gap-4 sm:grid-cols-3">
                        <div>
                            <label className="label" htmlFor="subject">
                                Subject
                            </label>
                            <select
                                id="subject"
                                className="field"
                                value={data.subject_id || ''}
                                onChange={(e) =>
                                    setData({
                                        ...data,
                                        subject_id: e.target.value,
                                        chapter_id: '',
                                        topic_id: '',
                                    })
                                }
                            >
                                <option value="">Choose…</option>
                                {subjects.map((s) => (
                                    <option key={s.id} value={s.id}>
                                        {s.name_en} ({s.slug})
                                    </option>
                                ))}
                            </select>
                            {err.subject_id && <p className="mt-1 text-sm text-bad">{err.subject_id}</p>}
                        </div>
                        <div>
                            <label className="label" htmlFor="chapter">
                                Chapter
                            </label>
                            <select
                                id="chapter"
                                className="field"
                                value={data.chapter_id || ''}
                                onChange={(e) =>
                                    setData({
                                        ...data,
                                        chapter_id: e.target.value,
                                        topic_id: '',
                                    })
                                }
                            >
                                <option value="">Choose…</option>
                                {subjectChapters.map((c) => (
                                    <option key={c.id} value={c.id}>
                                        {c.number}. {c.name}
                                    </option>
                                ))}
                            </select>
                            {err.chapter_id && <p className="mt-1 text-sm text-bad">{err.chapter_id}</p>}
                        </div>
                        <div>
                            <label className="label" htmlFor="topic">
                                Topic <span className="font-normal text-mute">(optional)</span>
                            </label>
                            <select
                                id="topic"
                                className="field"
                                value={data.topic_id || ''}
                                disabled={chapterTopics.length === 0}
                                onChange={(e) => setData('topic_id', e.target.value)}
                            >
                                <option value="">{chapterTopics.length ? 'None' : 'No topics in this chapter'}</option>
                                {chapterTopics.map((t) => (
                                    <option key={t.id} value={t.id}>
                                        {t.name}
                                    </option>
                                ))}
                            </select>
                            {err.topic_id && <p className="mt-1 text-sm text-bad">{err.topic_id}</p>}
                        </div>
                    </div>

                    <div>
                        <div className="flex items-center justify-between">
                            <label className="label" htmlFor="stem">
                                {data.type === 'cq'
                                    ? 'Stimulus (উদ্দীপক)'
                                    : data.type === 'structured'
                                      ? 'Question (shared text, figure or data for every part)'
                                      : 'Question'}
                            </label>
                            <button
                                type="button"
                                className="text-xs text-pri hover:underline"
                                onClick={() => setPreview(!preview)}
                            >
                                {preview ? 'Hide preview' : 'Preview'}
                            </button>
                        </div>
                        <textarea
                            id="stem"
                            rows={4}
                            className="field"
                            value={data.stem}
                            onChange={(e) => setData('stem', e.target.value)}
                        />
                        <p className="mt-1 text-xs text-mute">
                            Write math between dollar signs: <code>{'$v = u + at$'}</code>, or <code>{'$$x^2$$'}</code>{' '}
                            on its own line.
                        </p>
                        {err.stem && <p className="mt-1 text-sm text-bad">{err.stem}</p>}
                    </div>

                    {data.type === 'speaking' ? (
                        <p className="rounded-lg bg-bg p-3 text-sm text-mute">
                            Put this question in the IELTS Speaking subject: chapter 1 for Part 1 (short interview
                            questions), chapter 2 for Part 2 cue cards (write the points to cover and the timing),
                            chapter 3 for Part 3 discussion questions. Students answer aloud; the AI estimates their
                            bands.
                        </p>
                    ) : data.type === 'writing' ? (
                        <p className="rounded-lg bg-bg p-3 text-sm text-mute">
                            Put this prompt in the IELTS Writing subject: chapter 1 for Task 1 (150 words, describe a
                            chart or diagram; add the picture after saving), chapter 2 for Task 2 (250-word essay).
                            Students’ answers are scored by AI against the four public band criteria.
                        </p>
                    ) : data.type !== 'mcq' && !isWritten(data.type) ? (
                        <QuestionTypeFields
                            data={data}
                            set={(change) => setData({ ...data, ...change })}
                            error={
                                fieldError('options') ??
                                fieldError('audio') ??
                                fieldError('images') ??
                                fieldError('pairs')
                            }
                        />
                    ) : mcq ? (
                        <fieldset>
                            <legend className="label">Options (tick the correct one)</legend>
                            <div className="space-y-2">
                                {data.options.map((text, i) => (
                                    <div key={i} className="flex items-center gap-2">
                                        <input
                                            type="radio"
                                            name="correct"
                                            aria-label={`Option ${letters[i]} is correct`}
                                            checked={data.correct === i}
                                            onChange={() => setData('correct', i)}
                                            className="size-4 accent-[var(--color-ok)]"
                                        />
                                        <span className="w-5 text-sm font-semibold text-mute">{letters[i]}</span>
                                        <input
                                            className={`field ${data.correct === i ? 'border-ok' : ''}`}
                                            aria-label={`Option ${letters[i]}`}
                                            value={text}
                                            onChange={(e) =>
                                                setData(
                                                    'options',
                                                    data.options.map((o, j) => (j === i ? e.target.value : o)),
                                                )
                                            }
                                        />
                                    </div>
                                ))}
                            </div>
                            {fieldError('options') && (
                                <p className="mt-1 text-sm text-bad">Fill in all four options, each different.</p>
                            )}
                        </fieldset>
                    ) : (
                        <fieldset className="space-y-3">
                            <legend className="label">Parts</legend>
                            {data.type === 'structured' && (
                                <p className="text-xs text-mute">
                                    Copy each part and its marks from the past paper. Students write their answers and
                                    the AI marks each part out of its marks.
                                </p>
                            )}
                            {data.type === 'cq' && (
                                <button
                                    type="button"
                                    className="text-sm text-pri hover:underline"
                                    onClick={() =>
                                        setData(
                                            'parts',
                                            data.parts.length === 4
                                                ? data.parts.slice(0, 3).map((p, i) => ({ ...p, marks: mathMarks[i] }))
                                                : cqParts().map((p, i) => ({
                                                      ...p,
                                                      ...data.parts[i],
                                                      marks: p.marks,
                                                  })),
                                        )
                                    }
                                >
                                    {data.parts.length === 4
                                        ? 'Use 3 parts (2, 4 and 4 marks), as in maths'
                                        : 'Use 4 parts (1, 2, 3 and 4 marks)'}
                                </button>
                            )}
                            {data.parts.map((p, i) => (
                                <div key={i} className="rounded-lg border border-line p-3">
                                    <div className="flex items-center gap-2">
                                        {data.type === 'structured' ? (
                                            <span className="font-semibold">{structuredLabels[i]}</span>
                                        ) : (
                                            <>
                                                <span className="font-semibold">{partLabels[i]})</span>
                                                <span className="text-xs text-mute">
                                                    {data.parts.length === 4 && partHints[i]}
                                                </span>
                                            </>
                                        )}
                                        {data.type === 'structured' && data.parts.length > 1 && (
                                            <button
                                                type="button"
                                                className="text-xs text-bad hover:underline"
                                                onClick={() =>
                                                    setData(
                                                        'parts',
                                                        data.parts.filter((_, j) => j !== i),
                                                    )
                                                }
                                            >
                                                Remove
                                            </button>
                                        )}
                                        <label className="ml-auto flex items-center gap-1 text-xs text-mute">
                                            Marks
                                            <input
                                                type="number"
                                                min={1}
                                                max={data.type === 'structured' ? 20 : 10}
                                                className="field w-16 py-1"
                                                value={p.marks}
                                                onChange={(e) =>
                                                    setData(
                                                        'parts',
                                                        data.parts.map((x, j) =>
                                                            j === i ? { ...x, marks: Number(e.target.value) } : x,
                                                        ),
                                                    )
                                                }
                                            />
                                        </label>
                                    </div>
                                    <input
                                        className="field mt-2"
                                        placeholder="Question"
                                        aria-label={`Part ${data.type === 'structured' ? structuredLabels[i] : partLabels[i]} question`}
                                        value={p.prompt}
                                        onChange={(e) =>
                                            setData(
                                                'parts',
                                                data.parts.map((x, j) =>
                                                    j === i ? { ...x, prompt: e.target.value } : x,
                                                ),
                                            )
                                        }
                                    />
                                    <textarea
                                        className="field mt-2"
                                        rows={2}
                                        placeholder="Model answer"
                                        aria-label={`Part ${data.type === 'structured' ? structuredLabels[i] : partLabels[i]} model answer`}
                                        value={p.model_answer}
                                        onChange={(e) =>
                                            setData(
                                                'parts',
                                                data.parts.map((x, j) =>
                                                    j === i ? { ...x, model_answer: e.target.value } : x,
                                                ),
                                            )
                                        }
                                    />
                                </div>
                            ))}
                            {data.type === 'structured' && data.parts.length < structuredLabels.length && (
                                <button
                                    type="button"
                                    className="text-sm text-pri hover:underline"
                                    onClick={() =>
                                        setData('parts', [...data.parts, { prompt: '', model_answer: '', marks: 2 }])
                                    }
                                >
                                    + Add part
                                </button>
                            )}
                            {fieldError('parts') && <p className="text-sm text-bad">{fieldError('parts')}</p>}
                        </fieldset>
                    )}

                    {preview && (
                        <div className="rounded-lg bg-bg p-4">
                            <p className="mb-2 text-xs font-semibold text-mute">Preview</p>
                            <MathText text={data.stem} />
                            {!isWritten(data.type) ? (
                                <ol className="mt-2 grid gap-1 text-sm sm:grid-cols-2">
                                    {data.options.map((o, i) => (
                                        <li key={i} className={i === data.correct ? 'font-semibold text-ok' : ''}>
                                            {letters[i]}. <MathText text={o} />
                                        </li>
                                    ))}
                                </ol>
                            ) : (
                                <ol className="mt-2 space-y-1 text-sm">
                                    {data.parts.map((p, i) => (
                                        <li key={i}>
                                            {data.type === 'structured' ? structuredLabels[i] : `${partLabels[i]})`}{' '}
                                            <MathText text={p.prompt} /> [{p.marks}]
                                        </li>
                                    ))}
                                </ol>
                            )}
                            {data.explanation && (
                                <p className="mt-2 text-sm text-mute">
                                    💡 <MathText text={data.explanation} />
                                </p>
                            )}
                            <p className="mt-3 text-xs text-mute">{mathHelp}</p>
                        </div>
                    )}

                    <div>
                        <label className="label" htmlFor="explanation">
                            Explanation <span className="font-normal text-mute">(shown after answering)</span>
                        </label>
                        <textarea
                            id="explanation"
                            rows={2}
                            className="field"
                            value={data.explanation}
                            onChange={(e) => setData('explanation', e.target.value)}
                        />
                    </div>

                    {!subjects.find((s) => s.id === data.subject_id)?.one_version && (
                        <OtherVersionFields
                            questionId={question?.id}
                            original={data}
                            value={data.translation}
                            onChange={(v) => setData('translation', v)}
                            error={fieldError('translation')}
                        />
                    )}

                    <fieldset>
                        <legend className="label">Asked in past exams</legend>
                        <div className="space-y-2">
                            {data.sources.map((s, i) => (
                                <div key={i} className="grid gap-2 sm:grid-cols-[1fr_1fr_90px_1fr_80px_1fr_auto]">
                                    <select
                                        className="field"
                                        aria-label="Exam"
                                        value={s.exam}
                                        onChange={(e) => setSource(i, { exam: e.target.value })}
                                    >
                                        {exams.map((x) => (
                                            <option key={x}>{x}</option>
                                        ))}
                                    </select>
                                    <select
                                        className="field"
                                        aria-label="Board"
                                        value={s.board}
                                        onChange={(e) => setSource(i, { board: e.target.value })}
                                    >
                                        <option value="">No board</option>
                                        {boards.map((b) => (
                                            <option key={b}>{b}</option>
                                        ))}
                                    </select>
                                    <input
                                        className="field"
                                        inputMode="numeric"
                                        aria-label="Year"
                                        placeholder="Year"
                                        value={s.year}
                                        onChange={(e) =>
                                            setSource(i, {
                                                year: e.target.value
                                                    ? Number(e.target.value.replace(/\D/g, '').slice(0, 4))
                                                    : '',
                                            })
                                        }
                                    />
                                    <input
                                        className="field"
                                        aria-label="Institution"
                                        placeholder="University, like RU"
                                        value={s.institution}
                                        onChange={(e) => setSource(i, { institution: e.target.value })}
                                    />
                                    <input
                                        className="field"
                                        aria-label="Unit"
                                        placeholder="Unit"
                                        value={s.unit}
                                        onChange={(e) => setSource(i, { unit: e.target.value })}
                                    />
                                    <input
                                        className="field"
                                        aria-label="Paper item"
                                        placeholder={s.paper_id ? 'Paper item *' : 'Paper item'}
                                        required={Boolean(s.paper_id)}
                                        value={s.paper_item ?? ''}
                                        onChange={(e) => setSource(i, { paper_item: e.target.value || null })}
                                    />
                                    <button
                                        type="button"
                                        className="text-sm text-mute hover:text-bad"
                                        onClick={() =>
                                            setData(
                                                'sources',
                                                data.sources.filter((_, j) => j !== i),
                                            )
                                        }
                                    >
                                        Remove
                                    </button>
                                </div>
                            ))}
                        </div>
                        <p className="mt-1 text-xs text-mute">
                            Students see each one as a badge, such as RU-2021, once it has a year and a board or
                            university.
                        </p>
                        {fieldError('sources') && <p className="mt-1 text-sm text-bad">{fieldError('sources')}</p>}
                        {data.sources.some((s) => s.paper_id) && (
                            <p className="mt-1 text-xs text-mute">
                                Paper-linked questions need the matching item label (for example, MCQ 1 or CQ 3).
                            </p>
                        )}
                        <button
                            type="button"
                            className="mt-2 text-sm text-pri hover:underline"
                            onClick={() =>
                                setData('sources', [
                                    ...data.sources,
                                    {
                                        exam: exams[0],
                                        board: '',
                                        year: '',
                                        institution: '',
                                        unit: '',
                                        paper_id: null,
                                        paper_item: null,
                                    },
                                ])
                            }
                        >
                            + Add a past exam
                        </button>
                    </fieldset>

                    <div className="grid gap-4 sm:grid-cols-3">
                        <div>
                            <label className="label" htmlFor="difficulty">
                                Difficulty
                            </label>
                            <select
                                id="difficulty"
                                className="field"
                                value={data.difficulty}
                                onChange={(e) => setData('difficulty', Number(e.target.value))}
                            >
                                <option value={0}>
                                    {question?.difficulty_logit != null && !question.difficulty_set
                                        ? `${levelNames[question.difficulty]} (from answers)`
                                        : "From students' answers"}
                                </option>
                                {[1, 2, 3, 4, 5].map((d) => (
                                    <option key={d} value={d}>
                                        {levelNames[d]}
                                    </option>
                                ))}
                            </select>
                        </div>
                        <div>
                            <label className="label" htmlFor="status">
                                Status
                            </label>
                            <select
                                id="status"
                                className="field"
                                value={data.status}
                                onChange={(e) => setData('status', e.target.value)}
                            >
                                {statuses.map((s) => (
                                    <option key={s}>{s}</option>
                                ))}
                            </select>
                        </div>
                        <div>
                            <label className="label" htmlFor="source">
                                Note <span className="font-normal text-mute">(for staff)</span>
                            </label>
                            <input
                                id="source"
                                className="field"
                                value={data.source_note}
                                onChange={(e) => setData('source_note', e.target.value)}
                            />
                        </div>
                    </div>

                    <div className="flex flex-wrap justify-between gap-2">
                        <button className="btn-pri" disabled={form.processing}>
                            {question ? 'Save changes' : 'Save question'}
                        </button>
                        {question && (
                            <button
                                type="button"
                                className="btn-soft text-bad"
                                onClick={() =>
                                    window.confirm('Delete this question for good?') &&
                                    router.delete(`/admin/questions/${question.id}`)
                                }
                            >
                                Delete
                            </button>
                        )}
                    </div>
                </form>

                <aside className="space-y-4">
                    {question ? (
                        <Picture question={question} />
                    ) : (
                        <p className="card p-4 text-sm text-mute">
                            Save the question first, then you can add a picture or diagram.
                        </p>
                    )}
                    {question && (
                        <DuplicateList questionId={question.id} duplicates={duplicates} canReview={canReview} />
                    )}
                    {question?.merged_into && (
                        <p className="card p-4 text-sm text-mute">
                            Merged into{' '}
                            <Link href={`/admin/questions/${question.merged_into}/edit`} className="text-pri">
                                #{question.merged_into}
                            </Link>
                            .
                        </p>
                    )}
                    {question && (
                        <div className="card p-4 text-sm">
                            <h2 className="font-semibold">Details</h2>
                            <dl className="mt-2 space-y-1 text-mute">
                                <div>Came from: {question.origin}</div>
                                <div>Written by: {question.creator?.name ?? siteName}</div>
                                <div>
                                    Answered {question.answered_count} times
                                    {question.answered_count > 0 &&
                                        `, ${Math.round((question.correct_count / question.answered_count) * 100)}% correct`}
                                </div>
                                {question.examiner_note && <div className="text-ok">{question.examiner_note}</div>}
                            </dl>
                        </div>
                    )}
                    {question && (
                        <div className="card p-4 text-sm">
                            <h2 className="font-semibold">Reports ({reports?.length ?? 0})</h2>
                            {!reports?.length && <p className="mt-2 text-mute">No reports.</p>}
                            <ul className="mt-2 space-y-2">
                                {reports?.map((r) => (
                                    <li key={r.id} className="rounded-lg bg-bg p-2">
                                        <span className="font-medium">{reasonText[r.reason] ?? r.reason}</span>{' '}
                                        <span className="text-xs text-mute">({r.status})</span>
                                        {r.note && <p className="mt-1 text-mute">“{r.note}”</p>}
                                        <p className="text-xs text-mute">{r.user?.name ?? 'App user'}</p>
                                    </li>
                                ))}
                            </ul>
                        </div>
                    )}
                </aside>
            </div>
        </AdminLayout>
    );
}

function Picture({ question }: { question: AdminQuestion }) {
    const input = useRef<HTMLInputElement>(null);
    const form = useForm<{ image: File | null }>({ image: null });

    return (
        <div className="card space-y-3 p-4 text-sm">
            <h2 className="font-semibold">Picture or diagram</h2>
            {question.image_url ? (
                <img
                    src={question.image_url}
                    alt="Picture for this question"
                    className="rounded-lg border border-line"
                />
            ) : (
                <p className="text-mute">None. Add one when the question needs a figure, circuit or graph.</p>
            )}
            <input
                ref={input}
                type="file"
                accept="image/png,image/jpeg,image/webp,image/gif"
                className="text-xs"
                aria-label="Choose a picture"
                onChange={(e) => form.setData('image', e.target.files?.[0] ?? null)}
            />
            {form.errors.image && <p className="text-bad">{form.errors.image}</p>}
            <div className="flex gap-2">
                <button
                    type="button"
                    className="btn-pri py-1.5"
                    disabled={!form.data.image || form.processing}
                    onClick={() =>
                        form.post(`/admin/questions/${question.id}/image`, {
                            forceFormData: true,
                            preserveScroll: true,
                            onSuccess: () => {
                                form.reset();
                                if (input.current) input.current.value = '';
                            },
                        })
                    }
                >
                    {question.image_url ? 'Replace' : 'Upload'}
                </button>
                {question.image_url && (
                    <button
                        type="button"
                        className="btn-soft py-1.5 text-bad"
                        onClick={() =>
                            router.delete(`/admin/questions/${question.id}/image`, {
                                preserveScroll: true,
                            })
                        }
                    >
                        Remove
                    </button>
                )}
            </div>
            <p className="text-xs text-mute">PNG, JPG, WebP or GIF, up to 2 MB.</p>
        </div>
    );
}
