import { Form, Link } from '@inertiajs/react';
import { dateText, scoreText } from '@/components/format';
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
        <AppLayout title="Placement test">
            <section className="card mx-auto mt-4 max-w-xl p-6 text-center">
                <p className="text-4xl" aria-hidden="true">
                    🧭
                </p>
                <h1 className="mt-2 text-2xl font-bold">Find your starting point · কোথা থেকে শুরু করবে</h1>
                <p className="mt-2 text-mute">
                    {track.placement_count} questions from across {track.name_en} in {track.placement_minutes} minutes.
                    Chapters you already know are marked Strong, so your Daily Dose starts where you need it.
                </p>
                <p className="mt-1 text-sm text-mute">
                    {track.placement_minutes} মিনিটে {track.placement_count}টি প্রশ্ন। যা জানো তা বাদ দিয়ে তোমার ডেইলি ডোজ শুরু
                    হবে।
                </p>
                <Form action="/placement" method="post" className="mt-5">
                    {({ processing }) => (
                        <button className="btn-pri w-full" disabled={processing}>
                            {last ? 'Take it again' : 'Start the test'} · শুরু করো
                        </button>
                    )}
                </Form>
                <Link href="/dashboard" className="mt-3 inline-block text-sm text-mute hover:text-pri">
                    {last ? 'Back to home' : 'Skip for now'} · {last ? 'হোমে ফেরো' : 'এখন না'}
                </Link>
                {last && (
                    <p className="mt-4 text-xs text-mute">
                        Last taken {dateText(last.started_at)}: {scoreText(last)}.{' '}
                        <Link href={`/tests/${last.id}`} className="text-pri hover:underline">
                            See answers
                        </Link>
                    </p>
                )}
            </section>
        </AppLayout>
    );
}
