import { useForm } from '@inertiajs/react';
import { useState } from 'react';
import { dayAndTime, kindNames, type Homework } from '@/components/Homework';
import Icon, { type IconName } from '@/components/Icon';
import TeacherLayout from '@/layouts/TeacherLayout';
import { say, t } from '@/lib/lang';

interface Named {
    id: number;
    name_en: string;
    name_bn: string;
}
interface Subject extends Named {
    chapters: { id: number; number: number; name: string; questions: number }[];
}
interface Level extends Named {
    subjects: Subject[];
}

type Kind = Homework['kind'];

const kinds: { key: Kind; icon: IconName; hint: string }[] = [
    { key: 'practice', icon: 'list', hint: t('The answer shows after each question') },
    { key: 'mock', icon: 'timer', hint: t('With a clock. Answers show at the end') },
    { key: 'chapter', icon: 'award', hint: t('They practise one chapter until they do it well') },
];
const counts = [10, 20, 30, 50];
const days = [
    { days: 1, label: t('Tomorrow') },
    { days: 3, label: t('In 3 days') },
    { days: 7, label: t('In 7 days') },
];

/** 9 at night in Bangladesh, some days from today, as the date field writes it. */
const nightIn = (n: number) => new Date(Date.now() + (n * 24 + 6) * 3_600_000).toISOString().slice(0, 10) + 'T21:00';

function Step({ n, title, children }: { n: number; title: string; children: React.ReactNode }) {
    return (
        <fieldset className="card p-5">
            <legend className="contents">
                <span className="mb-3 flex items-center gap-3 text-lg font-semibold">
                    <span className="grid size-7 place-items-center rounded-full bg-pri-soft text-sm font-bold text-pri">
                        {n}
                    </span>
                    {title}
                </span>
            </legend>
            {children}
        </fieldset>
    );
}

const choice = (on: boolean) =>
    `rounded-xl border px-4 py-2.5 text-sm font-semibold transition-colors outline-none focus-visible:ring-2 focus-visible:ring-pri/40 ${
        on ? 'border-pri bg-pri-soft text-pri' : 'border-line bg-card hover:border-pri/50'
    }`;

