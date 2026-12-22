import { Form, Link } from '@inertiajs/react';
import { dateText, scoreText } from '@/components/format';
import { say, t } from '@/lib/lang';
import AppLayout from '@/layouts/AppLayout';
import type { Attempt, Track } from '@/types';

export default function Placement({
    track,
    last,
}: {
    track: Track & { placement_count: number; placement_minutes: number };
    last: Attempt | null;
}) {
    return (
        <AppLayout title={t('Placement test')}>
            <section className="card mx-auto mt-4 max-w-xl p-6 text-center">
                <p className="text-4xl" aria-hidden="true">
                    🧭
                </p>
                <h1 className="mt-2 text-2xl font-bold">{t('Find your starting point')}</h1>
                <p className="mt-2 text-mute">
                    {t(
                        '{0} questions from across {1} in {2} minutes. Chapters you already know are marked Strong, so your Daily Dose starts where you need it.',
                        track.placement_count,
                        say(track.name_en, track.name_bn),
                        track.placement_minutes,
                    )}
                </p>
                <Form action="/placement" method="post" className="mt-5">
                    {({ processing }) => (
                        <button className="btn-pri w-full" disabled={processing}>
                            {last ? t('Take it again') : t('Start the test')}
                        </button>
                    )}
                </Form>
                <Link href="/dashboard" className="mt-3 inline-block text-sm text-mute hover:text-pri">
                    {last ? t('Back to home') : t('Skip for now')}
                </Link>
                {last && (
                    <p className="mt-4 text-xs text-mute">
                        {t('Last taken {0}: {1}.', dateText(last.started_at), scoreText(last))}{' '}
                        <Link href={`/tests/${last.id}`} className="text-pri hover:underline">
                            {t('See answers')}
                        </Link>
                    </p>
                )}
            </section>
        </AppLayout>
    );
}
