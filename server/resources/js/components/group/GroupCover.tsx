import { coverOf, emblemOf } from '@/components/group/look';
import { t } from '@/lib/lang';

const letters = 'ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789';

/** A group's cover: its key filled in on an answer sheet, so two groups with one name still look different. */
export function Cover({ look, className = '' }: { look: { key: string; cover: string }; className?: string }) {
    return (
        <div
            aria-hidden="true"
            className={`relative overflow-hidden ${className}`}
            style={{ background: coverOf(look.cover).color }}
        >
            <svg viewBox="0 0 224 128" className="absolute top-0 right-3 h-full" preserveAspectRatio="xMaxYMid meet">
                {look.key.split('').flatMap((letter, column) =>
                    [0, 1, 2, 3, 4].map((row) => {
                        const filled = letters.indexOf(letter) % 5 === row;
                        return (
                            <circle
                                key={`${column}-${row}`}
                                cx={14 + column * 28}
                                cy={14 + row * 25}
                                r={9}
                                fill={filled ? '#ffc542' : 'none'}
                                stroke={filled ? '#ffc542' : '#ffffff66'}
                                strokeWidth={1.6}
                            />
                        );
                    }),
                )}
            </svg>
        </div>
    );
}

export function Emblem({ emblem, className = 'size-20 text-4xl' }: { emblem: string; className?: string }) {
    return (
        <span
            aria-hidden="true"
            className={`relative grid shrink-0 place-items-center rounded-2xl border-4 border-card bg-sun ${className}`}
        >
            {emblemOf(emblem).art}
        </span>
    );
}

export function Openness({ open }: { open: boolean }) {
    return <span>{open ? `🌐 ${t('Public group')}` : `🔒 ${t('Private group')}`}</span>;
}

export function memberCount(members: number) {
    return members === 1 ? t('1 member') : t('{0} members', members);
}

/** The leader's rules, one on each line. */
export function RuleList({ rules }: { rules: string }) {
    return (
        <ol className="list-decimal space-y-1 pl-5 break-words">
            {rules.split('\n').map((rule, i) => (
                <li key={i}>{rule}</li>
            ))}
        </ol>
    );
}
