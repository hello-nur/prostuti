import { Link, useForm, usePage } from '@inertiajs/react';
import { AIKeyNeeded, OwnKeyLink } from '@/components/AIHelp';
import { type CQPartInfo, partLabel } from '@/components/CQMarks';
import { dateLocale, t } from '@/lib/lang';
import { Bubble, QuestionSheetCard, QuestionStem } from '@/components/QuestionParts';
import MathText from '@/components/MathText';
import PastExamBadges from '@/components/PastExamBadges';
import AppLayout from '@/layouts/AppLayout';
import type { PastExam, SharedProps } from '@/types';

const numbers = [1, 2, 3, 4, 5, 6, 7, 8] as const;
type Key = `answer_${(typeof numbers)[number]}`;
type ImageKey = `image_${(typeof numbers)[number]}`;
type Fields = Record<Key, string> & Record<ImageKey, File | null>;

export default function Answer({
    question,
    image,
    used,
    limit,
    photos,
    closed,
    past,
    past_exams,
}: {
    question: { id: ID; type: string; stem: string; parts: CQPartInfo[] };
    image: string | null;
    used: number;
    limit: number;
    photos: boolean;
    closed: string;
    past_exams?: PastExam[] | null;
    past: { id: ID; status: string; created_at: string }[];
}) {
    const { aiState } = usePage<SharedProps>().props;
    const form = useForm<Fields>(
        Object.fromEntries(
            numbers.flatMap((n) => [
                [`answer_${n}`, ''],
                [`image_${n}`, null],
            ]),
        ) as Fields,
    );

    return (
        <AppLayout title={t('Write your answer')}>
            <Link href="/creative" className="text-sm text-pri hover:underline">
                {t('← Creative questions')}
            </Link>
            <h1 className="mt-2 text-2xl font-bold">{t('Write your answer')}</h1>
            <p className="mt-1 text-sm text-mute">
                {t(
                    photos
                        ? 'Type each part, or write on paper and add a clear photo. The AI marks each part like a board examiner and shows what was missing. {0}'
                        : 'Type each part. The AI marks each part like a board examiner and shows what was missing. {0}',
                    limit > 0 && t('{0} of {1} left today.', Math.max(limit - used, 0), limit),
                )}
            </p>

            <article className="mt-4">
                <QuestionSheetCard>
                    {past_exams && (
                        <p className="mb-3 flex flex-wrap gap-2">
                            <PastExamBadges exams={past_exams} />
                        </p>
                    )}
                    <QuestionStem text={question.stem} image={image} alt={t('Picture for this question')} />
                </QuestionSheetCard>
            </article>

            {aiState === 'needs_key' ? (
                <AIKeyNeeded />
            ) : closed ? (
                <p className="card mt-4 p-4 text-sm">{closed}</p>
            ) : (
                <form
                    className="mt-4 grid gap-4"
                    onSubmit={(e) => {
                        e.preventDefault();
                        form.post(`/creative/${question.id}/answers`, { forceFormData: true });
                    }}
                >
                    {question.parts.map((p) => {
                        const key = `answer_${p.part}` as Key;
                        const img = `image_${p.part}` as ImageKey;
                        return (
                            <label key={p.id} className="card grid gap-2 p-4 text-sm">
                                <span className="flex items-start gap-3 text-base">
                                    <Bubble>{partLabel(question.type, p.part).replace(')', '')}</Bubble>
                                    <span className="min-w-0 flex-1 overflow-x-auto overflow-y-hidden pt-1.5">
                                        <MathText text={p.prompt} />
                                    </span>
                                    <span className="chip mt-1.5 shrink-0 bg-line text-ink">
                                        {p.marks === 1 ? t('1 mark') : t('{0} marks', p.marks)}
                                    </span>
                                </span>
                                <textarea
                                    className="field h-28"
                                    value={form.data[key]}
                                    onChange={(e) => form.setData(key, e.target.value)}
                                    placeholder={t('Your answer')}
                                />
                                {photos && (
                                    <span className="flex flex-wrap items-center gap-2 text-xs text-mute">
                                        {t('Or a photo of your handwriting:')}
                                        <input
                                            type="file"
                                            accept="image/jpeg,image/png,image/webp"
                                            capture="environment"
                                            onChange={(e) => form.setData(img, e.target.files?.[0] ?? null)}
                                        />
                                    </span>
                                )}
                                {form.errors[img] && <span className="text-xs text-bad">{form.errors[img]}</span>}
                            </label>
                        );
                    })}
                    {!photos && (
                        <p className="text-xs text-mute">
                            {t('Photos are not part of free AI.')} <OwnKeyLink />
                        </p>
                    )}
                    {form.errors.answer_1 && <p className="text-sm text-bad">{form.errors.answer_1}</p>}
                    <div>
                        <button className="btn-pri" disabled={form.processing}>
                            {form.processing ? t('Sending…') : t('Mark my answer')}
                        </button>
                    </div>
                </form>
            )}

            {past.length > 0 && (
                <p className="mt-6 text-sm text-mute">
                    {t('Earlier tries:')}{' '}
                    {past.map((a, i) => (
                        <span key={a.id}>
                            {i > 0 && ' · '}
                            <Link className="text-pri hover:underline" href={`/cq-answers/${a.id}`}>
                                {new Date(a.created_at).toLocaleDateString(dateLocale, {
                                    day: 'numeric',
                                    month: 'short',
                                })}
                            </Link>
                        </span>
                    ))}
                </p>
            )}
        </AppLayout>
    );
}
