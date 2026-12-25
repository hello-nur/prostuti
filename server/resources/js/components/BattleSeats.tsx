import Icon from '@/components/Icon';
import { language, t } from '@/lib/lang';

export interface Seat {
    user_id: number;
    name: string;
    status: 'invited' | 'joined';
    host: boolean;
    me: boolean;
    ready: boolean;
    rank: number | null;
    correct: number | null;
    seconds: number | null;
}

const letters = language === 'bn' ? 'কখগঘঙচছজঝঞ' : 'ABCDEFGHIJ';

/** firstLetter keeps a Bangla letter together with its vowel sign. */
const firstLetter = (name: string) => {
    const [first] = new Intl.Segmenter('bn', { granularity: 'grapheme' }).segment(name);
    return first?.segment.toUpperCase() ?? '';
};

/** The seats of a battle as one row of an answer sheet: a bubble fills when a student sits down. */
export default function BattleSeats({ seats, max }: { seats: Seat[]; max: number }) {
    const joined = seats.filter((s) => s.status === 'joined');
    return (
        <ol className="flex flex-wrap justify-center gap-x-2 gap-y-3" aria-label={t('Players')}>
            {Array.from({ length: Math.max(max, joined.length) }, (_, i) => joined[i]).map((seat, i) => (
                <li key={seat?.user_id ?? `empty-${i}`} className="w-14 text-center text-xs">
                    <span
                        className={`relative mx-auto grid size-12 place-items-center rounded-full border-2 text-xl font-bold ${
                            seat ? 'animate-pencil border-pri bg-pri text-pri-ink' : 'border-omr text-omr'
                        }`}
                    >
                        {seat ? firstLetter(seat.name) : letters[i]}
                        {seat?.ready && (
                            <span className="absolute -right-1 -bottom-1 grid size-6 place-items-center rounded-full bg-ok text-white">
                                <Icon name="check" className="size-4" />
                                <span className="sr-only">{t('Finished')}</span>
                            </span>
                        )}
                    </span>
                    <span className="mt-1 block truncate font-medium">
                        {seat ? (seat.me ? t('You') : seat.name) : t('Empty')}
                    </span>
                    {seat?.host && <span className="block text-mute">{t('Host')}</span>}
                </li>
            ))}
        </ol>
    );
}
