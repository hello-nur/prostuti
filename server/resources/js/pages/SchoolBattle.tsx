import { place } from '@/lang/places';
import { Link } from '@inertiajs/react';
import AppLayout from '@/layouts/AppLayout';
import { say, t } from '@/lib/lang';

interface SchoolRank {
    rank: number;
    school_id: ID;
    name_en: string;
    name_bn: string;
    district: string;
    active: number;
    avg_xp: number;
}

interface ClassRank {
    track: string;
    name_en: string;
    name_bn: string;
    active: number;
    avg_xp: number;
}

export default function SchoolBattle({
    ranks,
    mine,
    school,
    classes,
    min_active,
    young,
}: {
    ranks: SchoolRank[];
    mine: SchoolRank | null;
    school: { name_en: string; name_bn: string } | null;
    classes: ClassRank[];
    min_active: number;
    young: boolean;
}) {
    return (
        <AppLayout title={t('School battle')}>
            <h1 className="text-2xl font-bold">{t('School battle')}</h1>
            <p className="mt-1 text-sm text-mute">
                {t(
                    'Schools are ranked by the average XP of their students who practised this week, not the total, so a small school can beat a big one. A school needs {0} active students to be ranked. It starts again each Saturday.',
                    min_active,
                )}
            </p>

            {!school ? (
                <p className="card mt-4 p-4 text-sm">
                    <Link href="/profile" className="text-pri hover:underline">
                        {t('Pick your school in your profile')}
                    </Link>{' '}
                    {t('to play for it.')}
                </p>
            ) : (
                <div className="card mt-4 p-4">
                    <b>{say(school.name_en, school.name_bn)}</b>
                    <p className="text-sm text-mute">
                        {mine
                            ? t('Rank {0} · {1} XP average from {2} students', mine.rank, mine.avg_xp, mine.active)
                            : t('Not ranked yet: {0} students need to practise this week.', min_active)}
                    </p>
                </div>
            )}

            {classes.length > 0 && !young && (
                <>
                    <h2 className="mt-6 text-lg font-semibold">{t('Class battle')}</h2>
                    <ol className="card mt-2 divide-y divide-line text-sm">
                        {classes.map((c, i) => (
                            <li key={c.track} className="flex gap-3 p-3">
                                <span className="w-5 text-mute">{i + 1}</span>
                                <span className="flex-1">
                                    {say(c.name_en, c.name_bn)}
                                    <span className="block text-xs text-mute">{t('{0} students', c.active)}</span>
                                </span>
                                <span className="tabular-nums">{t('{0} XP', c.avg_xp)}</span>
                            </li>
                        ))}
                    </ol>
                </>
            )}

            <h2 className="mt-6 text-lg font-semibold">{t('Top schools this week')}</h2>
            <ol className="card mt-2 divide-y divide-line text-sm">
                {ranks.map((r) => (
                    <li
                        key={r.school_id}
                        className={`flex gap-3 p-3 ${r.school_id === mine?.school_id ? 'bg-pri-soft/70 font-semibold' : ''}`}
                    >
                        <span className="w-6 text-right tabular-nums text-mute">{r.rank}</span>
                        <span className="min-w-0 flex-1">
                            <span className="block truncate">{say(r.name_en, r.name_bn)}</span>
                            <span className="block text-xs text-mute">
                                {t('{0} · {1} students', place(r.district), r.active)}
                            </span>
                        </span>
                        <span className="tabular-nums">{t('{0} XP', r.avg_xp)}</span>
                    </li>
                ))}
                {ranks.length === 0 && (
                    <li className="p-5 text-mute">{t('No school has enough active students yet.')}</li>
                )}
            </ol>
        </AppLayout>
    );
}
