import { useState } from 'react';

export interface Dates {
    from: string;
    to: string;
}

/** The date that is some days before another, both as 2026-12-27. */
export function daysBefore(day: string, days: number) {
    const at = new Date(`${day}T00:00:00Z`);
    at.setUTCDate(at.getUTCDate() - days);
    return at.toISOString().slice(0, 10);
}

/** Today, the last days up to a quarter of a year, or any two dates. */
export default function ActivityDates({
    dates,
    today,
    onChange,
}: {
    dates: Dates;
    today: string;
    onChange: (dates: Dates) => void;
}) {
    const [draft, setDraft] = useState(dates);
    const choose = (next: Dates) => {
        setDraft(next);
        onChange(next);
    };

    return (
        <div className="flex flex-wrap items-center gap-2 text-sm">
            {[1, 7, 30, 90].map((n) => {
                const range = { from: daysBefore(today, n - 1), to: today };
                const on = dates.from === range.from && dates.to === range.to;
                return (
                    <button
                        key={n}
                        type="button"
                        className={`${on ? 'btn-pri' : 'btn-soft'} py-1.5`}
                        aria-pressed={on}
                        onClick={() => choose(range)}
                    >
                        {n === 1 ? 'Today · আজ' : `${n} days · ${n} দিন`}
                    </button>
                );
            })}
            <form
                className="flex flex-wrap items-center gap-2"
                onSubmit={(e) => {
                    e.preventDefault();
                    onChange(draft);
                }}
            >
                <input
                    type="date"
                    className="field w-auto py-1.5"
                    aria-label="First day"
                    required
                    max={draft.to}
                    value={draft.from}
                    onChange={(e) => setDraft({ ...draft, from: e.target.value })}
                />
                <span className="text-mute">to</span>
                <input
                    type="date"
                    className="field w-auto py-1.5"
                    aria-label="Last day"
                    required
                    min={draft.from}
                    max={today}
                    value={draft.to}
                    onChange={(e) => setDraft({ ...draft, to: e.target.value })}
                />
                <button className="btn-soft py-1.5">Show · দেখাও</button>
            </form>
        </div>
    );
}

/** The credit that the maker of the free address list asks for, on every page that shows an area. */
export function AreaCredit() {
    return (
        <p className="mt-2 text-xs text-mute">
            The area is a guess from the internet connection. Mobile internet often shows Dhaka for a student who is
            somewhere else, so trust the district on the profile first.{' '}
            <a href="https://db-ip.com" className="underline" target="_blank" rel="noreferrer">
                IP Geolocation by DB-IP
            </a>
        </p>
    );
}
