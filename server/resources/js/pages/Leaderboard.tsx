import { place } from '@/lang/places';
import HelpLink from '@/components/HelpLink';
import { Link, router } from '@inertiajs/react';
import RankTable from '@/components/RankTable';
import { dateLocale, say, t } from '@/lib/lang';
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
    const since = new Date(week_started).toLocaleDateString(dateLocale, {
        timeZone: 'Asia/Dhaka',
        weekday: 'long',
        day: 'numeric',
        month: 'long',
    });

    return (
        <AppLayout title={t('Leaderboard')}>
            {league && (
                <div className="mb-4 flex gap-2" role="group" aria-label={t('Which board')}>
                    <button
                        className={filters.view === 'league' ? 'btn-pri py-2' : 'btn-soft py-2'}
                        onClick={() => showView('league')}
                    >
                        {t('My league')}
                    </button>
                    <button
                        className={filters.view === 'national' ? 'btn-pri py-2' : 'btn-soft py-2'}
                        onClick={() => showView('national')}
                    >
                        {t('National')}
                    </button>
                </div>
            )}
            {league && filters.view === 'league' ? <LeagueView league={league} /> : <National />}
        </AppLayout>
    );

    function National() {
        return (
            <>
                <h1 className="text-2xl font-bold">{t("This week's leaderboard")}</h1>
                <p className="mt-1 text-sm text-mute">
                    {t(
                        '{0} students ranked by correct answers since {1}. Every practice set, mock test and exam counts. It starts again each Saturday.',
                        say(track.name_en, track.name_bn),
                        since,
                    )}
                </p>

                <div className="mt-4 flex flex-wrap gap-2" role="group" aria-label={t('Where to rank')}>
                    <button className={district === '' ? 'btn-pri py-2' : 'btn-soft py-2'} onClick={() => pick('')}>
                        {t('Nationwide')}
                    </button>
                    {my_district && (
                        <button
                            className={district === my_district ? 'btn-pri py-2' : 'btn-soft py-2'}
                            onClick={() => pick(my_district)}
                        >
                            {place(my_district)}
                        </button>
                    )}
                    <select
                        className="field w-auto"
                        aria-label={t('Another district')}
                        value={district && district !== my_district ? district : ''}
                        onChange={(e) => pick(e.target.value)}
                    >
                        <option value="">{t('Another district…')}</option>
                        {districts.map((d) => (
                            <option key={d} value={d}>
                                {place(d)}
                            </option>
                        ))}
                    </select>
                </div>

                <div className="mt-4">
                    <RankTable ranks={ranks} mine={mine} unit={t('Correct')} />
                </div>

                {!mine && (
                    <p className="mt-4 text-sm text-mute">
                        {t('You are not on the board this week yet.')}{' '}
                        <Link href="/tests/new" className="text-pri hover:underline">
                            {t('Answer a few questions')}
                        </Link>{' '}
                        {t('to join.')}
                    </p>
                )}
                {!my_district && (
                    <p className="mt-2 text-xs text-mute">
                        {t('Add your district in')}{' '}
                        <Link href="/profile" className="text-pri hover:underline">
                            {t('Profile')}
                        </Link>{' '}
                        {t('to see where you stand near home.')}
                    </p>
                )}
            </>
        );
    }
}

function LeagueView({ league }: { league: Standing }) {
    const ends = new Date(league.ends_at).toLocaleString(dateLocale, {
        timeZone: 'Asia/Dhaka',
        weekday: 'long',
        hour: 'numeric',
        minute: '2-digit',
        hour12: true,
    });
    return (
        <div>
            <h1 className="flex items-center gap-1 text-2xl font-bold">
                {t('{0} league', say(league.tier_en, league.tier_bn))}
                <HelpLink article="xp-and-leagues" />
            </h1>
            <p className="mt-1 text-sm text-mute">
                {t(
                    '{0} {1} of your group race for XP until {2}. The top {3} move up a league. Every right answer, Daily Dose and mock test earns XP.',
                    league.members,
                    league.members === 1 ? 'student' : 'students',
                    ends,
                    league.promote,
                )}
            </p>
            {league.last_week && (
                <p className="card mt-3 bg-ok-soft p-3 text-sm font-semibold">
                    {t('You moved up to {0}', say(league.last_week.tier_en, league.last_week.tier_bn))}
                </p>
            )}
            <div className="mt-4 grid grid-cols-3 gap-3 text-center">
                <div className="card p-3">
                    <b className="block text-2xl">{league.mine.xp}</b>
                    <span className="text-xs text-mute">{t('XP this week')}</span>
                </div>
                <div className="card p-3">
                    <b className="block text-2xl">{league.mine.xp > 0 ? t('Top {0}%', league.percentile) : '–'}</b>
                    <span className="text-xs text-mute">{t('of your league')}</span>
                </div>
                <div className="card p-3">
                    <b className="block text-2xl">{league.best}</b>
                    <span className="text-xs text-mute">{t('Personal best')}</span>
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
                                <span className="ml-2 text-xs text-ok">{t('▲ moving up')}</span>
                            )}
                        </span>
                        <span className="tabular-nums">{t('{0} XP', r.xp)}</span>
                    </li>
                ))}
            </ol>
            <p className="mt-3 text-xs text-mute">
                {t('Only the upper part of each league is listed. Every week is a fresh start')}
            </p>
        </div>
    );
}
