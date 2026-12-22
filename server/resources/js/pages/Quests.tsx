import EmptyState from '@/components/EmptyState';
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
    day: 'Today · আজ',
    week: 'This week · এই সপ্তাহ',
    season: 'Season · মৌসুম',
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
        const text = `${c.title_en} on Prostuti`;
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

    return (
        <AppLayout title="Quests">
            <h1 className="text-2xl font-bold">Quests · কোয়েস্ট</h1>
            <p className="mt-1 text-sm text-mute">
                Small goals for today, this week and the season. Each one pays XP, and some give a badge.
            </p>

            <ul className="mt-5 grid gap-3 sm:grid-cols-2">
                {quests.map((q) => {
                    const pct = Math.round((q.progress / q.target) * 100);
                    return (
                        <li key={q.id} className={`card p-4 ${q.completed_at ? 'bg-ok-soft' : ''}`}>
                            <div className="flex items-start gap-2">
                                <span className="min-w-0 flex-1">
                                    <b className="block">{q.title_en}</b>
                                    <span className="block text-sm text-mute">{q.title_bn}</span>
                                </span>
                                <span className="text-xs text-mute">{periodName[q.period]}</span>
                            </div>
                            <div
                                className="mt-3 h-2 overflow-hidden rounded-full bg-line"
                                role="progressbar"
                                aria-valuenow={q.progress}
                                aria-valuemax={q.target}
                                aria-label={q.title_en}
                            >
                                <div className="h-full bg-pri" style={{ width: `${pct}%` }} />
                            </div>
                            <p className="mt-2 flex justify-between text-sm">
                                <span>
                                    {q.progress} / {q.target}
                                </span>
                                <span className="text-mute">
                                    {q.completed_at ? 'Done! · শেষ!' : `+${q.xp} XP`}
                                    {q.badge && ` · ${q.badge.icon} ${q.badge.name_en}`}
                                </span>
                            </p>
                        </li>
                    );
                })}
                {quests.length === 0 && (
                    <li className="sm:col-span-full">
                        <EmptyState
                            icon="award"
                            text="No quests are running right now. Your Daily Dose still earns XP."
                            bn="এখন কোনো কোয়েস্ট চলছে না। ডেইলি ডোজ করলেও XP পাবে।"
                            href="/dashboard"
                            action="Do today’s Daily Dose · আজকের ডোজ"
                            className=""
                        />
                    </li>
                )}
            </ul>

            <h2 className="mt-8 text-lg font-semibold">Badges · ব্যাজ</h2>
            {badges.length === 0 ? (
                <p className="mt-2 text-sm text-mute">Finish quests to earn badges. · কোয়েস্ট শেষ করে ব্যাজ জেতো।</p>
            ) : (
                <ul className="mt-2 flex flex-wrap gap-2">
                    {badges.map((b) => (
                        <li key={b.badge_id} className="rounded-full bg-pri-soft px-3 py-1 text-sm">
                            {b.badge?.icon} {b.badge?.name_en} · {b.badge?.name_bn}
                        </li>
                    ))}
                </ul>
            )}

            {cards.length > 0 && (
                <>
                    <h2 className="mt-8 text-lg font-semibold">Share · শেয়ার করো</h2>
                    <p className="text-sm text-mute">A picture of what you achieved, for Facebook or WhatsApp.</p>
                    <ul className="mt-3 grid grid-cols-2 gap-3 sm:grid-cols-4">
                        {cards.map((c) => (
                            <li key={`${c.kind}-${c.ref}`} className="card overflow-hidden">
                                <img src={c.url} alt={c.title_en} className="aspect-square w-full" loading="lazy" />
                                <button
                                    className="btn-soft m-2 w-[calc(100%-1rem)] py-1.5 text-sm"
                                    onClick={() => share(c)}
                                >
                                    Share
                                </button>
                            </li>
                        ))}
                    </ul>
                </>
            )}
        </AppLayout>
    );
}
