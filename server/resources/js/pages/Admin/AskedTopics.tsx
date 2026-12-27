import { router, useForm, usePage } from '@inertiajs/react';
import { usePages } from '@/components/Pager';
import { useEffect } from 'react';
import AdminLayout from '@/layouts/AdminLayout';
import { can, type SharedProps } from '@/types';

interface Subject {
    id: ID;
    slug: string;
    name_en: string;
    name_bn: string;
    papers: number;
}

interface Paper {
    id: ID;
    exam: string;
    board: string;
    year: number;
    status: 'queued' | 'running' | 'done' | 'failed';
    url: string | null;
    title: string | null;
    error: string | null;
    hidden: boolean;
}

interface Topic {
    id: ID;
    number: number;
    chapter: string;
    name: string;
    hidden: boolean;
    questions: number;
    paper_ids: ID[];
}

const setHidden = (url: string, hidden: boolean) => router.put(url, { hidden }, { preserveScroll: true });

export default function AskedTopics({
    subjects,
    current,
    papers,
    topics,
    per_day,
    today,
    browses,
}: {
    subjects: Subject[];
    current: string;
    papers: Paper[];
    topics: Topic[];
    per_day: number;
    today: number;
    browses: boolean;
}) {
    const { auth, errors } = usePage<SharedProps & { errors: Record<string, string> }>().props;
    const mayAsk = !!auth.user && can(auth.user, 'ai.settings');
    const form = useForm({ per_day });
    const subject = subjects.find((s) => s.slug === current);
    const searching = papers.some((p) => p.status === 'queued' || p.status === 'running');
    // The page follows a running search by itself.
    useEffect(() => {
        if (!searching) return;
        const timer = setInterval(() => router.reload({ only: ['papers', 'topics', 'subjects', 'today'] }), 5000);
        return () => clearInterval(timer);
    }, [searching]);
    const chapters = [...new Map(topics.map((x) => [x.number, x.chapter])).entries()];
    const { shown: onPage, pager } = usePages(papers, 10);
    const chapterPages = usePages(chapters, 6);
    const name = (id: ID) => {
        const p = papers.find((x) => x.id === id);
        return p ? `${p.board} ${p.year}` : '';
    };

    return (
        <AdminLayout title="What boards asked">
            <h1 className="text-2xl font-bold">What boards asked · বোর্ডে যা এসেছে</h1>
            <p className="mt-1 max-w-3xl text-sm text-mute">
                The AI looks up real SSC and HSC board papers on the web and notes only which topics they asked. It then
                writes its own new questions on those topics, the most asked first, and students see the board and year
                with a link to the page. Open a few links to check them, and hide what is wrong: hidden papers and
                topics give no board name and no new questions.
            </p>
            {!browses && (
                <p className="card mt-4 border-warn bg-warn-soft p-4 text-sm text-warn">
                    Searching the web needs a Groq key in Settings, with a gpt-oss model.
                </p>
            )}

            <div className="card mt-6 flex flex-wrap items-end gap-4 p-4 text-sm">
                <label className="block min-w-60 flex-1">
                    <span className="font-medium">Subject</span>
                    <select
                        className="field mt-1"
                        value={current}
                        onChange={(e) => router.get('/admin/asked-topics', { subject: e.target.value })}
                    >
                        {subjects.map((s) => (
                            <option key={s.id} value={s.slug}>
                                {s.name_en} · {s.name_bn} ({s.papers})
                            </option>
                        ))}
                    </select>
                </label>
                {mayAsk && subject && (
                    <button
                        type="button"
                        className="btn-pri"
                        disabled={!browses || searching}
                        onClick={() => router.post(`/admin/asked-topics/${subject.id}`, {}, { preserveScroll: true })}
                    >
                        {searching ? 'Searching…' : 'Look for the next paper now'}
                    </button>
                )}
                {mayAsk && (
                    <form
                        className="flex items-end gap-2"
                        onSubmit={(e) => {
                            e.preventDefault();
                            form.put('/admin/asked-topics', { preserveScroll: true });
                        }}
                    >
                        <label className="block">
                            <span className="font-medium">Papers a day (0 = off)</span>
                            <input
                                type="number"
                                min={0}
                                max={100}
                                className="field mt-1"
                                value={form.data.per_day}
                                onChange={(e) => form.setData('per_day', Number(e.target.value))}
                            />
                        </label>
                        <button className="btn-soft" disabled={form.processing}>
                            Save
                        </button>
                    </form>
                )}
                <p className="w-full text-xs text-mute">
                    {today} looked for in the last 24 hours. The AI looks for a subject's next paper after a student's
                    set needed new questions. One paper takes 10,000 to 30,000 tokens; Groq's free plan gives 200,000 a
                    day.
                </p>
                {(errors.search || errors.per_day) && (
                    <p className="w-full text-bad" role="alert">
                        {errors.search || errors.per_day}
                    </p>
                )}
            </div>

            <section data-list>
                <h2 className="mt-8 mb-2 font-semibold">Papers ({papers.length})</h2>
                {papers.length === 0 && <p className="card p-4 text-sm text-mute">None yet for this subject.</p>}
                <ul className="space-y-2">
                    {onPage.map((p) => (
                        <li key={p.id} className="card flex flex-wrap items-center gap-3 p-3 text-sm">
                            <span className={`font-medium ${p.hidden ? 'line-through' : ''}`}>
                                {p.exam} {p.board} {p.year}
                            </span>
                            <span className="min-w-0 flex-1 break-words text-mute">
                                {p.status === 'done' && p.url ? (
                                    <a href={p.url} target="_blank" rel="noreferrer nofollow" className="text-pri">
                                        {p.title || p.url}
                                    </a>
                                ) : p.status === 'failed' ? (
                                    `Not read: ${p.error}`
                                ) : (
                                    'Searching…'
                                )}
                            </span>
                            {p.status === 'done' && (
                                <button
                                    type="button"
                                    className="btn-soft"
                                    aria-label={`${p.hidden ? 'Show' : 'Hide'} ${p.board} ${p.year}`}
                                    onClick={() => setHidden(`/admin/asked-topics/papers/${p.id}`, !p.hidden)}
                                >
                                    {p.hidden ? 'Show' : 'Hide'}
                                </button>
                            )}
                        </li>
                    ))}
                </ul>

                {pager}
            </section>

            <section data-list>
                <h2 className="mt-8 mb-2 font-semibold">Topics ({topics.length})</h2>
                {chapterPages.shown.map(([number, chapter]) => (
                    <section key={number} className="card mb-3 p-4 text-sm">
                        <h3 className="font-medium">
                            {number}. {chapter}
                        </h3>
                        <ul className="mt-2 divide-y divide-line">
                            {topics
                                .filter((x) => x.number === number)
                                .map((x) => (
                                    <li key={x.id} className="flex flex-wrap items-center gap-3 py-2">
                                        <span
                                            className={`min-w-0 flex-1 break-words ${x.hidden ? 'line-through' : ''}`}
                                        >
                                            {x.name}
                                            <span className="block text-xs text-mute">
                                                {x.paper_ids.map(name).filter(Boolean).join(', ') || 'No shown paper'} ·{' '}
                                                {x.questions} {x.questions === 1 ? 'question' : 'questions'} written
                                            </span>
                                        </span>
                                        <button
                                            type="button"
                                            className="btn-soft"
                                            aria-label={`${x.hidden ? 'Show' : 'Hide'} ${x.name}`}
                                            onClick={() => setHidden(`/admin/asked-topics/${x.id}`, !x.hidden)}
                                        >
                                            {x.hidden ? 'Show' : 'Hide'}
                                        </button>
                                    </li>
                                ))}
                        </ul>
                    </section>
                ))}
                {chapterPages.pager}
            </section>
        </AdminLayout>
    );
}
