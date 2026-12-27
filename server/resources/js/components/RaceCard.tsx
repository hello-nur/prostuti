import { Link } from '@inertiajs/react';
import Icon from '@/components/Icon';
import { Face, medals, timeLeft, type Racer } from '@/components/Podium';
import { say, t } from '@/lib/lang';
import type { NextPlace } from '@/types';

export interface WeekRace {
    board: 'league' | 'national';
    tier_en: string;
    tier_bn: string;
    top: Racer[];
    mine: Racer | null;
    next: NextPlace | null;
    players: number;
    ends_at: string;
    last: Racer | null;
}

/** What it takes to pass the student above, without naming them. */
export function nextText(next: NextPlace | null, league: boolean) {
    if (!next) return t('You are in first place. Keep going!');
    return league
        ? t('{0} more XP to pass No. {1}', next.gap, next.rank)
        : t('{0} more right answer{1} to pass No. {2}', next.gap, next.gap === 1 ? '' : 's', next.rank);
}

/** Home's look at the leaderboard: the week drawn as a race, each lane as long as the student's points. */
export default function RaceCard({ race, me }: { race: WeekRace; me: number }) {
    const league = race.board === 'league';
    const lanes = [...race.top];
    if (race.mine && !lanes.some((r) => r.user_id === me)) lanes.push(race.mine);
    const most = Math.max(1, ...lanes.map((r) => r.points));
    const points = (n: number) => (league ? t('{0} XP', n) : t('{0} right', n));

    return (
        <Link
            href={`/leaderboard?view=${race.board}`}
            className="card group block rounded-3xl p-4 outline-none hover:border-pri focus-visible:ring-2 focus-visible:ring-pri/40"
        >
            <div className="flex items-start justify-between gap-2">
                <div>
                    <h2 className="text-lg leading-tight font-bold">{t("This week's race")}</h2>
                    <p className="text-sm text-mute">
                        {league ? t('{0} league', say(race.tier_en, race.tier_bn)) : t('Nationwide')}
                        {race.players > 1 && ` · ${t('{0} student{1}', race.players, 's')}`}
                    </p>
                </div>
                <span className="chip shrink-0 bg-warn-soft text-warn">{timeLeft(race.ends_at)}</span>
            </div>

            <ol className="relative mt-3 space-y-2 pr-5">
                <li aria-hidden="true" className="finish-line absolute inset-y-0 right-0 w-2.5 rounded-sm" />
                {lanes.map((r) => (
                    <Lane
                        key={r.user_id}
                        who={r}
                        name={r.user_id === me ? t('You') : r.name}
                        mine={r.user_id === me}
                        points={points(r.points)}
                        share={r.points / most}
                    />
                ))}
                {/* An empty week shows three free lanes; a student who has not started sees their own waiting below the others. */}
                {lanes.length === 0
                    ? [1, 2, 3].map((n) => <OpenLane key={n} rank={String(n)} name={t('Empty place')} />)
                    : !race.mine && <OpenLane rank="–" name={t('You')} />}
            </ol>

            <p className="mt-3 flex items-center gap-2 border-t border-line pt-3 text-sm font-semibold">
                <span className="min-w-0 flex-1">
                    {race.mine
                        ? nextText(race.next, league)
                        : lanes.length
                          ? t('Your lane is waiting. Answer a few questions to start.')
                          : t('Nobody has a right answer yet. The first one takes first place.')}
                    {race.last && (
                        <span className="mt-0.5 block font-normal text-mute">
                            {t("Last week's winner: {0}, {1} right", race.last.name, race.last.points)}
                        </span>
                    )}
                </span>
                <Icon
                    name="arrow"
                    className="size-5 text-pri transition-transform duration-200 group-hover:translate-x-0.5"
                />
                <span className="sr-only">{t('See the leaderboard')}</span>
            </p>
        </Link>
    );
}

function OpenLane({ rank, name }: { rank: string; name: string }) {
    return (
        <li>
            <span className="flex items-baseline gap-1.5 text-sm text-mute">
                <span className="min-w-4 tabular-nums">{rank}</span>
                {name}
            </span>
            <span className="mt-1 flex h-7 items-center">
                <span className="size-7 shrink-0 rounded-full border-2 border-dashed border-pri" />
                <span className="flex-1 border-t-2 border-dashed border-line" />
            </span>
        </li>
    );
}

function Lane({
    who,
    name,
    mine,
    points,
    share,
}: {
    who: Racer;
    name: string;
    mine: boolean;
    points: string;
    share: number;
}) {
    return (
        <li>
            <span className={`flex items-baseline gap-1.5 text-sm ${mine ? 'font-bold text-pri' : 'font-semibold'}`}>
                <span className="min-w-4 tabular-nums">{who.rank}</span>
                <span className="min-w-0 flex-1 truncate">{name}</span>
                <span className="shrink-0 font-normal text-mute tabular-nums">{points}</span>
            </span>
            <span className="mt-1 flex h-7 items-center rounded-full bg-bg">
                {/* The picture stands at the front of its lane, so the bar keeps room for it at zero points. */}
                <span
                    className={`flex h-3 items-center justify-end rounded-full ${mine ? 'bg-pri' : (medals[who.rank - 1] ?? 'bg-line')}`}
                    style={{ width: `calc(1.75rem + (100% - 1.75rem) * ${share})` }}
                >
                    <Face who={who} className="size-7 text-xs ring-2 ring-card" />
                </span>
            </span>
        </li>
    );
}
