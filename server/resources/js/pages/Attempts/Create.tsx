import { place } from '@/lang/places';
import { AIKeyNeeded } from '@/components/AIHelp';
import HelpLink from '@/components/HelpLink';
import { useForm, usePage } from '@inertiajs/react';
import { useMemo, useState } from 'react';
import { useVersion } from '@/components/VersionSwitch';
import AppLayout from '@/layouts/AppLayout';
import { say, t } from '@/lib/lang';
import type { Chapter, MockTemplate, SharedProps, Subject, Topic, Track } from '@/types';

const levels = [t('Any'), t('Very easy'), t('Easy'), t('Medium'), t('Hard'), t('Very hard')];

export default function Create({
    track,
    subjects,
    chapters,
    topics,
    boards,
    templates = [],
    category,
    mostAI = 30,
    bankOnly = false,
}: {
    mostAI?: number;
    bankOnly?: boolean;
    track: Track;
    subjects: Subject[];
    chapters: Chapter[];
    topics: Topic[];
    boards: string[];
    templates?: MockTemplate[];
    category?: string;
}) {
    const ready = useForm({ template_id: '' });
    const subjectName = useMemo(() => new Map(subjects.map((s) => [s.id, say(s.name_en, s.name_bn)])), [subjects]);
    const version = useVersion();
    const form = useForm({
        mode: 'mock',
        source: 'system',
        subject_ids: [] as ID[],
        chapter_ids: [] as ID[],
        topic_ids: [] as ID[],
        ai_chapter_ids: [] as ID[],
        ai_language: version as string,
        difficulty: 0,
        board: '',
        year: '',
        count: 25,
        minutes: 25,
        negative: track.negative_mark > 0,
    });
    form.transform((data) => ({ ...data, year: data.year ? Number(data.year) : 0 }));
    const mock = form.data.mode === 'mock';
    const ai = form.data.source === 'ai';
    const needsKey = usePage<SharedProps>().props.aiState === 'needs_key';
    const byChapter = useMemo(() => {
        const map = new Map<ID, Topic[]>();
        topics.forEach((t) => map.set(t.chapter_id, [...(map.get(t.chapter_id) ?? []), t]));
        return map;
    }, [topics]);
    const chosenTopics = form.data.chapter_ids.flatMap((id) => byChapter.get(id) ?? []);
    const toggleTopic = (id: ID) =>
        form.setData(
            'topic_ids',
            form.data.topic_ids.includes(id)
                ? form.data.topic_ids.filter((x) => x !== id)
                : [...form.data.topic_ids, id],
        );
    const [open, setOpen] = useState<ID | null>(null);
    const bySubject = useMemo(() => {
        const map = new Map<ID, Chapter[]>();
        chapters.forEach((c) => map.set(c.subject_id, [...(map.get(c.subject_id) ?? []), c]));
        return map;
    }, [chapters]);

    const toggleSubject = (id: ID) => {
        const on = form.data.subject_ids.includes(id);
        const own = (bySubject.get(id) ?? []).map((c) => c.id);
        form.setData({
            ...form.data,
            subject_ids: on ? form.data.subject_ids.filter((x) => x !== id) : [...form.data.subject_ids, id],
            chapter_ids: on ? form.data.chapter_ids.filter((x) => !own.includes(x)) : form.data.chapter_ids,
        });
    };
    const toggleChapter = (c: Chapter) => {
        const on = form.data.chapter_ids.includes(c.id);
        form.setData({
            ...form.data,
            subject_ids: form.data.subject_ids.includes(c.subject_id)
                ? form.data.subject_ids
                : [...form.data.subject_ids, c.subject_id],
            chapter_ids: on ? form.data.chapter_ids.filter((x) => x !== c.id) : [...form.data.chapter_ids, c.id],
            topic_ids: on
                ? form.data.topic_ids.filter((x) => !(byChapter.get(c.id) ?? []).some((t) => t.id === x))
                : form.data.topic_ids,
        });
    };
    const toggleAIChapter = (id: ID) =>
        form.setData(
            'ai_chapter_ids',
            form.data.ai_chapter_ids.includes(id)
                ? form.data.ai_chapter_ids.filter((x) => x !== id)
                : [...form.data.ai_chapter_ids, id],
        );
    const setSource = (source: string) => {
        if (source === 'ai') {
            const count = Math.min(form.data.count, mostAI);
            if (form.data.ai_chapter_ids.length === 0 && form.data.chapter_ids.length > 0) {
                form.setData({ ...form.data, source, count, ai_chapter_ids: [...form.data.chapter_ids] });
                return;
            }
            form.setData({ ...form.data, source, count });
            return;
        } else if (form.data.ai_chapter_ids.length > 0) {
            const picked = form.data.ai_chapter_ids
                .map((id) => chapters.find((c) => c.id === id))
                .filter((c): c is Chapter => c !== undefined);
            form.setData({
                ...form.data,
                source,
                subject_ids: [...new Set(picked.map((c) => c.subject_id))],
                chapter_ids: picked.map((c) => c.id),
                topic_ids: [],
            });
            return;
        }
        form.setData('source', source);
    };
    const pool = form.data.subject_ids.reduce((n, id) => {
        const own = bySubject.get(id) ?? [];
        const chosen = own.filter((c) => form.data.chapter_ids.includes(c.id));
        return n + (chosen.length ? chosen : own).reduce((m, c) => m + (c.questions_count ?? 0), 0);
    }, 0);

    return (
        <AppLayout title={mock ? t('New mock test') : t('New practice set')}>
            <form
                onSubmit={(e) => {
                    e.preventDefault();
                    form.post('/tests');
                }}
                className="grid gap-6 lg:grid-cols-[1fr_320px]"
            >
                <section>
                    <h1 className="flex items-center gap-1 text-2xl font-bold">
                        {mock ? t('New mock test') : t('New practice set')}
                        {mock && <HelpLink article="mock-tests" />}
                    </h1>
                    <p className="mt-1 text-sm text-mute">
                        {ai
                            ? t(
                                  'Pick chapters from one or more subjects. The AI writes fresh questions for the chapters you choose.',
                              )
                            : t(
                                  'Pick subjects. Open a subject to choose only some chapters; otherwise the whole subject is used.',
                              )}
                    </p>
                    {templates.length > 0 && (
                        <div className="mt-4">
                            <p className="label">{t('Real exam papers')}</p>
                            <p className="mb-2 text-xs text-mute">
                                {t('Same number of questions from each subject as the real exam.')}
                            </p>
                            {ready.errors.template_id && (
                                <p className="mb-2 text-sm text-bad">{ready.errors.template_id}</p>
                            )}
                            <ul className="grid gap-3 sm:grid-cols-2">
                                {templates.map((paper) => {
                                    const n = paper.distribution.reduce((m, p) => m + p.count, 0);
                                    return (
                                        <li key={paper.id} className="card flex flex-col p-4">
                                            <span className="font-semibold">{say(paper.name_en, paper.name_bn)}</span>
                                            <span className="mt-1 text-sm">
                                                {t(
                                                    '{0} questions · {1} minutes · {2}',
                                                    n,
                                                    paper.duration_minutes,
                                                    paper.negative_mark
                                                        ? t('−{0} per wrong', paper.negative_mark)
                                                        : t('no negative'),
                                                )}
                                            </span>
                                            {paper.distribution.length > 1 && (
                                                <span className="mt-1 text-xs text-mute">
                                                    {paper.distribution
                                                        .map((p) => `${subjectName.get(p.subject_id) ?? ''} ${p.count}`)
                                                        .join(' · ')}
                                                </span>
                                            )}
                                            <button
                                                type="button"
                                                className="btn-pri mt-3 self-start"
                                                disabled={ready.processing}
                                                onClick={() => {
                                                    ready.transform(() => ({ template_id: paper.id }));
                                                    ready.post('/tests');
                                                }}
                                            >
                                                {t('Start this paper')}
                                            </button>
                                        </li>
                                    );
                                })}
                            </ul>
                            <p className="label mt-6">{t('Or build your own')}</p>
                        </div>
                    )}
                    {form.errors.subject_ids && <p className="mt-3 text-sm text-bad">{form.errors.subject_ids}</p>}
                    {ai && needsKey ? (
                        <AIKeyNeeded className="mt-4" />
                    ) : ai ? (
                        <div className="card mt-4 p-3">
                            <div className="flex items-baseline justify-between gap-3">
                                <p className="label">{t('Chapters')}</p>
                                <p className="text-xs text-mute">{t('{0} chosen', form.data.ai_chapter_ids.length)}</p>
                            </div>
                            <p className="mb-2 text-xs text-mute">
                                {t(
                                    'Pick chapters from one or more subjects. The AI spreads your question count across them.',
                                )}
                            </p>
                            <div className="max-h-96 space-y-3 overflow-auto pr-1">
                                {subjects.map((s) => {
                                    const own = bySubject.get(s.id) ?? [];
                                    if (own.length === 0) return null;
                                    return (
                                        <div key={s.id}>
                                            <p className="text-sm font-medium">{say(s.name_en, s.name_bn)}</p>
                                            <div className="grid gap-1 sm:grid-cols-2">
                                                {own.map((c) => (
                                                    <label key={c.id} className="flex items-center gap-2 py-1 text-sm">
                                                        <input
                                                            type="checkbox"
                                                            checked={form.data.ai_chapter_ids.includes(c.id)}
                                                            onChange={() => toggleAIChapter(c.id)}
                                                            className="size-4 accent-[var(--color-pri)]"
                                                        />
                                                        <span className="truncate">
                                                            {c.number}. {c.name}
                                                        </span>
                                                        <span className="ml-auto text-xs text-mute">
                                                            {c.questions_count ?? 0}
                                                        </span>
                                                    </label>
                                                ))}
                                            </div>
                                        </div>
                                    );
                                })}
                            </div>
                        </div>
                    ) : (
                        <ul className="card mt-4 divide-y divide-line">
                            {subjects.map((s) => {
                                const own = bySubject.get(s.id) ?? [];
                                const chosen = own.filter((c) => form.data.chapter_ids.includes(c.id)).length;
                                return (
                                    <li key={s.id}>
                                        <div className="flex items-center gap-3 p-3">
                                            <input
                                                type="checkbox"
                                                aria-label={t('Use {0}', say(s.name_en, s.name_bn))}
                                                checked={form.data.subject_ids.includes(s.id)}
                                                onChange={() => toggleSubject(s.id)}
                                                className="size-4 accent-[var(--color-pri)]"
                                            />
                                            <span className="min-w-0 flex-1">
                                                <span className="block text-sm font-medium">
                                                    {say(s.name_en, s.name_bn)}
                                                </span>
                                                <span className="block text-xs text-mute">
                                                    {t(
                                                        '{0} questions · {1}',
                                                        s.questions_count ?? 0,
                                                        chosen ? t('{0} chapters chosen', chosen) : t('all chapters'),
                                                    )}
                                                </span>
                                            </span>
                                            <button
                                                type="button"
                                                className="text-sm text-pri hover:underline"
                                                onClick={() => setOpen(open === s.id ? null : s.id)}
                                            >
                                                {open === s.id ? t('Hide chapters') : t('Chapters')}
                                            </button>
                                        </div>
                                        {open === s.id && (
                                            <div className="grid gap-1 bg-bg/60 px-10 pb-3 sm:grid-cols-2">
                                                {own.map((c) => (
                                                    <label key={c.id} className="flex items-center gap-2 py-1 text-sm">
                                                        <input
                                                            type="checkbox"
                                                            checked={form.data.chapter_ids.includes(c.id)}
                                                            onChange={() => toggleChapter(c)}
                                                            className="accent-[var(--color-pri)]"
                                                        />
                                                        <span className="truncate">
                                                            {c.number}. {c.name}
                                                        </span>
                                                        <span className="ml-auto text-xs text-mute">
                                                            {c.questions_count ?? 0}
                                                        </span>
                                                    </label>
                                                ))}
                                            </div>
                                        )}
                                    </li>
                                );
                            })}
                        </ul>
                    )}

                    {!ai && chosenTopics.length > 0 && (
                        <div className="mt-4">
                            <p className="label">{t('Topics (optional)')}</p>
                            <div className="flex flex-wrap gap-2">
                                {chosenTopics.map((t) => (
                                    <button
                                        key={t.id}
                                        type="button"
                                        aria-pressed={form.data.topic_ids.includes(t.id)}
                                        onClick={() => toggleTopic(t.id)}
                                        className={`chip px-3 py-1 ${
                                            form.data.topic_ids.includes(t.id)
                                                ? 'bg-pri text-pri-ink'
                                                : 'bg-card text-mute ring-1 ring-line'
                                        }`}
                                    >
                                        {t.name} · {t.questions_count ?? 0}
                                    </button>
                                ))}
                            </div>
                        </div>
                    )}
                </section>

                <aside className="card h-fit space-y-4 p-5 lg:sticky lg:top-24">
                    <h2 className="font-semibold">{t('Settings')}</h2>
                    <div
                        className="grid grid-cols-2 gap-1 rounded-xl bg-bg p-1"
                        role="radiogroup"
                        aria-label={t('Kind of test')}
                    >
                        {(['mock', 'practice'] as const).map((m) => (
                            <button
                                key={m}
                                type="button"
                                role="radio"
                                aria-checked={form.data.mode === m}
                                onClick={() => form.setData('mode', m)}
                                className={`rounded-lg py-2 text-sm font-medium ${
                                    form.data.mode === m ? 'bg-card shadow-sm' : 'text-mute'
                                }`}
                            >
                                {m === 'mock' ? t('Timed mock') : t('Practice')}
                            </button>
                        ))}
                    </div>
                    <p className="text-xs text-mute">
                        {mock
                            ? t('Answers show after you submit, like a real exam.')
                            : t('The answer shows right after each question. No timer.')}
                    </p>
                    <div>
                        <label className="label" htmlFor="source">
                            {t('Questions from')}
                        </label>
                        <select
                            id="source"
                            className="field"
                            value={form.data.source}
                            onChange={(e) => setSource(e.target.value)}
                        >
                            <option value="system">{t('Question bank (system)')}</option>
                            <option value="ai">{t('AI-generated')}</option>
                        </select>
                        <p className="text-xs text-mute">
                            {ai
                                ? t(
                                      'Past exam questions, where we have them, and AI-written ones, spread across the chapters you picked. You have not seen any of them. A second AI checks every AI answer. Up to {0} at a time.',
                                      mostAI,
                                  )
                                : bankOnly
                                  ? t('Published questions from the question bank, without AI-written ones.')
                                  : t('Published questions from the question bank.')}
                        </p>
                        {ai && (
                            <p className="text-xs text-mute">
                                {form.data.ai_chapter_ids.length > 0
                                    ? t(
                                          '{0} chapter{1} selected · {2} questions.',
                                          form.data.ai_chapter_ids.length,
                                          form.data.ai_chapter_ids.length === 1 ? '' : 's',
                                          form.data.count,
                                      )
                                    : t('Pick at least one chapter on the left.')}
                            </p>
                        )}
                        {form.errors.ai_chapter_ids && (
                            <p className="mt-1 text-sm text-bad">{form.errors.ai_chapter_ids}</p>
                        )}
                    </div>
                    <div>
                        <label className="label" htmlFor="difficulty">
                            {t('Difficulty')}
                        </label>
                        <select
                            id="difficulty"
                            className="field"
                            value={form.data.difficulty}
                            onChange={(e) => form.setData('difficulty', Number(e.target.value))}
                        >
                            {levels.map((l, i) => (
                                <option key={l} value={i}>
                                    {l}
                                </option>
                            ))}
                        </select>
                    </div>
                    {!ai && category === 'board' && (
                        <div className="grid grid-cols-2 gap-2">
                            <div>
                                <label className="label" htmlFor="board">
                                    {t('Board')}
                                </label>
                                <select
                                    id="board"
                                    className="field"
                                    value={form.data.board}
                                    onChange={(e) => form.setData('board', e.target.value)}
                                >
                                    <option value="">{t('Any')}</option>
                                    {boards.map((b) => (
                                        <option key={b} value={b}>
                                            {place(b)}
                                        </option>
                                    ))}
                                </select>
                            </div>
                            <div>
                                <label className="label" htmlFor="year">
                                    {t('Year')}
                                </label>
                                <input
                                    id="year"
                                    inputMode="numeric"
                                    placeholder={t('Any')}
                                    className="field"
                                    value={form.data.year}
                                    onChange={(e) =>
                                        form.setData('year', e.target.value.replace(/\D/g, '').slice(0, 4))
                                    }
                                />
                            </div>
                        </div>
                    )}
                    {(form.data.board || form.data.year) && (
                        <p className="text-xs text-mute">{t('Only past board questions match these filters.')}</p>
                    )}
                    {ai && (
                        <div>
                            <label className="label" htmlFor="ai_language">
                                {t('Language')}
                            </label>
                            <select
                                id="ai_language"
                                className="field"
                                value={form.data.ai_language}
                                onChange={(e) => form.setData('ai_language', e.target.value)}
                            >
                                <option value="bn">বাংলা</option>
                                <option value="en">{t('English')}</option>
                            </select>
                        </div>
                    )}
                    <div>
                        <label className="label" htmlFor="count">
                            {t('Questions: {0}', form.data.count)}
                        </label>
                        <input
                            id="count"
                            type="range"
                            min={5}
                            max={ai ? mostAI : 100}
                            step={5}
                            value={form.data.count}
                            onChange={(e) => form.setData('count', Number(e.target.value))}
                            className="w-full accent-[var(--color-pri)]"
                        />
                        {form.errors.count && <p className="text-sm text-bad">{form.errors.count}</p>}
                    </div>
                    {mock && (
                        <div>
                            <label className="label" htmlFor="minutes">
                                {t('Time: {0} minutes', form.data.minutes)}
                            </label>
                            <input
                                id="minutes"
                                type="range"
                                min={5}
                                max={180}
                                step={5}
                                value={form.data.minutes}
                                onChange={(e) => form.setData('minutes', Number(e.target.value))}
                                className="w-full accent-[var(--color-pri)]"
                            />
                            {form.errors.minutes && <p className="text-sm text-bad">{form.errors.minutes}</p>}
                        </div>
                    )}
                    {!ai && mock && (
                        <label className="flex items-center gap-2 text-sm">
                            <input
                                type="checkbox"
                                checked={form.data.negative}
                                onChange={(e) => form.setData('negative', e.target.checked)}
                                className="accent-[var(--color-pri)]"
                            />
                            {t('Negative marking ({0} per wrong answer)', track.negative_mark || 0.25)}
                        </label>
                    )}
                    <p className="text-xs text-mute">
                        {ai
                            ? form.data.ai_chapter_ids.length > 0
                                ? t(
                                      '{0} chapter{1} selected · {2} questions requested.',
                                      form.data.ai_chapter_ids.length,
                                      form.data.ai_chapter_ids.length === 1 ? '' : 's',
                                      form.data.count,
                                  )
                                : t('No chapter chosen yet.')
                            : form.data.subject_ids.length
                              ? t(
                                    '{0} questions available{1}.',
                                    pool,
                                    pool < form.data.count ? t(', so the test will have fewer') : '',
                                )
                              : t('No subject chosen yet.')}
                    </p>
                    <button
                        className="btn-pri w-full"
                        disabled={
                            form.processing ||
                            (ai
                                ? needsKey || form.data.ai_chapter_ids.length === 0
                                : form.data.subject_ids.length === 0)
                        }
                    >
                        {mock ? t('Start test') : t('Start practice')}
                    </button>
                </aside>
            </form>
        </AppLayout>
    );
}
