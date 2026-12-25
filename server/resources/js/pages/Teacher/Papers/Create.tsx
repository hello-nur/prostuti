import { router, useForm } from '@inertiajs/react';
import { useState } from 'react';
import PaperHeading, { type Heading } from '@/components/PaperHeading';
import { choice, Step } from '@/components/Step';
import TeacherLayout from '@/layouts/TeacherLayout';
import { say, t } from '@/lib/lang';

interface Named {
    id: number;
    name_en: string;
    name_bn: string;
}
interface Subject extends Named {
    chapters: { id: number; number: number; name: string; questions: number; written: number }[];
}
interface Level extends Named {
    subjects: Subject[];
}

const mcqCounts = [0, 10, 20, 25, 30, 50];
const writtenCounts = [0, 2, 3, 5, 8];

/** What board exams give: a minute for a multiple choice question, about 20 for a creative one. */
const timeFor = (mcqs: number, written: number) => Math.min(300, Math.max(5, mcqs + written * 20));

export default function MakePaper({
    levels,
    version,
    school,
    subject_id,
}: {
    levels: Level[];
    version: 'bn' | 'en';
    school: string;
    /** The subject this teacher used last. */
    subject_id: number | null;
}) {
    const usual = levels.find((l) => l.subjects.some((s) => s.id === subject_id));
    const form = useForm<
        Heading & {
            version: 'bn' | 'en';
            level_id: number | null;
            subject_id: number | null;
            chapter_ids: number[];
            mcqs: number;
            written: number;
        }
    >({
        version,
        level_id: usual?.id ?? null,
        subject_id: usual ? subject_id : null,
        chapter_ids: [],
        mcqs: 20,
        written: 0,
        school,
        title: version === 'bn' ? 'শ্রেণি পরীক্ষা' : 'Class test',
        minutes: timeFor(20, 0),
    });
    const [ownTime, setOwnTime] = useState(false);
    const d = form.data;
    const level = levels.find((l) => l.id === d.level_id);
    const subject = level?.subjects.find((s) => s.id === d.subject_id);
    const chosen = subject?.chapters.filter((c) => !d.chapter_ids.length || d.chapter_ids.includes(c.id)) ?? [];
    const ready = {
        mcqs: chosen.reduce((sum, c) => sum + c.questions, 0),
        written: chosen.reduce((sum, c) => sum + c.written, 0),
    };
    const complete = !!subject && !!d.school.trim() && !!d.title.trim() && d.mcqs + d.written > 0;
    const error = form.errors.mcqs ?? form.errors.written ?? form.errors.chapter_ids ?? form.errors.subject_id;

    const count = (change: { mcqs?: number; written?: number }) =>
        form.setData((old) => {
            const next = { ...old, ...change };
            return { ...next, minutes: ownTime ? old.minutes : timeFor(next.mcqs, next.written) };
        });
    const toggle = (id: number) =>
        form.setData((old) => ({
            ...old,
            chapter_ids: old.chapter_ids.includes(id)
                ? old.chapter_ids.filter((c) => c !== id)
                : [...old.chapter_ids, id],
        }));
    const counts = (key: 'mcqs' | 'written', label: string, options: number[]) => (
        <div role="group" aria-label={label}>
            <p className="label">{label}</p>
            <div className="flex flex-wrap gap-2">
                {options.map((n) => (
                    <button
                        key={n}
                        type="button"
                        aria-pressed={d[key] === n}
                        onClick={() => count({ [key]: n })}
                        className={choice(d[key] === n)}
                    >
                        {n || t('None')}
                    </button>
                ))}
            </div>
            {subject && ready[key] < d[key] && (
                <p className="mt-2 text-sm text-warn">
                    {t('Only {0} questions are ready here, so the paper will have {0}.', ready[key])}
                </p>
            )}
        </div>
    );

    return (
        <TeacherLayout
            title={t('Make a question paper')}
            back={{ href: '/teacher/papers', label: t('Question papers') }}
        >
            <div className="flex flex-wrap items-center justify-between gap-3">
                <h1 className="text-2xl font-bold">{t('Make a question paper')}</h1>
                <div role="group" aria-label={t('Language of the paper')} className="flex gap-2">
                    {(['bn', 'en'] as const).map((v) => (
                        <button
                            key={v}
                            type="button"
                            aria-pressed={version === v}
                            // The other language has its own questions, so the page starts again with those.
                            onClick={() => router.get('/teacher/papers/create', { version: v }, { replace: true })}
                            className={choice(version === v)}
                        >
                            {v === 'bn' ? t('Paper in Bangla') : t('Paper in English')}
                        </button>
                    ))}
                </div>
            </div>
            <form
                className="mt-5 grid max-w-3xl gap-4"
                onSubmit={(e) => {
                    e.preventDefault();
                    form.post('/teacher/papers');
                }}
            >
                <Step n={1} title={t('From where?')}>
                    <div className="grid gap-3 sm:grid-cols-2">
                        <label>
                            <span className="label">{t('Class')}</span>
                            <select
                                className="field"
                                value={d.level_id ?? ''}
                                onChange={(e) =>
                                    form.setData((old) => ({
                                        ...old,
                                        level_id: Number(e.target.value) || null,
                                        subject_id: null,
                                        chapter_ids: [],
                                    }))
                                }
                            >
                                <option value="">{t('Choose')}</option>
                                {levels.map((l) => (
                                    <option key={l.id} value={l.id}>
                                        {say(l.name_en, l.name_bn)}
                                    </option>
                                ))}
                            </select>
                        </label>
                        <label>
                            <span className="label">{t('Subject')}</span>
                            <select
                                className="field"
                                disabled={!level}
                                value={d.subject_id ?? ''}
                                onChange={(e) =>
                                    form.setData((old) => ({
                                        ...old,
                                        subject_id: Number(e.target.value) || null,
                                        chapter_ids: [],
                                    }))
                                }
                            >
                                <option value="">{t('Choose')}</option>
                                {level?.subjects.map((s) => (
                                    <option key={s.id} value={s.id}>
                                        {say(s.name_en, s.name_bn)}
                                    </option>
                                ))}
                            </select>
                        </label>
                    </div>
                    {subject && (
                        <div role="group" aria-label={t('Which chapters?')} className="mt-4">
                            <p className="label">{t('Which chapters?')}</p>
                            <div className="flex flex-wrap gap-2">
                                <button
                                    type="button"
                                    aria-pressed={!d.chapter_ids.length}
                                    onClick={() => form.setData('chapter_ids', [])}
                                    className={choice(!d.chapter_ids.length)}
                                >
                                    {t('The whole book')}
                                </button>
                                {subject.chapters.map((c) => (
                                    <button
                                        key={c.id}
                                        type="button"
                                        aria-pressed={d.chapter_ids.includes(c.id)}
                                        onClick={() => toggle(c.id)}
                                        className={`${choice(d.chapter_ids.includes(c.id))} text-left`}
                                    >
                                        {c.number}. {c.name}
                                    </button>
                                ))}
                            </div>
                        </div>
                    )}
                </Step>

                <Step n={2} title={t('How many questions?')}>
                    <div className="grid gap-4">
                        {counts('mcqs', t('Multiple choice'), mcqCounts)}
                        {counts('written', t('Creative (written)'), writtenCounts)}
                    </div>
                </Step>

                <Step n={3} title={t('What to write at the top?')}>
                    <PaperHeading
                        value={d}
                        errors={form.errors}
                        onChange={(change) => {
                            if (change.minutes !== undefined) setOwnTime(true);
                            form.setData((old) => ({ ...old, ...change }));
                        }}
                    />
                </Step>

                {error && <p className="text-bad">{error}</p>}
                <div>
                    <button
                        className="btn-pri w-full px-6 py-3 text-base sm:w-auto"
                        disabled={form.processing || !complete}
                    >
                        {t('Make the paper')}
                    </button>
                    {!complete && (
                        <p className="mt-2 text-sm text-mute">
                            {!subject
                                ? t('First choose the class and subject.')
                                : d.mcqs + d.written === 0
                                  ? t('First choose how many questions.')
                                  : t('First write the school name and the name of the exam.')}
                        </p>
                    )}
                </div>
            </form>
        </TeacherLayout>
    );
}
