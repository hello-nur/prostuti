import { place } from '@/lang/places';
import { usePage } from '@inertiajs/react';
import { round } from '@/components/format';
import { t } from '@/lib/lang';
import type { RankRow, SharedProps } from '@/types';

function duration(seconds: number) {
    const m = Math.floor(seconds / 60);
    return `${m}:${String(seconds % 60).padStart(2, '0')}`;
}

const medal = ['bg-[#f4c542]/25 text-[#8a6400]', 'bg-[#c0c6cc]/35 text-[#4b5560]', 'bg-[#d08a4e]/25 text-[#7a4416]'];

/** A leaderboard, with the student's own row pinned below when they are outside the top. */
export default function RankTable({
    ranks,
    mine,
    showTime = false,
    unit = t('Score'),
}: {
    ranks: RankRow[];
    mine: RankRow | null;
    showTime?: boolean;
    unit?: string;
}) {
    const me = usePage<SharedProps>().props.auth.user?.id;
    const outside = mine && !ranks.some((r) => r.user_id === mine.user_id);

    if (ranks.length === 0) {
        return <p className="card p-5 text-sm text-mute">{t('Nobody here yet. Be the first.')}</p>;
    }

    const row = (r: RankRow) => (
        <tr key={r.user_id} className={r.user_id === me ? 'bg-pri-soft/70 font-semibold' : ''}>
            <td className="py-2.5 pl-4 pr-2">
                <span
                    className={`grid size-7 place-items-center rounded-full text-xs font-bold ${medal[r.rank - 1] ?? 'text-mute'}`}
                >
                    {r.rank}
                </span>
            </td>
            <td className="max-w-0 py-2.5 pr-2">
                <span className="block truncate">
                    {r.name}
                    {r.user_id === me && <span className="ml-1 text-xs font-normal text-pri">{t('(you)')}</span>}
                </span>
                {r.district && (
                    <span className="block truncate text-xs font-normal text-mute">{place(r.district)}</span>
                )}
            </td>
            <td className="py-2.5 pr-2 text-right tabular-nums">{round(r.score)}</td>
            <td className="hidden py-2.5 pr-2 text-right text-sm tabular-nums text-mute sm:table-cell">
                {r.correct} / {r.wrong}
            </td>
            {showTime && (
                <td className="py-2.5 pr-4 text-right text-sm tabular-nums text-mute">{duration(r.seconds)}</td>
            )}
        </tr>
    );

    return (
        <div className="card overflow-hidden">
            <table className="w-full table-fixed text-sm">
                <thead className="border-b border-line text-left text-xs text-mute">
                    <tr>
                        <th className="w-14 py-2 pl-4 font-medium">{t('Rank')}</th>
                        <th className="py-2 font-medium">{t('Student')}</th>
                        <th className="w-20 py-2 pr-2 text-right font-medium">{unit}</th>
                        <th className="hidden w-28 py-2 pr-2 text-right font-medium sm:table-cell">
                            {t('Right / wrong')}
                        </th>
                        {showTime && <th className="w-20 py-2 pr-4 text-right font-medium">{t('Time')}</th>}
                    </tr>
                </thead>
                <tbody className="divide-y divide-line">
                    {ranks.map(row)}
                    {outside && mine && (
                        <>
                            <tr aria-hidden="true">
                                <td colSpan={5} className="py-1 text-center text-xs text-mute">
                                    ⋯
                                </td>
                            </tr>
                            {row(mine)}
                        </>
                    )}
                </tbody>
            </table>
        </div>
    );
}
