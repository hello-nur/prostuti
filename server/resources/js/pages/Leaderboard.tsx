import { Link, router } from '@inertiajs/react';
import RankTable from '@/components/RankTable';
import AppLayout from '@/layouts/AppLayout';
import type { RankRow, Track } from '@/types';

export default function Leaderboard({
    ranks,
    mine,
    track,
    filters,
    districts,
    my_district,
    week_started,
}: {
    ranks: RankRow[];
    mine: RankRow | null;
    track: Track;
    filters: { district: string };
    districts: string[];
    my_district: string;
    week_started: string;
}) {
    const district = filters.district ?? '';
    const pick = (d: string) =>
        router.get('/leaderboard', { district: d || undefined }, { preserveScroll: true, preserveState: true });
    const since = new Date(week_started).toLocaleDateString('en-GB', {
        timeZone: 'Asia/Dhaka',
        weekday: 'long',
        day: 'numeric',
        month: 'long',
    });

    return (
        <AppLayout title="Leaderboard">
            <h1 className="text-2xl font-bold">This week's leaderboard</h1>
            <p className="mt-1 text-sm text-mute">
                {track.name_en} students ranked by correct answers since {since}. Every practice set, mock test and exam
                counts. It starts again each Saturday.
            </p>

            <div className="mt-4 flex flex-wrap gap-2" role="group" aria-label="Where to rank">
                <button className={district === '' ? 'btn-pri py-2' : 'btn-soft py-2'} onClick={() => pick('')}>
                    Nationwide
                </button>
                {my_district && (
                    <button
                        className={district === my_district ? 'btn-pri py-2' : 'btn-soft py-2'}
                        onClick={() => pick(my_district)}
                    >
                        {my_district}
                    </button>
                )}
                <select
                    className="field w-auto"
                    aria-label="Another district"
                    value={district && district !== my_district ? district : ''}
                    onChange={(e) => pick(e.target.value)}
                >
                    <option value="">Another district…</option>
                    {districts.map((d) => (
                        <option key={d}>{d}</option>
                    ))}
                </select>
            </div>

            <div className="mt-4">
                <RankTable ranks={ranks} mine={mine} unit="Correct" />
            </div>

            {!mine && (
                <p className="mt-4 text-sm text-mute">
                    You are not on the board this week yet.{' '}
                    <Link href="/tests/new" className="text-pri hover:underline">
                        Answer a few questions
                    </Link>{' '}
                    to join.
                </p>
            )}
            {!my_district && (
                <p className="mt-2 text-xs text-mute">
                    Add your district in{' '}
                    <Link href="/profile" className="text-pri hover:underline">
                        Profile
                    </Link>{' '}
                    to see where you stand near home.
                </p>
            )}
        </AppLayout>
    );
}
