import { Link, router, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';
import HelpLink from '@/components/HelpLink';
import Icon from '@/components/Icon';
import Podium, { Face, timeLeft, type Racer } from '@/components/Podium';
import { nextText } from '@/components/RaceCard';
import MenuArt from '@/components/MenuArt';
import { useGroups } from '@/components/SiteNav';
import { place } from '@/lang/places';
import AppLayout from '@/layouts/AppLayout';
import { dateLocale, say, t } from '@/lib/lang';
import type { NextPlace, RankRow, SharedProps, Track } from '@/types';

export interface LeagueRow {
    rank: number;
    user_id: number;
    name: string;
    xp: number;
    avatar_icon: string | null;
}

export interface Standing {
    league: { id: number; tier: number };
    tier_en: string;
    tier_bn: string;
    top_tier: boolean;
    ends_at: string;
    rows: LeagueRow[];
    mine: LeagueRow;
    next: NextPlace | null;
    members: number;
    promote: number;
    percentile: number;
    best: number;
    last_week: { tier_en: string; tier_bn: string; rank: number | null } | null;
}

interface DistrictRow {
    rank: number;
    district: string;
    correct: number;
    students: number;
}

interface Props {
    league: Standing | null;
    ranks: RankRow[];
    mine: RankRow | null;
    next: NextPlace | null;
    players: number;
    last_week: RankRow[];
    race: DistrictRow[];
    /** Class 1–5 students see their own place only, never other children's names. */
    young: boolean;
    track: Track;
    filters: { district: string; view: string };
    districts: string[];
    my_district: string;
    week_started: string;
    week_ends: string;
}

const accuracy = (r: RankRow) => Math.round((r.correct * 100) / Math.max(1, r.correct + r.wrong));

const racer = (r: RankRow): Racer => ({ ...r, points: r.correct });

const pick = (district: string) =>
    router.get(
        '/leaderboard',
        { view: 'national', district: district || undefined },
        { preserveScroll: true, preserveState: true },
    );

const segment = (on: boolean) =>
    `min-h-11 rounded-xl px-4 text-sm font-semibold transition ${on ? 'bg-pri text-pri-ink' : 'text-mute hover:text-ink'}`;

export default function Leaderboard(props: Props) {
    const { league, filters } = props;
    const showView = (view: string) => router.get('/leaderboard', { view }, { preserveScroll: true });
    const inLeague = !!league && filters.view === 'league';

    return (
        <AppLayout title={t('Leaderboard')}>
            {league && (
                <div className="card mb-3 inline-flex gap-1 p-1" role="group" aria-label={t('Which board')}>
                    <button
                        className={segment(inLeague)}
                        aria-pressed={inLeague}
                        onClick={() => !inLeague && showView('league')}
                    >
                        {t('My league')}
                    </button>
                    <button
                        className={segment(!inLeague)}
                        aria-pressed={!inLeague}
                        onClick={() => inLeague && showView('national')}
                    >
                        {t('National')}
                    </button>
                </div>
            )}
            {inLeague ? <LeagueView league={league} /> : <National {...props} />}
        </AppLayout>
    );
}

/** The green board on top: what is raced for and where the student stands, beside the three steps. */
function Board({
    line,
    title,
    ends,
    note,
    podium,
    children,
}: {
    line: string;
    title: ReactNode;
    ends: string;
    note: string;
    podium?: ReactNode;
    children: ReactNode;
}) {
    return (
        <section className="rounded-3xl bg-board text-white">
            <div
                className={`grid gap-6 px-5 pt-5 sm:px-7 sm:pt-7 ${podium ? 'md:grid-cols-[minmax(0,1fr)_minmax(0,24rem)] md:gap-10' : ''}`}
            >
                <div className={podium ? 'md:pb-7' : 'pb-5 sm:pb-7'}>
                    <p className="flex flex-wrap items-center gap-x-3 gap-y-1.5 text-sm text-board-mute">
                        {line}
                        <span className="chip gap-1 bg-black/20 text-white">
                            <Icon name="timer" className="size-4" />
                            {timeLeft(ends)}
                        </span>
                    </p>
                    <div className="mt-2">{title}</div>
                    <p className="mt-1 text-board-mute">{note}</p>
                    <div className="mt-5 rounded-2xl bg-black/20 p-4">{children}</div>
                </div>
                {podium && <div className="flex items-end">{podium}</div>}
            </div>
        </section>
    );
}

/** The student's own place in one look, and the next step up. */
function MyPlace({ rank, facts, next }: { rank: number; facts: string[]; next: string }) {
    return (
        <>
            <div className="flex items-center gap-4">
                <b className="font-display text-5xl leading-none text-sun">
                    <span className="sr-only">{t('Your place')} </span>
                    {rank}
                </b>
                <div className="min-w-0">
                    <p className="font-semibold">{t('Your place')}</p>
                    <p className="text-sm text-board-mute">{facts.join(' · ')}</p>
                </div>
            </div>
            <p className="mt-3 font-semibold text-balance">{next}</p>
            <PractiseButton />
        </>
    );
}

function NoPlace({ text }: { text: string }) {
    return (
        <>
            <p className="font-semibold">{t('You are not on the board this week yet.')}</p>
            <p className="mt-0.5 text-sm text-board-mute">{text}</p>
            <PractiseButton />
        </>
    );
}

function PractiseButton() {
    return (
        <Link
            href="/tests/new"
            className="mt-3 inline-flex min-h-12 w-full items-center justify-center rounded-2xl bg-sun px-6 font-bold text-sun-ink outline-none transition hover:brightness-105 focus-visible:ring-4 focus-visible:ring-white/50 sm:w-auto"
        >
            {t('Answer a few questions')}
        </Link>
    );
}

function National({
    ranks,
    mine,
    next,
    players,
    last_week,
    race,
    young,
    track,
    filters,
    districts,
    my_district,
    week_started,
    week_ends,
}: Props) {
    const me = usePage<SharedProps>().props.auth.user!.id;
    const district = filters.district ?? '';
    const top = ranks.filter((r) => r.correct > 0).slice(0, 3);
    const rest = ranks.filter((r) => !top.includes(r));
    const outside = !young && mine && !ranks.some((r) => r.user_id === mine.user_id) ? mine : null;
    const since = new Date(week_started).toLocaleDateString(dateLocale, {
        timeZone: 'Asia/Dhaka',
        weekday: 'long',
        day: 'numeric',
        month: 'long',
    });
    const start =
        players === 0
            ? t('Nobody has a right answer yet. The first one takes first place.')
            : t('Every right answer moves you up.');
    const chip = (on: boolean) => (on ? 'btn-pri min-h-11' : 'btn-soft min-h-11');

    return (
        <>
            <Board
                line={say(track.name_en, track.name_bn)}
                title={<h1 className="text-3xl leading-tight font-bold">{t("This week's leaderboard")}</h1>}
                ends={week_ends}
                note={[
                    district ? place(district) : t('Nationwide'),
                    t('Right answers since {0}', since),
                    ...(players > 1 ? [t('{0} students in the race', players)] : []),
                    ...(players === 1 ? [t('1 student in the race')] : []),
                ].join(' · ')}
                podium={!young && <Podium top={top.map(racer)} me={me} points={(n) => t('{0} right', n)} />}
            >
                {mine ? (
                    <MyPlace
                        rank={mine.rank}
                        facts={[t('{0} right', mine.correct), t('{0}% correct', accuracy(mine))]}
                        next={nextText(next, false)}
                    />
                ) : (
                    <NoPlace text={start} />
                )}
            </Board>

            <div className="mt-4 flex flex-wrap gap-2" role="group" aria-label={t('Where to rank')}>
                <button className={chip(district === '')} aria-pressed={district === ''} onClick={() => pick('')}>
                    {t('Nationwide')}
                </button>
                {my_district && (
                    <button
                        className={chip(district === my_district)}
                        aria-pressed={district === my_district}
                        onClick={() => pick(my_district)}
                    >
                        {place(my_district)}
                    </button>
                )}
                <select
                    className="field min-h-11 w-auto"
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
                {!my_district && (
                    <Link href="/profile?section=info" className="btn min-h-11 text-pri hover:underline">
                        <Icon name="plus" className="size-4" />
                        {t('Add your district')}
                    </Link>
                )}
            </div>

            {!mine && <Ways />}

            {(rest.length > 0 || outside) && (
                <section className="mt-6" aria-labelledby="others">
                    <h2 id="others" className="mb-2 text-xl font-bold">
                        {t('Everyone else')}
                    </h2>
                    <ol className="card divide-y divide-line">
                        {rest.map((r) => (
                            <RankLine key={r.user_id} row={r} mine={r.user_id === me} />
                        ))}
                        {outside && <RankLine row={outside} mine />}
                    </ol>
                </section>
            )}

            <div className="mt-6 grid items-start gap-4 md:grid-cols-2">
                {race.length > 0 && <Districts race={race} mine={my_district} shown={district} />}
                {last_week.some((r) => r.correct > 0) && <LastWeek ranks={last_week} />}
                <Rules
                    rules={[
                        t('Every right answer in practice, mock tests and exams counts as one.'),
                        t('With equal right answers, fewer mistakes ranks higher.'),
                        t('Everyone starts again from zero each Saturday.'),
                    ]}
                />
            </div>
        </>
    );
}

function Line({
    rank,
    who,
    mine,
    under,
    points,
}: {
    rank: number;
    who: { name: string; avatar_icon?: string | null };
    mine: boolean;
    under?: string;
    points: string;
}) {
    return (
        <li className={`flex items-center gap-3 px-4 py-2.5 ${mine ? 'bg-pri-soft/70' : ''}`}>
            <span className="min-w-6 text-right font-semibold text-mute tabular-nums">{rank}</span>
            <Face who={who} />
            <span className="min-w-0 flex-1">
                <span className="block truncate font-semibold">
                    {who.name}
                    {mine && <span className="ml-1 text-sm font-normal text-pri">{t('(you)')}</span>}
                </span>
                {under && <span className="block truncate text-sm text-mute">{under}</span>}
            </span>
            <span className="shrink-0 font-semibold tabular-nums">{points}</span>
        </li>
    );
}

function RankLine({ row, mine }: { row: RankRow; mine: boolean }) {
    const under = [...(row.district ? [place(row.district)] : []), t('{0}% correct', accuracy(row))].join(' · ');

    return <Line rank={row.rank} who={row} mine={mine} under={under} points={t('{0} right', row.correct)} />;
}

/** Districts against each other. Pressing one opens its own board. */
function Districts({ race, mine, shown }: { race: DistrictRow[]; mine: string; shown: string }) {
    const most = Math.max(1, ...race.map((d) => d.correct));

    return (
        <section className="card p-5" aria-labelledby="districts">
            <h2 id="districts" className="text-lg font-bold">
                {t('Race between districts')}
            </h2>
            <p className="text-sm text-mute">{t('All right answers of your group, added up by district.')}</p>
            <ol className="mt-3 space-y-1">
                {race.map((d) => (
                    <li key={d.district}>
                        <button
                            type="button"
                            aria-pressed={shown === d.district}
                            onClick={() => pick(d.district)}
                            className="block w-full rounded-xl px-2 py-1.5 text-left outline-none hover:bg-pri-soft/60 focus-visible:ring-2 focus-visible:ring-pri/40"
                        >
                            <span className="flex items-baseline gap-2">
                                <span className="min-w-4 text-mute tabular-nums">{d.rank}</span>
                                <span className={`truncate font-semibold ${d.district === mine ? 'text-pri' : ''}`}>
                                    {place(d.district)}
                                </span>
                                <span className="truncate text-sm text-mute">
                                    {t('{0} student{1}', d.students, d.students === 1 ? '' : 's')}
                                </span>
                                <span className="ml-auto shrink-0 font-semibold tabular-nums">
                                    {t('{0} right', d.correct)}
                                </span>
                            </span>
                            <span className="mt-1 block h-2 rounded-full bg-line" aria-hidden="true">
                                <span
                                    className={`block h-full rounded-full ${d.district === mine ? 'bg-pri' : 'bg-sun'}`}
                                    style={{ width: `${(d.correct / most) * 100}%` }}
                                />
                            </span>
                        </button>
                    </li>
                ))}
            </ol>
        </section>
    );
}

function LastWeek({ ranks }: { ranks: RankRow[] }) {
    return (
        <section className="card overflow-hidden pt-5" aria-labelledby="last-week">
            <h2 id="last-week" className="px-5 text-lg font-bold">
                {t("Last week's top three")}
            </h2>
            <ol className="mt-2 divide-y divide-line">
                {ranks
                    .filter((r) => r.correct > 0)
                    .slice(0, 3)
                    .map((r) => (
                        <RankLine key={r.user_id} row={r} mine={false} />
                    ))}
            </ol>
        </section>
    );
}

const ways = ['/tests/new', '/mistakes', '/papers', '/exams'];

/** Where right answers come from, for a student who is not on the board yet. Pages an admin hides are left out. */
function Ways() {
    const items = useGroups()
        .flatMap((g) => g.items)
        .filter((i) => ways.includes(i.href));
    if (items.length === 0) return null;

    return (
        <section className="mt-6" aria-labelledby="ways">
            <h2 id="ways" className="mb-2 text-xl font-bold">
                {t('Get on the board')}
            </h2>
            <div className="grid grid-cols-2 gap-3 sm:auto-cols-fr sm:grid-flow-col sm:grid-cols-none">
                {items.map((i) => (
                    <Link
                        key={i.href}
                        href={i.href}
                        className="card group flex flex-col items-center gap-2 rounded-3xl px-3 py-4 text-center font-semibold outline-none hover:border-pri focus-visible:ring-2 focus-visible:ring-pri/40"
                    >
                        <MenuArt
                            href={i.href}
                            className="size-14 transition-transform duration-200 group-hover:-translate-y-0.5"
                        />
                        {i.label}
                    </Link>
                ))}
            </div>
        </section>
    );
}

function Rules({ rules }: { rules: string[] }) {
    return (
        <section className="card p-5 only:col-span-full" aria-labelledby="rules">
            <h2 id="rules" className="flex items-center gap-1 text-lg font-bold">
                {t('How to move up')}
                <HelpLink article="xp-and-leagues" />
            </h2>
            <ul className="mt-2 grid gap-x-6 gap-y-2 md:in-[section:only-child]:grid-cols-3">
                {rules.map((rule) => (
                    <li key={rule} className="flex gap-2.5">
                        <Icon name="check" className="mt-0.5 size-5 text-ok" />
                        {rule}
                    </li>
                ))}
            </ul>
        </section>
    );
}

function LeagueView({ league }: { league: Standing }) {
    const me = league.mine.user_id;
    const top = league.rows.filter((r) => r.xp > 0).slice(0, 3);
    const rest = league.rows.filter((r) => !top.includes(r));
    const up = league.top_tier ? [] : rest.filter((r) => r.rank <= league.promote);
    const others = rest.filter((r) => !up.includes(r));
    const xp = (n: number) => t('{0} XP', n);
    const lines = (rows: LeagueRow[]) => (
        <ol className="card divide-y divide-line">
            {rows.map((r) => (
                <Line key={r.user_id} rank={r.rank} who={r} mine={r.user_id === me} points={xp(r.xp)} />
            ))}
        </ol>
    );

    return (
        <>
            {league.last_week && (
                <p className="card mb-3 bg-ok-soft p-3 font-semibold">
                    {t('You moved up to {0}', say(league.last_week.tier_en, league.last_week.tier_bn))}
                </p>
            )}
            <Board
                line={t('{0} students in the race', league.members)}
                title={
                    <h1 className="text-3xl leading-tight font-bold">
                        {t('{0} league', say(league.tier_en, league.tier_bn))}
                    </h1>
                }
                ends={league.ends_at}
                note={
                    league.top_tier
                        ? t('Every right answer moves you up.')
                        : t('The top {0} move up a league.', league.promote)
                }
                podium={<Podium top={top.map((r) => ({ ...r, points: r.xp }))} me={me} points={xp} />}
            >
                {league.mine.xp > 0 ? (
                    <MyPlace
                        rank={league.mine.rank}
                        facts={[
                            xp(league.mine.xp),
                            t('Top {0}%', league.percentile),
                            `${t('Personal best')} ${xp(league.best)}`,
                        ]}
                        next={nextText(league.next, true)}
                    />
                ) : (
                    <NoPlace text={t('Right answers, the Daily Dose and mock tests all earn XP.')} />
                )}
            </Board>

            {up.length > 0 && (
                <section className="mt-6" aria-labelledby="moving-up">
                    <h2 id="moving-up" className="mb-2 text-xl font-bold">
                        {t('Top {0} move up', league.promote)}
                    </h2>
                    {lines(up)}
                </section>
            )}
            {others.length > 0 && (
                <section className="mt-6" aria-labelledby="others">
                    <h2 id="others" className="mb-2 text-xl font-bold">
                        {t('Everyone else')}
                    </h2>
                    {lines(others)}
                </section>
            )}
            <p className="mt-2 text-sm text-mute">
                {t('Only the upper part of each league is listed. Every week is a fresh start')}
            </p>
            <div className="mt-6">
                <Rules
                    rules={[
                        t('Right answers, the Daily Dose and mock tests all earn XP.'),
                        t('Everyone starts again from zero each Saturday.'),
                    ]}
                />
            </div>
        </>
    );
}
