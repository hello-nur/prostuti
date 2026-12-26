import { useForm, usePage } from '@inertiajs/react';
import { useMemo, useState } from 'react';
import { AIKeyNeeded } from '@/components/AIHelp';
import { difficultyNames as levels } from '@/components/format';
import { useVersion } from '@/components/VersionSwitch';
import AppLayout from '@/layouts/AppLayout';
import { say, t } from '@/lib/lang';
import type { Chapter, SharedProps, Subject, Track } from '@/types';

export default function Create({
    subjects,
    chapters,
    enabled,
    limit,
    used,
    ownKey,
}: {
    ownKey: boolean;
    track: Track;
    subjects: Subject[];
    chapters: Chapter[];
    enabled: boolean;
    limit: number;
    used: number;
}) {
    const { aiState } = usePage<SharedProps>().props;
    const [subjectId, setSubjectId] = useState(subjects[0]?.id ?? 0);
    const version = useVersion();
    const form = useForm({ chapter_id: 0, count: 5, difficulty: 3, language: version as string });
    const own = useMemo(() => chapters.filter((c) => c.subject_id === subjectId), [chapters, subjectId]);
    const left = limit > 0 ? Math.max(0, limit - used) : null;

    return (
        <AppLayout title={t('AI practice')}>
            <div className="mx-auto max-w-xl">
                <h1 className="text-2xl font-bold">{t('AI practice')}</h1>
                <p className="mt-1 text-sm text-mute">
                    {t(
                        'Get a set of questions you have not seen, on one chapter. Past exam questions, where we have them, and checked AI ones come at once, and the AI writes the rest. A second AI checks every answer, and teachers review them later.',
                    )}
                </p>

                {aiState === 'needs_key' ? (
                    <AIKeyNeeded />
                ) : !enabled ? (
                    <p className="card mt-6 p-6 text-center text-mute">{t('AI practice is turned off right now.')}</p>
                ) : (
                    <form
                        className="card mt-6 space-y-4 p-5"
                        onSubmit={(e) => {
                            e.preventDefault();
                            form.post('/ai-practice');
                        }}
                    >
                        <div>
                            <label className="label" htmlFor="subject">
                                {t('Subject')}
                            </label>
                            <select
                                id="subject"
                                className="field"
                                value={subjectId}
                                onChange={(e) => {
                                    setSubjectId(Number(e.target.value));
                                    form.setData('chapter_id', 0);
                                }}
                            >
                                {subjects.map((s) => (
                                    <option key={s.id} value={s.id}>
                                        {say(s.name_en, s.name_bn)}
                                    </option>
                                ))}
                            </select>
                        </div>
                        <div>
                            <label className="label" htmlFor="chapter">
                                {t('Chapter')}
                            </label>
                            <select
                                id="chapter"
                                className="field"
                                value={form.data.chapter_id}
                                onChange={(e) => form.setData('chapter_id', Number(e.target.value))}
                            >
                                <option value={0}>{t('Choose a chapter…')}</option>
                                {own.map((c) => (
                                    <option key={c.id} value={c.id}>
                                        {c.number}. {c.name}
                                    </option>
                                ))}
                            </select>
                            {form.errors.chapter_id && (
                                <p className="mt-1 text-sm text-bad">{form.errors.chapter_id}</p>
                            )}
                        </div>
                        <div className="grid gap-4 sm:grid-cols-3">
                            <div>
                                <label className="label" htmlFor="count">
                                    {t('Questions')}
                                </label>
                                <select
                                    id="count"
                                    className="field"
                                    value={form.data.count}
                                    onChange={(e) => form.setData('count', Number(e.target.value))}
                                >
                                    {[3, 5, 10, 20, 30].map((n) => (
                                        <option key={n}>{n}</option>
                                    ))}
                                </select>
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
                                        <option key={l} value={i + 1}>
                                            {l}
                                        </option>
                                    ))}
                                </select>
                            </div>
                            <div>
                                <label className="label" htmlFor="language">
                                    {t('Language')}
                                </label>
                                <select
                                    id="language"
                                    className="field"
                                    value={form.data.language}
                                    onChange={(e) => form.setData('language', e.target.value)}
                                >
                                    <option value="bn">বাংলা</option>
                                    <option value="en">{t('English')}</option>
                                </select>
                            </div>
                        </div>
                        <div className="flex items-center justify-between gap-3">
                            <p className="text-xs text-mute">
                                {ownKey
                                    ? t('Using your own AI key, with no daily limit.')
                                    : left === null
                                      ? t('No daily limit.')
                                      : t('{0} of {1} sets left today.', left, limit)}
                            </p>
                            <button
                                className="btn-pri"
                                disabled={form.processing || !form.data.chapter_id || left === 0}
                            >
                                {t('Write my questions')}
                            </button>
                        </div>
                    </form>
                )}
            </div>
        </AppLayout>
    );
}
