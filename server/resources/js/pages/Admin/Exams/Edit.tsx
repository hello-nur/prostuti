import { Link, router, useForm, usePage } from '@inertiajs/react';
import { usePages } from '@/components/Pager';
import { useState, type ReactNode } from 'react';
import { confirmAction } from '@/components/confirm';
import ExamDetails from '@/components/ExamDetails';
import { examGroup, examWindow, hideExam, PublishExam, shortTime } from '@/components/ExamPublish';
import ExamStatus, { examStage } from '@/components/ExamStatus';
import MathText from '@/components/MathText';
import AdminLayout from '@/layouts/AdminLayout';
import { dhakaTime, type Chapter, type Exam, type Subject, type Track } from '@/types';

type Tab = 'questions' | 'settings' | 'results';

interface Item {
    id: number;
    position: number;
    question_id: number;
    stem: string;
    subject_id: number;
    subject: string;
    chapter: string;
    difficulty: number;
    status: string;
}

export default function Edit({
    exam,
    starts_at,
    ends_at,
    questions,
    tracks,
    subjects,
    chapters,
    sittings,
    search,
    found,
    results,
    now,
    ended,
}: {
    exam: Exam;
    starts_at: string;
    ends_at: string;
    questions: Item[];
    tracks: Track[];
    subjects: Subject[];
    chapters: Chapter[];
    sittings: number;
    search: string;
    found: Item[];
    results: Sitting[] | null;
    now: string;
    ended: boolean;
}) {
    const base = `/admin/exams/${exam.id}`;
    const remove = (item: Item) => router.delete(`${base}/questions/${item.question_id}`, { preserveScroll: true });
    const move = (item: Item, position: number) =>
        router.put(`${base}/questions/${item.question_id}`, { position }, { preserveScroll: true });
    const destroy = async () => {
        const yes = await confirmAction({
            title: `Delete “${exam.title}”?`,
            text: 'This cannot be undone.',
            confirm: 'Delete exam',
            tone: 'bad',
        });
        if (yes) router.delete(base);
    };
    const [tab, setTab] = useState<Tab>(ended && sittings > 0 ? 'results' : 'questions');
    const { shown, start, pager } = usePages(questions, 25);
    const [unsaved, setUnsaved] = useState(false);
    // Questions stay in the exam when its group changes, so point out the ones this group does not study.
    const studied = new Set(subjects.map((s) => s.id));
    const foreign = questions.filter((q) => !studied.has(q.subject_id)).length;
    const tabs: [Tab, string][] = [
        ['questions', `Questions (${questions.length})`],
        ['settings', unsaved ? 'Settings •' : 'Settings'],
        ['results', `Results (${sittings})`],
    ];

    return (
        <AdminLayout title={exam.title}>
            <Link href="/admin/exams" className="text-sm text-mute hover:text-ink">
                ← Exams
            </Link>
            <div className="mt-2 flex flex-wrap items-center gap-3">
                <h1 className="min-w-0 text-2xl font-bold">{exam.title}</h1>
                <ExamStatus exam={exam} now={now} />
            </div>
            <p className="mt-1 text-sm text-mute">
                {exam.kind === 'live' ? 'Live exam' : 'Model test'} · {examGroup(exam)} · {exam.duration_minutes} min
            </p>

            <NextStep
                exam={exam}
                now={now}
                questions={questions.length}
                foreign={foreign}
                sittings={sittings}
                unsaved={unsaved}
                open={setTab}
            />

            <div className="mt-6 flex gap-1 rounded-xl bg-card p-1 ring-1 ring-line" role="tablist">
                {tabs.map(([key, label]) => (
                    <button
                        key={key}
                        type="button"
                        role="tab"
                        id={`exam-tab-${key}`}
                        aria-selected={tab === key}
                        aria-controls={`exam-panel-${key}`}
                        onClick={() => setTab(key)}
                        className={`flex-1 rounded-lg px-2 py-2 text-center text-sm ${tab === key ? 'bg-pri text-white' : 'text-mute hover:text-ink'}`}
                    >
                        {label}
                    </button>
                ))}
            </div>

            <div
                role="tabpanel"
                id="exam-panel-questions"
                aria-labelledby="exam-tab-questions"
                hidden={tab !== 'questions'}
                className="mt-4"
            >
                <div className="grid gap-6 xl:grid-cols-[minmax(0,1fr)_380px]">
                    <section className="min-w-0" data-list>
                        {sittings > 0 && (
                            <p className="mb-2 rounded-xl bg-warn-soft p-3 text-sm text-warn">
                                Students have already sat this exam. Changing questions now only affects new sittings.
                            </p>
                        )}
                        {questions.length === 0 ? (
                            <p className="card p-5 text-sm text-mute">
                                No questions yet. Pick some at random from chapters, or search for exact ones.
                            </p>
                        ) : (
                            <ol className="card divide-y divide-line">
                                {shown.map((q, k) => {
                                    const i = start + k;
                                    return (
                                        <li key={q.id} className="flex gap-3 p-3">
                                            <span className="w-6 shrink-0 pt-0.5 text-right text-sm font-semibold text-mute">
                                                {i + 1}
                                            </span>
                                            <div className="min-w-0 flex-1">
                                                <p className="line-clamp-2 text-sm">
                                                    <MathText text={q.stem} />
                                                </p>
                                                <p className="mt-0.5 text-xs text-mute">
                                                    #{q.question_id} · {q.subject} · {q.chapter} · difficulty{' '}
                                                    {q.difficulty}
                                                    {!studied.has(q.subject_id) && (
                                                        <span className="text-warn"> · not for {examGroup(exam)}</span>
                                                    )}
                                                    {q.status !== 'published' && (
                                                        <span className="text-bad"> · no longer published</span>
                                                    )}
                                                </p>
                                            </div>
                                            <div className="flex shrink-0 items-start gap-1">
                                                <button
                                                    className="btn-soft px-2 py-1"
                                                    aria-label={`Move question ${i + 1} up`}
                                                    disabled={i === 0}
                                                    onClick={() => move(q, i - 1)}
                                                >
                                                    ↑
                                                </button>
                                                <button
                                                    className="btn-soft px-2 py-1"
                                                    aria-label={`Move question ${i + 1} down`}
                                                    disabled={i === questions.length - 1}
                                                    onClick={() => move(q, i + 1)}
                                                >
                                                    ↓
                                                </button>
                                                <button
                                                    className="btn-soft px-2 py-1 text-bad"
                                                    aria-label={`Remove question ${i + 1}`}
                                                    onClick={() => remove(q)}
                                                >
                                                    ✕
                                                </button>
                                            </div>
                                        </li>
                                    );
                                })}
                            </ol>
                        )}
                        {pager}
                    </section>

                    <aside className={`space-y-6 ${questions.length === 0 ? 'max-xl:order-first' : ''}`}>
                        <RandomPicker base={base} subjects={subjects} chapters={chapters} />
                        <Search base={base} search={search} found={found} />
                    </aside>
                </div>
            </div>

            <div
                role="tabpanel"
                id="exam-panel-settings"
                aria-labelledby="exam-tab-settings"
                hidden={tab !== 'settings'}
                className="mt-4 max-w-3xl"
            >
                <ExamDetails
                    initial={{
                        title: exam.title,
                        description: exam.description ?? '',
                        kind: exam.kind,
                        track_id: exam.track_id ?? '',
                        duration_minutes: exam.duration_minutes,
                        negative_mark: exam.negative_mark,
                        starts_at,
                        ends_at,
                        shuffle_questions: !!exam.shuffle_questions,
                        shuffle_options: !!exam.shuffle_options,
                        entry_minutes: exam.entry_minutes ?? 0,
                        one_device: !!exam.one_device,
                    }}
                    tracks={tracks}
                    action={base}
                    method="put"
                    submit="Save settings"
                    status={exam.status}
                    onDirty={setUnsaved}
                />
                {sittings === 0 && (
                    <button type="button" className="mt-4 text-sm text-bad hover:underline" onClick={destroy}>
                        Delete this exam
                    </button>
                )}
            </div>

            <div
                role="tabpanel"
                id="exam-panel-results"
                aria-labelledby="exam-tab-results"
                hidden={tab !== 'results'}
                className="mt-4"
            >
                <Results exam={exam} results={results ?? []} ended={ended} />
            </div>
        </AdminLayout>
    );
}

