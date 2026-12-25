import { t } from '@/lib/lang';

export interface Heading {
    school: string;
    title: string;
    minutes: number;
}

/** The three things a teacher writes at the top of a paper. */
export default function PaperHeading({
    value,
    errors,
    onChange,
}: {
    value: Heading;
    errors: Partial<Record<keyof Heading, string>>;
    onChange: (change: Partial<Heading>) => void;
}) {
    return (
        <div className="grid gap-3 sm:grid-cols-2">
            <label className="sm:col-span-2">
                <span className="label">{t('School name')}</span>
                <input
                    className="field"
                    maxLength={150}
                    value={value.school}
                    onChange={(e) => onChange({ school: e.target.value })}
                />
                {errors.school && <span className="text-sm text-bad">{errors.school}</span>}
            </label>
            <label>
                <span className="label">{t('Name of the exam')}</span>
                <input
                    className="field"
                    maxLength={150}
                    value={value.title}
                    onChange={(e) => onChange({ title: e.target.value })}
                />
                {errors.title && <span className="text-sm text-bad">{errors.title}</span>}
            </label>
            <label>
                <span className="label">{t('Time in minutes')}</span>
                <input
                    type="number"
                    min={5}
                    max={300}
                    className="field"
                    value={value.minutes || ''}
                    onChange={(e) => onChange({ minutes: Number(e.target.value) })}
                />
                {errors.minutes && <span className="text-sm text-bad">{errors.minutes}</span>}
            </label>
        </div>
    );
}
