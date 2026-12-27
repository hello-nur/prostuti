import { Link, useForm, usePage } from '@inertiajs/react';
import Pager from '@/components/Pager';
import { AIKeyNeeded } from '@/components/AIHelp';
import StaffIELTSLink from '@/components/StaffIELTSLink';
import { dateLocale, t } from '@/lib/lang';
import AppLayout from '@/layouts/AppLayout';
import type { SharedProps, Paginated } from '@/types';

interface Past {
    id: number;
    status: string;
    bands: { overall: number } | null;
    created_at: string;
}

export default function Speaking({
    past,
    current,
    used,
    limit,
    closed,
    ready,
}: {
    past: Paginated<Past>;
    current: number | null;
    used: number;
    limit: number;
    closed: string;
    ready: boolean;
}) {
    // With no questions yet, a key would not help.
    const needsKey = usePage<SharedProps>().props.aiState === 'needs_key' && ready;
    const form = useForm({});

    return (
        <AppLayout title={t('IELTS Speaking')}>
            <h1 className="text-2xl font-bold">{t('IELTS Speaking')}</h1>
            <p className="mt-1 text-sm text-mute">
                {t(
                    'A practice test in three parts like the real one: a short interview, a one-to-two minute talk from a cue card, and a discussion. Answer each question aloud. A speech-to-text model writes down what you said and the AI estimates your bands for fluency, vocabulary, grammar and pronunciation. It is practice guidance, not an official score.',
                )}
                {limit > 0 && ` · ${t('{0}/{1} today', used, limit)}`}
            </p>
            <p className="mt-2 text-sm text-mute">
                {t('Recordings are deleted once they are scored, unless you choose to keep them.')}
            </p>

            {needsKey && <AIKeyNeeded />}
            <div className={`card mt-6 p-5 ${needsKey ? 'hidden' : ''}`}>
                {current ? (
                    <Link href={`/ielts/speaking/${current}`} className="btn-pri">
                        {t('Continue your test')}
                    </Link>
                ) : closed ? (
                    <>
                        <p className="text-sm">{closed}</p>
                        <StaffIELTSLink />
                    </>
                ) : (
                    <form
                        onSubmit={(e) => {
                            e.preventDefault();
                            form.post('/ielts/speaking');
                        }}
                    >
                        <button className="btn-pri" disabled={form.processing}>
                            {t('Start a Speaking test')}
                        </button>
                        {(form.errors as Record<string, string>).test && (
                            <p className="mt-2 text-sm text-bad">{(form.errors as Record<string, string>).test}</p>
                        )}
                    </form>
                )}
            </div>

            {past.total > 0 && (
                <section data-list className="mt-6">
                    <h2 className="font-semibold">{t('Your tests')}</h2>
                    <ul className="mt-2 grid gap-2">
                        {past.data.map((test) => (
                            <li key={test.id}>
                                <Link
                                    href={`/ielts/speaking/${test.id}`}
                                    className="card flex justify-between p-3 text-sm"
                                >
                                    <span>
                                        {new Date(test.created_at).toLocaleDateString(dateLocale, {
                                            day: 'numeric',
                                            month: 'short',
                                        })}
                                    </span>
                                    <span className="font-semibold">
                                        {test.bands
                                            ? t('Band {0}', test.bands.overall)
                                            : test.status === 'failed'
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
