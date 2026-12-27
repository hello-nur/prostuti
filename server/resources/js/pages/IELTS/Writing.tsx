import { Link, useForm, usePage } from '@inertiajs/react';
import Pager from '@/components/Pager';
import { AIKeyNeeded } from '@/components/AIHelp';
import StaffIELTSLink from '@/components/StaffIELTSLink';
import { t } from '@/lib/lang';
import AppLayout from '@/layouts/AppLayout';
import type { SharedProps, Paginated } from '@/types';

interface Prompt {
    id: number;
    task: number;
    stem: string;
    image: string | null;
}

interface Past {
    id: number;
    task: number;
    status: string;
    words: number;
    bands: { overall: number } | null;
    created_at: string;
}

export default function Writing({
    prompts,
    past,
    used,
    limit,
    closed,
}: {
    prompts: Prompt[];
    past: Paginated<Past>;
    used: number;
    limit: number;
    closed: string;
}) {
    const { aiState } = usePage<SharedProps>().props;
    const form = useForm({ question_id: prompts[0]?.id ?? 0, essay: '' });
    const chosen = prompts.find((p) => p.id === form.data.question_id);
    const words = form.data.essay.trim() ? form.data.essay.trim().split(/\s+/).length : 0;
    const need = chosen?.task === 1 ? 150 : 250;

    return (
        <AppLayout title={t('IELTS Writing')}>
            <h1 className="text-2xl font-bold">{t('IELTS Writing')}</h1>
            <p className="mt-1 text-sm text-mute">
                {t(
                    'Write your answer and the AI scores it against the four public band criteria: Task Achievement or Response, Coherence and Cohesion, Lexical Resource, and Grammatical Range and Accuracy. It is practice guidance, not an official score.',
                )}
                {limit > 0 && ` · ${t('{0}/{1} today', used, limit)}`}
            </p>

            {prompts.length === 0 ? (
                <div className="card mt-6 p-6 text-center">
                    <p className="font-semibold">{t('Writing tasks are coming soon')}</p>
                    <p className="mt-1 text-sm text-mute">
                        {t('We are still adding tasks. Please come back in a few days.')}
                    </p>
                    <StaffIELTSLink />
                </div>
            ) : aiState === 'needs_key' ? (
                <AIKeyNeeded />
            ) : (
                <form
                    className="card mt-6 space-y-4 p-5"
                    onSubmit={(e) => {
                        e.preventDefault();
                        form.post('/ielts/writing');
                    }}
                >
                    <label className="block text-sm">
                        <span className="font-medium">{t('Task')}</span>
                        <select
                            className="field mt-1"
                            value={form.data.question_id}
                            onChange={(e) => form.setData('question_id', Number(e.target.value))}
                        >
                            {prompts.map((p) => (
                                <option key={p.id} value={p.id}>
                                    {t('Task {0}: {1}{2}', p.task, p.stem.slice(0, 80), p.stem.length > 80 ? '…' : '')}
                                </option>
                            ))}
                        </select>
                    </label>
                    {chosen && (
                        <div className="rounded-lg bg-bg p-4 text-sm whitespace-pre-line">
                            {chosen.stem}
                            {chosen.image && (
                                <img src={chosen.image} alt={t('Task 1 chart')} className="mt-3 max-h-80 rounded-lg" />
                            )}
                        </div>
                    )}
                    <label className="block text-sm">
                        <span className="font-medium">{t('Your answer')}</span>
                        <textarea
                            className="field mt-1 h-72"
                            value={form.data.essay}
                            onChange={(e) => form.setData('essay', e.target.value)}
                        />
                        <span className={`text-xs ${words < need ? 'text-warn' : 'text-ok'}`}>
                            {t('{0} words · aim for at least {1}', words, need)}
                        </span>
                        {form.errors.essay && <span className="block text-bad">{form.errors.essay}</span>}
                    </label>
                    {closed && <p className="text-sm text-warn">{closed}</p>}
                    <button className="btn-pri px-5 py-2" disabled={form.processing || !!closed}>
                        {t('Score my answer')}
                    </button>
                </form>
            )}

            {past.total > 0 && (
                <section data-list className="mt-8">
                    <h2 className="font-semibold">{t('Your answers')}</h2>
                    <ul className="card mt-2 divide-y divide-line text-sm">
                        {past.data.map((w) => (
                            <li key={w.id}>
                                <Link
                                    href={`/ielts/writing/${w.id}`}
                                    className="flex justify-between p-3 hover:bg-pri-soft/40"
                                >
                                    <span>{t('Task {0} · {1} words', w.task, w.words)}</span>
                                    <span className="font-semibold">
                                        {w.status === 'scored'
                                            ? t('Band {0}', w.bands?.overall)
                                            : w.status === 'failed'
                                              ? t('Could not score')
                                              : t('Scoring…')}
                                    </span>
                                </Link>
                            </li>
                        ))}
                    </ul>
                    <Pager page={past} />
                </section>
            )}
        </AppLayout>
    );
}