/** The top of the page: whether students see the exam, what is still missing, and the one button that comes next. */
function NextStep({
    exam,
    now,
    questions,
    foreign,
    sittings,
    unsaved,
    open,
}: {
    exam: Exam;
    now: string;
    questions: number;
    foreign: number;
    sittings: number;
    unsaved: boolean;
    open: (tab: Tab) => void;
}) {
    const { errors } = usePage().props;
    const draft = exam.status === 'draft';
    const closed = exam.kind === 'live' && !!exam.ends_at && Date.parse(now) >= Date.parse(exam.ends_at);
    const short = shortTime(exam, now);
    const stage = examStage(exam, now).text;
    const ready = questions > 0 && (!closed || sittings > 0);

    const says = draft
        ? 'Only staff can see it. Check these, then publish.'
        : stage === 'Waiting'
          ? `${examGroup(exam)} can see it now and start when it opens.`
          : stage === 'Completed'
            ? exam.merit_published_at
                ? 'The exam is over and students can see their ranks.'
                : sittings > 0
                  ? 'The exam is over. Publish the ranks in Results when you are ready.'
                  : 'The exam is over and nobody sat it. Set a new time in Settings to run it again.'
            : `${examGroup(exam)} can sit it now, from Home or the Exams page.`;

    return (
        <section className={`card mt-4 p-5 ${draft ? 'border-warn' : ''}`} aria-label="Publishing">
            <div className="flex flex-wrap items-center gap-4">
                <div className="min-w-0 flex-1 basis-64">
                    <h2 className="text-lg font-semibold">
                        {draft ? 'Students cannot see this exam yet' : 'Published: students can see this exam'}
                    </h2>
                    <p className="mt-1 text-sm text-mute">{says}</p>
                </div>
                {draft ? (
                    <PublishExam
                        exam={exam}
                        now={now}
                        disabled={!ready || unsaved}
                        className="btn-pri w-full px-6 py-3 sm:w-auto"
                    />
                ) : (
                    <div className="flex flex-wrap gap-2">
                        {stage === 'Completed' && !exam.merit_published_at && (
                            <button
                                type="button"
                                className="btn-pri"
                                onClick={() => open(sittings > 0 ? 'results' : 'settings')}
                            >
                                {sittings > 0 ? 'Go to results' : 'Set a new time'}
                            </button>
                        )}
                        <a href={`/exams/${exam.id}`} target="_blank" rel="noreferrer" className="btn-soft">
                            Open student page
                        </a>
                        <button type="button" className="btn-soft" onClick={() => hideExam(exam)}>
                            Hide from students
                        </button>
                    </div>
                )}
            </div>

            <ul className="mt-4 grid gap-3 sm:grid-cols-3">
                <Check
                    label="Questions"
                    ok={questions > 0 && foreign === 0}
                    change={() => open('questions')}
                    note={
                        foreign > 0
                            ? `${foreign} from subjects ${examGroup(exam)} does not study`
                            : questions === 0
                              ? 'Add at least one'
                              : undefined
                    }
                >
                    {questions === 0 ? 'None yet' : `${questions} added`}
                </Check>
                <Check label="For" ok change={() => open('settings')}>
                    {examGroup(exam)}
                </Check>
                <Check
                    label="Time"
                    ok={!short && (!closed || !draft)}
                    change={() => open('settings')}
                    note={closed && draft ? 'The closing time has passed' : (short ?? undefined)}
                >
                    {exam.kind === 'live' ? examWindow(exam) : 'Any time'}
                </Check>
            </ul>

            {unsaved && (
                <p className="mt-3 text-sm text-warn">
                    Settings has changes that are not saved.{' '}
                    <button type="button" className="font-semibold underline" onClick={() => open('settings')}>
                        Go to Settings
                    </button>
                </p>
            )}
            {errors.publish && (
                <p role="alert" className="mt-3 text-sm text-bad">
                    {errors.publish}
                </p>
            )}
        </section>
    );
}

