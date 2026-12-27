import AvatarArt from '@/components/AvatarArt';
import { t } from '@/lib/lang';

/** One student on a podium or in a race, whatever the points are. */
export interface Racer {
    rank: number;
    user_id: number;
    name: string;
    points: number;
    avatar_icon?: string | null;
}

/** A student's drawn picture, or the first letter of their name. */
export function Face({
    who,
    className = 'size-10 text-base',
}: {
    who: { name: string; avatar_icon?: string | null };
    className?: string;
}) {
    if (who.avatar_icon) return <AvatarArt icon={who.avatar_icon} className={className} />;

    return (
        <span
            aria-hidden="true"
            className={`grid shrink-0 place-items-center rounded-full bg-pri-soft font-bold text-pri ${className}`}
        >
            {Array.from(who.name)[0]?.toUpperCase()}
        </span>
    );
}

/** How long is left until the week ends. */
export function timeLeft(ends: string) {
    const minutes = Math.max(0, Math.floor((Date.parse(ends) - Date.now()) / 60_000));
    const hours = Math.floor(minutes / 60);
    if (hours >= 24) return t('{0} d {1} h left', Math.floor(hours / 24), hours % 24);
    return t('{0} h {1} min left', hours, minutes % 60);
}

/** Gold, silver and bronze. Dark ink reads on all three, in both themes. */
export const medals = ['bg-sun', 'bg-[#c9d6e6]', 'bg-[#f0b48a]'];

const heights = ['h-24 sm:h-32', 'h-16 sm:h-22', 'h-12 sm:h-15'];

/** Three steps on a green board, second and third beside the first. A place nobody holds yet is drawn as an open seat. */
export default function Podium({ top, me, points }: { top: Racer[]; me: number; points: (n: number) => string }) {
    return (
        <ol className="mx-auto grid w-full max-w-md grid-cols-3 items-end gap-2 sm:gap-3">
            {[0, 1, 2].map((i) => {
                const who = top[i];
                const face = i === 0 ? 'size-18 text-3xl sm:size-22' : 'size-14 text-2xl sm:size-17';

                return (
                    <li
                        key={i}
                        className={`flex min-w-0 flex-col items-center text-center ${['order-2', 'order-1', 'order-3'][i]}`}
                    >
                        {i === 0 && (
                            <svg viewBox="0 0 40 24" aria-hidden="true" className="mb-1 w-9">
                                <path
                                    d="M4 21 2 6l10 7 8-12 8 12 10-7-2 15z"
                                    className={who ? 'fill-sun' : 'fill-white/25'}
                                />
                            </svg>
                        )}
                        {who ? (
                            <Face
                                who={who}
                                className={`ring-4 ${who.user_id === me ? 'ring-sun' : 'ring-white/20'} ${face}`}
                            />
                        ) : (
                            <span className={`rounded-full border-3 border-dashed border-white/50 ${face}`} />
                        )}
                        <span className={`mt-2 w-full truncate font-semibold ${who ? '' : 'text-sm text-board-mute'}`}>
                            {who ? (who.user_id === me ? t('You') : who.name.split(' ')[0]) : t('Empty place')}
                        </span>
                        <span className="min-h-5 text-sm text-board-mute">{who && points(who.points)}</span>
                        <span
                            className={`mt-2 grid w-full place-items-center rounded-t-2xl font-display text-3xl font-bold sm:text-4xl ${heights[i]} ${
                                who ? `${medals[Math.min(who.rank, 3) - 1]} text-sun-ink` : 'bg-white/10 text-white/60'
                            }`}
                        >
                            {who?.rank ?? i + 1}
                        </span>
                    </li>
                );
            })}
        </ol>
    );
}