export default function GiveHomework({
    classroom,
    levels,
    subject_id,
}: {
    classroom: { id: number; name: string };
    levels: Level[];
    /** The subject this teacher used last. */
    subject_id: number | null;
}) {
    const usual = levels.find((l) => l.subjects.some((s) => s.id === subject_id));
    const [levelId, setLevelId] = useState<number | null>(usual?.id ?? null);
    const [ownDate, setOwnDate] = useState(false);
    const form = useForm<{
        kind: Kind;
        subject_id: number | null;
        chapter_id: number | null;
        count: number;
        minutes: number | null;
        due_at: string;
    }>({
        kind: 'practice',
        subject_id: usual ? subject_id : null,
        chapter_id: null,
        count: 10,
        minutes: 10,
        due_at: nightIn(1),
    });
    const d = form.data;
    const level = levels.find((l) => l.id === levelId);
    const subject = level?.subjects.find((s) => s.id === d.subject_id);
    const chapter = subject?.chapters.find((c) => c.id === d.chapter_id);
    const ready = chapter?.questions ?? subject?.chapters.reduce((sum, c) => sum + c.questions, 0) ?? 0;
    const complete = !!subject && !!d.due_at && (d.kind !== 'chapter' || !!chapter);
    const error = Object.values(form.errors)[0];

    return (
        <TeacherLayout
            title={t('Give homework')}
            back={{ href: `/teacher/classes/${classroom.id}`, label: classroom.name }}
        >
            <h1 className="text-2xl font-bold">{t('Give homework to {0}', classroom.name)}</h1>
            <form
                className="mt-5 grid max-w-3xl gap-4"
                onSubmit={(e) => {
                    e.preventDefault();
                    form.post(`/teacher/classes/${classroom.id}/homework`);
                }}
            >
                <Step n={1} title={t('What will they do?')}>
                    <div className="grid gap-2 sm:grid-cols-3">
                        {kinds.map((k) => (
                            <button
                                key={k.key}
                                type="button"
                                aria-pressed={d.kind === k.key}
                                onClick={() => form.setData('kind', k.key)}
                                className={`${choice(d.kind === k.key)} flex items-center gap-3 text-left sm:flex-col sm:items-start`}
                            >
                                <Icon name={k.icon} className="size-6 shrink-0" />
                                <span>
                                    <span className="block text-base">{kindNames[k.key]}</span>
                                    <span className="block font-normal text-mute">{k.hint}</span>
                                </span>
                            </button>
                        ))}
                    </div>
                </Step>

                <Step n={2} title={t('From where?')}>
                    <div className="grid gap-3 sm:grid-cols-3">
                        <label>
                            <span className="label">{t('Class')}</span>
                            <select
                                className="field"
                                value={levelId ?? ''}
                                onChange={(e) => {
                                    setLevelId(Number(e.target.value) || null);
                                    form.setData((old) => ({ ...old, subject_id: null, chapter_id: null }));
                                }}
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
                                        chapter_id: null,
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
                        <label>
                            <span className="label">{t('Chapter')}</span>
                            <select
                                className="field"
                                disabled={!subject}
                                value={d.chapter_id ?? ''}
                                onChange={(e) => form.setData('chapter_id', Number(e.target.value) || null)}
                            >
                                <option value="">{d.kind === 'chapter' ? t('Choose') : t('The whole book')}</option>
                                {subject?.chapters.map((c) => (
                                    <option key={c.id} value={c.id}>
                                        {c.number}. {c.name}
                                    </option>
                                ))}
                            </select>
                        </label>
                    </div>
                </Step>

                {d.kind !== 'chapter' && (
                    <Step n={3} title={t('How many questions?')}>
                        <div className="flex flex-wrap gap-2">
                            {counts.map((c) => (
                                <button
                                    key={c}
                                    type="button"
                                    aria-pressed={d.count === c}
                                    // A minute for each question, as board exams give.
                                    onClick={() => form.setData((old) => ({ ...old, count: c, minutes: c }))}
                                    className={choice(d.count === c)}
                                >
                                    {c}
                                </button>
                            ))}
                        </div>
                        {d.kind === 'mock' && (
                            <p className="mt-3 text-sm text-mute">{t('Time: {0} minutes', d.count)}</p>
                        )}
                        {subject && ready < d.count && (
                            <p className="mt-3 text-sm text-warn">
                                {t('Only {0} questions are ready here, so they will get {0}.', ready)}
                            </p>
                        )}
                    </Step>
                )}

                <Step n={d.kind === 'chapter' ? 3 : 4} title={t('Finish by when?')}>
                    <div className="flex flex-wrap gap-2">
                        {days.map((x) => {
                            const on = !ownDate && d.due_at === nightIn(x.days);
                            return (
                                <button
                                    key={x.days}
                                    type="button"
                                    aria-pressed={on}
                                    onClick={() => {
                                        setOwnDate(false);
                                        form.setData('due_at', nightIn(x.days));
                                    }}
                                    className={choice(on)}
                                >
                                    {x.label}
                                </button>
                            );
                        })}
                        <button
                            type="button"
                            aria-pressed={ownDate}
                            onClick={() => setOwnDate(true)}
                            className={choice(ownDate)}
                        >
                            {t('Another day')}
                        </button>
                    </div>
                    {ownDate && (
                        <input
                            type="datetime-local"
                            aria-label={t('Day and time')}
                            className="field mt-3 max-w-xs"
                            value={d.due_at}
                            onChange={(e) => form.setData('due_at', e.target.value)}
                        />
                    )}
                    {d.due_at && (
                        <p className="mt-3 text-sm text-mute">
                            {t('Last time: {0}', dayAndTime(`${d.due_at}:00+06:00`))}
                        </p>
                    )}
                </Step>

                {error && <p className="text-bad">{error}</p>}
                <div>
                    <button
                        className="btn-pri w-full px-6 py-3 text-base sm:w-auto"
                        disabled={form.processing || !complete}
                    >
                        {t('Give homework')}
                    </button>
                    {!complete && (
                        <p className="mt-2 text-sm text-mute">
                            {d.kind === 'chapter'
                                ? t('First choose the class, subject and chapter.')
                                : t('First choose the class and subject.')}
                        </p>
                    )}
                </div>
            </form>
        </TeacherLayout>
    );
}
