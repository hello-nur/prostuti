import { Link, router } from '@inertiajs/react';
import RankTable from '@/components/RankTable';
import AppLayout from '@/layouts/AppLayout';
import type { RankRow, Track } from '@/types';

export interface LeagueRow {
    rank: number;
    user_id: number;
    name: string;
    xp: number;
}

export interface Standing {
    league: { id: number; tier: number };
    tier_en: string;
    tier_bn: string;
    top_tier: boolean;
    ends_at: string;
    rows: LeagueRow[];
    mine: LeagueRow;
    members: number;
    promote: number;
    percentile: number;
    best: number;
    last_week: { tier_en: string; tier_bn: string; rank: number | null } | null;
}

export default function Leaderboard({
    league,
    ranks,
    mine,
    track,
    filters,
    districts,
    my_district,
    week_started,
}: {
    league: Standing | null;
    ranks: RankRow[];
    mine: RankRow | null;
    track: Track;
    filters: { district: string; view: string };
    districts: string[];
    my_district: string;
    week_started: string;
}) {
    const district = filters.district ?? '';
    const pick = (d: string) =>
        router.get(
            '/leaderboard',
            { view: 'national', district: d || undefined },
            { preserveScroll: true, preserveState: true },
        );
    const showView = (v: string) => router.get('/leaderboard', { view: v }, { preserveScroll: true });
    const since = new Date(week_started).toLocaleDateString('en-GB', {
        timeZone: 'Asia/Dhaka',
        weekday: 'long',
        day: 'numeric',
        month: 'long',
    });

    return (
        <AppLayout title="Leaderboard">
            {league && (
                <div className="mb-4 flex gap-2" role="group" aria-label="Which board">
                    <button
                        className={filters.view === 'league' ? 'btn-pri py-2' : 'btn-soft py-2'}
                        onClick={() => showView('league')}
                    >
                        My league · আমার লিগ
                    </button>
                    <button
                        className={filters.view === 'national' ? 'btn-pri py-2' : 'btn-soft py-2'}
                        onClick={() => showView('national')}
                    >
                        National · জাতীয়
                    </button>
                </div>
            )}
            {league && filters.view === 'league' ? <LeagueView league={league} /> : <National />}
        </AppLayout>
    );

    function National() {
        return (
            <>
                <h1 className="text-2xl font-bold">This week's leaderboard</h1>
                <p className="mt-1 text-sm text-mute">
                    {track.name_en} students ranked by correct answers since {since}. Every practice set, mock test and
                    exam counts. It starts again each Saturday.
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
            </>
        );
    }
}

function LeagueView({ league }: { league: Standing }) {
    const ends = new Date(league.ends_at).toLocaleString('en-GB', {
        timeZone: 'Asia/Dhaka',
        weekday: 'long',
        hour: 'numeric',
        minute: '2-digit',
        hour12: true,
    });
    return (
        <div>
            <h1 className="text-2xl font-bold">
                {league.tier_en} league · {league.tier_bn} লিগ
            </h1>
            <p className="mt-1 text-sm text-mute">
                {league.members} {league.members === 1 ? 'student' : 'students'} of your group race for XP until {ends}.
                The top {league.promote} move up a league. Every right answer, Daily Dose and mock test earns XP.
            </p>
            {league.last_week && (
                <p className="card mt-3 bg-ok-soft p-3 text-sm font-semibold">
                    You moved up to {league.last_week.tier_en} · তুমি {league.last_week.tier_bn} লিগে উঠেছ!
                </p>
            )}
            <div className="mt-4 grid grid-cols-3 gap-3 text-center">
                <div className="card p-3">
                    <b className="block text-2xl">{league.mine.xp}</b>
                    <span className="text-xs text-mute">XP this week · এই সপ্তাহে</span>
                </div>
                <div className="card p-3">
                    <b className="block text-2xl">{league.mine.xp > 0 ? `Top ${league.percentile}%` : '–'}</b>
                    <span className="text-xs text-mute">of your league · লিগে</span>
                </div>
                <div className="card p-3">
                    <b className="block text-2xl">{league.best}</b>
                    <span className="text-xs text-mute">Personal best · সেরা সপ্তাহ</span>
                </div>
            </div>
            <ol className="card mt-4 divide-y divide-line text-sm">
                {league.rows.map((r) => (
                    <li
                        key={r.user_id}
                        className={`flex items-center gap-3 px-4 py-2.5 ${r.user_id === league.mine.user_id ? 'bg-pri-soft/70 font-semibold' : ''}`}
                    >
                        <span className="w-6 text-right tabular-nums text-mute">{r.rank}</span>
                        <span className="min-w-0 flex-1 truncate">
                            {r.name}
                            {!league.top_tier && r.rank <= league.promote && (
                                <span className="ml-2 text-xs text-ok">▲ moving up</span>
                            )}
                        </span>
                        <span className="tabular-nums">{r.xp} XP</span>
                    </li>
                ))}
            </ol>
            <p className="mt-3 text-xs text-mute">
                Only the upper part of each league is listed. Every week is a fresh start · প্রতি সপ্তাহ নতুন শুরু।
            </p>
        </div>
    );
}
