import EmptyState from '@/components/EmptyState';
import { say, t } from '@/lib/lang';
import { usePages } from '@/components/Pager';
import AppLayout from '@/layouts/AppLayout';
import type { Badge, EarnedBadge } from '@/types';

interface QuestState {
    id: number;
    title_en: string;
    title_bn: string;
    goal: string;
    target: number;
    period: string;
    xp: number;
    progress: number;
    completed_at: string | null;
    ends_at: string | null;
    badge?: Badge;
}

interface Card {
    kind: string;
    ref: number;
    title_en: string;
    title_bn: string;
    url: string;
}

const periodName: Record<string, string> = {
    day: t('Today'),
    week: t('This week'),
    season: t('Season'),
};

export default function Quests({
    quests,
    badges,
    cards,
}: {
    quests: QuestState[];
    badges: EarnedBadge[];
    cards: Card[];
}) {
    const share = async (c: Card) => {
        const text = t('{0} on Prostuti', say(c.title_en, c.title_bn));
        if (navigator.share) {
            try {
                const blob = await (await fetch(c.url)).blob();
                const file = new File([blob], 'prostuti.png', { type: 'image/png' });
                if (navigator.canShare?.({ files: [file] })) {
                    await navigator.share({ files: [file], text });
                    return;
                }
                await navigator.share({ url: c.url, text });
                return;
            } catch {
                // The student closed the share sheet, or the browser cannot share files: open the picture instead.
            }
        }
        window.open(c.url, '_blank', 'noopener');
    };

    const { shown, pager } = usePages(quests, 12);

    return (
        <AppLayout title={t('Quests')}>
            <h1 className="text-2xl font-bold">{t('Quests')}</h1>
            <p className="mt-1 text-sm text-mute">
                {t('Small goals for today, this week and the season. Each one pays XP, and some give a badge.')}
            </p>

            <ul className="mt-5 grid gap-3 sm:grid-cols-2">
                {shown.map((q) => {
                    const pct = Math.round((q.progress / q.target) * 100);
                    return (
                        <li key={q.id} className={`card p-4 ${q.completed_at ? 'bg-ok-soft' : ''}`}>
                            <div className="flex items-start gap-2">
                                <span className="min-w-0 flex-1">
                                    <b className="block">{say(q.title_en, q.title_bn)}</b>
                                </span>
                                <span className="text-xs text-mute">{periodName[q.period]}</span>
                            </div>
                            <div
                                className="mt-3 h-2 overflow-hidden rounded-full bg-line"
                                role="progressbar"
                                aria-valuenow={q.progress}
                                aria-valuemax={q.target}
                                aria-label={say(q.title_en, q.title_bn)}
                            >
                                <div className="h-full bg-pri" style={{ width: `${pct}%` }} />
                            </div>
                            <p className="mt-2 flex justify-between text-sm">
                                <span>
                                    {q.progress} / {q.target}
                                </span>
                                <span className="text-mute">
                                    {q.completed_at ? t('Done!') : t('+{0} XP', q.xp)}
                                    {q.badge && ` · ${q.badge.icon} ${say(q.badge.name_en, q.badge.name_bn)}`}
                                </span>
                            </p>
                        </li>
                    );
                })}
                {quests.length === 0 && (
                    <li className="sm:col-span-full">
                        <EmptyState
                            icon="award"
                            text={t('No quests are running right now. Your Daily Dose still earns XP.')}
                            href="/dashboard"
                            action={t('Do today’s Daily Dose')}
                            className=""
                        />
                    </li>
                )}
            </ul>
            {pager}

            <h2 className="mt-8 text-lg font-semibold">{t('Badges')}</h2>
            {badges.length === 0 ? (
                <p className="mt-2 text-sm text-mute">{t('Finish quests to earn badges.')}</p>
            ) : (
                <ul className="mt-2 flex flex-wrap gap-2">
                    {badges.map((b) => (
                        <li key={b.badge_id} className="rounded-full bg-pri-soft px-3 py-1 text-sm">
                            {b.badge?.icon} {say(b.badge?.name_en, b.badge?.name_bn)}
                        </li>
                    ))}
                </ul>
            )}

            {cards.length > 0 && (
                <>
                    <h2 className="mt-8 text-lg font-semibold">{t('Share')}</h2>
                    <p className="text-sm text-mute">
                        {t('A picture of what you achieved, for Facebook or WhatsApp.')}
                    </p>
                    <ul className="mt-3 grid grid-cols-2 gap-3 sm:grid-cols-4">
                        {cards.map((c) => (
                            <li key={`${c.kind}-${c.ref}`} className="card overflow-hidden">
                                <img
                                    src={c.url}
                                    alt={say(c.title_en, c.title_bn)}
                                    className="aspect-square w-full"
                                    loading="lazy"
                                />
                                <button
                                    className="btn-soft m-2 w-[calc(100%-1rem)] py-1.5 text-sm"
                                    onClick={() => share(c)}
                                >
                                    {t('Share')}
                                </button>
                            </li>
                        ))}
                    </ul>
                </>
            )}
        </AppLayout>
    );
}
