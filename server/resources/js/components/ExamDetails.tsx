import { useForm } from '@inertiajs/react';
import { useEffect } from 'react';
import type { Exam, Track } from '@/types';

export interface ExamFields {
    title: string;
    description: string;
    kind: 'mock' | 'live';
    track_id: number | '';
    duration_minutes: number;
    negative_mark: number;
    starts_at: string;
    ends_at: string;
    shuffle_questions: boolean;
    shuffle_options: boolean;
    /** Minutes after the start a student may still begin; 0 means until the end. */
    entry_minutes: number;
    one_device: boolean;
}

/** The exam's settings: what it is called, who it is for, its time and marking, and for live exams its window. */
export default function ExamDetails({
    initial,
    tracks,
    action,
    method,
    submit,
    status,
    onDirty,
}: {
    initial: ExamFields;
    tracks: Track[];
    action: string;
    method: 'post' | 'put';
    submit: string;
    /** The saved exam's status, sent back as it is: publishing has its own button. */
    status?: Exam['status'];
    onDirty?: (dirty: boolean) => void;
}) {
    const form = useForm<ExamFields>(initial);
    const { data, setData, errors, processing, isDirty } = form;
    useEffect(() => onDirty?.(isDirty), [isDirty, onDirty]);
    const live = data.kind === 'live';
    const levels = Array.from(new Set(tracks.map((t) => t.level?.name_en ?? '')));

    return (
        <form
            className="card grid gap-4 p-5 sm:grid-cols-2"
            onSubmit={(e) => {
                e.preventDefault();
                form.transform((fields) => (status ? { ...fields, status } : fields));
                form.submit(method, action, { preserveScroll: true });
            }}
        >
            <div className="sm:col-span-2">
                <label className="label" htmlFor="exam-title">
                    Title
                </label>
                <input
                    id="exam-title"
                    className="field"
                    value={data.title}
                    onChange={(e) => setData('title', e.target.value)}
                    placeholder="SSC Physics weekly exam 12"
                />
                {errors.title && <p className="mt-1 text-sm text-bad">{errors.title}</p>}
            </div>

            <fieldset className="sm:col-span-2">
                <legend className="label">Kind</legend>
                <div className="grid gap-2 sm:grid-cols-2">
                    {(
                        [
                            [
                                'live',
                                'Live exam',
                                'Everyone sits it in a fixed window. Answers open when it ends; ranks when you publish the merit list.',
                            ],
                            [
                                'mock',
                                'Model test',
                                'Open any time. Each student sees their rank as soon as they finish.',
                            ],
                        ] as const
                    ).map(([value, label, help]) => (
                        <label
                            key={value}
                            className={`flex cursor-pointer gap-3 rounded-xl border p-3 ${data.kind === value ? 'border-pri bg-pri-soft' : 'border-line'}`}
                        >
                            <input
                                type="radio"
                                name="kind"
                                value={value}
                                checked={data.kind === value}
                                onChange={() => setData('kind', value)}
                                className="mt-1"
                            />
                            <span>
                                <span className="block text-sm font-semibold">{label}</span>
                                <span className="block text-xs text-mute">{help}</span>
                            </span>
                        </label>
                    ))}
                </div>
            </fieldset>

            <div>
                <label className="label" htmlFor="exam-track">
                    For
                </label>
                <select
                    id="exam-track"
                    className="field"
                    value={data.track_id}
                    onChange={(e) => setData('track_id', e.target.value ? Number(e.target.value) : '')}
                >
                    <option value="">Every student</option>
                    {levels.map((level) => (
                        <optgroup key={level} label={level}>
                            {tracks
                                .filter((t) => (t.level?.name_en ?? '') === level)
                                .map((t) => (
                                    <option key={t.id} value={t.id}>
                                        {[level, t.name_en].filter(Boolean).join(' · ')}
                                    </option>
                                ))}
                        </optgroup>
                    ))}
                </select>
                {errors.track_id && <p className="mt-1 text-sm text-bad">{errors.track_id}</p>}
            </div>

            <div className="grid grid-cols-2 gap-3">
                <div>
                    <label className="label" htmlFor="exam-minutes">
                        Minutes
                    </label>
                    <input
                        id="exam-minutes"
                        type="number"
                        min={5}
                        max={300}
                        className="field"
                        value={data.duration_minutes}
                        onChange={(e) => setData('duration_minutes', Number(e.target.value))}
                    />
                    {errors.duration_minutes && <p className="mt-1 text-sm text-bad">{errors.duration_minutes}</p>}
                </div>
                <div>
                    <label className="label" htmlFor="exam-negative">
                        Cut per wrong
                    </label>
                    <select
                        id="exam-negative"
                        className="field"
                        value={data.negative_mark}
                        onChange={(e) => setData('negative_mark', Number(e.target.value))}
                    >
                        {[0, 0.25, 0.5, 1].map((n) => (
                            <option key={n} value={n}>
                                {n === 0 ? 'None' : `−${n}`}
                            </option>
                        ))}
                    </select>
                </div>
            </div>

            {live && (
                <>
                    <div>
                        <label className="label" htmlFor="exam-starts">
                            Opens (Bangladesh time)
                        </label>
                        <input
                            id="exam-starts"
                            type="datetime-local"
                            className="field"
                            value={data.starts_at}
                            onChange={(e) => setData('starts_at', e.target.value)}
                        />
                        {errors.starts_at && <p className="mt-1 text-sm text-bad">{errors.starts_at}</p>}
                    </div>
                    <div>
                        <label className="label" htmlFor="exam-ends">
                            Closes (Bangladesh time)
                        </label>
                        <input
                            id="exam-ends"
                            type="datetime-local"
                            className="field"
                            value={data.ends_at}
                            onChange={(e) => setData('ends_at', e.target.value)}
                        />
                        {errors.ends_at && <p className="mt-1 text-sm text-bad">{errors.ends_at}</p>}
                    </div>
                    <p className="text-xs text-mute sm:col-span-2">
                        A student who starts late still has to finish by the closing time. Keep the window a little
                        longer than the exam so everyone gets the full time.
                    </p>
                </>
            )}

            <div className="sm:col-span-2">
                <label className="label" htmlFor="exam-description">
                    Instructions (optional)
                </label>
                <textarea
                    id="exam-description"
                    rows={3}
                    className="field"
                    value={data.description}
                    onChange={(e) => setData('description', e.target.value)}
                    placeholder="Syllabus: chapters 1–3."
                />
            </div>

            <details
                className="rounded-xl border border-line p-4 sm:col-span-2"
                open={!!errors.entry_minutes || undefined}
            >
                <summary className="cursor-pointer text-sm font-semibold">
                    More options <span className="font-normal text-mute">(late entry, shuffling, one device)</span>
                </summary>
                <div className="mt-4 space-y-4">
                    {live && (
                        <div>
                            <label className="label" htmlFor="exam-entry">
                                Late entry (minutes after opening)
                            </label>
                            <input
                                id="exam-entry"
                                type="number"
                                min={0}
                                max={600}
                                className="field"
                                value={data.entry_minutes}
                                onChange={(e) => setData('entry_minutes', Number(e.target.value))}
                            />
                            <p className="mt-1 text-xs text-mute">0 lets students begin any time until it closes.</p>
                            {errors.entry_minutes && <p className="mt-1 text-sm text-bad">{errors.entry_minutes}</p>}
                        </div>
                    )}
                    <fieldset className="space-y-2 sm:col-span-2">
                        <legend className="label">Fair play</legend>
                        {(
                            [
                                ['shuffle_questions', 'Shuffle the question order for each student'],
                                ['shuffle_options', 'Shuffle the options of each question for each student'],
                                [
                                    'one_device',
                                    'One device per sitting: a second phone or browser must take the sitting over, which stops the first',
                                ],
                            ] as const
                        ).map(([name, label]) => (
                            <label key={name} className="flex items-center gap-2 text-sm">
                                <input
                                    type="checkbox"
                                    checked={data[name]}
                                    onChange={(e) => setData(name, e.target.checked)}
                                />
                                {label}
                            </label>
                        ))}
                        <p className="text-xs text-mute">
                            Marking follows the chosen option, not its place, so shuffled sheets are marked the same.
                            Times a student leaves the exam screen are counted on the results below.
                        </p>
                    </fieldset>
                </div>
            </details>

            <div className="flex flex-wrap items-center justify-end gap-3 sm:col-span-2">
                {status && isDirty && <p className="text-sm text-warn">You have changes that are not saved.</p>}
                <button className="btn-pri" disabled={processing}>
                    {submit}
                </button>
            </div>
        </form>
    );
}
