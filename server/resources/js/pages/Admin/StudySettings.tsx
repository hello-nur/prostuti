import { useForm } from '@inertiajs/react';
import AdminLayout from '@/layouts/AdminLayout';

type Study = Record<string, number | number[]>;

const fields: { key: string; label: string; help: string; min: number; max: number }[] = [
    {
        key: 'daily_count',
        label: 'Questions per Daily Dose',
        help: 'How many questions each day’s set has.',
        min: 3,
        max: 50,
    },
    {
        key: 'review_share',
        label: 'Most review questions (%)',
        help: 'The largest share of a Daily Dose that due review questions may fill.',
        min: 0,
        max: 100,
    },
    { key: 'xp_correct', label: 'XP per right answer', help: 'Paid for every right answer.', min: 0, max: 1000 },
    {
        key: 'xp_review',
        label: 'XP per review',
        help: 'Extra for a review question now answered right.',
        min: 0,
        max: 1000,
    },
    { key: 'xp_daily', label: 'XP per finished Daily Dose', help: 'Paid once a day.', min: 0, max: 1000 },
    {
        key: 'xp_mock',
        label: 'XP per finished mock test',
        help: 'Paid when a mock test is submitted.',
        min: 0,
        max: 1000,
    },
    {
        key: 'freeze_after',
        label: 'Days in a row that earn a freeze',
        help: 'A freeze covers one missed day by itself. 0 turns freezes off.',
        min: 0,
        max: 60,
    },
    { key: 'max_freezes', label: 'Most freezes a student can hold', help: 'Usually 1: one a week.', min: 0, max: 10 },
    {
        key: 'practised_after',
        label: 'Answers for “Practised”',
        help: 'Answers in a chapter before it shows as Practised.',
        min: 1,
        max: 500,
    },
    {
        key: 'strong_score',
        label: 'Score for “Strong” (%)',
        help: 'Share right over the latest 30 answers.',
        min: 1,
        max: 100,
    },
    {
        key: 'mastered_score',
        label: 'Score for “Mastered” (%)',
        help: 'Also needs practice on different days.',
        min: 1,
        max: 100,
    },
    {
        key: 'mastery_answers',
        label: 'Answers before Strong or Mastered',
        help: 'So two lucky answers do not count as mastery.',
        min: 1,
        max: 500,
    },
    {
        key: 'mastery_days',
        label: 'Different days for “Mastered”',
        help: 'Sessions on this many different days.',
        min: 1,
        max: 30,
    },
    {
        key: 'decay_after_days',
        label: 'Days before scores start to fall',
        help: 'A chapter left alone this long starts losing points.',
        min: 1,
        max: 365,
    },
    {
        key: 'decay_per_week',
        label: 'Points lost per week after that',
        help: '0 turns the fall off.',
        min: 0,
        max: 50,
    },
    { key: 'xp_level', label: 'XP per level reached', help: 'Paid once for each chapter level.', min: 0, max: 1000 },
];

export default function StudySettings({ study, defaults }: { study: Study; defaults: Study }) {
    const form = useForm<Study>({ ...study, review_steps: (study.review_steps as number[] | null) ?? [1, 3, 7, 21] });
    const { data, setData, errors } = form;
    const steps = data.review_steps as number[];

    return (
        <AdminLayout title="Points and streaks">
            <form
                className="max-w-3xl space-y-6"
                onSubmit={(e) => {
                    e.preventDefault();
                    form.put('/admin/study-settings', { preserveScroll: true });
                }}
            >
                <div className="flex flex-wrap items-end justify-between gap-3">
                    <div>
                        <h1 className="text-2xl font-bold">Points and streaks · পয়েন্ট ও স্ট্রিক</h1>
                        <p className="mt-1 text-sm text-mute">
                            The Daily Dose, XP and streak rules for the website and the app. Changes apply within a
                            minute.
                        </p>
                    </div>
                    <button className="btn-pri" disabled={form.processing}>
                        Save
                    </button>
                </div>
                <div className="card grid gap-4 p-5 sm:grid-cols-2">
                    {fields
                        .filter((f) => f.key in data)
                        .map((f) => (
                            <label key={f.key} className="block text-sm">
                                <span className="font-medium">{f.label}</span>
                                <input
                                    type="number"
                                    className="field mt-1"
                                    min={f.min}
                                    max={f.max}
                                    value={data[f.key] as number}
                                    onChange={(e) => setData(f.key, Number(e.target.value))}
                                />
                                <span className="mt-1 block text-xs text-mute">
                                    {f.help} Default {String(defaults[f.key])}.
                                </span>
                                {errors[f.key] && <span className="block text-bad">{errors[f.key]}</span>}
                            </label>
                        ))}
                    <label className="block text-sm sm:col-span-2">
                        <span className="font-medium">Spaced review gaps (days) · রিভিউয়ের বিরতি</span>
                        <input
                            className="field mt-1"
                            inputMode="numeric"
                            defaultValue={steps.join(', ')}
                            onChange={(e) =>
                                setData(
                                    'review_steps',
                                    e.target.value
                                        .split(/[^0-9]+/)
                                        .filter(Boolean)
                                        .map(Number),
                                )
                            }
                        />
                        <span className="mt-1 block text-xs text-mute">
                            A wrong answer comes back after the first gap; each right answer moves it to the next, and
                            after the last it is learnt. Default {(defaults.review_steps as number[]).join(', ')}.
                        </span>
                        {(errors.review_steps || errors['review_steps.0']) && (
                            <span className="block text-bad">{errors.review_steps || errors['review_steps.0']}</span>
                        )}
                    </label>
                </div>
            </form>
        </AdminLayout>
    );
}