function Check({
    label,
    ok,
    note,
    change,
    children,
}: {
    label: string;
    ok: boolean;
    note?: string;
    change: () => void;
    children: ReactNode;
}) {
    return (
        <li className="flex items-start gap-3 rounded-xl border border-line p-3">
            <span
                aria-hidden
                className={`grid size-6 shrink-0 place-items-center rounded-full text-xs font-bold ${ok ? 'bg-ok-soft text-ok' : 'bg-warn-soft text-warn'}`}
            >
                {ok ? '✓' : '!'}
            </span>
            <div className="min-w-0 flex-1 text-sm">
                <p className="text-xs text-mute">{label}</p>
                <p className="font-medium">{children}</p>
                {note && <p className="mt-0.5 text-xs text-warn">{note}</p>}
            </div>
            <button
                type="button"
                className="text-sm font-medium text-pri hover:underline"
                aria-label={`Change ${label.toLowerCase()}`}
                onClick={change}
            >
                Change
            </button>
        </li>
    );
}

interface Sitting {
    user_id: number;
    name: string;
    contact: string | null;
    started_at: string;
    submitted_at: string | null;
    score: number;
    correct: number;
    wrong: number;
    exits: number;
}

/** Every sitting with its score and how often the student left the exam screen, and the merit list button. */
function Results({ exam, results, ended }: { exam: Exam; results: Sitting[]; ended: boolean }) {
    const { shown, pager } = usePages(results, 50);
    const publish = useForm({});
    const live = exam.kind === 'live';

    return (
        <section>
            <div className="mb-2 flex flex-wrap items-center gap-3">
                <h2 className="flex-1 font-semibold">Sittings and ranks</h2>
                {live && exam.merit_published_at && (
                    <span className="chip bg-ok-soft text-ok">
                        Ranks published {dhakaTime(exam.merit_published_at)}
                    </span>
                )}
                {live && !exam.merit_published_at && ended && results.length > 0 && (
                    <button
                        type="button"
                        className="btn-pri py-1.5"
                        disabled={publish.processing}
                        onClick={async () => {
                            const yes = await confirmAction({
                                title: 'Publish the ranks?',
                                text: 'Students see the merit list, and it cannot change after this.',
                                confirm: 'Publish ranks',
                            });
                            if (yes) publish.post(`/admin/exams/${exam.id}/merit`, { preserveScroll: true });
                        }}
                    >
                        Publish ranks (merit list)
                    </button>
                )}
            </div>
            {publish.errors && 'merit' in publish.errors && (
                <p className="mb-2 text-sm text-bad">{(publish.errors as Record<string, string>).merit}</p>
            )}
            {live && !exam.merit_published_at && (
                <p className="mb-2 text-xs text-mute">
                    {ended
                        ? 'Students can see their answers. They see their ranks after you publish them here.'
                        : 'Students see their answers when the exam closes. After that you can publish their ranks here.'}
                </p>
            )}
            {results.length === 0 ? (
                <p className="card p-4 text-sm text-mute">Nobody has sat it yet.</p>
            ) : (
                <div className="card overflow-x-auto">
                    <table className="w-full text-sm">
                        <thead className="text-left text-xs text-mute">
                            <tr>
                                <th className="p-2">Student</th>
                                <th className="p-2 text-right">Score</th>
                                <th className="p-2 text-right">Right / wrong</th>
                                <th className="p-2 text-right">Left the screen</th>
                                <th className="p-2">Finished</th>
                            </tr>
                        </thead>
                        <tbody>
                            {shown.map((s) => (
                                <tr key={s.user_id} className="border-t border-line">
                                    <td className="p-2">
                                        {s.name}
                                        <span className="block text-xs text-mute">{s.contact}</span>
                                    </td>
                                    <td className="p-2 text-right">{s.score}</td>
                                    <td className="p-2 text-right">
                                        {s.correct} / {s.wrong}
                                    </td>
                                    <td className={`p-2 text-right ${s.exits >= 3 ? 'font-semibold text-bad' : ''}`}>
                                        {s.exits}
                                    </td>
                                    <td className="p-2 text-xs text-mute">
                                        {s.submitted_at ? dhakaTime(s.submitted_at) : 'Not yet'}
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
            )}
            {pager}
        </section>
    );
}

function RandomPicker({ base, subjects, chapters }: { base: string; subjects: Subject[]; chapters: Chapter[] }) {
    const form = useForm<{ subject_ids: number[]; chapter_ids: number[]; difficulty: number; count: number }>({
        subject_ids: subjects.length ? [subjects[0].id] : [],
        chapter_ids: [],
        difficulty: 0,
        count: 10,
    });
    const { data, setData, errors, processing } = form;
    const shown = chapters.filter((c) => data.subject_ids.includes(c.subject_id));
    const toggle = (list: number[], id: number) => (list.includes(id) ? list.filter((x) => x !== id) : [...list, id]);

    return (
        <form
            className="card space-y-3 p-4"
            onSubmit={(e) => {
                e.preventDefault();
                form.post(`${base}/questions`, { preserveScroll: true });
            }}
        >
            <h2 className="font-semibold">Pick at random</h2>
            <p className="text-xs text-mute">Only published MCQs that are not in the exam already.</p>
            <div>
                <p className="label">Subjects</p>
                <div className="flex max-h-40 flex-wrap gap-1.5 overflow-y-auto">
                    {subjects.map((s) => (
                        <button
                            type="button"
                            key={s.id}
                            aria-pressed={data.subject_ids.includes(s.id)}
                            onClick={() => {
                                const next = toggle(data.subject_ids, s.id);
                                setData((d) => ({
                                    ...d,
                                    subject_ids: next,
                                    chapter_ids: d.chapter_ids.filter((c) =>
                                        chapters.some((ch) => ch.id === c && next.includes(ch.subject_id)),
                                    ),
                                }));
                            }}
                            className={`chip border ${data.subject_ids.includes(s.id) ? 'border-pri bg-pri-soft text-pri' : 'border-line text-mute'}`}
                        >
                            {s.name_en}
                        </button>
                    ))}
                </div>
                {errors.subject_ids && <p className="mt-1 text-sm text-bad">{errors.subject_ids}</p>}
            </div>
            {shown.length > 0 && (
                <div>
                    <p className="label">Chapters (none means all)</p>
                    <div className="max-h-48 space-y-1 overflow-y-auto rounded-lg border border-line p-2">
                        {shown.map((c) => (
                            <label key={c.id} className="flex items-center gap-2 text-sm">
                                <input
                                    type="checkbox"
                                    checked={data.chapter_ids.includes(c.id)}
                                    onChange={() => setData('chapter_ids', toggle(data.chapter_ids, c.id))}
                                />
                                <span className="min-w-0 flex-1 truncate">
                                    {c.number}. {c.name}
                                </span>
                                <span className="text-xs text-mute">{c.questions_count ?? 0}</span>
                            </label>
                        ))}
                    </div>
                </div>
            )}
            <div className="grid grid-cols-2 gap-2">
                <label className="text-sm">
                    <span className="label">Difficulty</span>
                    <select
                        className="field"
                        value={data.difficulty}
                        onChange={(e) => setData('difficulty', Number(e.target.value))}
                    >
                        <option value={0}>Any</option>
                        {[1, 2, 3, 4, 5].map((d) => (
                            <option key={d} value={d}>
                                {d}
                            </option>
                        ))}
                    </select>
                </label>
                <label className="text-sm">
                    <span className="label">How many</span>
                    <input
                        type="number"
                        min={1}
                        max={200}
                        className="field"
                        value={data.count}
                        onChange={(e) => setData('count', Number(e.target.value))}
                    />
                </label>
            </div>
            {errors.count && <p className="text-sm text-bad">{errors.count}</p>}
            <button className="btn-pri w-full" disabled={processing || data.subject_ids.length === 0}>
                Add {data.count} questions
            </button>
        </form>
    );
}

function Search({ base, search, found }: { base: string; search: string; found: Item[] }) {
    const [text, setText] = useState(search);
    const add = (q: Item) =>
        router.post(
            `${base}/questions`,
            { question_ids: [q.question_id] },
            { preserveScroll: true, preserveState: true },
        );

    return (
        <section className="card space-y-3 p-4">
            <h2 className="font-semibold">Add exact questions</h2>
            <form
                onSubmit={(e) => {
                    e.preventDefault();
                    router.get(
                        `${base}/edit`,
                        { search: text || undefined },
                        { preserveScroll: true, preserveState: true },
                    );
                }}
            >
                <input
                    className="field"
                    placeholder="Search text or #number…"
                    aria-label="Search questions"
                    value={text}
                    onChange={(e) => setText(e.target.value)}
                />
            </form>
            {search && found.length === 0 && <p className="text-sm text-mute">Nothing new matches “{search}”.</p>}
            <ul className="max-h-96 divide-y divide-line overflow-y-auto">
                {found.map((q) => (
                    <li key={q.question_id} className="flex gap-2 py-2">
                        <div className="min-w-0 flex-1">
                            <p className="line-clamp-2 text-sm">
                                <MathText text={q.stem} />
                            </p>
                            <p className="text-xs text-mute">
                                #{q.question_id} · {q.subject} · {q.chapter}
                            </p>
                        </div>
                        <button className="btn-soft shrink-0 px-2.5 py-1" onClick={() => add(q)}>
                            Add
                        </button>
                    </li>
                ))}
            </ul>
        </section>
    );
}
